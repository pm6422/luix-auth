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

const (
	// AppTypeTraditionalWeb is a traditional server-side web application (confidential client).
	AppTypeTraditionalWeb = "traditional_web"
	// AppTypeSPA is a single-page application (public client, requires PKCE S256).
	AppTypeSPA = "spa"
	// AppTypeNative is a native mobile/desktop application (public client, requires PKCE S256).
	AppTypeNative = "native"
	// AppTypeM2M is a machine-to-machine application (client_credentials grant).
	AppTypeM2M = "m2m"

	// AccessRuleUser grants access to a specific user.
	AccessRuleUser = "user"
	// AccessRuleUserRole grants access to users holding a specific user role.
	AccessRuleUserRole = "user_role"
	// AccessRuleOrganization is reserved for organization-based access (Phase 4).
	AccessRuleOrganization = "organization"
	// AccessRuleOrganizationRole is reserved for organization-role-based access (Phase 4).
	AccessRuleOrganizationRole = "organization_role"
)

// ApplicationInput holds parameters for creating or updating an application.
type ApplicationInput struct {
	Name                             string
	Description                      string
	Type                             string
	RedirectURIs                     []string
	PostLogoutRedirectURIs           []string
	CORSAllowedOrigins               []string
	CustomData                       string
	IDTokenTTLSec                    int32
	RefreshTokenTTLSec               int32
	RotateRefreshToken               bool
	AlwaysIssueRefreshToken          bool
	BackchannelLogoutURI             *string
	BackchannelLogoutSessionRequired bool
	BrandingEnabled                  bool
	BrandingConfig                   string
	AccessControlEnabled             bool
}

