//go:build linux && !android

package deviceid

import (
	"os"
	"strings"
)

// raw returns the Linux machine-id (systemd), falling back to the dbus
// machine-id, then the hostname. /etc/machine-id exists on all mainstream
// systemd distributions; in minimal containers it may be absent or empty.
func raw() string {
	for _, path := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
		if b, err := os.ReadFile(path); err == nil { //nolint:gosec // fixed system paths, not user input
			if id := strings.TrimSpace(string(b)); id != "" {
				return id
			}
		}
	}
	return strings.TrimSpace(hostname())
}
