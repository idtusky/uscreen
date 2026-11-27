package license

// AppendRevocation merges e into list and returns the new list. Revocation is
// irreversible, so an existing (license_key, device_id) pair keeps its first
// timestamp: clients compare revoked_at against their token's issued_at, and
// a later timestamp would wrongly condemn a token re-issued in between.
func AppendRevocation(list RevocationList, e RevocationEntry) RevocationList {
	for i := range list.Entries {
		if list.Entries[i].LicenseKey == e.LicenseKey && list.Entries[i].DeviceID == e.DeviceID {
			return list
		}
	}
	list.Entries = append(list.Entries, e)
	return list
}

// HasRevocation reports whether list already contains a whole-license entry
// or one for deviceID (used to skip redundant signing in the CLI).
func HasRevocation(list RevocationList, licenseKey, deviceID string) bool {
	for _, e := range list.Entries {
		if e.LicenseKey != licenseKey {
			continue
		}
		if e.DeviceID == "*" || e.DeviceID == deviceID {
			return true
		}
	}
	return false
}
