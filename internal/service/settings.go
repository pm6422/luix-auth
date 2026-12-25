package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/security"
)

const (
	// SettingKeyOIDCConfig stores global OIDC settings (such as SSO session TTL).
	SettingKeyOIDCConfig = "oidc_config"
	// SettingKeySignInExperience stores global sign-in experience and branding settings.
	SettingKeySignInExperience = "sign_in_experience"
	// SettingKeyCustomJWTConfig stores custom JWT settings such as extra ID token claim toggles.
	SettingKeyCustomJWTConfig = "custom_jwt_config"
	// SettingKeySecurityPolicy stores password policy and brute-force lockout parameters.
	SettingKeySecurityPolicy = "security_policy"
)

// OIDCConfig defines global OIDC session policy.
type OIDCConfig struct {
	// SessionTTLDays is the maximum global SSO session lifetime in days (aligned with Logto's 14-day default).
	SessionTTLDays int `json:"sessionTtlDays"`
}

// DefaultOIDCConfig returns the default global OIDC configuration.
func DefaultOIDCConfig() OIDCConfig {
	return OIDCConfig{SessionTTLDays: 14}
}

// SignInExperience defines global branding appearance and sign-in/sign-up options.
type SignInExperience struct {
	BrandColorLight      string `json:"brandColorLight"`
	BrandColorDark       string `json:"brandColorDark"`
	LogoURL              string `json:"logoUrl"`
	DarkLogoURL          string `json:"darkLogoUrl"`
	FaviconURL           string `json:"faviconUrl"`
	DarkFaviconURL       string `json:"darkFaviconUrl"`
	DarkModeEnabled      bool   `json:"darkModeEnabled"`
	SiteName             string `json:"siteName"`
	AllowPublicSignUp    bool   `json:"allowPublicSignUp"`
	AutoLinkByVerified   bool   `json:"autoLinkByVerifiedEmail"`
	RequireMissingSignUp bool   `json:"requireMissingSignUpIdentifier"`
	PasswordSignIn       bool   `json:"passwordSignIn"`
	UsernameSignUp       bool   `json:"usernameSignUp"`
	TermsOfUseURL        string `json:"termsOfUseUrl"`
	PrivacyPolicyURL     string `json:"privacyPolicyUrl"`
	SupportEmail         string `json:"supportEmail"`
	SupportWebsiteURL    string `json:"supportWebsiteUrl"`
	DefaultLocale        string `json:"defaultLocale"`
	AutoDetectLocale     bool   `json:"autoDetectLocale"`
}

// DefaultSignInExperience returns the default Phase 1 sign-in experience configuration.
// Security rule: Phase 1 does not yet support email verification codes, so public sign-up defaults to social login and username sign-up only.
func DefaultSignInExperience() SignInExperience {
	return SignInExperience{
		BrandColorLight:    "#18181b",
		BrandColorDark:     "#f4f4f5",
		DarkModeEnabled:    true,
		SiteName:           "Luix Passport",
		AllowPublicSignUp:  true,
		AutoLinkByVerified: true,
		PasswordSignIn:     true,
		UsernameSignUp:     false,
		DefaultLocale:      "zh-CN",
		AutoDetectLocale:   true,
	}
}

// IDTokenClaimsConfig controls which extended claims beyond standard claims may be included in ID tokens.
type IDTokenClaimsConfig struct {
	Roles             bool `json:"roles"`
	CustomData        bool `json:"customData"`
	Identities        bool `json:"identities"`
	Organizations     bool `json:"organizations"`
	OrganizationData  bool `json:"organizationData"`
	OrganizationRoles bool `json:"organizationRoles"`
}

// CustomJWTConfig defines custom JWT claim toggle settings.
type CustomJWTConfig struct {
	IDToken IDTokenClaimsConfig `json:"idToken"`
}

// DefaultCustomJWTConfig returns the default custom JWT configuration (enables the roles claim by default for clients such as Dozzle).
func DefaultCustomJWTConfig() CustomJWTConfig {
	return CustomJWTConfig{
		IDToken: IDTokenClaimsConfig{
			Roles: true,
		},
	}
}

// SecurityPolicy defines the global password policy and login brute-force lockout parameters.
type SecurityPolicy struct {
	Password               security.PasswordPolicy `json:"password"`
	MaxFailedAttempts      int                     `json:"maxFailedAttempts"`
	MaxIdentifierFailures  int                     `json:"maxIdentifierFailures"`
	LockoutDurationMinutes int                     `json:"lockoutDurationMinutes"`
}

