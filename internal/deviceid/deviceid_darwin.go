//go:build darwin && !ios

package deviceid

import (
	"os/exec"
	"strings"
)

// raw returns the macOS IOPlatformUUID (IOKit's per-machine identifier).
// Stable across reboots and updates; changes on a new logic board or after
// erasing/reinstalling the OS.
func raw() string {
	out, err := exec.Command("ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
	if err != nil {
		return strings.TrimSpace(hostname())
	}
	return parseIOPlatformUUID(string(out))
}
