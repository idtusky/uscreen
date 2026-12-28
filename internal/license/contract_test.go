package license

// Contract tests for uscreen ↔ seatkey / docs/wiki/auth-contract.md and
// docs/seatkey-integration.md §3.2–3.4. They pin the wire format and the
// documented startup/revocation rules so an unrelated refactor (especially an
// AI-assisted one) cannot silently change what the kiosk accepts or rejects.

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	ctLicenseKey = "SEAT-CONTRACT-0001"
	ctDeviceID   = "device-contract"
)

func ctKey() ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{0x11}, ed25519.SeedSize))
}

func ctPub(priv ed25519.PrivateKey) ed25519.PublicKey {
	return priv.Public().(ed25519.PublicKey)
}

func ctToken(now time.Time) Token {
	return Token{
		LicenseKey: ctLicenseKey,
		Product:    "uscreen",
		DeviceID:   ctDeviceID,
		SeatsMax:   1,
		SeatsUsed:  1,
		Status:     "active",
		IssuedAt:   now.Add(-time.Hour),
		ValidUntil: now.Add(24 * time.Hour),
		Offline:    true,
	}
}

func ctConfig(t *testing.T, dir string, priv ed25519.PrivateKey) Config {
	t.Helper()
	return Config{
		LicenseKey: ctLicenseKey,
		DeviceID:   ctDeviceID,
		PublicKey:  EncodePublicKey(ctPub(priv)),
		StateDir:   dir,
	}
}

func ctSign(t *testing.T, priv ed25519.PrivateKey, payload any) Envelope {
	t.Helper()
	env, err := Sign(priv, payload)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	return env
}

func ctWriteFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func ctWriteJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	ctWriteFile(t, path, data)
}

func ctWriteRevocations(t *testing.T, stateDir string, priv ed25519.PrivateKey, list RevocationList) Envelope {
	t.Helper()
	env := ctSign(t, priv, list)
	ctWriteJSON(t, filepath.Join(stateDir, "revocations.json"), env)
	return env
}

// TestContractTokenWireFormat pins the exact JSON bytes and deterministic
// signature Seatkey produces for a fixed token. A field rename, reorder,
// type change or time-format change fails here before it breaks interop.
func TestContractTokenWireFormat(t *testing.T) {
	priv := ctKey()
	exp := time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC)
	tok := Token{
		LicenseKey:   "SEAT-DEMO-0000-0001",
		Product:      "uscreen",
		CustomerName: "Demo Kiosk",
		DeviceID:     "device-demo",
		SeatsMax:     1,
		SeatsUsed:    1,
		Status:       "active",
		IssuedAt:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		ValidUntil:   time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		LicenseExp:   &exp,
		Offline:      true,
	}
	env := ctSign(t, priv, tok)

	payload, err := base64.StdEncoding.DecodeString(env.Payload)
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if string(payload) != goldenTokenPayloadJSON {
		t.Errorf("token payload JSON drifted:\n got  %s\n want %s", payload, goldenTokenPayloadJSON)
	}
	if env.Payload != goldenTokenPayload {
		t.Errorf("token payload base64 drifted")
	}
	if env.Signature != goldenTokenSignature {
		t.Errorf("token signature drifted")
	}
	if EncodePublicKey(ctPub(priv)) != goldenPublicKey {
		t.Errorf("public key encoding drifted")
	}

	// The same envelope from "seatkey" must verify here and decode all fields.
	var got Token
	if err := Verify(ctPub(priv), env, &got); err != nil {
		t.Fatalf("Verify golden token: %v", err)
	}
	if !reflect.DeepEqual(got, tok) {
		t.Errorf("decoded token mismatch:\n got  %+v\n want %+v", got, tok)
	}
}

func TestContractRevocationListWireFormat(t *testing.T) {
	priv := ctKey()
	list := RevocationList{
		Type:        RevocationListType,
		GeneratedAt: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Entries: []RevocationEntry{{
			LicenseKey: "SEAT-DEMO-0000-0001",
			DeviceID:   "*",
			RevokedAt:  time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
			Reason:     "seat_freed",
		}},
	}
	if list.Type != "seatkey.revocation_list.v1" {
		t.Fatalf("revocation list type changed: %q", list.Type)
	}
	env := ctSign(t, priv, list)
	payload, err := base64.StdEncoding.DecodeString(env.Payload)
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if string(payload) != goldenRevPayloadJSON {
		t.Errorf("revocation payload JSON drifted:\n got  %s\n want %s", payload, goldenRevPayloadJSON)
	}
	if env.Payload != goldenRevPayload || env.Signature != goldenRevSignature {
		t.Errorf("revocation envelope drifted")
	}
	var got RevocationList
	if err := Verify(ctPub(priv), env, &got); err != nil {
		t.Fatalf("Verify golden revocation list: %v", err)
	}
	if got.Type != list.Type || len(got.Entries) != 1 || got.Entries[0] != list.Entries[0] {
		t.Errorf("decoded revocation list mismatch: %+v", got)
	}
}