// DefaultSecurityPolicy returns the default security policy.
func DefaultSecurityPolicy() SecurityPolicy {
	return SecurityPolicy{
		Password:               security.DefaultPasswordPolicy(),
		MaxFailedAttempts:      5,
		MaxIdentifierFailures:  20,
		LockoutDurationMinutes: 15,
	}
}

// SettingsService provides type-safe reads and writes for system_settings JSONB entries.
type SettingsService struct {
	queries *db.Queries
}

// NewSettingsService creates a new SettingsService.
func NewSettingsService(q *db.Queries) *SettingsService {
	return &SettingsService{queries: q}
}

// GetOIDCConfig returns the global OIDC configuration, falling back to defaults when unset.
func (s *SettingsService) GetOIDCConfig(ctx context.Context) (OIDCConfig, error) {
	return getSettingJSON(ctx, s.queries, SettingKeyOIDCConfig, DefaultOIDCConfig())
}

// SaveOIDCConfig persists the global OIDC configuration.
func (s *SettingsService) SaveOIDCConfig(ctx context.Context, cfg OIDCConfig) error {
	if cfg.SessionTTLDays < 1 || cfg.SessionTTLDays > 365 {
		return fmt.Errorf("%w: sessionTtlDays must be between 1 and 365", ErrInvalidInput)
	}
	return upsertSettingJSON(ctx, s.queries, SettingKeyOIDCConfig, cfg)
}

// GetSignInExperience returns the global sign-in experience configuration.
func (s *SettingsService) GetSignInExperience(ctx context.Context) (SignInExperience, error) {
	return getSettingJSON(ctx, s.queries, SettingKeySignInExperience, DefaultSignInExperience())
}

// SaveSignInExperience persists the global sign-in experience configuration.
func (s *SettingsService) SaveSignInExperience(ctx context.Context, cfg SignInExperience) error {
	return upsertSettingJSON(ctx, s.queries, SettingKeySignInExperience, cfg)
}

// GetCustomJWTConfig returns the custom JWT configuration.
func (s *SettingsService) GetCustomJWTConfig(ctx context.Context) (CustomJWTConfig, error) {
	return getSettingJSON(ctx, s.queries, SettingKeyCustomJWTConfig, DefaultCustomJWTConfig())
}

// SaveCustomJWTConfig persists the custom JWT configuration.
func (s *SettingsService) SaveCustomJWTConfig(ctx context.Context, cfg CustomJWTConfig) error {
	return upsertSettingJSON(ctx, s.queries, SettingKeyCustomJWTConfig, cfg)
}

// GetSecurityPolicy returns the global security policy.
func (s *SettingsService) GetSecurityPolicy(ctx context.Context) (SecurityPolicy, error) {
	return getSettingJSON(ctx, s.queries, SettingKeySecurityPolicy, DefaultSecurityPolicy())
}

// SaveSecurityPolicy persists the global security policy.
func (s *SettingsService) SaveSecurityPolicy(ctx context.Context, cfg SecurityPolicy) error {
	if cfg.MaxFailedAttempts < 1 {
		cfg.MaxFailedAttempts = 5
	}
	if cfg.MaxIdentifierFailures < cfg.MaxFailedAttempts {
		cfg.MaxIdentifierFailures = cfg.MaxFailedAttempts * 4
	}
	if cfg.LockoutDurationMinutes < 1 {
		cfg.LockoutDurationMinutes = 15
	}
	return upsertSettingJSON(ctx, s.queries, SettingKeySecurityPolicy, cfg)
}

func getSettingJSON[T any](ctx context.Context, q *db.Queries, key string, fallback T) (T, error) {
	row, err := q.GetSetting(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fallback, nil
		}
		return fallback, fmt.Errorf("service: load setting %s: %w", key, err)
	}
	var out T
	if err := json.Unmarshal([]byte(row.Value), &out); err != nil {
		return fallback, fmt.Errorf("service: decode setting %s: %w", key, err)
	}
	return out, nil
}

func upsertSettingJSON[T any](ctx context.Context, q *db.Queries, key string, value T) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("service: encode setting %s: %w", key, err)
	}
	_, err = q.UpsertSetting(ctx, db.UpsertSettingParams{
		Key:   key,
		Value: string(raw),
	})
	if err != nil {
		return fmt.Errorf("service: save setting %s: %w", key, err)
	}
	return nil
}
