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

// UserView is a sanitized user view for the admin console and frontend (never includes password_hash).
type UserView struct {
	ID              string     `json:"id"`
	Username        *string    `json:"username,omitempty"`
	Email           *string    `json:"email,omitempty"`
	EmailVerified   bool       `json:"emailVerified"`
	Phone           *string    `json:"phone,omitempty"`
	PhoneVerified   bool       `json:"phoneVerified"`
	Name            string     `json:"name"`
	AvatarURL       string     `json:"avatarUrl"`
	Suspended       bool       `json:"suspended"`
	MFARequired     bool       `json:"mfaRequired"`
	Profile         string     `json:"profile"`
	CustomData      string     `json:"customData"`
	RegisteredAppID *string    `json:"registeredAppId,omitempty"`
	LastSignInAt    *time.Time `json:"lastSignInAt,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

// CreateUserInput holds parameters for creating an end user (at least one of username, email, phone, or name is required).
type CreateUserInput struct {
	Username        string
	Email           string
	EmailVerified   bool
	Phone           string
	PhoneVerified   bool
	Name            string
	AvatarURL       string
	Password        string
	Profile         string
	CustomData      string
	RegisteredAppID *string
}

// UserService manages end-user CRUD, Argon2id password authentication, two-tier brute-force lockout, and role/identity bindings.
type UserService struct {
	queries  *db.Queries
	hasher   *crypto.PasswordHasher
	settings *SettingsService
}

// NewUserService creates a new UserService.
func NewUserService(q *db.Queries, hasher *crypto.PasswordHasher, settings *SettingsService) *UserService {
	return &UserService{queries: q, hasher: hasher, settings: settings}
}

// Create creates a new end user; if a plaintext password is provided, it is validated against the security policy and hashed with Argon2id.
func (s *UserService) Create(ctx context.Context, in CreateUserInput) (*UserView, error) {
	username := strings.TrimSpace(in.Username)
	email := strings.TrimSpace(in.Email)
	phone := strings.TrimSpace(in.Phone)
	name := strings.TrimSpace(in.Name)
	if username == "" && email == "" && phone == "" && name == "" {
		return nil, fmt.Errorf("%w: at least one of username, email, phone, or name is required", ErrInvalidInput)
	}

	var pwHash *string
	if in.Password != "" {
		policy, err := s.settings.GetSecurityPolicy(ctx)
		if err != nil {
			return nil, err
		}
		if err := policy.Password.Validate(in.Password, username, email, phone); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
		h, err := s.hasher.Hash(ctx, in.Password)
		if err != nil {
			return nil, fmt.Errorf("service: hash user password: %w", err)
		}
		pwHash = &h
	}

	profile := strings.TrimSpace(in.Profile)
	if profile == "" {
		profile = "{}"
	}
	customData := strings.TrimSpace(in.CustomData)
	if customData == "" {
		customData = "{}"
	}

	row, err := s.queries.CreateUser(ctx, db.CreateUserParams{
		ID:              id.NextIDString(),
		Username:        nullableStr(username),
		Email:           nullableStr(email),
		EmailVerified:   in.EmailVerified && email != "",
		Phone:           nullableStr(phone),
		PhoneVerified:   in.PhoneVerified && phone != "",
		Name:            name,
		AvatarUrl:       strings.TrimSpace(in.AvatarURL),
		PasswordHash:    pwHash,
		Suspended:       false,
		MfaRequired:     false,
		Profile:         profile,
		CustomData:      customData,
		RegisteredAppID: in.RegisteredAppID,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: create user: %w", err)
	}
	v := toUserView(row)
	return &v, nil
}

// GetByID fetches the raw user row by ID (for internal services and OIDC claim building).
func (s *UserService) GetByID(ctx context.Context, userID string) (*db.User, error) {
	u, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get user %s: %w", userID, err)
	}
	return &u, nil
}

// GetByEmail fetches a user by email (case-insensitive).
func (s *UserService) GetByEmail(ctx context.Context, email string) (*db.User, error) {
	u, err := s.queries.GetUserByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get user by email: %w", err)
	}
	return &u, nil
}

// GetByUsername fetches a user by username (case-insensitive).
func (s *UserService) GetByUsername(ctx context.Context, username string) (*db.User, error) {
	u, err := s.queries.GetUserByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get user by username: %w", err)
	}
	return &u, nil
}

// List returns a paginated list of sanitized users matching the search term.
func (s *UserService) List(ctx context.Context, search string, limit, offset int32) ([]UserView, int64, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	search = strings.TrimSpace(search)
	rows, err := s.queries.ListUsers(ctx, db.ListUsersParams{
		Column1: search,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("service: list users: %w", err)
	}
	total, err := s.queries.CountUsers(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("service: count users: %w", err)
	}
	out := make([]UserView, 0, len(rows))
	for _, r := range rows {
		out = append(out, toUserView(r))
	}
	return out, total, nil
}

// UpdatePassword validates the password policy and updates the user's Argon2id password hash.
func (s *UserService) UpdatePassword(ctx context.Context, userID, newPassword string) error {
	u, err := s.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	policy, err := s.settings.GetSecurityPolicy(ctx)
	if err != nil {
		return err
	}
	if err := policy.Password.Validate(newPassword, derefStr(u.Username), derefStr(u.Email), derefStr(u.Phone)); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	h, err := s.hasher.Hash(ctx, newPassword)
	if err != nil {
		return fmt.Errorf("service: hash updated password: %w", err)
	}
	return s.queries.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: &h,
	})
}

// SetSuspended updates the user's suspended status.
func (s *UserService) SetSuspended(ctx context.Context, userID string, suspended bool) error {
	return s.queries.UpdateUserSuspended(ctx, db.UpdateUserSuspendedParams{
		ID:        userID,
		Suspended: suspended,
	})
}

// Delete deletes a user (cascades social identities, roles, and sessions).
func (s *UserService) Delete(ctx context.Context, userID string) error {
	n, err := s.queries.DeleteUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("service: delete user %s: %w", userID, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// AuthenticatePassword authenticates a user by email or username and password with two-tier lockout and dummy-hash enumeration protection.
func (s *UserService) AuthenticatePassword(ctx context.Context, identifier, password, clientIP string) (*db.User, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" || password == "" {
		return nil, ErrInvalidCredentials
	}
	policy, err := s.settings.GetSecurityPolicy(ctx)
	if err != nil {
		return nil, err
	}

	normID := strings.ToLower(identifier)
	scopedKey := "user:" + normID + "|" + strings.TrimSpace(clientIP)
	globalKey := "user:" + normID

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

	var user *db.User
	if strings.Contains(identifier, "@") {
		user, err = s.GetByEmail(ctx, identifier)
	} else {
		user, err = s.GetByUsername(ctx, identifier)
	}
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			s.hasher.VerifyDummy(ctx, password)
			_ = s.recordFailure(ctx, scopedKey, policy.MaxFailedAttempts, policy.LockoutDurationMinutes)
			_ = s.recordFailure(ctx, globalKey, policy.MaxIdentifierFailures, policy.LockoutDurationMinutes)
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if user.PasswordHash == nil || *user.PasswordHash == "" {
		s.hasher.VerifyDummy(ctx, password)
		_ = s.recordFailure(ctx, scopedKey, policy.MaxFailedAttempts, policy.LockoutDurationMinutes)
		_ = s.recordFailure(ctx, globalKey, policy.MaxIdentifierFailures, policy.LockoutDurationMinutes)
		return nil, ErrInvalidCredentials
	}

	ok, err := s.hasher.Verify(ctx, password, *user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("service: verify user password: %w", err)
	}
	if !ok {
		_ = s.recordFailure(ctx, scopedKey, policy.MaxFailedAttempts, policy.LockoutDurationMinutes)
		_ = s.recordFailure(ctx, globalKey, policy.MaxIdentifierFailures, policy.LockoutDurationMinutes)
		return nil, ErrInvalidCredentials
	}
	if user.Suspended {
		return nil, ErrAccountDisabled
	}

	_ = s.queries.DeleteLoginLockout(ctx, scopedKey)
	_ = s.queries.UpdateUserLastSignIn(ctx, user.ID)
	return user, nil
}

// UpdateUserInput holds parameters for updating an end user's profile and custom data.
type UpdateUserInput struct {
	Username      string
	Email         string
	EmailVerified bool
	Phone         string
	PhoneVerified bool
	Name          string
	AvatarURL     string
	MFARequired   bool
	Profile       string
	CustomData    string
}

// GetViewByID returns a sanitized user view by ID.
func (s *UserService) GetViewByID(ctx context.Context, userID string) (*UserView, error) {
	u, err := s.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	v := toUserView(*u)
	return &v, nil
}

// Update updates an end user's profile without modifying password_hash or suspended status.
func (s *UserService) Update(ctx context.Context, userID string, in UpdateUserInput) (*UserView, error) {
	username := strings.TrimSpace(in.Username)
	email := strings.TrimSpace(in.Email)
	phone := strings.TrimSpace(in.Phone)
	profile := strings.TrimSpace(in.Profile)
	if profile == "" {
		profile = "{}"
	}
	customData := strings.TrimSpace(in.CustomData)
	if customData == "" {
		customData = "{}"
	}
	row, err := s.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:            userID,
		Username:      nullableStr(username),
		Email:         nullableStr(email),
		EmailVerified: in.EmailVerified && email != "",
		Phone:         nullableStr(phone),
		PhoneVerified: in.PhoneVerified && phone != "",
		Name:          strings.TrimSpace(in.Name),
		AvatarUrl:     strings.TrimSpace(in.AvatarURL),
		MfaRequired:   in.MFARequired,
		Profile:       profile,
		CustomData:    customData,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: update user %s: %w", userID, err)
	}
	v := toUserView(row)
	return &v, nil
}

// ListRoles returns all roles currently assigned to the user.
func (s *UserService) ListRoles(ctx context.Context, userID string) ([]db.Role, error) {
	return s.queries.ListRolesByUserID(ctx, userID)
}

// ListRoleNames returns the names of all user roles held by the user (used for the roles scope claim).
func (s *UserService) ListRoleNames(ctx context.Context, userID string) ([]string, error) {
	return s.queries.ListRoleNamesByUserID(ctx, userID)
}

// AssignRole assigns a role to a user.
func (s *UserService) AssignRole(ctx context.Context, userID, roleID string) error {
	return s.queries.AddUserRole(ctx, db.AddUserRoleParams{
		UserID: userID,
		RoleID: roleID,
	})
}

// RemoveRole removes a role assignment from a user.
func (s *UserService) RemoveRole(ctx context.Context, userID, roleID string) error {
	return s.queries.RemoveUserRole(ctx, db.RemoveUserRoleParams{
		UserID: userID,
		RoleID: roleID,
	})
}

// ListIdentities returns all social identities linked to the user.
func (s *UserService) ListIdentities(ctx context.Context, userID string) ([]db.UserIdentity, error) {
	return s.queries.ListUserIdentitiesByUserID(ctx, userID)
}

// DeleteIdentity unlinks a specific social identity from the user.
func (s *UserService) DeleteIdentity(ctx context.Context, userID, identityID string) error {
	n, err := s.queries.DeleteUserIdentity(ctx, db.DeleteUserIdentityParams{
		ID:     identityID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// FindByEmail returns a user matching the case-insensitive email address, or ErrNotFound.
func (s *UserService) FindByEmail(ctx context.Context, email string) (*db.User, error) {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return nil, ErrNotFound
	}
	row, err := s.queries.GetUserByEmail(ctx, trimmed)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: find user by email: %w", err)
	}
	return &row, nil
}

// CompleteProfile fills in missing name/username fields collected after initial authentication.
func (s *UserService) CompleteProfile(ctx context.Context, userID, name, username string) (*db.User, error) {
	existing, err := s.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	nextName := existing.Name
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		nextName = trimmed
	}
	nextUsername := existing.Username
	if trimmed := strings.TrimSpace(username); trimmed != "" {
		nextUsername = &trimmed
	}
	row, err := s.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:            existing.ID,
		Username:      nextUsername,
		Email:         existing.Email,
		EmailVerified: existing.EmailVerified,
		Phone:         existing.Phone,
		PhoneVerified: existing.PhoneVerified,
		Name:          nextName,
		AvatarUrl:     existing.AvatarUrl,
		MfaRequired:   existing.MfaRequired,
		Profile:       existing.Profile,
		CustomData:    existing.CustomData,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: complete profile %s: %w", userID, err)
	}
	return &row, nil
}

func (s *UserService) isLocked(ctx context.Context, key string) (bool, error) {
	row, err := s.queries.GetLoginLockout(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return row.LockedUntil != nil && row.LockedUntil.After(time.Now().UTC()), nil
}

func (s *UserService) recordFailure(ctx context.Context, key string, maxAttempts, lockMinutes int) error {
	attempts := int32(1)
	if existing, err := s.queries.GetLoginLockout(ctx, key); err == nil {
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

func toUserView(r db.User) UserView {
	return UserView{
		ID:              r.ID,
		Username:        r.Username,
		Email:           r.Email,
		EmailVerified:   r.EmailVerified,
		Phone:           r.Phone,
		PhoneVerified:   r.PhoneVerified,
		Name:            r.Name,
		AvatarURL:       r.AvatarUrl,
		Suspended:       r.Suspended,
		MFARequired:     r.MfaRequired,
		Profile:         r.Profile,
		CustomData:      r.CustomData,
		RegisteredAppID: r.RegisteredAppID,
		LastSignInAt:    r.LastSignInAt,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

func nullableStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
