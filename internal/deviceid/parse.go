package deviceid

import (
	"os"
	"regexp"
	"strings"
)

// hostname is the last-resort fingerprint on every platform.
func hostname() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	return h
}

// guidRe matches the MachineGuid shape. The value is matched by shape, not
// by column name, so localized `reg query` output still parses.
var guidRe = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

// parseMachineGUID extracts the GUID from `reg query` output, or falls back
// to the hostname when nothing looks like a GUID.
func parseMachineGUID(out string) string {
	if m := guidRe.FindString(out); m != "" {
		return m
	}
	return strings.TrimSpace(hostname())
}

// ioPlatformUUIDRe matches the IOPlatformUUID line of `ioreg` output.
var ioPlatformUUIDRe = regexp.MustCompile(`"IOPlatformUUID"\s*=\s*"([^"]+)"`)

// parseIOPlatformUUID extracts the UUID from `ioreg` output, or falls back
// to the hostname when it is absent.
func parseIOPlatformUUID(out string) string {
	if m := ioPlatformUUIDRe.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return strings.TrimSpace(hostname())
}
