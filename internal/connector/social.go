// Package connector implements Phase 1 social sign-in connectors (Google / GitHub / Generic OIDC / Generic OAuth2).
// Security principles:
//   - Respect the provider's email_verified claim strictly; never infer missing or unverified values as true;
//   - Google and Generic OIDC enable PKCE S256 by default and verify ID Token signatures and claims via coreos/go-oidc/v3;
//   - GitHub marks EmailVerified=true only when /user/emails returns an entry with primary=true and verified=true.
package connector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Supported social connector key identifiers.
const (
	KeyGoogle        = "google"
	KeyGitHub        = "github"
	KeyGenericOIDC   = "generic_oidc"
	KeyGenericOAuth2 = "generic_oauth2"
)

// SocialConfig stores social connector configuration (encrypted with AES-256-GCM in the database).
type SocialConfig struct {
	ClientID              string   `json:"clientId"`
	ClientSecret          string   `json:"clientSecret"`
	IssuerURI             string   `json:"issuerUri,omitempty"`
	AuthorizationEndpoint string   `json:"authorizationEndpoint,omitempty"`
	TokenEndpoint         string   `json:"tokenEndpoint,omitempty"`
	UserInfoEndpoint      string   `json:"userInfoEndpoint,omitempty"`
	EmailsEndpoint        string   `json:"emailsEndpoint,omitempty"`
	Scope                 string   `json:"scope,omitempty"`
	UsePKCE               *bool    `json:"usePkce,omitempty"`
	UserIDClaim           string   `json:"userIdClaim,omitempty"`
	EmailClaim            string   `json:"emailClaim,omitempty"`
	EmailVerifiedClaim    string   `json:"emailVerifiedClaim,omitempty"`
	NameClaim             string   `json:"nameClaim,omitempty"`
	AvatarClaim           string   `json:"avatarClaim,omitempty"`
	Prompts               []string `json:"prompts,omitempty"`
}

// SupportsPKCE reports whether the connector should attach PKCE S256 parameters on authorization redirects.
func (c SocialConfig) SupportsPKCE(defaultVal bool) bool {
	if c.UsePKCE == nil {
		return defaultVal
	}
	return *c.UsePKCE
}

// ExternalUser represents a normalized external identity profile returned by a third-party social provider.
type ExternalUser struct {
	ProviderUserID string
	Email          string
	EmailVerified  bool
	Name           string
	AvatarURL      string
	Raw            map[string]any
}

// SocialProvider defines the unified interface for social sign-in connectors.
type SocialProvider interface {
	// AuthURL builds the third-party authorization redirect URL.
	AuthURL(redirectURI, state, codeChallenge string) string
	// Exchange trades the authorization code for provider tokens and fetches the normalized external user profile.
	Exchange(ctx context.Context, code, redirectURI, codeVerifier string) (*ExternalUser, error)
}

// NewSocialProvider constructs the social sign-in adapter corresponding to connectorKey and cfg.
func NewSocialProvider(ctx context.Context, connectorKey string, cfg SocialConfig) (SocialProvider, error) {
	if strings.TrimSpace(cfg.ClientID) == "" || strings.TrimSpace(cfg.ClientSecret) == "" {
		return nil, errors.New("connector: clientId and clientSecret are required")
	}
	switch strings.ToLower(strings.TrimSpace(connectorKey)) {
	case KeyGoogle:
		if strings.TrimSpace(cfg.IssuerURI) == "" {
			cfg.IssuerURI = "https://accounts.google.com"
		}
		if strings.TrimSpace(cfg.Scope) == "" {
			cfg.Scope = "openid profile email"
		}
		return newOIDCProvider(ctx, cfg)
	case KeyGenericOIDC:
		if strings.TrimSpace(cfg.IssuerURI) == "" {
			return nil, errors.New("connector: issuerUri is required for generic_oidc")
		}
		if strings.TrimSpace(cfg.Scope) == "" {
			cfg.Scope = "openid profile email"
		}
		return newOIDCProvider(ctx, cfg)
	case KeyGitHub:
		return newGitHubProvider(cfg), nil
	case KeyGenericOAuth2:
		if strings.TrimSpace(cfg.AuthorizationEndpoint) == "" ||
			strings.TrimSpace(cfg.TokenEndpoint) == "" ||
			strings.TrimSpace(cfg.UserInfoEndpoint) == "" {
			return nil, errors.New("connector: authorizationEndpoint, tokenEndpoint, and userInfoEndpoint are required for generic_oauth2")
		}
		return newGenericOAuth2Provider(cfg), nil
	default:
		return nil, fmt.Errorf("connector: unsupported social connector key %q", connectorKey)
	}
}

