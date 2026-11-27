package license

import (
	"testing"
	"time"
)

func TestAppendRevocationKeepsFirstEntry(t *testing.T) {
	first := RevocationEntry{LicenseKey: "k", DeviceID: "d", RevokedAt: time.Unix(100, 0), Reason: "seat_freed"}
	list := AppendRevocation(RevocationList{}, first)
	if len(list.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(list.Entries))
	}

	// Re-revoking the same pair keeps the original timestamp (a later one
	// would wrongly condemn a token re-issued in between).
	later := first
	later.RevokedAt = time.Unix(200, 0)
	later.Reason = "admin_revoked"
	list = AppendRevocation(list, later)
	if len(list.Entries) != 1 {
		t.Fatalf("duplicate revocation must not be appended, got %d", len(list.Entries))
	}
	if !list.Entries[0].RevokedAt.Equal(first.RevokedAt) {
		t.Fatalf("first timestamp must win, got %v", list.Entries[0].RevokedAt)
	}

	// Different device / license entries do append.
	list = AppendRevocation(list, RevocationEntry{LicenseKey: "k", DeviceID: "d2", RevokedAt: time.Unix(300, 0)})
	if len(list.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(list.Entries))
	}
}

func TestHasRevocation(t *testing.T) {
	list := RevocationList{Entries: []RevocationEntry{
		{LicenseKey: "k1", DeviceID: "*"},
		{LicenseKey: "k2", DeviceID: "d"},
	}}
	if !HasRevocation(list, "k1", "any") {
		t.Fatal("whole-license entry must match")
	}
	if !HasRevocation(list, "k2", "d") {
		t.Fatal("device entry must match")
	}
	if HasRevocation(list, "k2", "other") {
		t.Fatal("different device must not match")
	}
	if HasRevocation(list, "k3", "d") {
		t.Fatal("different license must not match")
	}
}
