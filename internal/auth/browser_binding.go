package auth

import (
	"context"
	"net/http"

	"github.com/pm6422/luix-passport/internal/crypto"
)

// InteractionCookieName is the HttpOnly cookie binding an OIDC auth request to the originating browser.
// Security: mitigates Login CSRF and auth-request hijacking (attacker sending their login link to a victim to steal auth codes).
const InteractionCookieName = "luix_passport_interaction"

type browserBindingCtxKey struct{}

// EnsureBrowserBinding reads the current browser-binding cookie, or generates a high-entropy one and sets it on the response.
// Returns the SHA-256 hex hash of the raw cookie value for storage in oidc_auth_requests.browser_binding_hash.
func EnsureBrowserBinding(w http.ResponseWriter, r *http.Request, secureCookies bool) (string, error) {
	if c, err := r.Cookie(InteractionCookieName); err == nil && c.Value != "" {
		return crypto.SHA256Hex(c.Value), nil
	}
	raw, err := crypto.RandomToken(32)
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     InteractionCookieName,
		Value:    raw,
		Path:     "/",
		MaxAge:   1800,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secureCookies,
	})
	return crypto.SHA256Hex(raw), nil
}

// VerifyBrowserBinding checks in constant time that the request cookie matches the auth request's bound hash.
func VerifyBrowserBinding(r *http.Request, expectedHash string) bool {
	if expectedHash == "" {
		return false
	}
	c, err := r.Cookie(InteractionCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	return crypto.VerifySHA256Hex(c.Value, expectedHash)
}

// WithBrowserBindingHash stores the interaction browser-binding cookie hash in the request context.
func WithBrowserBindingHash(ctx context.Context, hash string) context.Context {
	return context.WithValue(ctx, browserBindingCtxKey{}, hash)
}

// BrowserBindingHashFromContext retrieves the interaction browser-binding cookie hash from the request context.
func BrowserBindingHashFromContext(ctx context.Context) string {
	v, _ := ctx.Value(browserBindingCtxKey{}).(string)
	return v
}
