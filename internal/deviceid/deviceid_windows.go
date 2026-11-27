//go:build windows

package deviceid

import (
	"os/exec"
	"strings"
)

// raw returns the Windows MachineGuid: a stable per-machine GUID in
// HKLM\SOFTWARE\Microsoft\Cryptography, present since Windows 2000.
func raw() string {
	out, err := exec.Command("reg", "query", `HKLM\SOFTWARE\Microsoft\Cryptography`, "/v", "MachineGuid").Output()
	if err != nil {
		return strings.TrimSpace(hostname())
	}
	return parseMachineGUID(string(out))
}
