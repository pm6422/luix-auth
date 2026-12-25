package oidcprovider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
)

type resourcesCtxKey struct{}
type ssoSessionIDCtxKey struct{}

// WithResources stores the RFC 8707 resource list from /oidc/auth query params in the context.
func WithResources(ctx context.Context, resources []string) context.Context {
	return context.WithValue(ctx, resourcesCtxKey{}, resources)
}

// ResourcesFromContext retrieves the RFC 8707 resource list from the request context.
func ResourcesFromContext(ctx context.Context) []string {
	v, _ := ctx.Value(resourcesCtxKey{}).([]string)
	return v
}

// WithSSOSessionID stores the current SSO session ID in the context (for revocation during /oidc/session/end).
func WithSSOSessionID(ctx context.Context, sessionID string) context.Context {
	return context.WithValue(ctx, ssoSessionIDCtxKey{}, sessionID)
}

// SSOSessionIDFromContext reads the SSO session ID from the context.
func SSOSessionIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ssoSessionIDCtxKey{}).(string)
	return v
}

// Storage implements all required and optional zitadel/oidc/v3 storage interfaces.
type Storage struct {
	pool     *pgxpool.Pool
	queries  *db.Queries
	apps     *service.ApplicationService
	users    *service.UserService
	rbac     *service.RBACService
	sessions *service.SessionService
	keys     *service.KeyService
	settings *service.SettingsService
}

// Compile-time interface satisfaction checks.
var (
	_ op.Storage                        = (*Storage)(nil)
	_ op.ClientCredentialsStorage       = (*Storage)(nil)
	_ op.CanSetUserinfoFromRequest      = (*Storage)(nil)
	_ op.CanGetPrivateClaimsFromRequest = (*Storage)(nil)
	_ op.CanTerminateSessionFromRequest = (*Storage)(nil)
)

// NewStorage creates an OIDC storage adapter instance.
func NewStorage(
	pool *pgxpool.Pool,
	apps *service.ApplicationService,
	users *service.UserService,
	rbac *service.RBACService,
	sessions *service.SessionService,
	keys *service.KeyService,
	settings *service.SettingsService,
) *Storage {
	return &Storage{
		pool:     pool,
		queries:  db.New(pool),
		apps:     apps,
		users:    users,
		rbac:     rbac,
		sessions: sessions,
		keys:     keys,
		settings: settings,
	}
}

// CreateAuthRequest creates and persists an OIDC auth request, binding the browser interaction cookie hash and RFC 8707 resources.
func (s *Storage) CreateAuthRequest(ctx context.Context, authReq *oidc.AuthRequest, _ string) (op.AuthRequest, error) {
	app, err := s.apps.GetByID(ctx, authReq.ClientID)
	if err != nil {
		return nil, err
	}
	bindingHash := ""
	if v, ok := ctx.Value(browserBindingKey{}).(string); ok {
		bindingHash = v
	}
	if bindingHash == "" {
		return nil, oidc.ErrServerError().WithDescription("missing browser binding context")
	}

	scopes := nonNilSlice(authReq.Scopes)
	// zitadel/oidc/v3 only issues refresh tokens when offline_access is requested; add it per app setting.
	if app.AlwaysIssueRefreshToken && !containsStr(scopes, oidc.ScopeOfflineAccess) {
		scopes = append(scopes, oidc.ScopeOfflineAccess)
	}

	var maxAge *int64
	if authReq.MaxAge != nil {
		v := int64(*authReq.MaxAge)
		maxAge = &v
	}

	resources := nonNilSlice(ResourcesFromContext(ctx))
	row, err := s.queries.CreateOIDCAuthRequest(ctx, db.CreateOIDCAuthRequestParams{
		ID:                  id.NextIDString(),
		ApplicationID:       authReq.ClientID,
		RedirectUri:         authReq.RedirectURI,
		State:               authReq.State,
		Nonce:               authReq.Nonce,
		Scopes:              scopes,
		ResponseType:        string(authReq.ResponseType),
		CodeChallenge:       authReq.CodeChallenge,
		CodeChallengeMethod: string(authReq.CodeChallengeMethod),
		ResponseMode:        string(authReq.ResponseMode),
		Prompt:              nonNilSlice(authReq.Prompt),
		MaxAge:              maxAge,
		LoginHint:           authReq.LoginHint,
		UiLocales:           tagsToStrings(authReq.UILocales),
		Resources:           resources,
		BrowserBindingHash:  bindingHash,
		ExpiresAt:           time.Now().UTC().Add(10 * time.Minute),
	})
	if err != nil {
		return nil, fmt.Errorf("oidcprovider: create auth request: %w", err)
	}
	return NewAuthRequest(row, ""), nil
}

