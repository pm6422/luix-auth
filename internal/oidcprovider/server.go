package oidcprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/go-jose/go-jose/v4"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/config"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/rs/cors"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
	"golang.org/x/text/language"
)

// Server embeds *op.LegacyServer and overrides 3 key protocol points not fully covered by the library:
//  1. CodeExchange: enforces PKCE for confidential clients as well (preventing downgrade bypass) and issues at+jwt for RFC 8707 resource.
//  2. ClientCredentialsExchange: implements RFC 8707 resource validation, M2M role scope intersection, and RFC 9068 typ=at+jwt issuance.
//  3. RefreshToken: re-issues at+jwt when the original grant includes a resource.
type Server struct {
	*op.LegacyServer
	issuer string
	apps   *service.ApplicationService
	rbac   *service.RBACService
	keys   *service.KeyService
}

// Runtime bundles the full OIDC HTTP handler mounted at :3011 /oidc and its underlying provider references.
type Runtime struct {
	Provider *op.Provider
	Storage  *Storage
	Handler  http.Handler
}

// NewRuntime assembles the OIDC Provider Runtime matching Logto path conventions and Luix client compatibility requirements.
func NewRuntime(
	cfg config.Config,
	storage *Storage,
	apps *service.ApplicationService,
	rbac *service.RBACService,
	keys *service.KeyService,
	ssoManager *scs.SessionManager,
) (*Runtime, error) {
	cryptoKeyBytes, err := crypto.DeriveKey(cfg.AppSecretKey, "oidc-access-token-crypto", 32)
	if err != nil {
		return nil, err
	}
	var cryptoKey [32]byte
	copy(cryptoKey[:], cryptoKeyBytes)

	opCfg := &op.Config{
		CryptoKey:             cryptoKey,
		CryptoKeyId:           "luix-passport-at",
		CodeMethodS256:        true,
		AuthMethodPost:        true,
		GrantTypeRefreshToken: true,
		SupportedUILocales:    []language.Tag{language.SimplifiedChinese, language.English},
		SupportedScopes: []string{
			oidc.ScopeOpenID,
			oidc.ScopeProfile,
			oidc.ScopeEmail,
			oidc.ScopePhone,
			oidc.ScopeOfflineAccess,
			"roles",
			"custom_data",
			"identities",
		},
		SupportedClaims: []string{
			"sub", "name", "preferred_username", "username", "picture",
			"email", "email_verified", "phone_number", "phone_number_verified",
			"created_at", "roles", "custom_data", "identities",
		},
	}

	opOpts := []op.Option{
		// The library only accepts RS256/ES256/PS256 by default; ES384 must be added explicitly or RP-Logout will reject id_token_hint.
		op.WithIDTokenHintVerifierOpts(op.WithSupportedIDTokenHintSigningAlgorithms("ES384", "RS256")),
		op.WithAccessTokenVerifierOpts(op.WithSupportedAccessTokenSigningAlgorithms("ES384", "RS256")),
	}
	if strings.HasPrefix(cfg.IssuerURI(), "http://") {
		opOpts = append(opOpts, op.WithAllowInsecure())
	}

	provider, err := op.NewOpenIDProvider(cfg.IssuerURI(), opCfg, storage, opOpts...)
	if err != nil {
		return nil, fmt.Errorf("oidcprovider: init openid provider: %w", err)
	}

	// Match Logto /oidc/* endpoint paths exactly so existing applications require no path changes.
	endpoints := op.Endpoints{
		Authorization: op.NewEndpoint("auth"),
		Token:         op.NewEndpoint("token"),
		Userinfo:      op.NewEndpoint("me"),
		EndSession:    op.NewEndpoint("session/end"),
		JwksURI:       op.NewEndpoint("jwks"),
		Revocation:    op.NewEndpoint("token/revocation"),
		Introspection: op.NewEndpoint("token/introspection"),
	}

	srv := &Server{
		LegacyServer: op.NewLegacyServer(provider, endpoints),
		issuer:       cfg.IssuerURI(),
		apps:         apps,
		rbac:         rbac,
		keys:         keys,
	}

	// Security guard: enforce the originating browser's interaction binding cookie before executing /oidc/auth/callback.
	callbackHandler := func(w http.ResponseWriter, r *http.Request) {
		authReqID := strings.TrimSpace(r.URL.Query().Get("id"))
		if authReqID == "" {
			http.Error(w, "missing auth request id", http.StatusBadRequest)
			return
		}
		reqObj, err := storage.AuthRequestByID(r.Context(), authReqID)
		if err != nil {
			http.Error(w, "invalid or expired auth request", http.StatusBadRequest)
			return
		}
		ar := reqObj.(*AuthRequest)
		if !auth.VerifyBrowserBinding(r, ar.Row().BrowserBindingHash) {
			http.Error(w, "browser binding mismatch", http.StatusForbidden)
			return
		}
		op.AuthorizeCallback(w, r, provider)
	}

	// Override the library's unsafe default CORS config ("any origin + credentials") to allow only registered SPA origins.
	corsOpts := &cors.Options{
		AllowOriginRequestFunc: func(r *http.Request, origin string) bool {
			return apps.IsCORSOriginAllowed(r.Context(), origin)
		},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "Accept"},
		AllowCredentials: true,
		MaxAge:           300,
	}

	innerHandler := op.RegisterLegacyServer(srv, callbackHandler, op.WithServerCORSOptions(corsOpts))

	// Lightweight outer middleware:
	//   - /auth: issues the browser interaction binding cookie and forwards RFC 8707 resource query params;
	//   - /session/end: injects the current SSO session ID so TerminateSessionFromRequest can revoke it and destroy the cookie.
	// Note: chi r.Mount("/oidc", ...) preserves r.URL.Path as "/oidc/auth", so handle paths with and without the /oidc prefix.
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimSuffix(r.URL.Path, "/")
		switch {
		case p == "/auth" || p == "/oidc/auth":
			bindingHash, err := auth.EnsureBrowserBinding(w, r, cfg.SecureCookies)
			if err != nil {
				http.Error(w, "failed to establish interaction binding", http.StatusInternalServerError)
				return
			}
			ctx := WithBrowserBinding(r.Context(), bindingHash)
			if resList := r.URL.Query()["resource"]; len(resList) > 0 {
				ctx = WithResources(ctx, resList)
			}
			innerHandler.ServeHTTP(w, r.WithContext(ctx))
			return
		case p == "/session/end" || p == "/oidc/session/end":
			ctx := r.Context()
			if ssoManager != nil {
				if sid := ssoManager.GetString(ctx, auth.SessionKeyUserSessionID); sid != "" {
					ctx = WithSSOSessionID(ctx, sid)
					_ = ssoManager.Destroy(ctx)
				}
			}
			innerHandler.ServeHTTP(w, r.WithContext(ctx))
			return
		default:
			innerHandler.ServeHTTP(w, r)
		}
	})

	return &Runtime{
		Provider: provider,
		Storage:  storage,
		Handler:  wrapped,
	}, nil
}

