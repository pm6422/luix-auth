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

// UserSessionView is the admin console representation of an active end-user SSO session.
type UserSessionView struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId"`
	AuthTime     time.Time `json:"authTime"`
	AMR          []string  `json:"amr"`
	UserAgent    string    `json:"userAgent"`
	IPAddress    string    `json:"ipAddress"`
	CreatedAt    time.Time `json:"createdAt"`
	LastActiveAt time.Time `json:"lastActiveAt"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

// ListActiveByUser returns all non-revoked, non-expired SSO sessions for a user ordered by last activity.
func (s *SessionService) ListActiveByUser(ctx context.Context, userID string) ([]UserSessionView, error) {
	rows, err := s.queries.ListActiveUserSessionsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("service: list active user sessions: %w", err)
	}
	out := make([]UserSessionView, 0, len(rows))
	for _, r := range rows {
		amr := r.Amr
		if amr == nil {
			amr = []string{}
		}
		out = append(out, UserSessionView{
			ID:           r.ID,
			UserID:       r.UserID,
			AuthTime:     r.AuthTime,
			AMR:          amr,
			UserAgent:    r.UserAgent,
			IPAddress:    r.IpAddress,
			CreatedAt:    r.CreatedAt,
			LastActiveAt: r.LastActiveAt,
			ExpiresAt:    r.ExpiresAt,
		})
	}
	return out, nil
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

// RevokeForUser revokes a single active session owned by userID and all OIDC tokens bound to it.
func (s *SessionService) RevokeForUser(ctx context.Context, userID, sessionID string) error {
	if userID == "" || sessionID == "" {
		return ErrNotFound
	}
	n, err := s.queries.RevokeUserSessionForUser(ctx, db.RevokeUserSessionForUserParams{
		ID:     sessionID,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("service: revoke user session %s: %w", sessionID, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	if _, err := s.queries.RevokeOIDCTokensBySessionID(ctx, &sessionID); err != nil {
		return fmt.Errorf("service: revoke tokens for session %s: %w", sessionID, err)
	}
	return nil
}

// RevokeAllForUser revokes every active SSO session and OIDC token belonging to userID.
func (s *SessionService) RevokeAllForUser(ctx context.Context, userID string) error {
	if userID == "" {
		return ErrNotFound
	}
	if err := s.queries.RevokeAllUserSessions(ctx, userID); err != nil {
		return fmt.Errorf("service: revoke all sessions for user %s: %w", userID, err)
	}
	if _, err := s.queries.RevokeOIDCTokensByUserID(ctx, &userID); err != nil {
		return fmt.Errorf("service: revoke all tokens for user %s: %w", userID, err)
	}
	return nil
}
