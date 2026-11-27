//go:build js || wasip1

package deviceid

// raw is empty in the browser/WebAssembly: a persistent per-browser
// identifier is a frontend concern (e.g. a UUID in localStorage). The
// browser build of uscreen is for previews only — real kiosks run native.
func raw() string { return "" }
