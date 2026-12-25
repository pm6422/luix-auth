package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
)

// AdminView represents an administrator for the admin console (never includes password_hash).
type AdminView struct {
	ID          string     `json:"id"`
	Username    string     `json:"username"`
	Email       *string    `json:"email,omitempty"`
	Role        string     `json:"role"`
	Enabled     bool       `json:"enabled"`
	LastLoginAt *time.Time `json:"lastLoginAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// AdminService manages console administrator accounts and login authentication with brute-force lockout and dummy-hash enumeration protection.
type AdminService struct {
	queries  *db.Queries
	hasher   *crypto.PasswordHasher
	settings *SettingsService
}

// NewAdminService creates a new AdminService.
func NewAdminService(q *db.Queries, hasher *crypto.PasswordHasher, settings *SettingsService) *AdminService {
	return &AdminService{
		queries:  q,
		hasher:   hasher,
		settings: settings,
	}
}

// EnsureInitialAdmin creates the first administrator when admin_users is empty and initial credentials are provided.
// Skips if any administrator already exists to avoid overwriting passwords on restart.
func (s *AdminService) EnsureInitialAdmin(ctx context.Context, username, password string) (bool, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return false, nil
	}
	count, err := s.queries.CountAdminUsers(ctx)
	if err != nil {
		return false, fmt.Errorf("service: count admin users: %w", err)
	}
	if count > 0 {
		return false, nil
	}
	if _, err := s.CreateAdmin(ctx, username, password, "", "admin"); err != nil {
		return false, err
	}
	return true, nil
}

// CreateAdmin validates the password policy and creates a console administrator.
func (s *AdminService) CreateAdmin(ctx context.Context, username, password, email, role string) (*AdminView, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(email)
	role = strings.TrimSpace(role)
	if username == "" {
		return nil, fmt.Errorf("%w: username is required", ErrInvalidInput)
	}
	if role == "" {
		role = "admin"
	}

	policy, err := s.settings.GetSecurityPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if err := policy.Password.Validate(password, username, email); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	pwHash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return nil, fmt.Errorf("service: hash admin password: %w", err)
	}

	var emailPtr *string
	if email != "" {
		emailPtr = &email
	}
	row, err := s.queries.CreateAdminUser(ctx, db.CreateAdminUserParams{
		ID:           id.NextIDString(),
		Username:     username,
		Email:        emailPtr,
		PasswordHash: pwHash,
		Role:         role,
		Enabled:      true,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: create admin user: %w", err)
	}
	return &AdminView{
		ID:          row.ID,
		Username:    row.Username,
		Email:       row.Email,
		Role:        row.Role,
		Enabled:     row.Enabled,
		LastLoginAt: row.LastLoginAt,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

// Authenticate verifies an administrator's username and password with two-tier brute-force lockout (identifier+IP and global per-identifier).
func (s *AdminService) Authenticate(ctx context.Context, username, password, clientIP string) (*AdminView, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, ErrInvalidCredentials
	}
	policy, err := s.settings.GetSecurityPolicy(ctx)
	if err != nil {
		return nil, err
	}

	normUser := strings.ToLower(username)
	scopedKey := "admin:" + normUser + "|" + strings.TrimSpace(clientIP)
	globalKey := "admin:" + normUser

	if locked, err := s.isLocked(ctx, scopedKey); err != nil {
		return nil, err
	} else if locked {
		return nil, ErrAccountLocked
	}
	if locked, err := s.isLocked(ctx, globalKey); err != nil {
		return nil, err
	} else if locked {
		return nil, ErrAccountLocked
	}

	row, err := s.queries.GetAdminUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Run an equivalent Argon2id verification for missing accounts to avoid timing side channels.
			s.hasher.VerifyDummy(ctx, password)
			_ = s.recordFailure(ctx, scopedKey, policy.MaxFailedAttempts, policy.LockoutDurationMinutes)
			_ = s.recordFailure(ctx, globalKey, policy.MaxIdentifierFailures, policy.LockoutDurationMinutes)
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("service: load admin user: %w", err)
	}

	ok, err := s.hasher.Verify(ctx, password, row.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("service: verify admin password: %w", err)
	}
	if !ok {
		_ = s.recordFailure(ctx, scopedKey, policy.MaxFailedAttempts, policy.LockoutDurationMinutes)
		_ = s.recordFailure(ctx, globalKey, policy.MaxIdentifierFailures, policy.LockoutDurationMinutes)
		return nil, ErrInvalidCredentials
	}
	if !row.Enabled {
		return nil, ErrAccountDisabled
	}

	// Login succeeded: clear the identifier+IP failure counter and update last login time.
	_ = s.queries.DeleteLoginLockout(ctx, scopedKey)
	_ = s.queries.UpdateAdminLastLogin(ctx, row.ID)

	now := time.Now().UTC()
	return &AdminView{
		ID:          row.ID,
		Username:    row.Username,
		Email:       row.Email,
		Role:        row.Role,
		Enabled:     row.Enabled,
		LastLoginAt: &now,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

// ListAdmins returns all console administrators (without password hashes).
func (s *AdminService) ListAdmins(ctx context.Context) ([]AdminView, error) {
	rows, err := s.queries.ListAdminUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("service: list admin users: %w", err)
	}
	out := make([]AdminView, 0, len(rows))
	for _, r := range rows {
		out = append(out, AdminView{
			ID:          r.ID,
			Username:    r.Username,
			Email:       r.Email,
			Role:        r.Role,
			Enabled:     r.Enabled,
			LastLoginAt: r.LastLoginAt,
			CreatedAt:   r.CreatedAt,
			UpdatedAt:   r.UpdatedAt,
		})
	}
	return out, nil
}

// ChangePassword validates the password policy and updates an administrator's password.
func (s *AdminService) ChangePassword(ctx context.Context, adminID, newPassword string) error {
	row, err := s.queries.GetAdminUserByID(ctx, adminID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("service: load admin user: %w", err)
	}
	policy, err := s.settings.GetSecurityPolicy(ctx)
	if err != nil {
		return err
	}
	email := ""
	if row.Email != nil {
		email = *row.Email
	}
	if err := policy.Password.Validate(newPassword, row.Username, email); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	pwHash, err := s.hasher.Hash(ctx, newPassword)
	if err != nil {
		return fmt.Errorf("service: hash new admin password: %w", err)
	}
	return s.queries.UpdateAdminPassword(ctx, db.UpdateAdminPasswordParams{
		ID:           adminID,
		PasswordHash: pwHash,
	})
}

// SetEnabled enables or disables the specified administrator account.
func (s *AdminService) SetEnabled(ctx context.Context, adminID string, enabled bool) error {
	return s.queries.UpdateAdminEnabled(ctx, db.UpdateAdminEnabledParams{
		ID:      adminID,
		Enabled: enabled,
	})
}

func (s *AdminService) isLocked(ctx context.Context, key string) (bool, error) {
	row, err := s.queries.GetLoginLockout(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("service: check lockout: %w", err)
	}
	return row.LockedUntil != nil && row.LockedUntil.After(time.Now().UTC()), nil
}

func (s *AdminService) recordFailure(ctx context.Context, key string, maxAttempts, lockMinutes int) error {
	attempts := int32(1)
	if existing, err := s.queries.GetLoginLockout(ctx, key); err == nil {
		// Reset attempt count to 1 if the previous lockout has already expired.
		if existing.LockedUntil != nil && existing.LockedUntil.Before(time.Now().UTC()) {
			attempts = 1
		} else {
			attempts = existing.FailedAttempts + 1
		}
	}
	var lockedUntil *time.Time
	if int(attempts) >= maxAttempts {
		until := time.Now().UTC().Add(time.Duration(lockMinutes) * time.Minute)
		lockedUntil = &until
	}
	_, err := s.queries.UpsertLoginLockout(ctx, db.UpsertLoginLockoutParams{
		Identifier:     key,
		FailedAttempts: attempts,
		LockedUntil:    lockedUntil,
	})
	return err
}
