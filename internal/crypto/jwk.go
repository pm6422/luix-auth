package crypto

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"

	"github.com/go-jose/go-jose/v4"
)

// GeneratedSigningKey holds a newly generated ES384 (P-384) signing key and its JWK metadata.
type GeneratedSigningKey struct {
	// KID is the JWK Thumbprint (RFC 7638 SHA-256) and serves as the signing_keys primary key.
	KID string
	// Alg is fixed to ES384, matching the default verification algorithm of luix-spring-boot and sky-trading.
	Alg string
	// PrivateKeyPEM is the PKCS#8 PEM-encoded EC private key (must be encrypted with AES-256-GCM before storage).
	PrivateKeyPEM string
	// PublicJWKJSON is the public JWK JSON string suitable for exposure at /oidc/jwks.
	PublicJWKJSON string
	// PrivateKey is the decoded in-memory ECDSA private key.
	PrivateKey *ecdsa.PrivateKey
}

// GenerateES384Key generates a fresh P-384 ECDSA signing key and computes its RFC 7638 SHA-256 thumbprint as kid.
func GenerateES384Key() (*GeneratedSigningKey, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("crypto: generate P-384 key: %w", err)
	}

	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, fmt.Errorf("crypto: marshal PKCS8 private key: %w", err)
	}
	privPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	}))

	pubJWK := jose.JSONWebKey{
		Key:       priv.Public(),
		Algorithm: string(jose.ES384),
		Use:       "sig",
	}
	// RFC 7638: use the SHA-256 thumbprint of the canonical public JWK as a deterministic, collision-resistant kid.
	thumb, err := pubJWK.Thumbprint(crypto.SHA256)
	if err != nil {
		return nil, fmt.Errorf("crypto: compute JWK thumbprint: %w", err)
	}
	kid := base64.RawURLEncoding.EncodeToString(thumb)
	pubJWK.KeyID = kid

	pubJSON, err := json.Marshal(pubJWK)
	if err != nil {
		return nil, fmt.Errorf("crypto: marshal public JWK: %w", err)
	}

	return &GeneratedSigningKey{
		KID:           kid,
		Alg:           string(jose.ES384),
		PrivateKeyPEM: privPEM,
		PublicJWKJSON: string(pubJSON),
		PrivateKey:    priv,
	}, nil
}

// ParseECPrivateKeyPEM parses an ECDSA private key from PKCS#8 (or SEC1) PEM text.
func ParseECPrivateKeyPEM(pemStr string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("crypto: invalid PEM block for EC private key")
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		ecKey, ok := key.(*ecdsa.PrivateKey)
		if !ok {
			return nil, errors.New("crypto: PKCS8 key is not an ECDSA private key")
		}
		return ecKey, nil
	}
	ecKey, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("crypto: parse EC private key: %w", err)
	}
	return ecKey, nil
}

// ParsePublicJWK unmarshals a stored JWK JSON string into a go-jose JSONWebKey.
func ParsePublicJWK(rawJSON string) (jose.JSONWebKey, error) {
	var jwk jose.JSONWebKey
	if err := json.Unmarshal([]byte(rawJSON), &jwk); err != nil {
		return jose.JSONWebKey{}, fmt.Errorf("crypto: parse public JWK: %w", err)
	}
	if !jwk.Valid() || !jwk.IsPublic() {
		return jose.JSONWebKey{}, errors.New("crypto: JWK is invalid or not public")
	}
	return jwk, nil
}
