// Command license is uscreen's offline signing tool (path A). It is the
// alternative to a seatkeyd server: the same Ed25519 envelope format, so a
// file issued here verifies with internal/license unchanged.
//
// Usage:
//
//	license keygen                                  create keys/private.seed + keys/public.pub
//	license request --key KEY [--device ID]         print the JSON a customer sends to the
//	                [--name NAME]                   admin (paste it into seatkey's dashboard
//	                                                "Offline activation" panel, or feed it to
//	                                                `license issue` yourself)
//	license issue --key KEY [--device ID] ...        sign an offline activation file
//	license verify --file activation.json [--pubkey FILE] [--device ID]
//	license revoke --key KEY --device ID|*           add a revocation to revocations.json
package main

import (
	"crypto/ed25519"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"uscreen/internal/deviceid"
	"uscreen/internal/license"
)

const defaultKeysDir = "keys"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "keygen":
		err = cmdKeygen(os.Args[2:])
	case "request":
		err = cmdRequest(os.Args[2:])
	case "issue":
		err = cmdIssue(os.Args[2:])
	case "verify":
		err = cmdVerify(os.Args[2:])
	case "revoke":
		err = cmdRevoke(os.Args[2:])
	case "-h", "--help", "help":
		usage()
		return
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "license:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `license - uscreen offline signing tool

Usage:
  license keygen
  license request --key KEY [--device ID] [--name NAME]
  license issue   --key KEY [--device ID] [--days 365] [--out activation.json]
  license verify  --file activation.json [--pubkey FILE] [--device ID]
  license revoke  --key KEY --device ID|* [--out revocations.json]

