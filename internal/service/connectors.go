package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/connector"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/mailer"
)

const (
	// ConnectorCategorySocial is the social sign-in connector category.
	ConnectorCategorySocial = "social"
	// ConnectorCategoryEmail is the email delivery connector category (SMTP).
	ConnectorCategoryEmail = "email"
	// MaskedSecretValue is the placeholder returned to the admin console for masked secret fields.
	MaskedSecretValue = "••••••••"
)

// ConnectorInput holds parameters for creating or updating a connector.
type ConnectorInput struct {
	Slug         string          `json:"slug"`
	ConnectorKey string          `json:"connectorKey"`
	Category     string          `json:"category"`
	Name         string          `json:"name"`
	Config       json.RawMessage `json:"config"`
	Enabled      bool            `json:"enabled"`
	SortOrder    int32           `json:"sortOrder"`
	Metadata     string          `json:"metadata"`
}

// ConnectorView represents a connector for the admin console with sensitive fields masked.
type ConnectorView struct {
	ID           string         `json:"id"`
	Slug         string         `json:"slug"`
	ConnectorKey string         `json:"connectorKey"`
	Category     string         `json:"category"`
	Name         string         `json:"name"`
	LogoURL      string         `json:"logoUrl,omitempty"`
	DarkLogoURL  string         `json:"darkLogoUrl,omitempty"`
	Config       map[string]any `json:"config"`
	Enabled      bool           `json:"enabled"`
	SortOrder    int32          `json:"sortOrder"`
	Metadata     string         `json:"metadata"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
}

// SocialConnectorPublic is the public social connector metadata exposed to the :3011 sign-in page (no credentials).
type SocialConnectorPublic struct {
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	ConnectorKey string `json:"connectorKey"`
	LogoURL      string `json:"logoUrl,omitempty"`
	DarkLogoURL  string `json:"darkLogoUrl,omitempty"`
}

// ConnectorService manages AES-GCM encrypted connector storage, SMTP test delivery, and social login linking policy.
type ConnectorService struct {
	pool     *pgxpool.Pool
	queries  *db.Queries
	cipher   *crypto.Cipher
	settings *SettingsService
}

// NewConnectorService creates a new ConnectorService.
func NewConnectorService(pool *pgxpool.Pool, cipher *crypto.Cipher, settings *SettingsService) *ConnectorService {
	return &ConnectorService{
		pool:     pool,
		queries:  db.New(pool),
		cipher:   cipher,
		settings: settings,
	}
}

// Create creates a connector and encrypts its config JSON with AES-256-GCM before storing it in config_enc.
func (s *ConnectorService) Create(ctx context.Context, in ConnectorInput) (*ConnectorView, error) {
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	key := strings.ToLower(strings.TrimSpace(in.ConnectorKey))
	cat := strings.ToLower(strings.TrimSpace(in.Category))
	name := strings.TrimSpace(in.Name)
	if slug == "" || key == "" || name == "" {
		return nil, fmt.Errorf("%w: slug, connectorKey, and name are required", ErrInvalidInput)
	}
	if cat != ConnectorCategorySocial && cat != ConnectorCategoryEmail {
		return nil, fmt.Errorf("%w: invalid connector category %q", ErrInvalidInput, cat)
	}
	cfgJSON := normalizeJSONBytes(in.Config)
	encCfg, err := s.cipher.Encrypt(string(cfgJSON))
	if err != nil {
		return nil, fmt.Errorf("service: encrypt connector config: %w", err)
	}
	meta := strings.TrimSpace(in.Metadata)
	if meta == "" {
		meta = "{}"
	}
	row, err := s.queries.CreateConnector(ctx, db.CreateConnectorParams{
		ID:           id.NextIDString(),
		Slug:         slug,
		ConnectorKey: key,
		Category:     cat,
		Name:         name,
		ConfigEnc:    encCfg,
		Enabled:      in.Enabled,
		SortOrder:    in.SortOrder,
		Metadata:     meta,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: create connector: %w", err)
	}
	return s.toMaskedView(row), nil
}

// GetByID fetches the raw connector record by ID.
func (s *ConnectorService) GetByID(ctx context.Context, connectorID string) (*db.Connector, error) {
	row, err := s.queries.GetConnectorByID(ctx, connectorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get connector %s: %w", connectorID, err)
	}
	return &row, nil
}

// GetViewByID fetches the masked connector view by ID.
func (s *ConnectorService) GetViewByID(ctx context.Context, connectorID string) (*ConnectorView, error) {
	row, err := s.GetByID(ctx, connectorID)
	if err != nil {
		return nil, err
	}
	return s.toMaskedView(*row), nil
}

// GetBySlug fetches the raw connector record by its callback route slug.
func (s *ConnectorService) GetBySlug(ctx context.Context, slug string) (*db.Connector, error) {
	row, err := s.queries.GetConnectorBySlug(ctx, strings.ToLower(strings.TrimSpace(slug)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get connector by slug %s: %w", slug, err)
	}
	return &row, nil
}

// List returns masked connector views for the given category (or all when empty).
func (s *ConnectorService) List(ctx context.Context, category string) ([]ConnectorView, error) {
	rows, err := s.queries.ListConnectors(ctx, strings.ToLower(strings.TrimSpace(category)))
	if err != nil {
		return nil, fmt.Errorf("service: list connectors: %w", err)
	}
	out := make([]ConnectorView, 0, len(rows))
	for _, r := range rows {
		out = append(out, *s.toMaskedView(r))
	}
	return out, nil
}

// ListEnabledSocial returns public metadata (slug, name, connectorKey, optional icon URLs) for enabled social connectors.
func (s *ConnectorService) ListEnabledSocial(ctx context.Context) ([]SocialConnectorPublic, error) {
	rows, err := s.queries.ListEnabledSocialConnectors(ctx)
	if err != nil {
		return nil, fmt.Errorf("service: list enabled social connectors: %w", err)
	}
	out := make([]SocialConnectorPublic, 0, len(rows))
	for _, r := range rows {
		logoURL, darkLogoURL := parseConnectorMetadata(r.Metadata)
		out = append(out, SocialConnectorPublic{
			Slug:         r.Slug,
			Name:         r.Name,
			ConnectorKey: r.ConnectorKey,
			LogoURL:      logoURL,
			DarkLogoURL:  darkLogoURL,
		})
	}
	return out, nil
}

// Update updates a connector's name, config, enabled state, and sort order, preserving existing secrets when incoming values are empty or masked.
func (s *ConnectorService) Update(ctx context.Context, connectorID string, in ConnectorInput) (*ConnectorView, error) {
	existing, err := s.GetByID(ctx, connectorID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = existing.Name
	}

	mergedCfgEnc := existing.ConfigEnc
	if len(strings.TrimSpace(string(in.Config))) > 0 {
		mergedJSON, err := s.mergeSecretFields(existing.ConfigEnc, in.Config)
		if err != nil {
			return nil, err
		}
		enc, err := s.cipher.Encrypt(mergedJSON)
		if err != nil {
			return nil, fmt.Errorf("service: re-encrypt connector config: %w", err)
		}
		mergedCfgEnc = enc
	}

	meta := strings.TrimSpace(in.Metadata)
	if meta == "" {
		meta = existing.Metadata
	}
	row, err := s.queries.UpdateConnector(ctx, db.UpdateConnectorParams{
		ID:        connectorID,
		Name:      name,
		ConfigEnc: mergedCfgEnc,
		Enabled:   in.Enabled,
		SortOrder: in.SortOrder,
		Metadata:  meta,
	})
	if err != nil {
		return nil, fmt.Errorf("service: update connector %s: %w", connectorID, err)
	}
	return s.toMaskedView(row), nil
}

// Delete deletes the specified connector.
func (s *ConnectorService) Delete(ctx context.Context, connectorID string) error {
	n, err := s.queries.DeleteConnector(ctx, connectorID)
	if err != nil {
		return fmt.Errorf("service: delete connector %s: %w", connectorID, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetSocialConfig decrypts and unmarshals a social connector's configuration.
func (s *ConnectorService) GetSocialConfig(conn *db.Connector) (connector.SocialConfig, error) {
	plain, err := s.cipher.Decrypt(conn.ConfigEnc)
	if err != nil {
		return connector.SocialConfig{}, fmt.Errorf("service: decrypt social connector config: %w", err)
	}
	var cfg connector.SocialConfig
	if err := json.Unmarshal([]byte(plain), &cfg); err != nil {
		return connector.SocialConfig{}, fmt.Errorf("service: decode social connector config: %w", err)
	}
	return cfg, nil
}

// GetSMTPConfig decrypts and unmarshals an email connector's SMTP configuration.
func (s *ConnectorService) GetSMTPConfig(conn *db.Connector) (mailer.SMTPConfig, error) {
	plain, err := s.cipher.Decrypt(conn.ConfigEnc)
	if err != nil {
		return mailer.SMTPConfig{}, fmt.Errorf("service: decrypt SMTP connector config: %w", err)
	}
	var cfg mailer.SMTPConfig
	if err := json.Unmarshal([]byte(plain), &cfg); err != nil {
		return mailer.SMTPConfig{}, fmt.Errorf("service: decode SMTP connector config: %w", err)
	}
	return cfg, nil
}

// SendTestEmail decrypts an email connector's SMTP configuration and sends a test email.
func (s *ConnectorService) SendTestEmail(ctx context.Context, connectorID, toEmail string) error {
	conn, err := s.GetByID(ctx, connectorID)
	if err != nil {
		return err
	}
	if conn.Category != ConnectorCategoryEmail {
		return fmt.Errorf("%w: connector %s is not an email connector", ErrInvalidInput, connectorID)
	}
	cfg, err := s.GetSMTPConfig(conn)
	if err != nil {
		return err
	}
	return mailer.SendTest(ctx, cfg, toEmail)
}

// ResolveSocialLogin resolves the local user account after a social login callback:
//  1. Look up an existing binding by (connector_id, provider_user_id);
//  2. If none exists and an email is provided, check for a local user with the same email:
//     - Auto-link only when AutoLinkByVerified is enabled and both external and local email_verified are true;
//     - Otherwise reject with ErrConflict to prevent account takeover;
//  3. If no user matches, check AllowPublicSignUp (returning ErrSignUpDisabled when false);
//  4. Atomically create the local user and user_identities binding in a single transaction.
func (s *ConnectorService) ResolveSocialLogin(ctx context.Context, conn *db.Connector, ext *connector.ExternalUser, appID string) (*db.User, bool, error) {
	if conn == nil || ext == nil || strings.TrimSpace(ext.ProviderUserID) == "" {
		return nil, false, fmt.Errorf("%w: invalid external user identity", ErrInvalidInput)
	}

	// 1. Existing social identity binding.
	ident, err := s.queries.GetUserIdentityByProvider(ctx, db.GetUserIdentityByProviderParams{
		ConnectorID:    conn.ID,
		ProviderUserID: ext.ProviderUserID,
	})
	if err == nil {
		user, uErr := s.queries.GetUserByID(ctx, ident.UserID)
		if uErr != nil {
			return nil, false, uErr
		}
		if user.Suspended {
			return nil, false, ErrAccountDisabled
		}
		_ = s.queries.UpdateUserLastSignIn(ctx, user.ID)
		return &user, false, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, fmt.Errorf("service: lookup social identity: %w", err)
	}

	sie, err := s.settings.GetSignInExperience(ctx)
	if err != nil {
		return nil, false, err
	}

	detailsJSON := "{}"
	if len(ext.Raw) > 0 {
		if rawBytes, mErr := json.Marshal(ext.Raw); mErr == nil {
			detailsJSON = string(rawBytes)
		}
	}

	// 2. Account-takeover guard and dual-verified auto-linking for matching local email.
	extEmail := strings.TrimSpace(ext.Email)
	if extEmail != "" {
		localUser, lErr := s.queries.GetUserByEmail(ctx, extEmail)
		if lErr == nil {
			if !sie.AutoLinkByVerified || !ext.EmailVerified || !localUser.EmailVerified {
				return nil, false, fmt.Errorf("%w: an account with this email already exists and cannot be automatically linked", ErrConflict)
			}
			if localUser.Suspended {
				return nil, false, ErrAccountDisabled
			}
			if _, err := s.queries.CreateUserIdentity(ctx, db.CreateUserIdentityParams{
				ID:             id.NextIDString(),
				UserID:         localUser.ID,
				ConnectorID:    conn.ID,
				ProviderUserID: ext.ProviderUserID,
				Details:        detailsJSON,
			}); err != nil {
				return nil, false, fmt.Errorf("service: link verified social identity: %w", err)
			}
			_ = s.queries.UpdateUserLastSignIn(ctx, localUser.ID)
			return &localUser, false, nil
		} else if !errors.Is(lErr, pgx.ErrNoRows) {
			return nil, false, fmt.Errorf("service: lookup user by email for social link: %w", lErr)
		}
	}

	// 3. Public sign-up check for new users.
	if !sie.AllowPublicSignUp {
		return nil, false, ErrSignUpDisabled
	}

	// 4. Create user and social identity binding in a single transaction.
	var created db.User
	var regApp *string
	if strings.TrimSpace(appID) != "" {
		regApp = &appID
	}
	err = db.WithTx(ctx, s.pool, func(q *db.Queries, _ pgx.Tx) error {
		u, err := q.CreateUser(ctx, db.CreateUserParams{
			ID:              id.NextIDString(),
			Email:           nullableStr(extEmail),
			EmailVerified:   ext.EmailVerified && extEmail != "",
			Name:            strings.TrimSpace(ext.Name),
			AvatarUrl:       strings.TrimSpace(ext.AvatarURL),
			Suspended:       false,
			MfaRequired:     false,
			Profile:         "{}",
			CustomData:      "{}",
			RegisteredAppID: regApp,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return ErrConflict
			}
			return fmt.Errorf("service: create user from social login: %w", err)
		}
		if _, err := q.CreateUserIdentity(ctx, db.CreateUserIdentityParams{
			ID:             id.NextIDString(),
			UserID:         u.ID,
			ConnectorID:    conn.ID,
			ProviderUserID: ext.ProviderUserID,
			Details:        detailsJSON,
		}); err != nil {
			return fmt.Errorf("service: create social identity binding: %w", err)
		}
		_ = q.UpdateUserLastSignIn(ctx, u.ID)
		created = u
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return &created, true, nil
}

func (s *ConnectorService) toMaskedView(r db.Connector) *ConnectorView {
	maskedCfg := map[string]any{}
	if plain, err := s.cipher.Decrypt(r.ConfigEnc); err == nil {
		var raw map[string]any
		if json.Unmarshal([]byte(plain), &raw) == nil {
			maskedCfg = maskSensitiveMap(raw)
		}
	}
	logoURL, darkLogoURL := parseConnectorMetadata(r.Metadata)
	return &ConnectorView{
		ID:           r.ID,
		Slug:         r.Slug,
		ConnectorKey: r.ConnectorKey,
		Category:     r.Category,
		Name:         r.Name,
		LogoURL:      logoURL,
		DarkLogoURL:  darkLogoURL,
		Config:       maskedCfg,
		Enabled:      r.Enabled,
		SortOrder:    r.SortOrder,
		Metadata:     r.Metadata,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}

func (s *ConnectorService) mergeSecretFields(existingEnc string, incomingRaw json.RawMessage) (string, error) {
	var incoming map[string]any
	if err := json.Unmarshal(normalizeJSONBytes(incomingRaw), &incoming); err != nil {
		return "", fmt.Errorf("%w: invalid connector config JSON", ErrInvalidInput)
	}
	existing := map[string]any{}
	if plain, err := s.cipher.Decrypt(existingEnc); err == nil {
		_ = json.Unmarshal([]byte(plain), &existing)
	}
	for k, v := range incoming {
		if isSensitiveKey(k) {
			if str, ok := v.(string); ok && (str == "" || str == MaskedSecretValue) {
				if prev, exists := existing[k]; exists {
					incoming[k] = prev
					continue
				}
			}
		}
	}
	out, err := json.Marshal(incoming)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func maskSensitiveMap(src map[string]any) map[string]any {
	out := make(map[string]any, len(src))
	for k, v := range src {
		if isSensitiveKey(k) {
			if s, ok := v.(string); ok && s != "" {
				out[k] = MaskedSecretValue
				continue
			}
		}
		out[k] = v
	}
	return out
}

func isSensitiveKey(key string) bool {
	k := strings.ToLower(key)
	return strings.Contains(k, "secret") || strings.Contains(k, "password") || strings.Contains(k, "token") || strings.Contains(k, "apikey")
}

func normalizeJSONBytes(raw json.RawMessage) []byte {
	t := strings.TrimSpace(string(raw))
	if t == "" {
		return []byte("{}")
	}
	return []byte(t)
}

type connectorMetadata struct {
	LogoURL     string `json:"logoUrl"`
	DarkLogoURL string `json:"darkLogoUrl"`
}

func parseConnectorMetadata(raw string) (logoURL, darkLogoURL string) {
	t := strings.TrimSpace(raw)
	if t == "" {
		return "", ""
	}
	var meta connectorMetadata
	if err := json.Unmarshal([]byte(t), &meta); err != nil {
		return "", ""
	}
	return sanitizeHTTPURL(meta.LogoURL), sanitizeHTTPURL(meta.DarkLogoURL)
}

func sanitizeHTTPURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "http" && scheme != "https") || parsed.Host == "" {
		return ""
	}
	return trimmed
}
