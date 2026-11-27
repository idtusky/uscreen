package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fixture struct {
	priv ed25519.PrivateKey
	pub  ed25519.PublicKey
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	seed, err := GenerateSeed()
	if err != nil {
		t.Fatalf("GenerateSeed: %v", err)
	}
	priv, pub, err := KeypairFromSeed(seed)
	if err != nil {
		t.Fatalf("KeypairFromSeed: %v", err)
	}
	return fixture{priv: priv, pub: pub}
}

func (f fixture) cfg(dir string, now time.Time) Config {
	return Config{
		LicenseKey: "SEAT-AAAA-BBBB-CCCC-DDDD",
		DeviceID:   "device-1",
		PublicKey:  EncodePublicKey(f.pub),
		StateDir:   dir,
	}
}

func (f fixture) token(now time.Time) Token {
	return Token{
		LicenseKey: "SEAT-AAAA-BBBB-CCCC-DDDD",
		Product:    "uscreen",
		DeviceID:   "device-1",
		SeatsMax:   1,
		SeatsUsed:  1,
		Status:     "active",
		IssuedAt:   now.Add(-time.Hour),
		ValidUntil: now.Add(24 * time.Hour),
		Offline:    true,
	}
}

func (f fixture) activation(t *testing.T, tok Token) Envelope {
	t.Helper()
	env, err := Sign(f.priv, tok)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	return env
}

func writeActivation(t *testing.T, dir string, env Envelope) string {
	t.Helper()
	path := filepath.Join(dir, "activation.json")
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestEnsureValidOfflineActivation(t *testing.T) {
	f := newFixture(t)
	dir := t.TempDir()
	now := time.Now()

	env := f.activation(t, f.token(now))
	cfg := f.cfg(dir, now)
	cfg.ActivationPath = writeActivation(t, t.TempDir(), env)

	st, err := EnsureValid(cfg)
	if err != nil {
		t.Fatalf("EnsureValid: %v", err)
	}
	if !st.Offline || st.LicenseKey != cfg.LicenseKey || st.DeviceID != cfg.DeviceID {
		t.Fatalf("unexpected status: %+v", st)
	}
	// The activation file was cached locally.
	if _, err := os.Stat(filepath.Join(dir, "activation.json")); err != nil {
		t.Fatalf("expected activation cache: %v", err)
	}
}

func TestEnsureValidWithoutActivationIsNotActivated(t *testing.T) {
	f := newFixture(t)
	_, err := EnsureValid(f.cfg(t.TempDir(), time.Now()))
	if !errors.Is(err, ErrNotActivated) {
		t.Fatalf("got %v, want ErrNotActivated", err)
	}
}

func TestEnsureValidExpired(t *testing.T) {
	f := newFixture(t)
	now := time.Now()
	tok := f.token(now)
	tok.ValidUntil = now.Add(-time.Minute)

	dir := t.TempDir()
	cfg := f.cfg(dir, now)
	cfg.ActivationPath = writeActivation(t, t.TempDir(), f.activation(t, tok))

	_, err := EnsureValid(cfg)
	if !errors.Is(err, ErrExpired) {
		t.Fatalf("got %v, want ErrExpired", err)
	}
}

func TestEnsureValidDeviceMismatch(t *testing.T) {
	f := newFixture(t)
	now := time.Now()
	dir := t.TempDir()
	cfg := f.cfg(dir, now)
	cfg.DeviceID = "another-machine"
	cfg.ActivationPath = writeActivation(t, t.TempDir(), f.activation(t, f.token(now)))

	_, err := EnsureValid(cfg)
	if !errors.Is(err, ErrMismatch) {
		t.Fatalf("got %v, want ErrMismatch", err)
	}
}

func TestEnsureValidTamperedActivation(t *testing.T) {
	f := newFixture(t)
	now := time.Now()
	env := f.activation(t, f.token(now))
	// Re-sign with a different key: the payload stays, the signature is wrong.
	other := newFixture(t)
	env, _ = Sign(other.priv, f.token(now))

	dir := t.TempDir()
	cfg := f.cfg(dir, now)
	cfg.ActivationPath = writeActivation(t, t.TempDir(), env)

	_, err := EnsureValid(cfg)
	if err == nil || !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("got %v, want ErrInvalidSignature", err)
	}
}

// fakeSeatkey serves a signed activation/validate envelope and a signed
// revocation list, so the online path can be tested without a real server.
func fakeSeatkey(t *testing.T, f fixture, tok Token, revocations *Envelope) *httptest.Server {
	t.Helper()
	env := f.activation(t, tok)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/activate", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(env)
	})
	mux.HandleFunc("/v1/validate", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(env)
	})
	mux.HandleFunc("/v1/revocations", func(w http.ResponseWriter, r *http.Request) {
		if revocations == nil {
			_ = json.NewEncoder(w).Encode(Envelope{})
			return
		}
		_ = json.NewEncoder(w).Encode(*revocations)
	})
	return httptest.NewServer(mux)
}