// CodeExchange overrides the authorization code exchange flow:
//  1. Even for confidential clients, if the auth request included code_challenge, code_verifier is strictly required (preventing PKCE downgrade);
//  2. If the auth request includes a registered RFC 8707 resource, issue an RFC 9068 at+jwt as the access token.
func (s *Server) CodeExchange(ctx context.Context, r *op.ClientRequest[oidc.AccessTokenRequest]) (*op.Response, error) {
	authReq, err := op.AuthRequestByCode(ctx, s.Provider().Storage(), r.Data.Code)
	if err != nil {
		return nil, err
	}
	// PKCE downgrade protection: require code_verifier whenever a challenge was sent, regardless of client type.
	if cc := authReq.GetCodeChallenge(); cc != nil && cc.Challenge != "" {
		if err = op.AuthorizeCodeChallenge(r.Data.CodeVerifier, cc); err != nil {
			return nil, err
		}
	}
	if r.Client.GetID() != authReq.GetClientID() {
		return nil, oidc.ErrInvalidGrant()
	}
	if r.Data.RedirectURI != authReq.GetRedirectURI() {
		return nil, oidc.ErrInvalidGrant().WithDescription("redirect_uri does not correspond")
	}
	resp, err := op.CreateTokenResponse(ctx, authReq, r.Client, s.Provider(), true, r.Data.Code, "")
	if err != nil {
		return nil, err
	}

	if ar, ok := authReq.(*AuthRequest); ok && len(ar.Row().Resources) == 1 {
		res, rErr := s.rbac.GetResourceByIndicator(ctx, ar.Row().Resources[0])
		if rErr == nil {
			jwtTok, ttlSec, mErr := s.mintAtJWT(ctx, r.Client.GetID(), authReq.GetSubject(), res.Indicator, authReq.GetScopes(), res.AccessTokenTtlSec)
			if mErr == nil {
				resp.AccessToken = jwtTok
				resp.ExpiresIn = uint64(ttlSec)
			}
		}
	}
	return op.NewResponse(resp), nil
}