type oidcSocialProvider struct {
	cfg      SocialConfig
	provider *oidc.Provider
	oauthCfg oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func newOIDCProvider(ctx context.Context, cfg SocialConfig) (*oidcSocialProvider, error) {
	discoverCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	p, err := oidc.NewProvider(discoverCtx, strings.TrimRight(strings.TrimSpace(cfg.IssuerURI), "/"))
	if err != nil {
		return nil, fmt.Errorf("connector: discover OIDC issuer %s: %w", cfg.IssuerURI, err)
	}
	scopes := splitScopes(cfg.Scope, []string{oidc.ScopeOpenID, "profile", "email"})
	oauthCfg := oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Endpoint:     p.Endpoint(),
		Scopes:       scopes,
	}
	return &oidcSocialProvider{
		cfg:      cfg,
		provider: p,
		oauthCfg: oauthCfg,
		verifier: p.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
	}, nil
}

func (p *oidcSocialProvider) AuthURL(redirectURI, state, codeChallenge string) string {
	cfg := p.oauthCfg
	cfg.RedirectURL = redirectURI
	opts := make([]oauth2.AuthCodeOption, 0, 3)
	if p.cfg.SupportsPKCE(true) && codeChallenge != "" {
		opts = append(opts,
			oauth2.SetAuthURLParam("code_challenge", codeChallenge),
			oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		)
	}
	if len(p.cfg.Prompts) > 0 {
		opts = append(opts, oauth2.SetAuthURLParam("prompt", strings.Join(p.cfg.Prompts, " ")))
	}
	return cfg.AuthCodeURL(state, opts...)
}

func (p *oidcSocialProvider) Exchange(ctx context.Context, code, redirectURI, codeVerifier string) (*ExternalUser, error) {
	cfg := p.oauthCfg
	cfg.RedirectURL = redirectURI
	var opts []oauth2.AuthCodeOption
	if p.cfg.SupportsPKCE(true) && codeVerifier != "" {
		opts = append(opts, oauth2.SetAuthURLParam("code_verifier", codeVerifier))
	}
	tok, err := cfg.Exchange(ctx, code, opts...)
	if err != nil {
		return nil, fmt.Errorf("connector: exchange OIDC code: %w", err)
	}
	rawIDToken, ok := tok.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, errors.New("connector: missing id_token in token response")
	}
	idToken, err := p.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("connector: verify id_token: %w", err)
	}
	var claims map[string]any
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("connector: decode id_token claims: %w", err)
	}

	// If the ID token omits email, fall back to querying the UserInfo endpoint to enrich the profile.
	emailClaim := pickClaimName(p.cfg.EmailClaim, "email")
	if stringClaim(claims, emailClaim) == "" {
		if ui, uiErr := p.provider.UserInfo(ctx, oauth2.StaticTokenSource(tok)); uiErr == nil {
			var uiClaims map[string]any
			if err := ui.Claims(&uiClaims); err == nil {
				for k, v := range uiClaims {
					if _, exists := claims[k]; !exists {
						claims[k] = v
					}
				}
			}
		}
	}

	return mapExternalUser(p.cfg, idToken.Subject, claims)
}

type githubSocialProvider struct {
	cfg              SocialConfig
	oauthCfg         oauth2.Config
	userInfoEndpoint string
	emailsEndpoint   string
	httpClient       *http.Client
}

func newGitHubProvider(cfg SocialConfig) *githubSocialProvider {
	authURL := firstNonEmpty(cfg.AuthorizationEndpoint, "https://github.com/login/oauth/authorize")
	tokenURL := firstNonEmpty(cfg.TokenEndpoint, "https://github.com/login/oauth/access_token")
	userURL := firstNonEmpty(cfg.UserInfoEndpoint, "https://api.github.com/user")
	emailsURL := firstNonEmpty(cfg.EmailsEndpoint, "https://api.github.com/user/emails")
	scopes := splitScopes(cfg.Scope, []string{"read:user", "user:email"})
	return &githubSocialProvider{
		cfg: cfg,
		oauthCfg: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  authURL,
				TokenURL: tokenURL,
			},
			Scopes: scopes,
		},
		userInfoEndpoint: userURL,
		emailsEndpoint:   emailsURL,
		httpClient:       &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *githubSocialProvider) AuthURL(redirectURI, state, _ string) string {
	cfg := p.oauthCfg
	cfg.RedirectURL = redirectURI
	return cfg.AuthCodeURL(state)
}

func (p *githubSocialProvider) Exchange(ctx context.Context, code, redirectURI, _ string) (*ExternalUser, error) {
	cfg := p.oauthCfg
	cfg.RedirectURL = redirectURI
	tok, err := cfg.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("connector: exchange github code: %w", err)
	}

	userClaims, err := fetchJSONMap(ctx, p.httpClient, p.userInfoEndpoint, tok.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("connector: fetch github profile: %w", err)
	}
	sub := stringClaim(userClaims, "id")
	if sub == "" {
		return nil, errors.New("connector: github profile missing id")
	}

	// GitHub requires querying /user/emails separately and accepting email_verified only when primary=true and verified=true.
	var email string
	var emailVerified bool
	if emails, err := fetchGitHubEmails(ctx, p.httpClient, p.emailsEndpoint, tok.AccessToken); err == nil {
		for _, e := range emails {
			if e.Primary && e.Verified && strings.TrimSpace(e.Email) != "" {
				email = strings.TrimSpace(e.Email)
				emailVerified = true
				break
			}
		}
		if email == "" {
			for _, e := range emails {
				if e.Primary && strings.TrimSpace(e.Email) != "" {
					email = strings.TrimSpace(e.Email)
					emailVerified = false
					break
				}
			}
		}
	}
	if email == "" {
		email = strings.TrimSpace(stringClaim(userClaims, "email"))
		emailVerified = false
	}

	name := firstNonEmpty(stringClaim(userClaims, "name"), stringClaim(userClaims, "login"))
	return &ExternalUser{
		ProviderUserID: sub,
		Email:          email,
		EmailVerified:  emailVerified,
		Name:           name,
		AvatarURL:      stringClaim(userClaims, "avatar_url"),
		Raw:            userClaims,
	}, nil
}

