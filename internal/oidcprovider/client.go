// Package oidcprovider implements a Logto-compatible OIDC / OAuth 2.1 provider based on github.com/zitadel/oidc/v3 (v3.56.0).
// It adapts PostgreSQL 18 via Storage and overrides op.LegacyServer to add RFC 8707 resource, RFC 9068 at+jwt,
// and PKCE downgrade protection for confidential clients.
package oidcprovider

import (
	"strings"
	"time"

	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
)

// Client adapts a database applications record to the zitadel/oidc/v3 op.Client interface.
type Client struct {
	app db.Application
}

// NewClient constructs an op.Client adapter.
func NewClient(app db.Application) *Client {
	return &Client{app: app}
}

// App returns the underlying application database model.
func (c *Client) App() db.Application {
	return c.app
}

// GetID returns the OIDC client_id.
func (c *Client) GetID() string {
	return c.app.ID
}

// RedirectURIs returns the exact-match callback URI list.
func (c *Client) RedirectURIs() []string {
	return c.app.RedirectUris
}

// PostLogoutRedirectURIs returns the allowed post-logout redirect URI list.
func (c *Client) PostLogoutRedirectURIs() []string {
	return c.app.PostLogoutRedirectUris
}

// ApplicationType maps the application type to the standard OIDC classification.
func (c *Client) ApplicationType() op.ApplicationType {
	switch c.app.Type {
	case service.AppTypeSPA:
		return op.ApplicationTypeUserAgent
	case service.AppTypeNative:
		return op.ApplicationTypeNative
	default:
		return op.ApplicationTypeWeb
	}
}

// AuthMethod returns the client authentication method: none for public clients (SPA/Native),
// and Basic for confidential clients (with POST enabled globally).
func (c *Client) AuthMethod() oidc.AuthMethod {
	switch c.app.Type {
	case service.AppTypeSPA, service.AppTypeNative:
		return oidc.AuthMethodNone
	default:
		return oidc.AuthMethodBasic
	}
}

// ResponseTypes returns the allowed response types.
func (c *Client) ResponseTypes() []oidc.ResponseType {
	if c.app.Type == service.AppTypeM2M {
		return []oidc.ResponseType{}
	}
	return []oidc.ResponseType{oidc.ResponseTypeCode}
}

// GrantTypes returns the allowed OAuth 2.0 grant types.
func (c *Client) GrantTypes() []oidc.GrantType {
	if c.app.Type == service.AppTypeM2M {
		return []oidc.GrantType{oidc.GrantTypeClientCredentials}
	}
	return []oidc.GrantType{oidc.GrantTypeCode, oidc.GrantTypeRefreshToken}
}

// LoginURL returns our custom SSO interaction entry point, which checks the SSO session,
// prompt=none/login, and application access control rules.
func (c *Client) LoginURL(authRequestID string) string {
	return "/interaction/" + authRequestID
}

// AccessTokenType defaults to opaque access tokens (requests carrying a resource parameter mint RFC 9068 at+jwt in server.go).
func (c *Client) AccessTokenType() op.AccessTokenType {
	return op.AccessTokenTypeBearer
}

// IDTokenLifetime returns the configured ID Token lifetime for this application.
func (c *Client) IDTokenLifetime() time.Duration {
	if c.app.IDTokenTtlSec <= 0 {
		return time.Hour
	}
	return time.Duration(c.app.IDTokenTtlSec) * time.Second
}

// DevMode returns true when the application registers an http://localhost or http://127.0.0.1 redirect URI,
// allowing local dev SPAs to use HTTP callbacks without relaxing HTTPS enforcement for production domains.
func (c *Client) DevMode() bool {
	for _, uri := range c.app.RedirectUris {
		u := strings.ToLower(strings.TrimSpace(uri))
		if strings.HasPrefix(u, "http://localhost") || strings.HasPrefix(u, "http://127.0.0.1") {
			return true
		}
	}
	return false
}

// RestrictAdditionalIdTokenScopes keeps all custom additional scopes (actual claim emission is controlled by custom_jwt_config).
func (c *Client) RestrictAdditionalIdTokenScopes() func(scopes []string) []string {
	return func(scopes []string) []string { return scopes }
}

// RestrictAdditionalAccessTokenScopes keeps all additional scopes.
func (c *Client) RestrictAdditionalAccessTokenScopes() func(scopes []string) []string {
	return func(scopes []string) []string { return scopes }
}

// IsScopeAllowed allows standard OIDC scopes and Logto extension scopes (such as roles, custom_data, identities).
func (c *Client) IsScopeAllowed(scope string) bool {
	switch scope {
	case oidc.ScopeOpenID,
		oidc.ScopeProfile,
		oidc.ScopeEmail,
		oidc.ScopePhone,
		oidc.ScopeAddress,
		oidc.ScopeOfflineAccess,
		"roles",
		"custom_data",
		"identities":
		return true
	default:
		return false
	}
}

// IDTokenUserinfoClaimsAssertion must return true; otherwise zitadel/oidc/v3 omits email/email_verified/profile
// from the ID Token and serves them only from UserInfo, breaking login verification in luix-go and luix-spring-boot.
func (c *Client) IDTokenUserinfoClaimsAssertion() bool {
	return true
}

// ClockSkew returns the allowed clock skew.
func (c *Client) ClockSkew() time.Duration {
	return 0
}
