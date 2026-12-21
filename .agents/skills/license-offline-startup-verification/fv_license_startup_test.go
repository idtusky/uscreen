package license

// Bounded exhaustive check of uscreen's OFFLINE LICENSE STARTUP decision.
// It is injected into package license by `go test -overlay` (see overlay.json
// and run.sh); it is never copied into internal/license.
//
// PROPERTY (the promise under test)
//
//   With Server == "", EnsureValid succeeds exactly when at least one
//   activation source the kiosk can see at that restart is valid for the
//   configured license and device: correctly signed by the configured public
//   key, LicenseKey == cfg.LicenseKey, DeviceID == cfg.DeviceID, now <=
//   ValidUntil, and not revoked by the signed local revocation list under the
//   documented rule (revoked_at strictly after the token's issued_at, licence
//   match, device match or "*").
//
// The two sources are
//
//   cached: <StateDir>/activation.json   (written by an earlier run)
//   file:   cfg.ActivationPath            (USCREEN_LICENSE_ACTIVATION)
//
// BOUNDED SPACE (324 states)
//
//   cached slot x file slot: 6 x 6 variants
//     absent, valid, expired, signed-by-another-key, other-license,
//     other-device
//   revocation list in <StateDir>/revocations.json: 9 variants
//     absent, hit, wildcard, stale (before issue), other device, other
//     license, revoked_at == issued_at (strict-after boundary), mixed hit,
//     mixed no-hit
//
// Every state is built on disk and handed to the real EnsureValid. The
// oracle below is written from docs/seatkey-integration.md sections 3.2/3.4,
// not from the implementation's branches.

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	fvLicenseKey = "SEAT-FV-LICENSE"
	fvDeviceID   = "fv-device"
)

type fvSlot int

const (
	fvSlotNone fvSlot = iota
	fvSlotOK
	fvSlotExpired
	fvSlotBadSignature
	fvSlotWrongLicense
	fvSlotWrongDevice
)

var fvSlotNames = [...]string{"absent", "valid", "expired", "bad-signature", "wrong-license", "wrong-device"}

func (s fvSlot) String() string { return fvSlotNames[s] }

type fvRev int

const (
	fvRevNone fvRev = iota
	fvRevHit
	fvRevWildcard
	fvRevStale
	fvRevOtherDevice
	fvRevOtherLicense
	fvRevAtIssue
	fvRevMixedHit
	fvRevMixedNoHit
)

var fvRevNames = [...]string{
	"absent", "hit", "wildcard", "stale", "other-device", "other-license",
	"revoked-at-equals-issued", "mixed-hit", "mixed-no-hit",
}

func (r fvRev) String() string { return fvRevNames[r] }

type fvFixed struct {
	priv  ed25519.PrivateKey
	other ed25519.PrivateKey
	pub   ed25519.PublicKey
	now   time.Time
}

func fvSeed(b byte) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{b}, ed25519.SeedSize))
}

func fvNewFixed() fvFixed {
	priv := fvSeed(0x11)
	other := fvSeed(0x22)
	return fvFixed{priv: priv, other: other, pub: priv.Public().(ed25519.PublicKey), now: time.Now()}
}

// fvToken is the token every non-absent slot is built from, before the named
// field is changed to make the variant.
func (f fvFixed) fvToken() Token {
	return Token{
		LicenseKey: fvLicenseKey,
		Product:    "uscreen",
		DeviceID:   fvDeviceID,
		SeatsMax:   1,
		SeatsUsed:  1,
		Status:     "active",
		IssuedAt:   f.now.Add(-time.Hour),
		ValidUntil: f.now.Add(24 * time.Hour),
		Offline:    true,
	}
}

// fvEnvelope builds the on-disk envelope for a slot variant. The bool is
// false for fvSlotNone.
func (f fvFixed) fvEnvelope(t *testing.T, s fvSlot) (Envelope, bool) {
	t.Helper()
	if s == fvSlotNone {
		return Envelope{}, false
	}
	tok := f.fvToken()
	key := f.priv
	switch s {
	case fvSlotOK:
	case fvSlotExpired:
		tok.IssuedAt = f.now.Add(-48 * time.Hour)
		tok.ValidUntil = f.now.Add(-time.Hour)
	case fvSlotBadSignature:
		key = f.other
	case fvSlotWrongLicense:
		tok.LicenseKey = "SEAT-SOMEBODY-ELSE"
	case fvSlotWrongDevice:
		tok.DeviceID = "some-other-machine"
	default:
		t.Fatalf("unknown slot variant %d", s)
	}
	env, err := Sign(key, tok)
	if err != nil {
		t.Fatalf("Sign(%s): %v", s, err)
	}
	return env, true
}

