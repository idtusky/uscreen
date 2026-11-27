//go:build !windows && !darwin && !ios && !linux && !android && !js && !wasip1

package deviceid

import "os"

// raw covers the remaining GOOS values (freebsd, openbsd, netbsd, ...):
// no stable machine identifier is prescribed there, so fall back to the
// hostname. Good enough for those platforms, not for production kiosks.
func raw() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	return h
}