Signing keys live in ./keys (private.seed is gitignored). Environment:
  USCREEN_LICENSE_PUBKEY   base64 public key (overrides --pubkey)
  USCREEN_LICENSE_SEED     base64 private seed (overrides --seed)`)
}

// --- keygen ---

func cmdKeygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	dir := fs.String("dir", defaultKeysDir, "directory for private.seed and public.pub")
	force := fs.Bool("force", false, "overwrite existing keys")
	_ = fs.Parse(args)

	seedPath := filepath.Join(*dir, "private.seed")
	pubPath := filepath.Join(*dir, "public.pub")
	if !*force {
		if _, err := os.Stat(seedPath); err == nil {
			return fmt.Errorf("%s already exists (use -force to overwrite)", seedPath)
		}
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		return err
	}

	seed, err := license.GenerateSeed()
	if err != nil {
		return err
	}
	_, pub, err := license.KeypairFromSeed(seed)
	if err != nil {
		return err
	}
	if err := os.WriteFile(seedPath, []byte(seed+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(pubPath, []byte(license.EncodePublicKey(pub)+"\n"), 0o644); err != nil { //nolint:gosec // public key, not a secret
		return err
	}

	// The server's public key is meant to be embedded in the app or shipped
	// to clients (see the README); printing it here saves hunting for it.
	fmt.Printf("private seed: %s (never commit this file)\n", seedPath)
	fmt.Printf("public key:   %s\n", pubPath)
	fmt.Printf("\nEmbed it in uscreen:\n  USCREEN_LICENSE_PUBKEY=%s\n", license.EncodePublicKey(pub))
	return nil
}

// --- request (interop with seatkey's dashboard) ---

func cmdRequest(args []string) error {
	fs := flag.NewFlagSet("request", flag.ExitOnError)
	key := fs.String("key", "", "license key")
	device := fs.String("device", "auto", "device id (default: this machine's)")
	name := fs.String("name", "", "human-readable device name")
	_ = fs.Parse(args)

	if *key == "" {
		return fmt.Errorf("--key is required")
	}
	deviceID := *device
	if deviceID == "auto" {
		deviceID = deviceid.Machine()
	}
	nameValue := *name
	if nameValue == "" {
		nameValue = hostname()
	}

	// Field names match seatkey's "Offline activation" panel exactly
	// (device_id and device_name; the dashboard ignores extras), so this JSON
	// can be pasted into the dashboard as is, or fed to `license issue`.
	out := map[string]string{
		"license_key": *key,
		"device_id":   deviceID,
		"device_name": nameValue,
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// --- issue ---

func cmdIssue(args []string) error {
	fs := flag.NewFlagSet("issue", flag.ExitOnError)
	key := fs.String("key", "", "license key")
	device := fs.String("device", "auto", "device id (default: this machine's)")
	product := fs.String("product", "uscreen", "product name")
	customer := fs.String("customer", "", "customer name")
	days := fs.Int("days", int(license.DefaultOfflineValidity/(24*time.Hour)), "validity in days")
	expires := fs.String("expires", "", "license expiry date (YYYY-MM-DD), caps -days")
	out := fs.String("out", "activation.json", "output activation file")
	seedPath := fs.String("seed", filepath.Join(defaultKeysDir, "private.seed"), "private seed file")
	_ = fs.Parse(args)

	if *key == "" {
		return fmt.Errorf("--key is required")
	}
	if *days < 1 || *days > 3650 {
		return fmt.Errorf("--days must be between 1 and 3650")
	}
	seed, err := readSeed(*seedPath)
	if err != nil {
		return err
	}
	priv, _, err := license.KeypairFromSeed(seed)
	if err != nil {
		return err
	}

	deviceID := *device
	if deviceID == "auto" {
		deviceID = deviceid.Machine()
	}

	now := time.Now().UTC()
	validUntil := now.Add(time.Duration(*days) * 24 * time.Hour)
	var expiresAt *time.Time
	if *expires != "" {
		t, err := time.Parse("2006-01-02", *expires)
		if err != nil {
			return fmt.Errorf("--expires must be YYYY-MM-DD: %w", err)
		}
		end := t.Add(24 * time.Hour)
		expiresAt = &end
		if end.Before(validUntil) {
			validUntil = end
		}
	}

	tok := license.Token{
		LicenseKey:   *key,
		Product:      *product,
		CustomerName: *customer,
		DeviceID:     deviceID,
		SeatsMax:     1,
		SeatsUsed:    1,
		Status:       "active",
		IssuedAt:     now,
		ValidUntil:   validUntil,
		LicenseExp:   expiresAt,
		Offline:      true,
	}
	env, err := license.Sign(priv, tok)
	if err != nil {
		return err
	}
	if err := writeEnvelope(*out, env); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n  license %s, device %s, valid until %s\n",
		*out, tok.LicenseKey, tok.DeviceID, tok.ValidUntil.Format(time.RFC3339))
	return nil
}

// --- verify ---

func cmdVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	file := fs.String("file", "activation.json", "activation file")
	pubPath := fs.String("pubkey", filepath.Join(defaultKeysDir, "public.pub"), "public key file")
	device := fs.String("device", "", "expected device id (optional)")
	_ = fs.Parse(args)

	pub, err := readPubkey(*pubPath)
	if err != nil {
		return err
	}
	env, err := readEnvelope(*file)
	if err != nil {
		return err
	}
	var tok license.Token
	if err := license.Verify(pub, env, &tok); err != nil {
		return fmt.Errorf("signature invalid: %w", err)
	}
	if *device != "" && tok.DeviceID != *device {
		return fmt.Errorf("token is for device %q, expected %q", tok.DeviceID, *device)
	}
	if time.Now().After(tok.ValidUntil) {
		return fmt.Errorf("activation expired on %s", tok.ValidUntil.Format(time.RFC3339))
	}
	fmt.Printf("OK  license %s  product %s  device %s  valid until %s\n",
		tok.LicenseKey, tok.Product, tok.DeviceID, tok.ValidUntil.Format(time.RFC3339))
	return nil
}

// --- revoke ---

func cmdRevoke(args []string) error {
	fs := flag.NewFlagSet("revoke", flag.ExitOnError)
	key := fs.String("key", "", "license key")
	device := fs.String("device", "", "device id, or * for the whole license")
	out := fs.String("out", "revocations.json", "revocation list file (created or updated)")
	seedPath := fs.String("seed", filepath.Join(defaultKeysDir, "private.seed"), "private seed file")
	reason := fs.String("reason", "admin_revoked", "reason recorded in the list")
	_ = fs.Parse(args)

	if *key == "" || *device == "" {
		return fmt.Errorf("--key and --device are required (device may be *)")
	}
	seed, err := readSeed(*seedPath)
	if err != nil {
		return err
	}
	priv, _, err := license.KeypairFromSeed(seed)
	if err != nil {
		return err
	}

	var list license.RevocationList
	if env, err := readEnvelope(*out); err == nil {
		// Verify the existing list with our own key before extending it.
		_, pub, err := license.KeypairFromSeed(seed)
		if err != nil {
			return err
		}
		if err := license.Verify(pub, env, &list); err != nil {
			return fmt.Errorf("existing %s does not verify with this seed: %w", *out, err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	list.Type = license.RevocationListType
	before := len(list.Entries)
	list = license.AppendRevocation(list, license.RevocationEntry{
		LicenseKey: *key,
		DeviceID:   *device,
		RevokedAt:  time.Now().UTC(),
		Reason:     *reason,
	})
	if len(list.Entries) == before {
		fmt.Printf("%s already contains %s/%s; nothing to do\n", *out, *key, *device)
		return nil
	}
	list.GeneratedAt = time.Now().UTC()
	env, err := license.Sign(priv, list)
	if err != nil {
		return err
	}
	if err := writeEnvelope(*out, env); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n  revoked %s/%s (%d entries total)\n", *out, *key, *device, len(list.Entries))
	return nil
}

// --- helpers ---

func readSeed(path string) (string, error) {
	if v := os.Getenv("USCREEN_LICENSE_SEED"); v != "" {
		return v, nil
	}
	data, err := os.ReadFile(path) //nolint:gosec // path is a CLI argument
	if err != nil {
		return "", fmt.Errorf("read seed (run `license keygen` first): %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

func readPubkey(path string) (ed25519.PublicKey, error) {
	var raw string
	if v := os.Getenv("USCREEN_LICENSE_PUBKEY"); v != "" {
		raw = v
	} else {
		data, err := os.ReadFile(path) //nolint:gosec // path is a CLI argument
		if err != nil {
			return nil, err
		}
		raw = strings.TrimSpace(string(data))
	}
	return license.DecodePublicKey(raw)
}

func readEnvelope(path string) (license.Envelope, error) {
	var env license.Envelope
	data, err := os.ReadFile(path) //nolint:gosec // path is a CLI argument
	if err != nil {
		return env, err
	}
	err = json.Unmarshal(data, &env)
	return env, err
}

func writeEnvelope(path string, env license.Envelope) error {
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func hostname() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	return h
}
