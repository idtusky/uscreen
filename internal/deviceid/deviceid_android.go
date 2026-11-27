//go:build android

package deviceid

// raw is empty on Android: the stable per-install identifier there is
// Settings.Secure.ANDROID_ID, which needs the Android runtime — read it in a
// native module (Kotlin host) and hand it to Go via mygo.Native instead.
// Do not use this package's value on Android without that override: an empty
// preimage makes every device produce the same identifier.
func raw() string { return "" }
