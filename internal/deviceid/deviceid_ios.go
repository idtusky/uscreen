//go:build ios

package deviceid

// raw is empty on iOS: the per-vendor identifier (identifierForVendor) is a
// UIKit API, reachable only from the Swift host. Supply it through a native
// module; see deviceid_android.go's note — same rule, same risk of a
// shared identifier when left empty.
func raw() string { return "" }
