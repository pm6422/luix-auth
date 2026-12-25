package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/db"
)

// SessionService manages end-user SSO sessions (user_sessions), decoupled from scs cookie sessions.
// This table is the source of truth for SSO validity, supporting device display and single-session revocation.
type SessionService struct {
	queries *db.Queries
}

// NewSessionService creates a new SessionService.
func NewSessionService(q *db.Queries) *SessionService {
	return &SessionService{queries: q}
}

// Create creates a new end-user SSO session.
func (s *SessionService) Create(ctx context.Context, userID string, authTime time.Time, amr []string, userAgent, ipAddr string, ttl time.Duration) (*db.UserSession, error) {
	if amr == nil {
		amr = []string{}
	}
	expiresAt := time.Now().UTC().Add(ttl)
	row, err := s.queries.CreateUserSession(ctx, db.CreateUserSessionParams{
		ID:        id.NextIDString(),
		UserID:    userID,
		AuthTime:  authTime.UTC(),
		Amr:       amr,
		UserAgent: userAgent,
		IpAddress: ipAddr,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("service: create user session: %w", err)
	}
	return &row, nil
}

// GetActive fetches an active session; returns ErrNotFound if revoked or expired.
func (s *SessionService) GetActive(ctx context.Context, sessionID string) (*db.UserSession, error) {
	if sessionID == "" {
		return nil, ErrNotFound
	}
	row, err := s.queries.GetUserSessionByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get user session: %w", err)
	}
	if row.RevokedAt != nil || !row.ExpiresAt.After(time.Now().UTC()) {
		return nil, ErrNotFound
	}
	return &row, nil
}

// Touch updates the session's last-active timestamp.
func (s *SessionService) Touch(ctx context.Context, sessionID string) {
	_ = s.queries.TouchUserSession(ctx, sessionID)
}

// Revoke revokes the specified session and all OIDC tokens bound to it.
func (s *SessionService) Revoke(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	if err := s.queries.RevokeUserSession(ctx, sessionID); err != nil {
		return fmt.Errorf("service: revoke user session: %w", err)
	}
	if _, err := s.queries.RevokeOIDCTokensBySessionID(ctx, &sessionID); err != nil {
		return fmt.Errorf("service: revoke session tokens: %w", err)
	}
	return nil
}