// AuthRequestByID loads an unexpired authorization request.
func (s *Storage) AuthRequestByID(ctx context.Context, authRequestID string) (op.AuthRequest, error) {
	row, err := s.queries.GetOIDCAuthRequestByID(ctx, authRequestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("auth request not found")
		}
		return nil, oidc.ErrServerError().WithParent(err)
	}
	if !row.ExpiresAt.After(time.Now().UTC()) {
		return nil, errors.New("auth request expired")
	}
	return NewAuthRequest(row, ""), nil
}

// SaveAuthCode stores the SHA-256 hash of the authorization code and a new token family ID (60s TTL).
func (s *Storage) SaveAuthCode(ctx context.Context, authRequestID, code string) error {
	familyID, err := crypto.RandomToken(32)
	if err != nil {
		return oidc.ErrServerError().WithParent(err)
	}
	_, err = s.queries.CreateOIDCAuthCode(ctx, db.CreateOIDCAuthCodeParams{
		CodeHash:      crypto.SHA256Hex(code),
		AuthRequestID: authRequestID,
		TokenFamilyID: familyID,
		ExpiresAt:     time.Now().UTC().Add(60 * time.Second),
	})
	if err != nil {
		return fmt.Errorf("oidcprovider: save auth code: %w", err)
	}
	return nil
}

// AuthRequestByCode atomically consumes an authorization code; revokes the associated token family on replay.
func (s *Storage) AuthRequestByCode(ctx context.Context, code string) (op.AuthRequest, error) {
	codeHash := crypto.SHA256Hex(code)
	consumed, err := s.queries.ConsumeOIDCAuthCode(ctx, codeHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Replay detection: if the code exists and was already consumed, revoke its entire token family.
			if existing, gErr := s.queries.GetOIDCAuthCode(ctx, codeHash); gErr == nil && existing.ConsumedAt != nil {
				_, _ = s.queries.RevokeOIDCTokenFamily(ctx, existing.TokenFamilyID)
				slog.Warn("Detected authorization code replay; revoked token family.", "tokenFamilyId", existing.TokenFamilyID)
			}
			return nil, oidc.ErrInvalidGrant().WithDescription("invalid or reused authorization code")
		}
		return nil, oidc.ErrServerError().WithParent(err)
	}

	reqRow, err := s.queries.GetOIDCAuthRequestByID(ctx, consumed.AuthRequestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, oidc.ErrInvalidGrant().WithDescription("authorization request not found")
		}
		return nil, oidc.ErrServerError().WithParent(err)
	}
	if reqRow.DoneAt == nil {
		return nil, oidc.ErrInvalidGrant().WithDescription("authorization request not completed")
	}
	return NewAuthRequest(reqRow, consumed.TokenFamilyID), nil
}

// DeleteAuthRequest deletes a completed auth request (consumed auth codes are intentionally kept until expiry for replay detection).
func (s *Storage) DeleteAuthRequest(ctx context.Context, authRequestID string) error {
	return s.queries.DeleteOIDCAuthRequest(ctx, authRequestID)
}

