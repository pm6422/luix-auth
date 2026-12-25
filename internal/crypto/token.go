package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// MinTokenBytes is the minimum random entropy in bytes for all security tokens (client_secret, auth codes, refresh tokens, session IDs).
const MinTokenBytes = 32

// RandomToken generates at least 32 bytes of entropy from crypto/rand encoded as URL-safe Base64.
// Security rule: never use luix-go/id (predictable time-ordered TSID) for secrets or tokens.
func RandomToken(numBytes int) (string, error) {
	if numBytes < MinTokenBytes {
		return "", fmt.Errorf("crypto: token length must be at least %d bytes, got %d", MinTokenBytes, numBytes)
	}
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("crypto: generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// SHA256Hex returns the hex-encoded SHA-256 digest of raw for safely storing auth codes, refresh tokens, and client secret hashes.
func SHA256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// VerifySHA256Hex verifies a raw credential against an expected SHA-256 hex digest in constant time to prevent timing attacks.
func VerifySHA256Hex(raw, expectedHex string) bool {
	if raw == "" || expectedHex == "" {
		return false
	}
	actual := SHA256Hex(raw)
	return subtle.ConstantTimeCompare([]byte(actual), []byte(expectedHex)) == 1
}
