package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/pm6422/luix-passport/internal/crypto"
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
	// SettingKeyMFAPolicy stores multi-factor authentication and trusted device settings.
	SettingKeyMFAPolicy = "mfa_policy"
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
	BrandColorLight           string   `json:"brandColorLight"`
	BrandColorDark            string   `json:"brandColorDark"`
	LogoURL                   string   `json:"logoUrl"`
	DarkLogoURL               string   `json:"darkLogoUrl"`
	FaviconURL                string   `json:"faviconUrl"`
	DarkFaviconURL            string   `json:"darkFaviconUrl"`
	DarkModeEnabled           bool     `json:"darkModeEnabled"`
	SiteName                  string   `json:"siteName"`
	AllowPublicSignUp         bool     `json:"allowPublicSignUp"`
	AutoLinkByVerified        bool     `json:"autoLinkByVerifiedEmail"`
	RequireMissingSignUp      bool     `json:"requireMissingSignUpIdentifier"`
	PasswordSignIn            bool     `json:"passwordSignIn"`
	EmailCodeSignIn           bool     `json:"emailCodeSignIn"`
	EmailSignUp               bool     `json:"emailSignUp"`
	ForgotPasswordEnabled     bool     `json:"forgotPasswordEnabled"`
	UsernameSignUp            bool     `json:"usernameSignUp"`
	CollectProfileEnabled     bool     `json:"collectProfileEnabled"`
	CollectProfileFields      []string `json:"collectProfileFields"`
	UsernameMinLength         int      `json:"usernameMinLength"`
	UsernameMaxLength         int      `json:"usernameMaxLength"`
	UnknownSessionRedirectURL string   `json:"unknownSessionRedirectUrl"`
	TermsOfUseURL             string   `json:"termsOfUseUrl"`
	PrivacyPolicyURL          string   `json:"privacyPolicyUrl"`
	SupportEmail              string   `json:"supportEmail"`
	SupportWebsiteURL         string   `json:"supportWebsiteUrl"`
	DefaultLocale             string   `json:"defaultLocale"`
	AutoDetectLocale          bool     `json:"autoDetectLocale"`
}