// CreateAccessToken creates and persists an opaque access token (1-hour default TTL).
func (s *Storage) CreateAccessToken(ctx context.Context, req op.TokenRequest) (string, time.Time, error) {
	familyID, sessionID, appID, userID, authTime, amr, resources, err := extractTokenMeta(req)
	if err != nil {
		return "", time.Time{}, err
	}
	if familyID == "" {
		familyID, err = crypto.RandomToken(32)
		if err != nil {
			return "", time.Time{}, oidc.ErrServerError().WithParent(err)
		}
	}
	expiresAt := time.Now().UTC().Add(time.Hour)
	tok, err := s.queries.CreateOIDCToken(ctx, db.CreateOIDCTokenParams{
		ID:            id.NextIDString(),
		TokenHash:     nil,
		TokenType:     "access",
		TokenFamilyID: familyID,
		SessionID:     sessionID,
		ApplicationID: appID,
		UserID:        userID,
		Scopes:        nonNilSlice(req.GetScopes()),
		Resources:     nonNilSlice(resources),
		AuthTime:      authTime,
		Amr:           nonNilSlice(amr),
		ExpiresAt:     expiresAt,
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("oidcprovider: create access token: %w", err)
	}
	return tok.ID, expiresAt, nil
}

// CreateAccessAndRefreshTokens creates an access token and refresh token, applying 70% window rotation and forced rotation for public clients.
func (s *Storage) CreateAccessAndRefreshTokens(ctx context.Context, req op.TokenRequest, currentRefreshToken string) (string, string, time.Time, error) {
	accessID, accessExp, err := s.CreateAccessToken(ctx, req)
	if err != nil {
		return "", "", time.Time{}, err
	}
	familyID, sessionID, appID, userID, authTime, amr, resources, err := extractTokenMeta(req)
	if err != nil {
		return "", "", time.Time{}, err
	}
	app, err := s.apps.GetByID(ctx, appID)
	if err != nil {
		return "", "", time.Time{}, err
	}
	isPublic := app.Type == service.AppTypeSPA || app.Type == service.AppTypeNative
	ttl := time.Duration(app.RefreshTokenTtlSec) * time.Second
	if ttl <= 0 {
		ttl = 14 * 24 * time.Hour
	}

	now := time.Now().UTC()
	var refreshExp time.Time
	if currentRefreshToken == "" {
		refreshExp = now.Add(ttl)
	} else {
		oldRow, err := s.queries.GetOIDCTokenByHash(ctx, strPtr(crypto.SHA256Hex(currentRefreshToken)))
		if err != nil {
			return "", "", time.Time{}, op.ErrInvalidRefreshToken
		}
		familyID = oldRow.TokenFamilyID
		if !ShouldRotateRefreshToken(oldRow.CreatedAt, oldRow.ExpiresAt, now, app.RotateRefreshToken, isPublic) {
			return accessID, currentRefreshToken, accessExp, nil
		}
		if err := s.queries.MarkRefreshTokenRotated(ctx, oldRow.ID); err != nil {
			return "", "", time.Time{}, fmt.Errorf("oidcprovider: mark refresh token rotated: %w", err)
		}
		// Public clients (SPA/Native) keep the original expiry on rotation to prevent indefinite renewal.
		if isPublic {
			refreshExp = oldRow.ExpiresAt
		} else {
			refreshExp = now.Add(ttl)
		}
	}

	newRefresh, err := crypto.RandomToken(32)
	if err != nil {
		return "", "", time.Time{}, oidc.ErrServerError().WithParent(err)
	}
	hash := crypto.SHA256Hex(newRefresh)
	if _, err := s.queries.CreateOIDCToken(ctx, db.CreateOIDCTokenParams{
		ID:            id.NextIDString(),
		TokenHash:     &hash,
		TokenType:     "refresh",
		TokenFamilyID: familyID,
		SessionID:     sessionID,
		ApplicationID: appID,
		UserID:        userID,
		Scopes:        nonNilSlice(req.GetScopes()),
		Resources:     nonNilSlice(resources),
		AuthTime:      authTime,
		Amr:           nonNilSlice(amr),
		ExpiresAt:     refreshExp,
	}); err != nil {
		return "", "", time.Time{}, fmt.Errorf("oidcprovider: save refresh token: %w", err)
	}
	return accessID, newRefresh, accessExp, nil
}

// TokenRequestByRefreshToken validates the refresh token, checks for replay attacks, user status, and current app access rules.
func (s *Storage) TokenRequestByRefreshToken(ctx context.Context, refreshToken string) (op.RefreshTokenRequest, error) {
	row, err := s.queries.GetOIDCTokenByHash(ctx, strPtr(crypto.SHA256Hex(refreshToken)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, op.ErrInvalidRefreshToken
		}
		return nil, oidc.ErrServerError().WithParent(err)
	}
	now := time.Now().UTC()
	if row.TokenType != "refresh" || row.RevokedAt != nil || !row.ExpiresAt.After(now) {
		return nil, op.ErrInvalidRefreshToken
	}
	if IsRefreshTokenReplay(row.RotatedAt, now) {
		_, _ = s.queries.RevokeOIDCTokenFamily(ctx, row.TokenFamilyID)
		slog.Warn("Detected refresh token replay; revoked token family.", "tokenFamilyId", row.TokenFamilyID)
		return nil, op.ErrInvalidRefreshToken
	}
	if row.UserID != nil && *row.UserID != "" {
		user, err := s.users.GetByID(ctx, *row.UserID)
		if err != nil || user.Suspended {
			return nil, op.ErrInvalidRefreshToken
		}
		app, err := s.apps.GetByID(ctx, row.ApplicationID)
		if err != nil {
			return nil, op.ErrInvalidRefreshToken
		}
		allowed, err := s.apps.EvaluateAccess(ctx, app, user.ID)
		if err != nil || !allowed {
			return nil, op.ErrInvalidRefreshToken
		}
	}
	return NewRefreshTokenReq(row), nil
}

// TerminateSession satisfies the default interface; session termination primarily runs through TerminateSessionFromRequest.
func (s *Storage) TerminateSession(ctx context.Context, _, _ string) error {
	if sid := SSOSessionIDFromContext(ctx); sid != "" {
		return s.sessions.Revoke(ctx, sid)
	}
	return nil
}

// TerminateSessionFromRequest destroys the SSO session and associated tokens, returning the validated post-logout redirect URI.
func (s *Storage) TerminateSessionFromRequest(ctx context.Context, endSessionRequest *op.EndSessionRequest) (string, error) {
	if sid := SSOSessionIDFromContext(ctx); sid != "" {
		if err := s.sessions.Revoke(ctx, sid); err != nil {
			slog.Warn("Failed to revoke SSO session during end_session.", "err", err)
		}
	}
	return endSessionRequest.RedirectURI, nil
}

// RevokeToken revokes an opaque access token (by ID) or refresh token (by SHA-256 hash).
func (s *Storage) RevokeToken(ctx context.Context, tokenOrTokenID, userID, clientID string) *oidc.Error {
	if userID != "" {
		if tok, err := s.queries.GetOIDCTokenByID(ctx, tokenOrTokenID); err == nil && tok.ApplicationID == clientID {
			_ = s.queries.RevokeOIDCTokenByID(ctx, tok.ID)
		}
		return nil
	}
	if tok, err := s.queries.GetOIDCTokenByHash(ctx, strPtr(crypto.SHA256Hex(tokenOrTokenID))); err == nil && tok.ApplicationID == clientID {
		_ = s.queries.RevokeOIDCTokenByID(ctx, tok.ID)
	}
	return nil
}

// GetRefreshTokenInfo resolves the owning user and token ID of a refresh token for revocation ownership checks.
func (s *Storage) GetRefreshTokenInfo(ctx context.Context, clientID, token string) (string, string, error) {
	row, err := s.queries.GetOIDCTokenByHash(ctx, strPtr(crypto.SHA256Hex(token)))
	if err != nil || row.TokenType != "refresh" || row.ApplicationID != clientID {
		return "", "", op.ErrInvalidRefreshToken
	}
	uid := ""
	if row.UserID != nil {
		uid = *row.UserID
	}
	return uid, row.ID, nil
}

// SigningKey returns the currently active ES384 signing private key.
func (s *Storage) SigningKey(ctx context.Context) (op.SigningKey, error) {
	k, err := s.keys.GetActiveSigningKey(ctx)
	if err != nil {
		return nil, err
	}
	return SigningKeyAdapter{key: k}, nil
}

// SignatureAlgorithms advertises only the ES384 algorithm actually used for signing.
func (s *Storage) SignatureAlgorithms(_ context.Context) ([]jose.SignatureAlgorithm, error) {
	return []jose.SignatureAlgorithm{jose.ES384}, nil
}

// KeySet returns the active and all unrevoked previous public keys for zero-downtime key rotation.
func (s *Storage) KeySet(ctx context.Context) ([]op.Key, error) {
	jwks, err := s.keys.ListPublicJWKs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]op.Key, 0, len(jwks))
	for _, j := range jwks {
		out = append(out, PublicKeyAdapter{jwk: j})
	}
	return out, nil
}