// ApplicationSecretView represents an application secret for the admin console (value is decrypted only for admins).
type ApplicationSecretView struct {
	ID            string     `json:"id"`
	ApplicationID string     `json:"applicationId"`
	Name          string     `json:"name"`
	Value         string     `json:"value"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// ApplicationService manages client applications, secret rotation, CORS allowlists, and per-app access rules.
type ApplicationService struct {
	queries *db.Queries
	cipher  *crypto.Cipher
}

// NewApplicationService creates a new ApplicationService.
func NewApplicationService(q *db.Queries, cipher *crypto.Cipher) *ApplicationService {
	return &ApplicationService{queries: q, cipher: cipher}
}

// Create creates a new application and generates a default secret for confidential clients (traditional_web / m2m).
func (s *ApplicationService) Create(ctx context.Context, in ApplicationInput) (*db.Application, *ApplicationSecretView, error) {
	name := strings.TrimSpace(in.Name)
	appType := strings.TrimSpace(in.Type)
	if name == "" {
		return nil, nil, fmt.Errorf("%w: application name is required", ErrInvalidInput)
	}
	if !isValidAppType(appType) {
		return nil, nil, fmt.Errorf("%w: invalid application type %q", ErrInvalidInput, appType)
	}

	in = normalizeApplicationInput(in)
	app, err := s.queries.CreateApplication(ctx, db.CreateApplicationParams{
		ID:                               id.NextIDString(),
		Name:                             name,
		Description:                      strings.TrimSpace(in.Description),
		Type:                             appType,
		RedirectUris:                     in.RedirectURIs,
		PostLogoutRedirectUris:           in.PostLogoutRedirectURIs,
		CorsAllowedOrigins:               in.CORSAllowedOrigins,
		CustomData:                       in.CustomData,
		IDTokenTtlSec:                    in.IDTokenTTLSec,
		RefreshTokenTtlSec:               in.RefreshTokenTTLSec,
		RotateRefreshToken:               in.RotateRefreshToken,
		AlwaysIssueRefreshToken:          in.AlwaysIssueRefreshToken,
		BackchannelLogoutUri:             in.BackchannelLogoutURI,
		BackchannelLogoutSessionRequired: in.BackchannelLogoutSessionRequired,
		BrandingEnabled:                  in.BrandingEnabled,
		BrandingConfig:                   in.BrandingConfig,
		AccessControlEnabled:             in.AccessControlEnabled,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("service: create application: %w", err)
	}

	var defaultSecret *ApplicationSecretView
	if appType == AppTypeTraditionalWeb || appType == AppTypeM2M {
		sec, err := s.CreateSecret(ctx, app.ID, "Default secret", nil)
		if err != nil {
			return nil, nil, err
		}
		defaultSecret = sec
	}
	return &app, defaultSecret, nil
}

// GetByID fetches an application by client_id.
func (s *ApplicationService) GetByID(ctx context.Context, appID string) (*db.Application, error) {
	app, err := s.queries.GetApplicationByID(ctx, appID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get application %s: %w", appID, err)
	}
	return &app, nil
}

// List returns all applications.
func (s *ApplicationService) List(ctx context.Context) ([]db.Application, error) {
	return s.queries.ListApplications(ctx)
}

// Update updates application metadata, branding, and access-control settings without changing the app type.
func (s *ApplicationService) Update(ctx context.Context, appID string, in ApplicationInput) (*db.Application, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: application name is required", ErrInvalidInput)
	}
	in = normalizeApplicationInput(in)
	app, err := s.queries.UpdateApplication(ctx, db.UpdateApplicationParams{
		ID:                               appID,
		Name:                             name,
		Description:                      strings.TrimSpace(in.Description),
		RedirectUris:                     in.RedirectURIs,
		PostLogoutRedirectUris:           in.PostLogoutRedirectURIs,
		CorsAllowedOrigins:               in.CORSAllowedOrigins,
		CustomData:                       in.CustomData,
		IDTokenTtlSec:                    in.IDTokenTTLSec,
		RefreshTokenTtlSec:               in.RefreshTokenTTLSec,
		RotateRefreshToken:               in.RotateRefreshToken,
		AlwaysIssueRefreshToken:          in.AlwaysIssueRefreshToken,
		BackchannelLogoutUri:             in.BackchannelLogoutURI,
		BackchannelLogoutSessionRequired: in.BackchannelLogoutSessionRequired,
		BrandingEnabled:                  in.BrandingEnabled,
		BrandingConfig:                   in.BrandingConfig,
		AccessControlEnabled:             in.AccessControlEnabled,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: update application %s: %w", appID, err)
	}
	return &app, nil
}

// Delete deletes an application (cascades secrets and rules; clears registered_app_id on users).
func (s *ApplicationService) Delete(ctx context.Context, appID string) error {
	n, err := s.queries.DeleteApplication(ctx, appID)
	if err != nil {
		return fmt.Errorf("service: delete application %s: %w", appID, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateSecret generates and stores an encrypted high-entropy secret (>= 32 bytes) for the application.
func (s *ApplicationService) CreateSecret(ctx context.Context, appID, name string, expiresAt *time.Time) (*ApplicationSecretView, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Secret"
	}
	raw, err := crypto.RandomToken(32)
	if err != nil {
		return nil, fmt.Errorf("service: generate application secret: %w", err)
	}
	enc, err := s.cipher.Encrypt(raw)
	if err != nil {
		return nil, fmt.Errorf("service: encrypt application secret: %w", err)
	}
	row, err := s.queries.CreateApplicationSecret(ctx, db.CreateApplicationSecretParams{
		ID:            id.NextIDString(),
		ApplicationID: appID,
		Name:          name,
		SecretEnc:     enc,
		SecretHash:    crypto.SHA256Hex(raw),
		ExpiresAt:     expiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("service: save application secret: %w", err)
	}
	return &ApplicationSecretView{
		ID:            row.ID,
		ApplicationID: row.ApplicationID,
		Name:          row.Name,
		Value:         raw,
		ExpiresAt:     row.ExpiresAt,
		CreatedAt:     row.CreatedAt,
	}, nil
}

// ListSecrets returns all secrets for an application, decrypted for admin viewing and rotation.
func (s *ApplicationService) ListSecrets(ctx context.Context, appID string) ([]ApplicationSecretView, error) {
	rows, err := s.queries.ListApplicationSecrets(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("service: list application secrets: %w", err)
	}
	out := make([]ApplicationSecretView, 0, len(rows))
	for _, r := range rows {
		plain, err := s.cipher.Decrypt(r.SecretEnc)
		if err != nil {
			return nil, fmt.Errorf("service: decrypt application secret %s: %w", r.ID, err)
		}
		out = append(out, ApplicationSecretView{
			ID:            r.ID,
			ApplicationID: r.ApplicationID,
			Name:          r.Name,
			Value:         plain,
			ExpiresAt:     r.ExpiresAt,
			CreatedAt:     r.CreatedAt,
		})
	}
	return out, nil
}

// DeleteSecret deletes a specific secret belonging to an application.
func (s *ApplicationService) DeleteSecret(ctx context.Context, appID, secretID string) error {
	n, err := s.queries.DeleteApplicationSecret(ctx, db.DeleteApplicationSecretParams{
		ID:            secretID,
		ApplicationID: appID,
	})
	if err != nil {
		return fmt.Errorf("service: delete application secret: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// VerifySecret validates a client secret using constant-time SHA-256 comparison, skipping expired secrets.
func (s *ApplicationService) VerifySecret(ctx context.Context, appID, rawSecret string) (bool, error) {
	if rawSecret == "" {
		return false, nil
	}
	rows, err := s.queries.ListApplicationSecrets(ctx, appID)
	if err != nil {
		return false, fmt.Errorf("service: load secrets for verification: %w", err)
	}
	now := time.Now().UTC()
	matched := false
	for _, r := range rows {
		if r.ExpiresAt != nil && !r.ExpiresAt.After(now) {
			continue
		}
		if crypto.VerifySHA256Hex(rawSecret, r.SecretHash) {
			matched = true
		}
	}
	return matched, nil
}

// AddAccessRule idempotently adds an allow rule for application-level access control.
func (s *ApplicationService) AddAccessRule(ctx context.Context, appID, ruleType, targetID string, orgID *string) (*db.ApplicationAccessRule, error) {
	if ruleType != AccessRuleUser && ruleType != AccessRuleUserRole && ruleType != AccessRuleOrganization && ruleType != AccessRuleOrganizationRole {
		return nil, fmt.Errorf("%w: invalid ruleType %q", ErrInvalidInput, ruleType)
	}
	if strings.TrimSpace(targetID) == "" {
		return nil, fmt.Errorf("%w: targetId is required", ErrInvalidInput)
	}
	row, err := s.queries.AddApplicationAccessRule(ctx, db.AddApplicationAccessRuleParams{
		ID:             id.NextIDString(),
		ApplicationID:  appID,
		RuleType:       ruleType,
		TargetID:       strings.TrimSpace(targetID),
		OrganizationID: orgID,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: add application access rule: %w", err)
	}
	return &row, nil
}

// ListAccessRules returns all access rules for an application.
func (s *ApplicationService) ListAccessRules(ctx context.Context, appID string) ([]db.ApplicationAccessRule, error) {
	return s.queries.ListApplicationAccessRules(ctx, appID)
}

// DeleteAccessRule deletes an access rule from an application.
func (s *ApplicationService) DeleteAccessRule(ctx context.Context, appID, ruleID string) error {
	n, err := s.queries.DeleteApplicationAccessRule(ctx, db.DeleteApplicationAccessRuleParams{
		ID:            ruleID,
		ApplicationID: appID,
	})
	if err != nil {
		return fmt.Errorf("service: delete application access rule: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// EvaluateAccess checks whether a user is allowed to access the target application.
// Security rule: when access control is enabled with no rules, it must fail closed (deny by default).
func (s *ApplicationService) EvaluateAccess(ctx context.Context, app *db.Application, userID string) (bool, error) {
	if !app.AccessControlEnabled {
		return true, nil
	}
	rules, err := s.queries.ListApplicationAccessRules(ctx, app.ID)
	if err != nil {
		return false, fmt.Errorf("service: load access rules for app %s: %w", app.ID, err)
	}
	roleIDs, err := s.queries.ListRoleIDsByUserID(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("service: load user role ids: %w", err)
	}
	return MatchAccessRules(true, rules, userID, roleIDs), nil
}

// MatchAccessRules evaluates access rules purely in memory for easy unit testing of edge cases.
func MatchAccessRules(enabled bool, rules []db.ApplicationAccessRule, userID string, userRoleIDs []string) bool {
	if !enabled {
		return true
	}
	if len(rules) == 0 {
		return false
	}
	roleSet := make(map[string]struct{}, len(userRoleIDs))
	for _, rid := range userRoleIDs {
		roleSet[rid] = struct{}{}
	}
	for _, rule := range rules {
		switch rule.RuleType {
		case AccessRuleUser:
			if rule.TargetID == userID {
				return true
			}
		case AccessRuleUserRole:
			if _, ok := roleSet[rule.TargetID]; ok {
				return true
			}
		}
	}
	return false
}

// IsCORSOriginAllowed checks whether an origin is listed in any application's CORS allowlist.
func (s *ApplicationService) IsCORSOriginAllowed(ctx context.Context, origin string) bool {
	origin = strings.TrimRight(strings.TrimSpace(origin), "/")
	if origin == "" {
		return false
	}
	origins, err := s.queries.ListAllCORSAllowedOrigins(ctx)
	if err != nil {
		return false
	}
	for _, allowed := range origins {
		if strings.EqualFold(strings.TrimRight(strings.TrimSpace(allowed), "/"), origin) {
			return true
		}
	}
	return false
}

func isValidAppType(t string) bool {
	switch t {
	case AppTypeTraditionalWeb, AppTypeSPA, AppTypeNative, AppTypeM2M:
		return true
	default:
		return false
	}
}

// normalizeApplicationInput ensures TEXT[] fields passed to pgx are non-nil slices to satisfy NOT NULL constraints.
func normalizeApplicationInput(in ApplicationInput) ApplicationInput {
	if in.RedirectURIs == nil {
		in.RedirectURIs = []string{}
	}
	if in.PostLogoutRedirectURIs == nil {
		in.PostLogoutRedirectURIs = []string{}
	}
	if in.CORSAllowedOrigins == nil {
		in.CORSAllowedOrigins = []string{}
	}
	if strings.TrimSpace(in.CustomData) == "" {
		in.CustomData = "{}"
	}
	if strings.TrimSpace(in.BrandingConfig) == "" {
		in.BrandingConfig = "{}"
	}
	if in.IDTokenTTLSec <= 0 {
		in.IDTokenTTLSec = 3600
	}
	if in.RefreshTokenTTLSec <= 0 {
		in.RefreshTokenTTLSec = 1209600
	}
	return in
}