func TestEnsureValidOnlineActivation(t *testing.T) {
	f := newFixture(t)
	now := time.Now()
	srv := fakeSeatkey(t, f, f.token(now), nil)
	defer srv.Close()

	dir := t.TempDir()
	cfg := f.cfg(dir, now)
	cfg.Server = srv.URL

	st, err := EnsureValid(cfg)
	if err != nil {
		t.Fatalf("EnsureValid online: %v", err)
	}
	if st.LicenseKey != cfg.LicenseKey {
		t.Fatalf("unexpected status: %+v", st)
	}
	if _, err := os.Stat(filepath.Join(dir, "activation.json")); err != nil {
		t.Fatalf("online activation must be cached: %v", err)
	}
}

func TestEnsureValidOnlineRevoked(t *testing.T) {
	f := newFixture(t)
	now := time.Now()
	tok := f.token(now)
	tok.IssuedAt = now.Add(-2 * time.Hour)

	revEnv, err := Sign(f.priv, RevocationList{
		Type:        RevocationListType,
		GeneratedAt: now,
		Entries: []RevocationEntry{{
			LicenseKey: tok.LicenseKey,
			DeviceID:   tok.DeviceID,
			RevokedAt:  now.Add(-time.Hour),
			Reason:     "seat_freed",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := fakeSeatkey(t, f, tok, &revEnv)
	defer srv.Close()

	cfg := f.cfg(t.TempDir(), now)
	cfg.Server = srv.URL

	_, err = EnsureValid(cfg)
	if !errors.Is(err, ErrRevoked) {
		t.Fatalf("got %v, want ErrRevoked", err)
	}
}

func TestEnsureValidFallsBackToCacheWhenServerDown(t *testing.T) {
	f := newFixture(t)
	now := time.Now()
	dir := t.TempDir()

	// Cache a valid activation, then point the client at a dead server.
	cfg := f.cfg(dir, now)
	cfg.ActivationPath = writeActivation(t, t.TempDir(), f.activation(t, f.token(now)))
	if _, err := EnsureValid(cfg); err != nil {
		t.Fatalf("seed cache: %v", err)
	}

	cfg.Server = "http://127.0.0.1:1" // nothing listens there
	st, err := EnsureValid(cfg)
	if err != nil {
		t.Fatalf("cached activation must survive an unreachable server: %v", err)
	}
	if !st.Offline {
		t.Fatalf("unexpected status: %+v", st)
	}
}

func TestCryptoRoundTripAndTamper(t *testing.T) {
	f := newFixture(t)
	tok := Token{LicenseKey: "k", DeviceID: "d", SeatsMax: 2}

	env, err := Sign(f.priv, tok)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	var got Token
	if err := Verify(f.pub, env, &got); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got != tok {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, tok)
	}

	// Tampering with the payload breaks the signature.
	raw, err := base64.StdEncoding.DecodeString(env.Payload)
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	raw[0] ^= 0xff
	env.Payload = base64.StdEncoding.EncodeToString(raw)
	if err := Verify(f.pub, env, &got); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("tampered payload: got %v, want ErrInvalidSignature", err)
	}
}

func TestCheckRevocationsSemantics(t *testing.T) {
	f := newFixture(t)
	now := time.Now()

	mkEnv := func(entries ...RevocationEntry) *Envelope {
		env, err := Sign(f.priv, RevocationList{Type: RevocationListType, GeneratedAt: now, Entries: entries})
		if err != nil {
			t.Fatal(err)
		}
		return &env
	}
	tok := Token{LicenseKey: "k", DeviceID: "d", IssuedAt: now.Add(-time.Hour)}

	if err := CheckRevocations(f.pub, nil, tok); err != nil {
		t.Fatalf("nil list: %v", err)
	}
	// Entry older than the token's issuance: the re-issued token survives.
	old := mkEnv(RevocationEntry{LicenseKey: "k", DeviceID: "d", RevokedAt: now.Add(-2 * time.Hour)})
	if err := CheckRevocations(f.pub, old, tok); err != nil {
		t.Fatalf("pre-issuance revocation must not apply: %v", err)
	}
	// Entry after issuance: revoked.
	fresh := mkEnv(RevocationEntry{LicenseKey: "k", DeviceID: "d", RevokedAt: now})
	if err := CheckRevocations(f.pub, fresh, tok); !errors.Is(err, ErrRevoked) {
		t.Fatalf("post-issuance revocation: got %v, want ErrRevoked", err)
	}
	// Whole-license entry.
	star := mkEnv(RevocationEntry{LicenseKey: "k", DeviceID: "*", RevokedAt: now})
	if err := CheckRevocations(f.pub, star, tok); !errors.Is(err, ErrRevoked) {
		t.Fatalf("whole-license revocation: got %v, want ErrRevoked", err)
	}
	// Another license's entry does not apply.
	other := mkEnv(RevocationEntry{LicenseKey: "other", DeviceID: "*", RevokedAt: now})
	if err := CheckRevocations(f.pub, other, tok); err != nil {
		t.Fatalf("unrelated license: %v", err)
	}
}