type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func fetchGitHubEmails(ctx context.Context, client *http.Client, endpoint, accessToken string) ([]githubEmail, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var out []githubEmail
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type genericOAuth2Provider struct {
	cfg        SocialConfig
	oauthCfg   oauth2.Config
	httpClient *http.Client
}

func newGenericOAuth2Provider(cfg SocialConfig) *genericOAuth2Provider {
	scopes := splitScopes(cfg.Scope, []string{"profile", "email"})
	return &genericOAuth2Provider{
		cfg: cfg,
		oauthCfg: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  cfg.AuthorizationEndpoint,
				TokenURL: cfg.TokenEndpoint,
			},
			Scopes: scopes,
		},
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *genericOAuth2Provider) AuthURL(redirectURI, state, codeChallenge string) string {
	cfg := p.oauthCfg
	cfg.RedirectURL = redirectURI
	opts := make([]oauth2.AuthCodeOption, 0, 2)
	if p.cfg.SupportsPKCE(false) && codeChallenge != "" {
		opts = append(opts,
			oauth2.SetAuthURLParam("code_challenge", codeChallenge),
			oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		)
	}
	return cfg.AuthCodeURL(state, opts...)
}

func (p *genericOAuth2Provider) Exchange(ctx context.Context, code, redirectURI, codeVerifier string) (*ExternalUser, error) {
	cfg := p.oauthCfg
	cfg.RedirectURL = redirectURI
	var opts []oauth2.AuthCodeOption
	if p.cfg.SupportsPKCE(false) && codeVerifier != "" {
		opts = append(opts, oauth2.SetAuthURLParam("code_verifier", codeVerifier))
	}
	tok, err := cfg.Exchange(ctx, code, opts...)
	if err != nil {
		return nil, fmt.Errorf("connector: exchange oauth2 code: %w", err)
	}
	claims, err := fetchJSONMap(ctx, p.httpClient, p.cfg.UserInfoEndpoint, tok.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("connector: fetch oauth2 userinfo: %w", err)
	}
	return mapExternalUser(p.cfg, "", claims)
}

func mapExternalUser(cfg SocialConfig, fallbackSub string, claims map[string]any) (*ExternalUser, error) {
	sub := firstNonEmpty(stringClaim(claims, pickClaimName(cfg.UserIDClaim, "sub")), stringClaim(claims, "id"), fallbackSub)
	if sub == "" {
		return nil, errors.New("connector: provider userinfo missing subject identifier")
	}
	email := strings.TrimSpace(stringClaim(claims, pickClaimName(cfg.EmailClaim, "email")))
	// Security rule: set EmailVerified=true only when the claim is an explicit boolean true; never infer from missing values or strings.
	verifiedClaim := pickClaimName(cfg.EmailVerifiedClaim, "email_verified")
	verified := false
	if b, ok := claims[verifiedClaim].(bool); ok && b && email != "" {
		verified = true
	}
	name := firstNonEmpty(stringClaim(claims, pickClaimName(cfg.NameClaim, "name")), stringClaim(claims, "preferred_username"), email)
	avatar := firstNonEmpty(stringClaim(claims, pickClaimName(cfg.AvatarClaim, "picture")), stringClaim(claims, "avatar_url"))
	return &ExternalUser{
		ProviderUserID: sub,
		Email:          email,
		EmailVerified:  verified,
		Name:           name,
		AvatarURL:      avatar,
		Raw:            claims,
	}, nil
}

func fetchJSONMap(ctx context.Context, client *http.Client, endpoint, accessToken string) (map[string]any, error) {
	if _, err := url.ParseRequestURI(endpoint); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func splitScopes(raw string, fallback []string) []string {
	fields := strings.Fields(strings.TrimSpace(raw))
	if len(fields) == 0 {
		return fallback
	}
	return fields
}

func pickClaimName(custom, fallback string) string {
	if s := strings.TrimSpace(custom); s != "" {
		return s
	}
	return fallback
}

func stringClaim(m map[string]any, key string) string {
	if m == nil || key == "" {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return strconv.FormatInt(int64(val), 10)
	case json.Number:
		return val.String()
	default:
		return fmt.Sprintf("%v", val)
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}
