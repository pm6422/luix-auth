// Package management implements the :3012 Management API (/api/v1/*) with dual authentication: admin session cookies and M2M at+jwt.
package management

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/api/admin"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/service"
)

type authPrincipalCtxKey struct{}

// Principal represents the authenticated caller identity (admin session or M2M application).
type Principal struct {
	Kind string // "admin" | "m2m"
	ID   string // admin_users.id or applications.id
}

// PrincipalFromContext retrieves the authenticated caller identity from the request context.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(authPrincipalCtxKey{}).(Principal)
	return p, ok
}

// AuthMiddleware implements dual authentication:
//  1. If Authorization: Bearer <token> is present:
//     - Verifies the JOSE typ header ("at+jwt" or "JWT") and signing algorithm (ES384 only);
//     - Verifies the signature against active + previous public keys (JWKS);
//     - Strictly checks iss, exp, and nbf (returns 401 on invalid issuer, signature, or expiry);
//     - Strictly checks aud == managementIndicator and scope contains "all" (returns 403 otherwise).
//  2. Otherwise verifies an active, enabled admin ID in adminSession:
//     - Enforces same-origin Origin/Referer checks (CSRF protection) on mutating requests (POST/PUT/PATCH/DELETE).
func (s *Server) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authz := strings.TrimSpace(r.Header.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
			tokenStr := strings.TrimSpace(authz[7:])
			principal, status, code, msg := s.verifyBearerM2MToken(r.Context(), tokenStr)
			if status != 0 {
				web.WriteError(w, status, code, msg)
				return
			}
			ctx := context.WithValue(r.Context(), authPrincipalCtxKey{}, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		// Cookie session authentication path
		adminID := s.adminSession.GetString(r.Context(), auth.SessionKeyAdminUserID)
		if adminID == "" {
			web.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			return
		}
		if isMutatingMethod(r.Method) && !admin.IsSameOriginRequest(r, s.adminEndpoint) {
			web.WriteError(w, http.StatusForbidden, "CSRF_REJECTED", "Cross-origin state-changing request rejected")
			return
		}
		admins, err := s.admins.ListAdmins(r.Context())
		if err != nil {
			web.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify administrator")
			return
		}
		found := false
		for _, a := range admins {
			if a.ID == adminID && a.Enabled {
				found = true
				break
			}
		}
		if !found {
			_ = s.adminSession.Destroy(r.Context())
			web.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Administrator session invalid")
			return
		}
		ctx := context.WithValue(r.Context(), authPrincipalCtxKey{}, Principal{Kind: "admin", ID: adminID})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) verifyBearerM2MToken(ctx context.Context, rawToken string) (Principal, int, string, string) {
	if rawToken == "" {
		return Principal{}, http.StatusUnauthorized, "INVALID_TOKEN", "Empty bearer token"
	}
	jwsObj, err := jose.ParseSigned(rawToken, []jose.SignatureAlgorithm{jose.ES384})
	if err != nil || len(jwsObj.Signatures) == 0 {
		return Principal{}, http.StatusUnauthorized, "INVALID_TOKEN", "Malformed or unsupported JWT algorithm"
	}
	hdr := jwsObj.Signatures[0].Header
	typVal, _ := hdr.ExtraHeaders["typ"].(string)
	if typVal != "" && !strings.EqualFold(typVal, "at+jwt") && !strings.EqualFold(typVal, "JWT") {
		return Principal{}, http.StatusUnauthorized, "INVALID_TOKEN", "Unsupported JWT type"
	}

	jwks, err := s.keys.ListPublicJWKs(ctx)
	if err != nil || len(jwks) == 0 {
		return Principal{}, http.StatusInternalServerError, "KEY_ERROR", "Failed to load verification keys"
	}

	var payload []byte
	verified := false
	for _, k := range jwks {
		if hdr.KeyID != "" && k.KeyID != "" && k.KeyID != hdr.KeyID {
			continue
		}
		ecPub, ok := k.Key.(*ecdsa.PublicKey)
		if !ok {
			continue
		}
		if p, vErr := jwsObj.Verify(ecPub); vErr == nil {
			payload = p
			verified = true
			break
		}
	}
	if !verified {
		return Principal{}, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid JWT signature"
	}

	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Principal{}, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid JWT payload"
	}

	// Validate iss and time window
	iss, _ := claims["iss"].(string)
	if strings.TrimRight(iss, "/") != strings.TrimRight(s.issuer, "/") {
		return Principal{}, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid JWT issuer"
	}
	now := time.Now().UTC().Unix()
	exp, ok := asInt64(claims["exp"])
	if !ok || exp <= now {
		return Principal{}, http.StatusUnauthorized, "INVALID_TOKEN", "JWT has expired"
	}
	if nbf, hasNbf := asInt64(claims["nbf"]); hasNbf && nbf > now+60 {
		return Principal{}, http.StatusUnauthorized, "INVALID_TOKEN", "JWT is not yet valid"
	}

	// Require aud to contain the built-in Management API indicator; return 403 otherwise
	if !audienceContains(claims["aud"], s.mgmtIndicator) {
		return Principal{}, http.StatusForbidden, "INSUFFICIENT_AUDIENCE", "Token audience does not match Management API"
	}

	// Require scope to contain all; return 403 otherwise
	scopeStr, _ := claims["scope"].(string)
	if !hasScope(scopeStr, service.BuiltinManagementAPIScopeAll) {
		return Principal{}, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Token lacks required 'all' scope"
	}

	sub, _ := claims["sub"].(string)
	if sub == "" {
		sub, _ = claims["client_id"].(string)
	}
	return Principal{Kind: "m2m", ID: sub}, 0, "", ""
}

func audienceContains(aud any, target string) bool {
	target = strings.TrimRight(strings.TrimSpace(target), "/")
	switch v := aud.(type) {
	case string:
		return strings.TrimRight(strings.TrimSpace(v), "/") == target
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimRight(strings.TrimSpace(s), "/") == target {
				return true
			}
		}
	}
	return false
}

func hasScope(scopeStr, required string) bool {
	for _, s := range strings.Fields(scopeStr) {
		if s == required {
			return true
		}
	}
	return false
}

func asInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case json.Number:
		parsed, err := n.Int64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		web.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, service.ErrConflict):
		web.WriteError(w, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, service.ErrInvalidInput):
		web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, service.ErrAccountDisabled):
		web.WriteError(w, http.StatusForbidden, "ACCOUNT_DISABLED", err.Error())
	case errors.Is(err, service.ErrSignUpDisabled):
		web.WriteError(w, http.StatusForbidden, "SIGN_UP_DISABLED", err.Error())
	default:
		web.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}
