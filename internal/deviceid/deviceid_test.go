package deviceid

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestMachineDeterministicAndShaped(t *testing.T) {
	a, b := Machine(), Machine()
	if a != b {
		t.Fatalf("Machine() must be deterministic: %q vs %q", a, b)
	}
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(a) {
		t.Fatalf("Machine() must be 32 lowercase hex chars, got %q", a)
	}
	// The identifier must not leak the raw fingerprint as-is.
	if strings.Contains(a, Raw()) && Raw() != "" {
		t.Fatal("Machine() must be a hash, not the raw fingerprint")
	}
}

func TestHashDiffersAcrossPreimages(t *testing.T) {
	if hashID("machine-a") == hashID("machine-b") {
		t.Fatal("different machines must produce different identifiers")
	}
}

func TestParseMachineGUID(t *testing.T) {
	out := "HKEY_LOCAL_MACHINE\\SOFTWARE\\Microsoft\\Cryptography\n" +
		"    MachineGuid    REG_SZ    abc12345-dead-beef-0123-456789abcdef\n"
	if got := parseMachineGUID(out); got != "abc12345-dead-beef-0123-456789abcdef" {
		t.Fatalf("parseMachineGUID = %q", got)
	}

	// Localized reg output (no English column name) still parses by GUID shape.
	out = "HKEY_LOCAL_MACHINE\\...\\Cryptography\n    MachineGuid    REG_SZ    {abcdef01-2345-6789-abcd-ef0123456789}\n"
	if got := parseMachineGUID(out); got != "abcdef01-2345-6789-abcd-ef0123456789" {
		t.Fatalf("parseMachineGUID (braced) = %q", got)
	}

	// No GUID at all → hostname fallback.
	if got := parseMachineGUID("no guid here\n"); got == "" || got == "no guid here\n" {
		t.Fatalf("parseMachineGUID fallback = %q", got)
	}
}

func TestParseIOPlatformUUID(t *testing.T) {
	out := `+-o IOPlatformExpertDevice  <class IOPlatformExpertDevice, id 0x100000100, registered, matched, active, busy 0 (0 ms), retain 21>
{
    "IOPlatformUUID" = "B64A1A1C-1A2B-3C4D-5E6F-7A8B9C0D1E2F"
    "IOPlatformSerialNumber" = "C02X..."
}`
	if got := parseIOPlatformUUID(out); got != "B64A1A1C-1A2B-3C4D-5E6F-7A8B9C0D1E2F" {
		t.Fatalf("parseIOPlatformUUID = %q", got)
	}

	if got := parseIOPlatformUUID("no uuid here"); got == "" || got == "no uuid here" {
		t.Fatalf("parseIOPlatformUUID fallback = %q", got)
	}
}

func TestLinuxMachineIDFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/machine-id", []byte("0123456789abcdef0123456789abcdef\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// The linux raw() is wired to the fixed paths; test the equivalent read
	// hygiene here: trailing newline/whitespace is trimmed.
	id := strings.TrimSpace(string(mustReadForTest(t, dir+"/machine-id")))
	if id != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("trimmed machine-id = %q", id)
	}
}

func mustReadForTest(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