// DefaultSignInExperience returns the default sign-in experience configuration.
func DefaultSignInExperience() SignInExperience {
	return SignInExperience{
		BrandColorLight:       "#18181b",
		BrandColorDark:        "#f4f4f5",
		DarkModeEnabled:       true,
		SiteName:              "Luix Passport",
		AllowPublicSignUp:     true,
		AutoLinkByVerified:    true,
		PasswordSignIn:        true,
		EmailCodeSignIn:       true,
		EmailSignUp:           true,
		ForgotPasswordEnabled: true,
		UsernameSignUp:        false,
		CollectProfileEnabled: false,
		CollectProfileFields:  []string{"name"},
		UsernameMinLength:     3,
		UsernameMaxLength:     32,
		DefaultLocale:         "zh-CN",
		AutoDetectLocale:      true,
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

// SecurityPolicy defines the global password policy, brute-force lockout, verification code, blocklist, and CAPTCHA parameters.
type SecurityPolicy struct {
	Password                    security.PasswordPolicy  `json:"password"`
	Blocklist                   security.BlocklistPolicy `json:"blocklist"`
	Captcha                     security.CaptchaPolicy   `json:"captcha"`
	MaxFailedAttempts           int                      `json:"maxFailedAttempts"`
	MaxIdentifierFailures       int                      `json:"maxIdentifierFailures"`
	LockoutDurationMinutes      int                      `json:"lockoutDurationMinutes"`
	VerificationCodeTTLMinutes  int                      `json:"verificationCodeTtlMinutes"`
	VerificationCodeMaxAttempts int                      `json:"verificationCodeMaxAttempts"`
}

// DefaultSecurityPolicy returns the default security policy.
func DefaultSecurityPolicy() SecurityPolicy {
	return SecurityPolicy{
		Password:                    security.DefaultPasswordPolicy(),
		MaxFailedAttempts:           5,
		MaxIdentifierFailures:       20,
		LockoutDurationMinutes:      15,
		VerificationCodeTTLMinutes:  10,
		VerificationCodeMaxAttempts: 5,
	}
}

// SettingsService provides type-safe reads and writes for system_settings JSONB entries.
type SettingsService struct {
	queries *db.Queries
	cipher  *crypto.Cipher
}

// NewSettingsService creates a new SettingsService.
func NewSettingsService(q *db.Queries) *SettingsService {
	return &SettingsService{queries: q}
}

// WithCipher attaches the AES-256-GCM cipher used to encrypt secret fields in system settings (e.g. CAPTCHA secret key).
func (s *SettingsService) WithCipher(c *crypto.Cipher) *SettingsService {
	s.cipher = c
	return s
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

// SaveSignInExperience persists the global sign-in experience configuration with normalized bounds.
func (s *SettingsService) SaveSignInExperience(ctx context.Context, cfg SignInExperience) error {
	if cfg.UsernameMinLength <= 0 {
		cfg.UsernameMinLength = 3
	}
	if cfg.UsernameMinLength > 64 {
		cfg.UsernameMinLength = 64
	}
	if cfg.UsernameMaxLength <= 0 {
		cfg.UsernameMaxLength = 32
	}
	if cfg.UsernameMaxLength < cfg.UsernameMinLength {
		cfg.UsernameMaxLength = cfg.UsernameMinLength
	}
	if cfg.UsernameMaxLength > 64 {
		cfg.UsernameMaxLength = 64
	}
	filtered := make([]string, 0, len(cfg.CollectProfileFields))
	seen := make(map[string]bool)
	for _, f := range cfg.CollectProfileFields {
		k := strings.ToLower(strings.TrimSpace(f))
		if (k == "name" || k == "username") && !seen[k] {
			seen[k] = true
			filtered = append(filtered, k)
		}
	}
	cfg.CollectProfileFields = filtered
	cfg.UnknownSessionRedirectURL = strings.TrimSpace(cfg.UnknownSessionRedirectURL)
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

// GetSecurityPolicy returns the global security policy with decrypted secrets (for internal enforcement only).
func (s *SettingsService) GetSecurityPolicy(ctx context.Context) (SecurityPolicy, error) {
	cfg, err := getSettingJSON(ctx, s.queries, SettingKeySecurityPolicy, DefaultSecurityPolicy())
	if err != nil {
		return cfg, err
	}
	if cfg.Captcha.SecretKeyEnc != "" && s.cipher != nil {
		if plain, dErr := s.cipher.Decrypt(cfg.Captcha.SecretKeyEnc); dErr == nil {
			cfg.Captcha.SecretKey = plain
		}
	}
	cfg.Captcha.SecretKeyEnc = ""
	return cfg, nil
}

// GetSecurityPolicyView returns the security policy with sensitive secret fields masked for the admin console.
func (s *SettingsService) GetSecurityPolicyView(ctx context.Context) (SecurityPolicy, error) {
	cfg, err := s.GetSecurityPolicy(ctx)
	if err != nil {
		return cfg, err
	}
	if cfg.Captcha.SecretKey != "" {
		cfg.Captcha.SecretKey = MaskedSecretValue
	}
	cfg.Captcha.SecretKeyEnc = ""
	return cfg, nil
}

// SaveSecurityPolicy persists the global security policy, encrypting CAPTCHA secrets and preserving masked values.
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
	if cfg.VerificationCodeTTLMinutes < 1 {
		cfg.VerificationCodeTTLMinutes = 10
	} else if cfg.VerificationCodeTTLMinutes > 60 {
		cfg.VerificationCodeTTLMinutes = 60
	}
	if cfg.VerificationCodeMaxAttempts < 1 {
		cfg.VerificationCodeMaxAttempts = 5
	} else if cfg.VerificationCodeMaxAttempts > 20 {
		cfg.VerificationCodeMaxAttempts = 20
	}

	cfg.Blocklist.BlockedEmails = normalizeStringList(cfg.Blocklist.BlockedEmails)
	cfg.Blocklist.BlockedDomains = normalizeStringList(cfg.Blocklist.BlockedDomains)

	provider := strings.ToLower(strings.TrimSpace(cfg.Captcha.Provider))
	if provider != "turnstile" && provider != "cap" {
		provider = ""
	}
	cfg.Captcha.Provider = provider
	cfg.Captcha.SiteKey = strings.TrimSpace(cfg.Captcha.SiteKey)
	cfg.Captcha.Endpoint = strings.TrimRight(strings.TrimSpace(cfg.Captcha.Endpoint), "/")

	secret := strings.TrimSpace(cfg.Captcha.SecretKey)
	if secret == "" || secret == MaskedSecretValue {
		if existing, err := s.GetSecurityPolicy(ctx); err == nil && existing.Captcha.Provider == provider {
			secret = existing.Captcha.SecretKey
		} else {
			secret = ""
		}
	}
	cfg.Captcha.SecretKeyEnc = ""
	if secret != "" && s.cipher != nil {
		enc, err := s.cipher.Encrypt(secret)
		if err != nil {
			return fmt.Errorf("service: encrypt captcha secret: %w", err)
		}
		cfg.Captcha.SecretKeyEnc = enc
		cfg.Captcha.SecretKey = ""
	} else {
		cfg.Captcha.SecretKey = secret
	}

	return upsertSettingJSON(ctx, s.queries, SettingKeySecurityPolicy, cfg)
}

// MFAPolicy defines global multi-factor authentication rules and trusted device lifetime.
type MFAPolicy struct {
	Policy               string `json:"policy"` // "optional" | "user_controlled" | "mandatory"
	TotpEnabled          bool   `json:"totpEnabled"`
	WebAuthnEnabled      bool   `json:"webAuthnEnabled"`
	EmailEnabled         bool   `json:"emailEnabled"`
	BackupCodesEnabled   bool   `json:"backupCodesEnabled"`
	TrustedDeviceEnabled bool   `json:"trustedDeviceEnabled"`
	TrustedDeviceTTLDays int    `json:"trustedDeviceTtlDays"`
}

// DefaultMFAPolicy returns the default MFA configuration.
func DefaultMFAPolicy() MFAPolicy {
	return MFAPolicy{
		Policy:               "user_controlled",
		TotpEnabled:          true,
		WebAuthnEnabled:      true,
		EmailEnabled:         false,
		BackupCodesEnabled:   true,
		TrustedDeviceEnabled: true,
		TrustedDeviceTTLDays: 30,
	}
}

// GetMFAPolicy returns the global MFA policy.
func (s *SettingsService) GetMFAPolicy(ctx context.Context) (MFAPolicy, error) {
	return getSettingJSON(ctx, s.queries, SettingKeyMFAPolicy, DefaultMFAPolicy())
}

// SaveMFAPolicy validates and persists the global MFA policy.
func (s *SettingsService) SaveMFAPolicy(ctx context.Context, cfg MFAPolicy) error {
	p := strings.ToLower(strings.TrimSpace(cfg.Policy))
	switch p {
	case "optional", "user_controlled", "mandatory":
	default:
		p = "user_controlled"
	}
	cfg.Policy = p
	if cfg.TrustedDeviceTTLDays < 1 {
		cfg.TrustedDeviceTTLDays = 30
	} else if cfg.TrustedDeviceTTLDays > 180 {
		cfg.TrustedDeviceTTLDays = 180
	}
	return upsertSettingJSON(ctx, s.queries, SettingKeyMFAPolicy, cfg)
}

func normalizeStringList(items []string) []string {
	out := make([]string, 0, len(items))
	seen := make(map[string]bool)
	for _, item := range items {
		clean := strings.ToLower(strings.TrimSpace(item))
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	return out
}

func getSettingJSON[T any](ctx context.Context, q *db.Queries, key string, fallback T) (T, error) {
	row, err := q.GetSetting(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fallback, nil
		}
		return fallback, fmt.Errorf("service: load setting %s: %w", key, err)
	}
	// Seed output with fallback so existing rows missing newly introduced keys retain sane defaults.
	out := fallback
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
