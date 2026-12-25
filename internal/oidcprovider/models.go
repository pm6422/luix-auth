package oidcprovider

import (
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/zitadel/oidc/v3/pkg/oidc"
)

// AuthRequest adapts db.OidcAuthRequest to op.AuthRequest and op.IDTokenRequest.
type AuthRequest struct {
	row           db.OidcAuthRequest
	tokenFamilyID string
}

// NewAuthRequest wraps a database auth request record and an optional token family ID.
func NewAuthRequest(row db.OidcAuthRequest, tokenFamilyID string) *AuthRequest {
	return &AuthRequest{row: row, tokenFamilyID: tokenFamilyID}
}

// Row returns the underlying database row.
func (a *AuthRequest) Row() db.OidcAuthRequest { return a.row }

// TokenFamilyID returns the token family ID bound to this authorization code (for replay detection and cascade revocation).
func (a *AuthRequest) TokenFamilyID() string { return a.tokenFamilyID }

func (a *AuthRequest) GetID() string                  { return a.row.ID }
func (a *AuthRequest) GetACR() string                 { return "" }
func (a *AuthRequest) GetAMR() []string               { return a.row.Amr }
func (a *AuthRequest) GetClientID() string            { return a.row.ApplicationID }
func (a *AuthRequest) GetNonce() string               { return a.row.Nonce }
func (a *AuthRequest) GetRedirectURI() string         { return a.row.RedirectUri }
func (a *AuthRequest) GetState() string               { return a.row.State }
func (a *AuthRequest) GetScopes() []string            { return a.row.Scopes }
func (a *AuthRequest) GetResponseType() oidc.ResponseType {
	return oidc.ResponseType(a.row.ResponseType)
}
func (a *AuthRequest) GetResponseMode() oidc.ResponseMode {
	return oidc.ResponseMode(a.row.ResponseMode)
}
func (a *AuthRequest) GetAudience() []string {
	aud := []string{a.row.ApplicationID}
	return append(aud, a.row.Resources...)
}
func (a *AuthRequest) GetAuthTime() time.Time {
	if a.row.AuthTime != nil {
		return *a.row.AuthTime
	}
	return time.Time{}
}
func (a *AuthRequest) GetCodeChallenge() *oidc.CodeChallenge {
	if a.row.CodeChallenge == "" {
		return nil
	}
	return &oidc.CodeChallenge{
		Challenge: a.row.CodeChallenge,
		Method:    oidc.CodeChallengeMethod(a.row.CodeChallengeMethod),
	}
}
func (a *AuthRequest) GetSubject() string {
	if a.row.UserID != nil {
		return *a.row.UserID
	}
	return ""
}
func (a *AuthRequest) Done() bool {
	return a.row.DoneAt != nil
}

// RefreshTokenReq adapts db.OidcToken to op.RefreshTokenRequest and op.IDTokenRequest.
type RefreshTokenReq struct {
	row    db.OidcToken
	scopes []string
}

// NewRefreshTokenReq constructs a refresh token request context.
func NewRefreshTokenReq(row db.OidcToken) *RefreshTokenReq {
	cp := make([]string, len(row.Scopes))
	copy(cp, row.Scopes)
	return &RefreshTokenReq{row: row, scopes: cp}
}

// Row returns the original refresh token database record.
func (r *RefreshTokenReq) Row() db.OidcToken { return r.row }

func (r *RefreshTokenReq) GetAMR() []string { return r.row.Amr }
func (r *RefreshTokenReq) GetAudience() []string {
	aud := []string{r.row.ApplicationID}
	return append(aud, r.row.Resources...)
}
func (r *RefreshTokenReq) GetAuthTime() time.Time {
	if r.row.AuthTime != nil {
		return *r.row.AuthTime
	}
	return time.Time{}
}
func (r *RefreshTokenReq) GetClientID() string { return r.row.ApplicationID }
func (r *RefreshTokenReq) GetScopes() []string { return r.scopes }
func (r *RefreshTokenReq) GetSubject() string {
	if r.row.UserID != nil {
		return *r.row.UserID
	}
	return ""
}
func (r *RefreshTokenReq) SetCurrentScopes(scopes []string) {
	r.scopes = scopes
}

// ClientCredentialsReq adapts an M2M client_credentials request to op.TokenRequest.
type ClientCredentialsReq struct {
	clientID string
	scopes   []string
	audience []string
}

func (c *ClientCredentialsReq) GetSubject() string    { return c.clientID }
func (c *ClientCredentialsReq) GetAudience() []string { return c.audience }
func (c *ClientCredentialsReq) GetScopes() []string   { return c.scopes }

// SigningKeyAdapter adapts service.ActiveSigningKey to op.SigningKey.
type SigningKeyAdapter struct {
	key *service.ActiveSigningKey
}

func (k SigningKeyAdapter) SignatureAlgorithm() jose.SignatureAlgorithm {
	return jose.SignatureAlgorithm(k.key.Alg)
}
func (k SigningKeyAdapter) Key() any   { return k.key.PrivateKey }
func (k SigningKeyAdapter) ID() string { return k.key.KID }

// PublicKeyAdapter adapts jose.JSONWebKey to op.Key (exposed via /oidc/jwks).
type PublicKeyAdapter struct {
	jwk jose.JSONWebKey
}

func (k PublicKeyAdapter) ID() string { return k.jwk.KeyID }
func (k PublicKeyAdapter) Algorithm() jose.SignatureAlgorithm {
	return jose.SignatureAlgorithm(k.jwk.Algorithm)
}
func (k PublicKeyAdapter) Use() string {
	if k.jwk.Use == "" {
		return "sig"
	}
	return k.jwk.Use
}
func (k PublicKeyAdapter) Key() any { return k.jwk.Key }
