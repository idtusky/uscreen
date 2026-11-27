// Package license verifies signed activation envelopes for uscreen, either
// issued by a self-hosted seatkeyd over the network (path B) or as an
// offline activation file (path A). The wire format — Envelope{payload,
// signature} with an Ed25519 signature over the exact payload bytes — is
// identical to Seatkey's, so envelopes from either source verify with the
// same code, and the client never needs to re-serialize the payload (no JSON
// canonicalization): it verifies the raw bytes and only then decodes them.
package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
)

// ErrInvalidSignature is returned when the signature does not match the
// payload under the given public key.
var ErrInvalidSignature = errors.New("invalid signature")

// Envelope pairs a JSON payload with an Ed25519 signature over the exact
// payload bytes. Signing raw bytes (rather than re-marshaling a struct on
// the verifying side) means there is no canonicalization step that verifier
// and signer could disagree on.
//
// Format-compatible with Seatkey (github.com/Laaaaksh/seatkey/internal/
// crypto), MIT-licensed; kept here so uscreen's licensing does not depend on
// the Seatkey repository being present at build time.
type Envelope struct {
	Payload   string `json:"payload"`   // base64 standard encoding of the payload's JSON bytes
	Signature string `json:"signature"` // base64 standard encoding of the Ed25519 signature
}

// Sign marshals payload to JSON and signs the resulting bytes.
func Sign(priv ed25519.PrivateKey, payload any) (Envelope, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, err
	}
	sig := ed25519.Sign(priv, data)
	return Envelope{
		Payload:   base64.StdEncoding.EncodeToString(data),
		Signature: base64.StdEncoding.EncodeToString(sig),
	}, nil
}

// Verify checks the envelope's signature against pub and, if valid,
// unmarshals the payload into v.
func Verify(pub ed25519.PublicKey, env Envelope, v any) error {
	data, err := base64.StdEncoding.DecodeString(env.Payload)
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(env.Signature)
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, data, sig) {
		return ErrInvalidSignature
	}
	return json.Unmarshal(data, v)
}