// TestContractVerifyUsesRawPayloadBytes: the contract says verify the raw
// decoded payload bytes, never a re-serialized struct. Non-canonical JSON
// signed by seatkey must verify, while a signature over a different
// serialization of the same fields must not.
func TestContractVerifyUsesRawPayloadBytes(t *testing.T) {
	priv := ctKey()
	rawPayload := []byte(`{"product":"uscreen",  "offline":true, "license_key":"SEAT-CONTRACT-0001",` +
		`"device_id":"device-contract","seats_max":1,"seats_used":1,"status":"active",` +
		`"issued_at":"2026-01-01T00:00:00Z","valid_until":"2027-01-01T00:00:00Z",` +
		`"customer_name":"Demo Kiosk","license_expires_at":"2028-01-01T00:00:00Z"}`)
	rawSig := ed25519.Sign(priv, rawPayload)
	env := Envelope{
		Payload:   base64.StdEncoding.EncodeToString(rawPayload),
		Signature: base64.StdEncoding.EncodeToString(rawSig),
	}
	var tok Token
	if err := Verify(ctPub(priv), env, &tok); err != nil {
		t.Fatalf("non-canonical signed payload must verify: %v", err)
	}
	if tok.LicenseKey != "SEAT-CONTRACT-0001" || tok.DeviceID != "device-contract" || tok.Product != "uscreen" {
		t.Fatalf("decoded token wrong: %+v", tok)
	}

	// A verifier that re-marshals the parsed struct would hash canonical JSON
	// and reject. Sign the canonical form instead, ship the non-canonical
	// payload: must fail with ErrInvalidSignature.
	canonical, err := json.Marshal(tok)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(canonical, rawPayload) {
		t.Fatal("test setup: payload unexpectedly canonical")
	}
	bad := Envelope{
		Payload:   base64.StdEncoding.EncodeToString(rawPayload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, canonical)),
	}
	if err := Verify(ctPub(priv), bad, &tokenTarget{}); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("signature over canonical bytes with raw payload: got %v, want ErrInvalidSignature", err)
	}
}

type tokenTarget struct {
	Token
}

// TestContractOfflineStartupAccept: a valid pre-placed offline activation
// starts the kiosk, seeds the cache (0600), and maps every Status field.
func TestContractOfflineStartupAccept(t *testing.T) {
	priv := ctKey()
	now := time.Now()
	tok := ctToken(now)
	exp := now.Add(365 * 24 * time.Hour)
	tok.LicenseExp = &exp

	dir := t.TempDir()
	activationPath := filepath.Join(t.TempDir(), "activation.json")
	ctWriteJSON(t, activationPath, ctSign(t, priv, tok))

	cfg := ctConfig(t, dir, priv)
	cfg.ActivationPath = activationPath
	st, err := EnsureValid(cfg)
	if err != nil {
		t.Fatalf("EnsureValid: %v", err)
	}
	if !st.Offline || st.LicenseKey != tok.LicenseKey || st.Product != tok.Product ||
		st.DeviceID != tok.DeviceID || st.SeatsMax != tok.SeatsMax || st.SeatsUsed != tok.SeatsUsed {
		t.Errorf("status mismatch: %+v", st)
	}
	if !st.IssuedAt.Equal(tok.IssuedAt) || !st.ValidUntil.Equal(tok.ValidUntil) {
		t.Errorf("status times mismatch: %+v", st)
	}
	if st.LicenseExp == nil || !st.LicenseExp.Equal(*tok.LicenseExp) {
		t.Errorf("status license expiry mismatch: %+v", st.LicenseExp)
	}
	cacheInfo, err := os.Stat(filepath.Join(dir, "activation.json"))
	if err != nil {
		t.Fatalf("activation must be cached: %v", err)
	}
	if perm := cacheInfo.Mode().Perm(); perm != 0o600 {
		t.Errorf("cached activation mode = %o, want 600", perm)
	}
}

