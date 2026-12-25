// Package crypto provides core cryptographic primitives for Luix Passport:
//   - AES-256-GCM envelope encryption for data at rest (via luix-go/crypto)
//   - Deterministic HKDF-SHA256 subkey derivation (e.g. zitadel/oidc CryptoKey)
//   - Argon2id-only password hashing with a concurrency semaphore (no legacy multi-algorithm overhead)
//   - High-entropy random tokens and constant-time digest verification
//   - ES384 (P-384) signing key generation and RFC 7638 JWK thumbprint (kid) calculation
package crypto

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"

	luixcrypto "github.com/pm6422/luix-go/crypto"
	"golang.org/x/crypto/hkdf"
)

// Cipher provides thread-safe AES-256-GCM encryption/decryption for persisted private keys, connector credentials, and app secrets.
type Cipher struct {
	inner *luixcrypto.AesGcmCrypto
}

// NewCipher initializes an AES-256-GCM cipher with the master secret (standard Base64 format: IV || ciphertext || tag).
func NewCipher(masterSecret string) (*Cipher, error) {
	inner, err := luixcrypto.NewStandard(masterSecret)
	if err != nil {
		return nil, fmt.Errorf("crypto: init aes-gcm cipher: %w", err)
	}
	return &Cipher{inner: inner}, nil
}

// Encrypt encrypts UTF-8 plaintext and returns standard Base64 ciphertext; empty strings are returned as-is.
func (c *Cipher) Encrypt(plain string) (string, error) {
	return c.inner.Encrypt(plain)
}

// Decrypt decrypts standard Base64 ciphertext and returns the original UTF-8 plaintext; empty strings are returned as-is.
func (c *Cipher) Decrypt(cipherText string) (string, error) {
	return c.inner.Decrypt(cipherText)
}

// DeriveKey deterministically derives a purpose-specific subkey from masterKey using HKDF-SHA256.
// Typical use: derive a fixed 32-byte CryptoKey for zitadel/oidc/v3 so issued opaque access tokens remain decryptable across restarts.
func DeriveKey(masterKey []byte, info string, size int) ([]byte, error) {
	if len(masterKey) < 32 {
		return nil, errors.New("crypto: masterKey must be at least 32 bytes")
	}
	if size <= 0 || size > 64 {
		return nil, fmt.Errorf("crypto: invalid derived key size %d", size)
	}
	reader := hkdf.New(sha256.New, masterKey, nil, []byte(info))
	out := make([]byte, size)
	if _, err := io.ReadFull(reader, out); err != nil {
		return nil, fmt.Errorf("crypto: hkdf derive key: %w", err)
	}
	return out, nil
}