// fvRevocationList builds the signed list for a revocation variant. The bool
// is false for fvRevNone.
func (f fvFixed) fvRevocationList(t *testing.T, r fvRev) (RevocationList, bool) {
	t.Helper()
	if r == fvRevNone {
		return RevocationList{}, false
	}
	after := f.now.Add(-30 * time.Minute) // after the token's IssuedAt (now-1h)
	stale := f.now.Add(-2 * time.Hour)    // before the token's IssuedAt
	atIssue := f.now.Add(-time.Hour)      // equal to the token's IssuedAt
	list := RevocationList{Type: RevocationListType, GeneratedAt: f.now}
	entry := func(license, device string, at time.Time) RevocationEntry {
		return RevocationEntry{LicenseKey: license, DeviceID: device, RevokedAt: at, Reason: "fv"}
	}
	switch r {
	case fvRevHit:
		list.Entries = []RevocationEntry{entry(fvLicenseKey, fvDeviceID, after)}
	case fvRevWildcard:
		list.Entries = []RevocationEntry{entry(fvLicenseKey, "*", after)}
	case fvRevStale:
		list.Entries = []RevocationEntry{entry(fvLicenseKey, fvDeviceID, stale)}
	case fvRevOtherDevice:
		list.Entries = []RevocationEntry{entry(fvLicenseKey, "some-other-machine", after)}
	case fvRevOtherLicense:
		list.Entries = []RevocationEntry{entry("SEAT-SOMEBODY-ELSE", fvDeviceID, after)}
	case fvRevAtIssue:
		list.Entries = []RevocationEntry{entry(fvLicenseKey, fvDeviceID, atIssue)}
	case fvRevMixedHit:
		list.Entries = []RevocationEntry{
			entry("SEAT-SOMEBODY-ELSE", "*", after),
			entry(fvLicenseKey, "some-other-machine", after),
			entry(fvLicenseKey, fvDeviceID, stale),
			entry(fvLicenseKey, fvDeviceID, after),
		}
	case fvRevMixedNoHit:
		list.Entries = []RevocationEntry{
			entry("SEAT-SOMEBODY-ELSE", "*", after),
			entry(fvLicenseKey, "some-other-machine", after),
			entry(fvLicenseKey, fvDeviceID, stale),
			entry("SEAT-SOMEBODY-ELSE", fvDeviceID, after),
		}
	default:
		t.Fatalf("unknown revocation variant %d", r)
	}
	return list, true
}

// fvRevocationApplies is the oracle for the revocation list variants: would
// the signed list reject a valid token for (fvLicenseKey, fvDeviceID) issued
// at now-1h? Read from docs/seatkey-integration.md 3.4: revoked_at must be
// strictly after issued_at, the license must match, and the device must match
// or be "*".
func fvRevocationApplies(r fvRev) bool {
	switch r {
	case fvRevHit, fvRevWildcard, fvRevMixedHit:
		return true
	}
	return false
}

// fvSlotValid is the oracle for one activation source. A slot is valid only
// when its envelope is the "valid" variant and the revocation list does not
// apply to it.
func fvSlotValid(s fvSlot, r fvRev) bool {
	return s == fvSlotOK && !fvRevocationApplies(r)
}

type fvScenario struct {
	cache fvSlot
	file  fvSlot
	rev   fvRev
}

func (sc fvScenario) String() string {
	return fmt.Sprintf("cache=%s file=%s revocations=%s", sc.cache, sc.file, sc.rev)
}

// fvWant is the oracle: should this offline restart succeed?
func fvWant(sc fvScenario) bool {
	return fvSlotValid(sc.cache, sc.rev) || fvSlotValid(sc.file, sc.rev)
}

func fvScenarios() []fvScenario {
	var all []fvScenario
	for c := fvSlotNone; c <= fvSlotWrongDevice; c++ {
		for f := fvSlotNone; f <= fvSlotWrongDevice; f++ {
			for r := fvRevNone; r <= fvRevMixedNoHit; r++ {
				all = append(all, fvScenario{cache: c, file: f, rev: r})
			}
		}
	}
	return all
}

func fvWriteJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// fvEnsureValid lays the scenario's files on disk and calls the real
// EnsureValid with an offline Config. It returns the observed error text.
func fvEnsureValid(t *testing.T, f fvFixed, sc fvScenario) (ok bool, errText string) {
	t.Helper()
	root := t.TempDir()
	stateDir := filepath.Join(root, "state")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}

	if sc.cache != fvSlotNone {
		env, _ := f.fvEnvelope(t, sc.cache)
		fvWriteJSON(t, filepath.Join(stateDir, "activation.json"), env)
	}

	activationPath := ""
	if sc.file != fvSlotNone {
		env, _ := f.fvEnvelope(t, sc.file)
		activationPath = filepath.Join(root, "preplaced-activation.json")
		fvWriteJSON(t, activationPath, env)
	}

	if sc.rev != fvRevNone {
		if list, ok := f.fvRevocationList(t, sc.rev); ok {
			env, err := Sign(f.priv, list)
			if err != nil {
				t.Fatalf("sign revocation list: %v", err)
			}
			fvWriteJSON(t, filepath.Join(stateDir, "revocations.json"), env)
		}
	}

	cfg := Config{
		LicenseKey:     fvLicenseKey,
		DeviceID:       fvDeviceID,
		PublicKey:      EncodePublicKey(f.pub),
		StateDir:       stateDir,
		ActivationPath: activationPath,
	}
	_, err := EnsureValid(cfg)
	if err == nil {
		return true, ""
	}
	return false, err.Error()
}

// TestFVOfflineStartupSoundness: the kiosk must never start on an invalid
// activation. A failure here is a NEW security finding (or a broken oracle).
func TestFVOfflineStartupSoundness(t *testing.T) {
	f := fvNewFixed()
	scenarios := fvScenarios()
	if len(scenarios) != 324 {
		t.Fatalf("bounded space changed: %d scenarios, want 324", len(scenarios))
	}
	checked := 0
	accepted := 0
	for _, sc := range scenarios {
		checked++
		got, errText := fvEnsureValid(t, f, sc)
		if got {
			accepted++
		}
		if got && !fvWant(sc) {
			t.Errorf("SOUNDNESS: offline restart ACCEPTED an activation that is not valid: %s (EnsureValid returned nil)", sc)
		}
		if !got && len(errText) == 0 {
			t.Errorf("EnsureValid returned a nil error text? %s", sc)
		}
	}
	t.Logf("soundness: checked %d offline startup states, want accept in %d, accepted %d",
		checked, countWant(scenarios), accepted)
}

func countWant(scenarios []fvScenario) int {
	n := 0
	for _, sc := range scenarios {
		if fvWant(sc) {
			n++
		}
	}
	return n
}

// TestFVOfflineStartupAvailability: a valid activation the kiosk can see must
// make it start. A failure here is the known offline-renewal finding (F1) as
// long as the failing scenarios are the documented cache-poisoned ones.
func TestFVOfflineStartupAvailability(t *testing.T) {
	f := fvNewFixed()
	scenarios := fvScenarios()
	checked := 0
	failed := 0
	byCache := map[fvSlot]int{}
	for _, sc := range scenarios {
		checked++
		got, errText := fvEnsureValid(t, f, sc)
		if !got && fvWant(sc) {
			failed++
			byCache[sc.cache]++
			if failed <= 6 {
				t.Errorf("AVAILABILITY: valid activation ignored: %s -> EnsureValid error: %s", sc, errText)
			}
		}
	}
	if failed > 6 {
		t.Logf("... %d availability violations in total", failed)
	}
	for c := fvSlotNone; c <= fvSlotWrongDevice; c++ {
		if n := byCache[c]; n > 0 {
			t.Logf("availability violations by cached slot: cache=%s -> %d states", c, n)
		}
	}
	t.Logf("availability: checked %d offline startup states, %d violations", checked, failed)
}

// TestFVCheckRevocationsDirect pins the revocation rule directly, without the
// startup wrapper: a signed entry rejects exactly when the license matches,
// the device matches or is "*", and revoked_at is strictly after issued_at.
// This is the part of the oracle that the startup matrix only samples.
func TestFVCheckRevocationsDirect(t *testing.T) {
	f := fvNewFixed()
	tok := f.fvToken()
	for r := fvRevNone; r <= fvRevMixedNoHit; r++ {
		if r == fvRevNone {
			if err := CheckRevocations(f.pub, nil, tok); err != nil {
				t.Errorf("nil revocation list must pass, got %v", err)
			}
			continue
		}
		list, _ := f.fvRevocationList(t, r)
		env, err := Sign(f.priv, list)
		if err != nil {
			t.Fatalf("sign list: %v", err)
		}
		err = CheckRevocations(f.pub, &env, tok)
		wantRevoked := fvRevocationApplies(r)
		gotRevoked := errors.Is(err, ErrRevoked)
		if gotRevoked != wantRevoked {
			t.Errorf("CheckRevocations with revocations=%s: revoked=%v want %v (err=%v)", r, gotRevoked, wantRevoked, err)
		}
		if err != nil && !wantRevoked {
			t.Errorf("CheckRevocations with revocations=%s: unexpected error %v", r, err)
		}
	}
}
