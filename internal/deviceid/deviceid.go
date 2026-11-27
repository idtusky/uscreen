// Package deviceid derives a stable, cross-platform device identifier for
// licensing. Seatkey's /v1/activate takes a device_id that the *application*
// chooses (it must be identical for the same machine on every call, and at
// most 128 chars); this package provides that value.
//
// The raw platform fingerprint (registry MachineGuid, IOPlatformUUID,
// /etc/machine-id, ...) is hashed with SHA-256, so the identifier never
// leaks the hardware UUID and has a fixed length.
package deviceid

import (
	"crypto/sha256"
	"encoding/hex"
)

// Machine returns the device's stable identifier: 32 lowercase hex chars.
// Same machine = same value across processes and reboots; a changed mainboard,
// reinstalled OS, or reset machine-id changes it (and requires re-activation).
func Machine() string {
	return hashID(raw())
}

// preimage prefix keeps identifiers from different products distinct, so a
// key issued for one app never matches another app's identifier.
const preimagePrefix = "uscreen:"

// Raw returns the raw platform fingerprint before hashing. Empty on
// platforms without a stable identifier (Android/iOS/Web need their runtime
// or frontend; see the per-platform files).
func Raw() string { return raw() }

func hashID(raw string) string {
	sum := sha256.Sum256([]byte(preimagePrefix + raw))
	return hex.EncodeToString(sum[:16])
}
