// Package admin implements the :3012 admin console authentication API and same-origin CSRF middleware.
package admin

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/service"
)

// Handler holds dependencies for the admin console authentication handlers.
type Handler struct {
	admins        *service.AdminService
	audit         *service.AuditService
	adminSession  *scs.SessionManager
	adminEndpoint string
	trustProxy    bool
}

// NewHandler creates an admin console authentication HTTP handler.
func NewHandler(
	admins *service.AdminService,
	adminSession *scs.SessionManager,
	adminEndpoint string,
	trustProxy bool,
) *Handler {
	return &Handler{
		admins:        admins,
		adminSession:  adminSession,
		adminEndpoint: strings.TrimRight(strings.TrimSpace(adminEndpoint), "/"),
		trustProxy:    trustProxy,
	}
}

// WithAudit attaches the audit logging service for administrator sign-in events.
func (h *Handler) WithAudit(audit *service.AuditService) *Handler {
	h.audit = audit
	return h
}

// RegisterRoutes registers administrator login, logout, and current-session routes (mounted on :3012).
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/api/admin/auth/login", h.HandleLogin)
	r.Post("/api/admin/auth/logout", h.HandleLogout)
	r.Get("/api/admin/auth/me", h.HandleMe)
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// HandleLogin verifies administrator credentials, rotates the scs session ID on success, and stores it in admin_sessions.
func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if !IsSameOriginRequest(r, h.adminEndpoint) {
		web.WriteError(w, http.StatusForbidden, "CSRF_REJECTED", "Cross-origin state-changing request rejected")
		return
	}
	var body loginRequest
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	ip := auth.ClientIP(r, h.trustProxy)
	adm, err := h.admins.Authenticate(r.Context(), body.Username, body.Password, ip)
	if err != nil {
		reason := "invalid_credentials"
		switch {
		case errors.Is(err, service.ErrAccountLocked):
			reason = "account_locked"
			web.WriteError(w, http.StatusTooManyRequests, "ACCOUNT_LOCKED", "Too many failed attempts; please try again later")
		case errors.Is(err, service.ErrAccountDisabled):
			reason = "account_disabled"
			web.WriteError(w, http.StatusForbidden, "ACCOUNT_DISABLED", "Administrator account is disabled")
		default:
			web.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid username or password")
		}
		if h.audit != nil {
			h.audit.Record(r.Context(), service.AuditEntry{
				EventKey:  service.AuditEventAdminSignIn,
				Result:    service.AuditResultFailed,
				ActorType: service.AuditActorAdmin,
				IPAddress: ip,
				UserAgent: r.UserAgent(),
				Payload:   map[string]any{"username": strings.TrimSpace(body.Username), "reason": reason},
			})
		}
		return
	}
	if err := h.adminSession.RenewToken(r.Context()); err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SESSION_ERROR", "Failed to create administrator session")
		return
	}
	h.adminSession.Put(r.Context(), auth.SessionKeyAdminUserID, adm.ID)
	if h.audit != nil {
		h.audit.Record(r.Context(), service.AuditEntry{
			EventKey:  service.AuditEventAdminSignIn,
			Result:    service.AuditResultSuccess,
			ActorType: service.AuditActorAdmin,
			ActorID:   adm.ID,
			IPAddress: ip,
			UserAgent: r.UserAgent(),
			Payload:   map[string]any{"username": adm.Username},
		})
	}
	web.WriteJSON(w, http.StatusOK, adm)
}

// HandleLogout destroys the current administrator session and clears the cookie.
func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if !IsSameOriginRequest(r, h.adminEndpoint) {
		web.WriteError(w, http.StatusForbidden, "CSRF_REJECTED", "Cross-origin state-changing request rejected")
		return
	}
	if err := h.adminSession.Destroy(r.Context()); err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SESSION_ERROR", "Failed to destroy administrator session")
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// HandleMe returns the currently signed-in administrator (or 401 if unauthenticated or disabled).
func (h *Handler) HandleMe(w http.ResponseWriter, r *http.Request) {
	adminID := h.adminSession.GetString(r.Context(), auth.SessionKeyAdminUserID)
	if adminID == "" {
		web.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Administrator login required")
		return
	}
	list, err := h.admins.ListAdmins(r.Context())
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load administrator")
		return
	}
	for _, a := range list {
		if a.ID == adminID {
			if !a.Enabled {
				_ = h.adminSession.Destroy(r.Context())
				web.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Administrator account disabled")
				return
			}
			web.WriteJSON(w, http.StatusOK, a)
			return
		}
	}
	_ = h.adminSession.Destroy(r.Context())
	web.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Administrator session invalid")
}

// RequireSameOriginCSRF enforces Origin/Referer checks on cookie-authenticated mutating requests (POST/PUT/PATCH/DELETE)
// to protect the admin console API against CSRF attacks.
func RequireSameOriginCSRF(adminEndpoint string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isMutatingMethod(r.Method) && !IsSameOriginRequest(r, adminEndpoint) {
				web.WriteError(w, http.StatusForbidden, "CSRF_REJECTED", "Cross-origin state-changing request rejected")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// IsSameOriginRequest checks whether the request Origin or Referer matches the admin console origin (falling back to Host).
// Non-browser requests with neither Origin nor Referer (e.g., direct curl checks) are allowed;
// whenever Origin or Referer is present, it must strictly match the expected origin.
func IsSameOriginRequest(r *http.Request, adminEndpoint string) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" {
		if strings.EqualFold(origin, "null") {
			return false
		}
		return originMatches(origin, r, adminEndpoint)
	}
	referer := strings.TrimSpace(r.Header.Get("Referer"))
	if referer != "" {
		return originMatches(referer, r, adminEndpoint)
	}
	return true
}

func originMatches(candidate string, r *http.Request, adminEndpoint string) bool {
	cu, err := url.Parse(candidate)
	if err != nil || cu.Host == "" {
		return false
	}
	if adminEndpoint != "" {
		if eu, err := url.Parse(adminEndpoint); err == nil && eu.Host != "" {
			if strings.EqualFold(cu.Scheme, eu.Scheme) && strings.EqualFold(cu.Host, eu.Host) {
				return true
			}
		}
	}
	return strings.EqualFold(cu.Host, r.Host)
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