// TestContractRevocationRules pins the documented revocation rule from
// docs/seatkey-integration.md §3.4 and the oracle in the offline-startup
// skill: license matches, device matches or "*", revoked_at strictly after
// issued_at, and a list signed by another key or of another type is rejected.
func TestContractRevocationRules(t *testing.T) {
	priv := ctKey()
	other := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{0x22}, ed25519.SeedSize))
	now := time.Now()
	tok := ctToken(now)
	issued := tok.IssuedAt

	tests := []struct {
		name       string
		entries    []RevocationEntry
		signer     ed25519.PrivateKey
		listType   string
		wantRevoke bool
		wantErrSub string
	}{
		{name: "no entries", wantRevoke: false},
		{name: "hit after issue", entries: []RevocationEntry{{LicenseKey: ctLicenseKey, DeviceID: ctDeviceID, RevokedAt: issued.Add(time.Minute)}}, wantRevoke: true},
		{name: "wildcard device", entries: []RevocationEntry{{LicenseKey: ctLicenseKey, DeviceID: "*", RevokedAt: issued.Add(time.Minute)}}, wantRevoke: true},
		{name: "equals issued_at is not strictly after", entries: []RevocationEntry{{LicenseKey: ctLicenseKey, DeviceID: ctDeviceID, RevokedAt: issued}}, wantRevoke: false},
		{name: "before issue is stale", entries: []RevocationEntry{{LicenseKey: ctLicenseKey, DeviceID: ctDeviceID, RevokedAt: issued.Add(-time.Hour)}}, wantRevoke: false},
		{name: "other device", entries: []RevocationEntry{{LicenseKey: ctLicenseKey, DeviceID: "other", RevokedAt: issued.Add(time.Minute)}}, wantRevoke: false},
		{name: "other license", entries: []RevocationEntry{{LicenseKey: "other", DeviceID: "*", RevokedAt: issued.Add(time.Minute)}}, wantRevoke: false},
		{name: "mixed hits after misses", entries: []RevocationEntry{
			{LicenseKey: "other", DeviceID: "*", RevokedAt: issued.Add(time.Minute)},
			{LicenseKey: ctLicenseKey, DeviceID: "other", RevokedAt: issued.Add(time.Minute)},
			{LicenseKey: ctLicenseKey, DeviceID: ctDeviceID, RevokedAt: issued.Add(-time.Hour)},
			{LicenseKey: ctLicenseKey, DeviceID: ctDeviceID, RevokedAt: issued.Add(time.Minute)},
		}, wantRevoke: true},
		{name: "bad signature", entries: []RevocationEntry{{LicenseKey: ctLicenseKey, DeviceID: "*", RevokedAt: issued.Add(time.Minute)}}, signer: other, wantErrSub: "revocation list signature invalid"},
		{name: "unsupported type", listType: "seatkey.revocation_list.v2", wantErrSub: "not supported"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			signer := priv
			if tc.signer != nil {
				signer = tc.signer
			}
			listType := RevocationListType
			if tc.listType != "" {
				listType = tc.listType
			}
			env := ctSign(t, signer, RevocationList{Type: listType, GeneratedAt: now, Entries: tc.entries})
			err := CheckRevocations(ctPub(priv), &env, tok)
			if tc.wantErrSub != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErrSub) {
					t.Fatalf("got %v, want error containing %q", err, tc.wantErrSub)
				}
				return
			}
			if tc.wantRevoke {
				if !errors.Is(err, ErrRevoked) {
					t.Fatalf("got %v, want ErrRevoked", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestContractOfflineStartupRejections runs the real EnsureValid end to end
// for every documented rejection reason, plus the strict-after revocation
// boundary, and checks the UI-facing error classification.
func TestContractOfflineStartupRejections(t *testing.T) {
	priv := ctKey()
	other := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{0x22}, ed25519.SeedSize))
	now := time.Now()

	tests := []struct {
		name    string
		mutate  func(tok *Token)
		signer  ed25519.PrivateKey
		rev     *RevocationEntry
		wantErr error
	}{
		{name: "valid", wantErr: nil},
		{name: "expired", mutate: func(tok *Token) { tok.ValidUntil = now.Add(-time.Minute) }, wantErr: ErrExpired},
		{name: "other license", mutate: func(tok *Token) { tok.LicenseKey = "SEAT-OTHER" }, wantErr: ErrMismatch},
		{name: "other device", mutate: func(tok *Token) { tok.DeviceID = "other-machine" }, wantErr: ErrMismatch},
		{name: "signed by another key", signer: other, wantErr: ErrInvalidSignature},
		{name: "revoked after issue", rev: &RevocationEntry{LicenseKey: ctLicenseKey, DeviceID: ctDeviceID, RevokedAt: now.Add(-30 * time.Minute)}, wantErr: ErrRevoked},
		{name: "wildcard revocation", rev: &RevocationEntry{LicenseKey: ctLicenseKey, DeviceID: "*", RevokedAt: now.Add(-30 * time.Minute)}, wantErr: ErrRevoked},
		{name: "revocation equal to issued_at", rev: &RevocationEntry{LicenseKey: ctLicenseKey, DeviceID: ctDeviceID, RevokedAt: now.Add(-time.Hour)}, wantErr: nil},
		{name: "stale revocation", rev: &RevocationEntry{LicenseKey: ctLicenseKey, DeviceID: ctDeviceID, RevokedAt: now.Add(-2 * time.Hour)}, wantErr: nil},
		{name: "other device revocation", rev: &RevocationEntry{LicenseKey: ctLicenseKey, DeviceID: "other-machine", RevokedAt: now.Add(-30 * time.Minute)}, wantErr: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tok := ctToken(now)
			if tc.mutate != nil {
				tc.mutate(&tok)
			}
			signer := priv
			if tc.signer != nil {
				signer = tc.signer
			}
			dir := t.TempDir()
			activationPath := filepath.Join(t.TempDir(), "activation.json")
			ctWriteJSON(t, activationPath, ctSign(t, signer, tok))
			if tc.rev != nil {
				ctWriteRevocations(t, dir, priv, RevocationList{
					Type: RevocationListType, GeneratedAt: now, Entries: []RevocationEntry{*tc.rev},
				})
			}
			cfg := ctConfig(t, dir, priv)
			cfg.ActivationPath = activationPath
			_, err := EnsureValid(cfg)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("got %v, want success", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// TestContractMissingActivationAndPublicKey covers the two documented
// "cannot start" configuration errors.
func TestContractMissingActivationAndPublicKey(t *testing.T) {
	priv := ctKey()
	_, err := EnsureValid(ctConfig(t, t.TempDir(), priv))
	if !errors.Is(err, ErrNotActivated) {
		t.Errorf("no activation: got %v, want ErrNotActivated", err)
	}

	cfg := ctConfig(t, t.TempDir(), priv)
	cfg.PublicKey = ""
	if _, err := EnsureValid(cfg); err == nil {
		t.Errorf("empty public key must fail")
	}
}

// TestContractRevocationRollbackGuard: a server response older than the
// cached list must not replace it; a list with a bad signature must not be
// cached either.
func TestContractRevocationRollbackGuard(t *testing.T) {
	priv := ctKey()
	now := time.Now()

	newer := ctSign(t, priv, RevocationList{
		Type: RevocationListType, GeneratedAt: now,
		Entries: []RevocationEntry{{LicenseKey: ctLicenseKey, DeviceID: "*", RevokedAt: now.Add(-30 * time.Hour), Reason: "newer"}},
	})
	older := ctSign(t, priv, RevocationList{
		Type: RevocationListType, GeneratedAt: now.Add(-time.Hour),
		Entries: []RevocationEntry{{LicenseKey: ctLicenseKey, DeviceID: "*", RevokedAt: now.Add(-40 * time.Hour), Reason: "older"}},
	})
	badSig := Envelope{
		Payload:   older.Payload,
		Signature: base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize)),
	}

	for _, tc := range []struct {
		name string
		srv  Envelope
	}{
		{name: "older list", srv: older},
		{name: "bad signature", srv: badSig},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			ctWriteJSON(t, filepath.Join(dir, "revocations.json"), newer)
			tok := ctToken(now)
			srv := fakeSeatkey(t, fixture{priv: priv, pub: ctPub(priv)}, tok, &tc.srv)
			defer srv.Close()

			cfg := ctConfig(t, dir, priv)
			cfg.Server = srv.URL
			// The online token is issued after the revocation entry, so the
			// startup itself succeeds; the point is what got cached.
			if _, err := EnsureValid(cfg); err != nil {
				t.Fatalf("EnsureValid: %v", err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "revocations.json"))
			if err != nil {
				t.Fatal(err)
			}
			var got Envelope
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			var list RevocationList
			if err := Verify(ctPub(priv), got, &list); err != nil {
				t.Fatalf("cached list invalid: %v", err)
			}
			if !list.GeneratedAt.Equal(now) || len(list.Entries) != 1 || list.Entries[0].Reason != "newer" {
				t.Errorf("newer local list was replaced: %+v", list)
			}
		})
	}
}

// TestContractRevokedAheadOfBoundary pins the exported anchor helper used by
// the eventual TypeScript verifier.
func TestContractRevokedAheadOfBoundary(t *testing.T) {
	now := time.Now()
	tok := Token{IssuedAt: now}
	if RevokedAheadOf(tok, RevocationEntry{RevokedAt: now}) {
		t.Error("revoked_at == issued_at must not count as ahead")
	}
	if RevokedAheadOf(tok, RevocationEntry{RevokedAt: now.Add(-time.Second)}) {
		t.Error("older revocation must not count as ahead")
	}
	if !RevokedAheadOf(tok, RevocationEntry{RevokedAt: now.Add(time.Second)}) {
		t.Error("newer revocation must count as ahead")
	}
}