// GetClientByClientID loads the client configuration and adapts it to op.Client.
func (s *Storage) GetClientByClientID(ctx context.Context, clientID string) (op.Client, error) {
	app, err := s.apps.GetByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, errors.New("client not found")
		}
		return nil, oidc.ErrServerError().WithParent(err)
	}
	return NewClient(*app), nil
}

// AuthorizeClientIDSecret verifies a confidential client secret using constant-time comparison (supports multi-secret rotation and expiry).
func (s *Storage) AuthorizeClientIDSecret(ctx context.Context, clientID, clientSecret string) error {
	ok, err := s.apps.VerifySecret(ctx, clientID, clientSecret)
	if err != nil {
		return oidc.ErrServerError().WithParent(err)
	}
	if !ok {
		return errors.New("invalid client credentials")
	}
	return nil
}

// ClientCredentials verifies M2M application credentials and returns its op.Client.
func (s *Storage) ClientCredentials(ctx context.Context, clientID, clientSecret string) (op.Client, error) {
	app, err := s.apps.GetByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, errors.New("client not found")
		}
		return nil, oidc.ErrServerError().WithParent(err)
	}
	if app.Type != service.AppTypeM2M {
		return nil, errors.New("client is not a machine-to-machine application")
	}
	ok, err := s.apps.VerifySecret(ctx, clientID, clientSecret)
	if err != nil {
		return nil, oidc.ErrServerError().WithParent(err)
	}
	if !ok {
		return nil, errors.New("invalid client credentials")
	}
	return NewClient(*app), nil
}

