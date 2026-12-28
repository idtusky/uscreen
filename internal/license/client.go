package license

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Common license-check errors, so callers (and the UI) can tell them apart.
var (
	// ErrNotActivated: no cached activation and no server to ask (or the
	// activation file is missing).
	ErrNotActivated = errors.New("not activated")
	// ErrExpired: the token's valid_until has passed.
	ErrExpired = errors.New("license expired")
	// ErrMismatch: the token belongs to a different license/device than
	// this machine's configuration.
	ErrMismatch = errors.New("license/device mismatch")
)

// Config is everything the client needs to verify uscreen's license.
type Config struct {
	// Server is the seatkeyd base URL (path B). Empty means pure offline:
	// only the pre-placed activation file is used (path A).
	Server string
	// LicenseKey identifies the license; required for online and offline
	// consistency checks.
	LicenseKey string
	// DeviceID is this machine's identifier (use deviceid.Machine()).
	DeviceID string
	// DeviceName is reported to the server on first activation.
	DeviceName string
	// PublicKey is the base64 server public key, embedded at build time or
	// read from a file; used to verify every envelope.
	PublicKey string
	// StateDir is where activation.json, revocations.json are cached. Empty
	// defaults to ".uscreen-license" next to the executable.
	StateDir string
	// ActivationPath, when set, is a pre-placed offline activation file
	// (path A) that seeds the cache on first run.
	ActivationPath string
}

// Status is what a successful check produces; useful for a UI badge.
type Status struct {
	LicenseKey string     `json:"license_key"`
	Product    string     `json:"product"`
	DeviceID   string     `json:"device_id"`
	Offline    bool       `json:"offline"`
	IssuedAt   time.Time  `json:"issued_at"`
	ValidUntil time.Time  `json:"valid_until"`
	LicenseExp *time.Time `json:"license_expires_at,omitempty"`
	SeatsMax   int        `json:"seats_max"`
	SeatsUsed  int        `json:"seats_used"`
}

// EnsureValid performs the startup license check and returns the verified
// status. It never needs the network to fail closed: with a cached envelope
// the machine keeps running until valid_until (path B's grace period, path
// A's offline window), and the signed revocation list is checked from the
// local copy when the network is unavailable.
func EnsureValid(cfg Config) (Status, error) {
	c := &client{cfg: cfg}
	return c.ensureValid(time.Now())
}

// serverTimeout bounds every server call: a kiosk must not hang at startup
// on a dead network.
const serverTimeout = 5 * time.Second

type client struct {
	cfg      Config
	stateDir string
	pub      ed25519.PublicKey
	http     *http.Client
}

func (c *client) ensureValid(now time.Time) (Status, error) {
	if c.cfg.PublicKey == "" {
		return Status{}, errors.New("license: no public key configured")
	}
	pub, err := DecodePublicKey(c.cfg.PublicKey)
	if err != nil {
		return Status{}, fmt.Errorf("license: bad public key: %w", err)
	}
	c.pub = pub
	c.http = &http.Client{Timeout: serverTimeout}

	if c.cfg.StateDir == "" {
		exe, err := os.Executable()
		if err != nil {
			return Status{}, fmt.Errorf("license: cannot locate state dir: %w", err)
		}
		c.stateDir = filepath.Join(filepath.Dir(exe), ".uscreen-license")
	} else {
		c.stateDir = c.cfg.StateDir
	}
	if err := os.MkdirAll(c.stateDir, 0o700); err != nil {
		return Status{}, fmt.Errorf("license: state dir: %w", err)
	}

	// Seed a fresh activation from the pre-placed offline file (path A) when
	// there is no cache yet.
	cached, err := c.loadCachedActivation()
	if err != nil {
		return Status{}, err
	}
	if cached == nil && c.cfg.ActivationPath != "" {
		env, err := readEnvelope(c.cfg.ActivationPath)
		if err != nil {
			return Status{}, fmt.Errorf("license: activation file %s: %w", c.cfg.ActivationPath, err)
		}
		if err := writeEnvelope(filepath.Join(c.stateDir, "activation.json"), env); err != nil {
			return Status{}, err
		}
		cached = &env
	}

	// Online path B: ask the server to (re)issue a token. On success we cache
	// it and refresh the revocation list; on any failure we keep what we have
	// and fall through to the offline checks.
	if c.cfg.Server != "" {
		if env, err := c.refreshOnline(); err == nil {
			cached = &env
			_ = c.fetchRevocations() // best effort; the local copy is still checked
		} else if cached == nil {
			return Status{}, fmt.Errorf("license: no cached activation and server unreachable: %w", err)
		}
	}

	if cached == nil {
		return Status{}, ErrNotActivated
	}
	return c.verifyCached(*cached, now)
}

