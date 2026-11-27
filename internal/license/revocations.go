package license

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"
)

// ErrRevoked is returned by CheckRevocations when a token is on the signed
// revocation list.
var ErrRevoked = errors.New("license revoked")

// RevocationList is the signed payload publishing revocations so clients can
// deny offline activations that were revoked after being issued — the
// offline equivalent of a certificate revocation list. Same payload shape
// (type string included) as Seatkey's, so a list produced by seatkeyd
// verifies here unchanged.
type RevocationList struct {
	Type        string            `json:"type"`
	GeneratedAt time.Time         `json:"generated_at"`
	Entries     []RevocationEntry `json:"entries"`
}

// RevocationEntry revokes a whole license (DeviceID "*") or one device of it.
type RevocationEntry struct {
	LicenseKey string    `json:"license_key"`
	DeviceID   string    `json:"device_id"`
	RevokedAt  time.Time `json:"revoked_at"`
	Reason     string    `json:"reason"`
}

// RevocationListType identifies the payload so future versions can be told
// apart without guessing. Matches Seatkey's type string exactly.
const RevocationListType = "seatkey.revocation_list.v1"

// RevokedAheadOf returns the token's issued-at anchor rule used by
// CheckRevocations (exported for tests and the eventual TS verifier):
// the token survives a revocation entry only when it was issued strictly
// after the entry was recorded.
func RevokedAheadOf(tok Token, e RevocationEntry) bool {
	return e.RevokedAt.After(tok.IssuedAt)
}

// CheckRevocations verifies a revocation-list envelope against pub and
// reports whether tok is revoked by it. This is the client's offline check:
// no network, only the cached public key and the signed list.
//
// Semantics (Seatkey's "lenient" policy, kept for interoperability): an
// entry only revokes a token when the entry was recorded strictly after the
// token was issued, so a device that is re-activated after a revocation gets
// a fresh token that survives, while the old offline file dies. A
// whole-license entry ("*") behaves the same way. A stale list is never a
// reason to fail: an offline machine may hold an old copy, and failing
// closed would brick kiosks — revocation lands when a newer list is shipped.
//
// A nil env (no local list) verifies nothing and is not an error.
func CheckRevocations(pub ed25519.PublicKey, env *Envelope, tok Token) error {
	if env == nil {
		return nil
	}
	var list RevocationList
	if err := Verify(pub, *env, &list); err != nil {
		return fmt.Errorf("revocation list signature invalid: %w", err)
	}
	if list.Type != "" && list.Type != RevocationListType {
		return fmt.Errorf("revocation list type %q is not supported", list.Type)
	}
	for _, e := range list.Entries {
		if e.LicenseKey != tok.LicenseKey {
			continue
		}
		matches := e.DeviceID == "*" || e.DeviceID == tok.DeviceID
		if matches && RevokedAheadOf(tok, e) {
			return fmt.Errorf("%w: %s device %q revoked at %s",
				ErrRevoked, e.LicenseKey, e.DeviceID, e.RevokedAt.Format(time.RFC3339))
		}
	}
	return nil
}