// ClientCredentialsExchange overrides the M2M token exchange flow:
//   - Validates RFC 8707 resource strictly (exactly 1 registered resource in api_resources);
//   - Intersects requested scopes with permissions granted to the M2M app via roles (unauthorized scopes are stripped; an empty intersection still issues a token without scope);
//   - Issues an RFC 9068 access token signed with ES384 and JOSE header typ="at+jwt".
func (s *Server) ClientCredentialsExchange(ctx context.Context, r *op.ClientRequest[oidc.ClientCredentialsRequest]) (*op.Response, error) {
	resources := r.Form["resource"]
	if len(resources) != 1 || strings.TrimSpace(resources[0]) == "" {
		return nil, oidc.ErrInvalidTarget().WithDescription("exactly one registered resource parameter is required")
	}
	indicator := strings.TrimSpace(resources[0])
	res, err := s.rbac.GetResourceByIndicator(ctx, indicator)
	if err != nil {
		return nil, oidc.ErrInvalidTarget().WithDescription("resource is not registered")
	}

	allowedScopes, err := s.rbac.ListAllowedScopesForAppAndResource(ctx, r.Client.GetID(), res.Indicator)
	if err != nil {
		return nil, oidc.ErrServerError().WithParent(err)
	}
	granted := intersectScopes(r.Data.Scope, allowedScopes)

	tokenStr, ttlSec, err := s.mintAtJWT(ctx, r.Client.GetID(), r.Client.GetID(), res.Indicator, granted, res.AccessTokenTtlSec)
	if err != nil {
		return nil, oidc.ErrServerError().WithParent(err)
	}
	return op.NewResponse(&oidc.AccessTokenResponse{
		AccessToken: tokenStr,
		TokenType:   oidc.BearerToken,
		ExpiresIn:   uint64(ttlSec),
		Scope:       granted,
	}), nil
}

// mintAtJWT signs an RFC 9068 (typ: at+jwt) access token with the active ES384 private key.
func (s *Server) mintAtJWT(ctx context.Context, clientID, subject, audience string, scopes []string, ttlSec int32) (string, int32, error) {
	if ttlSec <= 0 {
		ttlSec = 3600
	}
	activeKey, err := s.keys.GetActiveSigningKey(ctx)
	if err != nil {
		return "", 0, err
	}
	signerOpts := (&jose.SignerOptions{}).WithType("at+jwt").WithHeader("kid", activeKey.KID)
	signer, err := jose.NewSigner(jose.SigningKey{
		Algorithm: jose.ES384,
		Key:       activeKey.PrivateKey,
	}, signerOpts)
	if err != nil {
		return "", 0, fmt.Errorf("oidcprovider: init at+jwt signer: %w", err)
	}

	now := time.Now().UTC()
	jti, err := crypto.RandomToken(32)
	if err != nil {
		return "", 0, err
	}
	claims := map[string]any{
		"iss":       s.issuer,
		"sub":       subject,
		"client_id": clientID,
		"aud":       audience,
		"iat":       now.Unix(),
		"exp":       now.Add(time.Duration(ttlSec) * time.Second).Unix(),
		"jti":       jti,
	}
	if len(scopes) > 0 {
		claims["scope"] = strings.Join(scopes, " ")
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", 0, err
	}
	jws, err := signer.Sign(payload)
	if err != nil {
		return "", 0, err
	}
	compact, err := jws.CompactSerialize()
	if err != nil {
		return "", 0, err
	}
	return compact, ttlSec, nil
}

func intersectScopes(requested, allowed []string) []string {
	if len(requested) == 0 || len(allowed) == 0 {
		return []string{}
	}
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, a := range allowed {
		allowedSet[a] = struct{}{}
	}
	out := make([]string, 0, len(requested))
	seen := make(map[string]struct{}, len(requested))
	for _, req := range requested {
		if _, ok := allowedSet[req]; ok {
			if _, dup := seen[req]; !dup {
				seen[req] = struct{}{}
				out = append(out, req)
			}
		}
	}
	return out
}