// ClientCredentialsTokenRequest returns a base M2M TokenRequest (resource validation and at+jwt signing are handled by Server overrides).
func (s *Storage) ClientCredentialsTokenRequest(_ context.Context, clientID string, scopes []string) (op.TokenRequest, error) {
	return &ClientCredentialsReq{
		clientID: clientID,
		scopes:   nonNilSlice(scopes),
		audience: []string{clientID},
	}, nil
}

// SetUserinfoFromScopes is deprecated by zitadel/oidc/v3; logic is consolidated in SetUserinfoFromRequest.
func (s *Storage) SetUserinfoFromScopes(context.Context, *oidc.UserInfo, string, string, []string) error {
	return nil
}

// SetUserinfoFromRequest populates standard ID Token claims and extension claims gated by custom_jwt_config.
func (s *Storage) SetUserinfoFromRequest(ctx context.Context, userinfo *oidc.UserInfo, req op.IDTokenRequest, scopes []string) error {
	return s.populateUserinfo(ctx, userinfo, req.GetSubject(), scopes)
}

// SetUserinfoFromToken populates claims for the /oidc/me UserInfo endpoint (verifying the token is unrevoked and user is active).
func (s *Storage) SetUserinfoFromToken(ctx context.Context, userinfo *oidc.UserInfo, tokenID, subject, _ string) error {
	tok, err := s.queries.GetOIDCTokenByID(ctx, tokenID)
	if err != nil || tok.RevokedAt != nil || !tok.ExpiresAt.After(time.Now().UTC()) {
		return oidc.ErrAccessDenied().WithDescription("invalid or revoked access token")
	}
	return s.populateUserinfo(ctx, userinfo, subject, tok.Scopes)
}

// SetIntrospectionFromToken populates token introspection responses (to be expanded in Phase 5).
func (s *Storage) SetIntrospectionFromToken(ctx context.Context, resp *oidc.IntrospectionResponse, tokenID, subject, clientID string) error {
	tok, err := s.queries.GetOIDCTokenByID(ctx, tokenID)
	if err != nil || tok.RevokedAt != nil || !tok.ExpiresAt.After(time.Now().UTC()) {
		resp.Active = false
		return nil
	}
	resp.Active = true
	resp.Subject = subject
	resp.ClientID = clientID
	resp.Scope = tok.Scopes
	resp.Expiration = oidc.FromTime(tok.ExpiresAt)
	return nil
}

// GetPrivateClaimsFromScopes satisfies the interface; logic is consolidated in GetPrivateClaimsFromRequest.
func (s *Storage) GetPrivateClaimsFromScopes(context.Context, string, string, []string) (map[string]any, error) {
	return map[string]any{}, nil
}

// GetPrivateClaimsFromRequest provides extension claims for JWT access tokens minted by the library.
func (s *Storage) GetPrivateClaimsFromRequest(ctx context.Context, req op.TokenRequest, restrictedScopes []string) (map[string]any, error) {
	claims := map[string]any{}
	if containsStr(restrictedScopes, "roles") && req.GetSubject() != "" {
		names, err := s.users.ListRoleNames(ctx, req.GetSubject())
		if err == nil {
			claims["roles"] = names
		}
	}
	return claims, nil
}