// verifyCached runs every offline check on an envelope: signature, identity,
// expiry, and revocation.
func (c *client) verifyCached(env Envelope, now time.Time) (Status, error) {
	var tok Token
	if err := Verify(c.pub, env, &tok); err != nil {
		return Status{}, fmt.Errorf("license: activation signature invalid: %w", err)
	}
	if tok.LicenseKey != "" && c.cfg.LicenseKey != "" && tok.LicenseKey != c.cfg.LicenseKey {
		return Status{}, fmt.Errorf("%w: token is for %q, configured %q", ErrMismatch, tok.LicenseKey, c.cfg.LicenseKey)
	}
	if tok.DeviceID != "" && c.cfg.DeviceID != "" && tok.DeviceID != c.cfg.DeviceID {
		return Status{}, fmt.Errorf("%w: token is for device %q, this machine is %q", ErrMismatch, tok.DeviceID, c.cfg.DeviceID)
	}
	if now.After(tok.ValidUntil) {
		return Status{}, fmt.Errorf("%w: valid until %s", ErrExpired, tok.ValidUntil.Format(time.RFC3339))
	}

	revEnv, err := c.loadRevocations()
	if err != nil {
		return Status{}, fmt.Errorf("license: revocation list unreadable: %w", err)
	}
	if err := CheckRevocations(c.pub, revEnv, tok); err != nil {
		if errors.Is(err, ErrRevoked) {
			return Status{}, err
		}
		return Status{}, err
	}

	return Status{
		LicenseKey: tok.LicenseKey,
		Product:    tok.Product,
		DeviceID:   tok.DeviceID,
		Offline:    tok.Offline,
		IssuedAt:   tok.IssuedAt,
		ValidUntil: tok.ValidUntil,
		LicenseExp: tok.LicenseExp,
		SeatsMax:   tok.SeatsMax,
		SeatsUsed:  tok.SeatsUsed,
	}, nil
}

func (c *client) loadCachedActivation() (*Envelope, error) {
	env, err := readEnvelope(filepath.Join(c.stateDir, "activation.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("license: cached activation unreadable: %w", err)
	}
	return &env, nil
}

// refreshOnline asks the server for a fresh token: validate for an existing
// activation, activate as a fallback (e.g. after the seat was freed and
// re-activated). Both answers are signature-checked before being cached.
func (c *client) refreshOnline() (Envelope, error) {
	attempts := []string{"/v1/validate"}
	if env, err := c.loadCachedActivation(); err == nil && env != nil {
		// A cached offline activation was never registered with this server:
		// activate first so the device gets a seat.
		var tok Token
		if err := Verify(c.pub, *env, &tok); err == nil && tok.Offline {
			attempts = []string{"/v1/activate", "/v1/validate"}
		}
	}
	attempts = append(attempts, "/v1/activate")

	var lastErr error
	for _, path := range attempts {
		env, err := c.postActivation(path)
		if err != nil {
			lastErr = err
			continue
		}
		return env, nil
	}
	return Envelope{}, lastErr
}

func (c *client) postActivation(path string) (Envelope, error) {
	req := map[string]string{
		"license_key": c.cfg.LicenseKey,
		"device_id":   c.cfg.DeviceID,
	}
	if path == "/v1/activate" {
		req["device_name"] = c.cfg.DeviceName
	}
	data, err := json.Marshal(req)
	if err != nil {
		return Envelope{}, err
	}

	resp, err := c.http.Post(c.cfg.Server+path, "application/json", bytes.NewReader(data))
	if err != nil {
		return Envelope{}, fmt.Errorf("contact %s%s: %w", c.cfg.Server, path, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return Envelope{}, fmt.Errorf("server rejected %s: %s", path, firstMessage(body))
	}

	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return Envelope{}, fmt.Errorf("decode %s response: %w", path, err)
	}
	if err := Verify(c.pub, env, &Token{}); err != nil {
		return Envelope{}, fmt.Errorf("server response failed signature check: %w", err)
	}
	if err := writeEnvelope(filepath.Join(c.stateDir, "activation.json"), env); err != nil {
		return Envelope{}, err
	}
	return env, nil
}

// fetchRevocations pulls the signed revocation list from the server and
// stores it; failures keep whatever is already on disk.
func (c *client) fetchRevocations() error {
	resp, err := c.http.Get(c.cfg.Server + "/v1/revocations")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("server returned %d", resp.StatusCode)
	}
	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return err
	}
	if err := Verify(c.pub, env, &RevocationList{}); err != nil {
		return fmt.Errorf("revocation list failed signature check: %w", err)
	}

	// Rollback guard: never replace a newer local list with an older one.
	if local, err := c.loadRevocations(); err == nil && local != nil {
		var a, b RevocationList
		if Verify(c.pub, *local, &a) == nil && Verify(c.pub, env, &b) == nil && a.GeneratedAt.After(b.GeneratedAt) {
			return errors.New("server sent an older revocation list; keeping the local one")
		}
	}
	return writeEnvelope(filepath.Join(c.stateDir, "revocations.json"), env)
}

func (c *client) loadRevocations() (*Envelope, error) {
	env, err := readEnvelope(filepath.Join(c.stateDir, "revocations.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &env, nil
}

func readEnvelope(path string) (Envelope, error) {
	var env Envelope
	data, err := os.ReadFile(path) //nolint:gosec // path is inside the local state directory
	if err != nil {
		return env, err
	}
	err = json.Unmarshal(data, &env)
	return env, err
}

func writeEnvelope(path string, env Envelope) error {
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func firstMessage(body []byte) string {
	var apiErr struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &apiErr) == nil && apiErr.Message != "" {
		return apiErr.Message
	}
	return string(body)
}
