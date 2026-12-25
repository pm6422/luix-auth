package service

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
)

const (
	// SigningAlgES384 is the default OIDC signing algorithm (aligned with luix-spring-boot and sky-trading defaults).
	SigningAlgES384 = "ES384"

	keyStatusActive   = "active"
	keyStatusPrevious = "previous"
)

// ActiveSigningKey holds the decrypted active ES384 key ready for signing JWTs.
type ActiveSigningKey struct {
	KID        string
	Alg        string
	PrivateKey *ecdsa.PrivateKey
	PublicJWK  jose.JSONWebKey
	CreatedAt  time.Time
}

// SigningKeyMetadata contains non-sensitive key metadata safe to display in the admin console.
type SigningKeyMetadata struct {
	ID        string     `json:"id"`
	Alg       string     `json:"alg"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"createdAt"`
	RotatedAt *time.Time `json:"rotatedAt,omitempty"`
}

// KeyService manages encrypted storage, lookup, and zero-downtime rotation of OIDC ES384 signing keys and cookie keys.
type KeyService struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	cipher  *crypto.Cipher
}

// NewKeyService creates a new KeyService.
func NewKeyService(pool *pgxpool.Pool, cipher *crypto.Cipher) *KeyService {
	return &KeyService{
		pool:    pool,
		queries: db.New(pool),
		cipher:  cipher,
	}
}

// EnsureActiveKeys guarantees at least one active ES384 signing key and one active cookie key exist in the database.
func (s *KeyService) EnsureActiveKeys(ctx context.Context) error {
	if _, err := s.queries.GetActiveSigningKeyByAlg(ctx, SigningAlgES384); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("service: check active signing key: %w", err)
		}
		if _, err := s.RotateSigningKey(ctx); err != nil {
			return err
		}
	}

	if _, err := s.queries.GetActiveCookieKey(ctx); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("service: check active cookie key: %w", err)
		}
		if _, err := s.RotateCookieKey(ctx); err != nil {
			return err
		}
	}
	return nil
}

// GetActiveSigningKey loads and decrypts the active ES384 key used to sign new JWTs.
func (s *KeyService) GetActiveSigningKey(ctx context.Context) (*ActiveSigningKey, error) {
	row, err := s.queries.GetActiveSigningKeyByAlg(ctx, SigningAlgES384)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get active signing key: %w", err)
	}
	pemStr, err := s.cipher.Decrypt(row.PrivateKeyEnc)
	if err != nil {
		return nil, fmt.Errorf("service: decrypt active signing key: %w", err)
	}
	priv, err := crypto.ParseECPrivateKeyPEM(pemStr)
	if err != nil {
		return nil, fmt.Errorf("service: parse active signing key: %w", err)
	}
	pubJWK, err := crypto.ParsePublicJWK(row.PublicJwk)
	if err != nil {
		return nil, fmt.Errorf("service: parse active public JWK: %w", err)
	}
	return &ActiveSigningKey{
		KID:        row.ID,
		Alg:        row.Alg,
		PrivateKey: priv,
		PublicJWK:  pubJWK,
		CreatedAt:  row.CreatedAt,
	}, nil
}

// ListPublicJWKs returns all active and previous public keys for /oidc/jwks zero-downtime rotation verification.
func (s *KeyService) ListPublicJWKs(ctx context.Context) ([]jose.JSONWebKey, error) {
	rows, err := s.queries.ListPublicSigningKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("service: list public signing keys: %w", err)
	}
	jwks := make([]jose.JSONWebKey, 0, len(rows))
	for _, row := range rows {
		jwk, err := crypto.ParsePublicJWK(row.PublicJwk)
		if err != nil {
			return nil, fmt.Errorf("service: parse public JWK %s: %w", row.ID, err)
		}
		jwks = append(jwks, jwk)
	}
	return jwks, nil
}