// GetKeyByIDAndClientID is used for private_key_jwt (disabled in Phase 1).
func (s *Storage) GetKeyByIDAndClientID(context.Context, string, string) (*jose.JSONWebKey, error) {
	return nil, errors.New("private_key_jwt not enabled")
}

// ValidateJWTProfileScopes is used for RFC 7523 JWT Profile Grant (disabled in Phase 1).
func (s *Storage) ValidateJWTProfileScopes(context.Context, string, []string) ([]string, error) {
	return nil, oidc.ErrUnsupportedGrantType()
}

// Health checks PostgreSQL connectivity.
func (s *Storage) Health(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Storage) populateUserinfo(ctx context.Context, userinfo *oidc.UserInfo, userID string, scopes []string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Suspended {
		return oidc.ErrAccessDenied().WithDescription("account is suspended")
	}
	jwtCfg, err := s.settings.GetCustomJWTConfig(ctx)
	if err != nil {
		return err
	}

	userinfo.Subject = user.ID
	if containsStr(scopes, oidc.ScopeProfile) {
		userinfo.Name = user.Name
		userinfo.Picture = user.AvatarUrl
		if user.Username != nil && *user.Username != "" {
			userinfo.PreferredUsername = *user.Username
			userinfo.AppendClaims("username", *user.Username)
		} else if user.Name != "" {
			userinfo.PreferredUsername = user.Name
		}
		userinfo.AppendClaims("created_at", user.CreatedAt.UTC().UnixMilli())
	}
	if containsStr(scopes, oidc.ScopeEmail) && user.Email != nil && *user.Email != "" {
		userinfo.Email = *user.Email
		// Always emit boolean email_verified (luix-go and luix-spring-boot rely on it to block unverified email account takeover).
		userinfo.EmailVerified = oidc.Bool(user.EmailVerified)
	}
	if containsStr(scopes, oidc.ScopePhone) && user.Phone != nil && *user.Phone != "" {
		userinfo.PhoneNumber = *user.Phone
		userinfo.PhoneNumberVerified = oidc.Bool(user.PhoneVerified)
	}
	if containsStr(scopes, "roles") && jwtCfg.IDToken.Roles {
		names, err := s.users.ListRoleNames(ctx, user.ID)
		if err != nil {
			return err
		}
		userinfo.AppendClaims("roles", names)
	}
	if containsStr(scopes, "custom_data") && jwtCfg.IDToken.CustomData {
		var cd any
		if err := json.Unmarshal([]byte(user.CustomData), &cd); err == nil {
			userinfo.AppendClaims("custom_data", cd)
		}
	}
	if containsStr(scopes, "identities") && jwtCfg.IDToken.Identities {
		ids, err := s.users.ListIdentities(ctx, user.ID)
		if err == nil {
			idMap := make(map[string]any, len(ids))
			for _, row := range ids {
				idMap[row.ConnectorID] = map[string]any{"userId": row.ProviderUserID}
			}
			userinfo.AppendClaims("identities", idMap)
		}
	}
	return nil
}

func extractTokenMeta(req op.TokenRequest) (familyID string, sessionID *string, appID string, userID *string, authTime *time.Time, amr []string, resources []string, err error) {
	switch r := req.(type) {
	case *AuthRequest:
		row := r.Row()
		return r.TokenFamilyID(), row.SessionID, row.ApplicationID, row.UserID, row.AuthTime, row.Amr, row.Resources, nil
	case *RefreshTokenReq:
		row := r.Row()
		return row.TokenFamilyID, row.SessionID, row.ApplicationID, row.UserID, row.AuthTime, row.Amr, row.Resources, nil
	case *ClientCredentialsReq:
		return "", nil, r.clientID, nil, nil, []string{}, r.audience, nil
	default:
		return "", nil, "", nil, nil, []string{}, []string{}, fmt.Errorf("oidcprovider: unsupported token request type %T", req)
	}
}

func nonNilSlice(in []string) []string {
	if in == nil {
		return []string{}
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func tagsToStrings(tags oidc.Locales) []string {
	if len(tags) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.String())
	}
	return out
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, target) {
			return true
		}
	}
	return false
}

func strPtr(s string) *string {
	return &s
}

type browserBindingKey struct{}

// WithBrowserBinding injects the browser interaction binding cookie hash into ctx (used by CreateAuthRequest).
func WithBrowserBinding(ctx context.Context, hash string) context.Context {
	return context.WithValue(ctx, browserBindingKey{}, hash)
}