// ListSigningKeyMetadata returns signing key metadata visible to the admin console (without private key material).
func (s *KeyService) ListSigningKeyMetadata(ctx context.Context) ([]SigningKeyMetadata, error) {
	rows, err := s.queries.ListPublicSigningKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("service: list signing key metadata: %w", err)
	}
	out := make([]SigningKeyMetadata, 0, len(rows))
	for _, row := range rows {
		out = append(out, SigningKeyMetadata{
			ID:        row.ID,
			Alg:       row.Alg,
			Status:    row.Status,
			CreatedAt: row.CreatedAt,
			RotatedAt: row.RotatedAt,
		})
	}
	return out, nil
}

// RotateSigningKey atomically demotes the current active key to previous and generates a new active ES384 key.
// Note: previous keys are not revoked immediately so already-issued JWTs remain verifiable via /oidc/jwks during the rotation window.
func (s *KeyService) RotateSigningKey(ctx context.Context) (*SigningKeyMetadata, error) {
	generated, err := crypto.GenerateES384Key()
	if err != nil {
		return nil, fmt.Errorf("service: generate new ES384 key: %w", err)
	}
	encPEM, err := s.cipher.Encrypt(generated.PrivateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("service: encrypt new ES384 key: %w", err)
	}

	var meta SigningKeyMetadata
	err = db.WithTx(ctx, s.pool, func(q *db.Queries, _ pgx.Tx) error {
		if err := q.DemoteActiveSigningKey(ctx, SigningAlgES384); err != nil {
			return fmt.Errorf("service: demote active signing key: %w", err)
		}
		row, err := q.InsertSigningKey(ctx, db.InsertSigningKeyParams{
			ID:            generated.KID,
			Alg:           generated.Alg,
			PrivateKeyEnc: encPEM,
			PublicJwk:     generated.PublicJWKJSON,
			Status:        keyStatusActive,
			RotatedAt:     nil,
		})
		if err != nil {
			return fmt.Errorf("service: insert new signing key: %w", err)
		}
		meta = SigningKeyMetadata{
			ID:        row.ID,
			Alg:       row.Alg,
			Status:    row.Status,
			CreatedAt: row.CreatedAt,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

// RevokeExpiredPreviousKeys revokes only previous public keys rotated longer ago than maxTokenTTL.
// This ensures JWTs within their lifetime stay verifiable even after back-to-back rotations.
func (s *KeyService) RevokeExpiredPreviousKeys(ctx context.Context, maxTokenTTL time.Duration) (int64, error) {
	cutoff := time.Now().UTC().Add(-maxTokenTTL)
	n, err := s.queries.RevokeExpiredPreviousSigningKeys(ctx, &cutoff)
	if err != nil {
		return 0, fmt.Errorf("service: revoke expired previous keys: %w", err)
	}
	return n, nil
}

// RotateCookieKey generates a new high-entropy cookie signing key and demotes the old active key to previous.
func (s *KeyService) RotateCookieKey(ctx context.Context) (string, error) {
	rawKey, err := crypto.RandomToken(32)
	if err != nil {
		return "", fmt.Errorf("service: generate cookie key: %w", err)
	}
	encKey, err := s.cipher.Encrypt(rawKey)
	if err != nil {
		return "", fmt.Errorf("service: encrypt cookie key: %w", err)
	}
	keyID := id.NextIDString()
	err = db.WithTx(ctx, s.pool, func(q *db.Queries, _ pgx.Tx) error {
		if err := q.DemoteActiveCookieKeys(ctx); err != nil {
			return fmt.Errorf("service: demote active cookie keys: %w", err)
		}
		_, err := q.InsertCookieKey(ctx, db.InsertCookieKeyParams{
			ID:     keyID,
			KeyEnc: encKey,
			Status: keyStatusActive,
		})
		return err
	})
	if err != nil {
		return "", fmt.Errorf("service: rotate cookie key: %w", err)
	}
	return keyID, nil
}
