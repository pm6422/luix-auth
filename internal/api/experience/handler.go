// Package experience implements the :3011 SSO interaction dispatcher (/interaction/{id}) and sign-in/registration experience APIs.
package experience

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/oidcprovider"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/alexedwards/scs/v2"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
)

// Handler holds dependencies for the sign-in experience and SSO interaction handlers.
type Handler struct {
	queries    *db.Queries
	runtime    *oidcprovider.Runtime
	apps       *service.ApplicationService
	users      *service.UserService
	sessions   *service.SessionService
	settings   *service.SettingsService
	connectors *service.ConnectorService
	endpoint   string
	ssoManager *scs.SessionManager
	trustProxy bool
}

// NewHandler creates the sign-in experience HTTP handler.
func NewHandler(
	queries *db.Queries,
	runtime *oidcprovider.Runtime,
	apps *service.ApplicationService,
	users *service.UserService,
	sessions *service.SessionService,
	settings *service.SettingsService,
	ssoManager *scs.SessionManager,
	trustProxy bool,
) *Handler {
	return &Handler{
		queries:    queries,
		runtime:    runtime,
		apps:       apps,
		users:      users,
		sessions:   sessions,
		settings:   settings,
		ssoManager: ssoManager,
		trustProxy: trustProxy,
	}
}

// WithSocial attaches the social connector service and public base URL (used to build /callback/{slug} redirect URIs).
func (h *Handler) WithSocial(connectors *service.ConnectorService, endpoint string) *Handler {
	h.connectors = connectors
	h.endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	return h
}

// RegisterRoutes registers interaction, experience config, social callback, and credential routes on the :3011 router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/interaction/{authRequestID}", h.HandleInteraction)
	r.Get("/api/experience/config", h.HandleExperienceConfig)
	r.Post("/api/experience/sign-in/password", h.HandlePasswordSignIn)
	r.Post("/api/experience/register", h.HandleUsernameRegister)
	r.Get("/api/experience/social/{slug}/start", h.HandleSocialStart)
	r.Post("/api/experience/social/{slug}/start", h.HandleSocialStart)
	r.Get("/callback/{slug}", h.HandleSocialCallback)
	r.Post("/callback/{slug}", h.HandleSocialCallback)
}

// HandleInteraction handles authorization requests redirected from /oidc/auth:
//  1. Enforces the browser interaction binding cookie (Login CSRF protection);
//  2. If a valid SSO session satisfies max_age and prompt=login is absent, checks app access rules and silently issues a code;
//  3. If prompt=none cannot complete silently, returns login_required or access_denied per OIDC;
//  4. Otherwise redirects to the sign-in experience page /sign-in?authRequestId=....
func (h *Handler) HandleInteraction(w http.ResponseWriter, r *http.Request) {
	authReqID := strings.TrimSpace(chi.URLParam(r, "authRequestID"))
	ar, err := h.loadBoundAuthRequest(r, authReqID)
	if err != nil {
		handleBoundError(w, err)
		return
	}

	app, err := h.apps.GetByID(r.Context(), ar.Row().ApplicationID)
	if err != nil {
		http.Error(w, "application not found", http.StatusBadRequest)
		return
	}

	prompts := ar.Row().Prompt
	forceLogin := hasPrompt(prompts, "login")
	silentOnly := hasPrompt(prompts, "none")

	if !forceLogin {
		if sid := h.ssoManager.GetString(r.Context(), auth.SessionKeyUserSessionID); sid != "" {
			if sess, sErr := h.sessions.GetActive(r.Context(), sid); sErr == nil && satisfiesMaxAge(sess.AuthTime, ar.Row().MaxAge) {
				if user, uErr := h.users.GetByID(r.Context(), sess.UserID); uErr == nil && !user.Suspended {
					allowed, aErr := h.apps.EvaluateAccess(r.Context(), app, user.ID)
					if aErr != nil {
						http.Error(w, "failed to evaluate access control", http.StatusInternalServerError)
						return
					}
					if !allowed {
						if silentOnly {
							op.AuthRequestError(w, r, ar, oidc.ErrAccessDenied().WithDescription("user is not allowed to access this application"), h.runtime.Provider)
							return
						}
						http.Redirect(w, r, "/access-denied?app="+url.QueryEscape(app.Name), http.StatusFound)
						return
					}
					h.sessions.Touch(r.Context(), sess.ID)
					if _, err := h.queries.CompleteOIDCAuthRequest(r.Context(), db.CompleteOIDCAuthRequestParams{
						ID:        ar.GetID(),
						SessionID: &sess.ID,
						UserID:    &user.ID,
						AuthTime:  &sess.AuthTime,
						Amr:       sess.Amr,
					}); err != nil {
						http.Error(w, "failed to complete auth request", http.StatusInternalServerError)
						return
					}
					http.Redirect(w, r, "/oidc/auth/callback?id="+url.QueryEscape(ar.GetID()), http.StatusFound)
					return
				}
			}
		}
	}

	if silentOnly {
		op.AuthRequestError(w, r, ar, oidc.ErrLoginRequired().WithDescription("authentication is required"), h.runtime.Provider)
		return
	}
	http.Redirect(w, r, "/sign-in?authRequestId="+url.QueryEscape(ar.GetID()), http.StatusFound)
}

type passwordSignInRequest struct {
	AuthRequestID string `json:"authRequestId"`
	Identifier    string `json:"identifier"`
	Password      string `json:"password"`
}

// HandlePasswordSignIn verifies username/email and password, creates an SSO session, and completes the auth request.
func (h *Handler) HandlePasswordSignIn(w http.ResponseWriter, r *http.Request) {
	var body passwordSignInRequest
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	ar, err := h.loadBoundAuthRequest(r, body.AuthRequestID)
	if err != nil {
		writeBoundJSONError(w, err)
		return
	}
	app, err := h.apps.GetByID(r.Context(), ar.Row().ApplicationID)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "APP_NOT_FOUND", "Application not found")
		return
	}

	ip := auth.ClientIP(r, h.trustProxy)
	user, err := h.users.AuthenticatePassword(r.Context(), body.Identifier, body.Password, ip)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAccountLocked):
			web.WriteError(w, http.StatusTooManyRequests, "ACCOUNT_LOCKED", "Too many failed attempts; please try again later")
		case errors.Is(err, service.ErrAccountDisabled):
			web.WriteError(w, http.StatusForbidden, "ACCOUNT_DISABLED", "This account has been suspended")
		default:
			web.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid username/email or password")
		}
		return
	}

	allowed, err := h.apps.EvaluateAccess(r.Context(), app, user.ID)
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "ACCESS_CHECK_FAILED", "Failed to evaluate application access rules")
		return
	}
	if !allowed {
		web.WriteError(w, http.StatusForbidden, "ACCESS_DENIED", "You do not have permission to access this application")
		return
	}

	redirectTo, err := h.establishSessionAndComplete(w, r, ar, user.ID, []string{"pwd"}, ip)
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SESSION_ERROR", "Failed to establish SSO session")
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]string{"redirectTo": redirectTo})
}

type registerRequest struct {
	AuthRequestID string `json:"authRequestId"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	Name          string `json:"name"`
}

// HandleUsernameRegister handles Phase 1 self-service registration (username + password only; unverified self-supplied emails are disallowed).
func (h *Handler) HandleUsernameRegister(w http.ResponseWriter, r *http.Request) {
	var body registerRequest
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	ar, err := h.loadBoundAuthRequest(r, body.AuthRequestID)
	if err != nil {
		writeBoundJSONError(w, err)
		return
	}
	sie, err := h.settings.GetSignInExperience(r.Context())
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SETTINGS_ERROR", "Failed to load sign-in experience settings")
		return
	}
	if !sie.AllowPublicSignUp || !sie.UsernameSignUp {
		web.WriteError(w, http.StatusForbidden, "SIGN_UP_DISABLED", "Self-service username registration is disabled")
		return
	}
	if strings.TrimSpace(body.Username) == "" || body.Password == "" {
		web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "Username and password are required")
		return
	}

	appID := ar.Row().ApplicationID
	user, err := h.users.Create(r.Context(), service.CreateUserInput{
		Username:        body.Username,
		Name:            body.Name,
		Password:        body.Password,
		RegisteredAppID: &appID,
	})
	if err != nil {
		if errors.Is(err, service.ErrConflict) {
			web.WriteError(w, http.StatusConflict, "USERNAME_TAKEN", "Username is already in use")
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
			return
		}
		web.WriteError(w, http.StatusInternalServerError, "CREATE_USER_FAILED", "Failed to create account")
		return
	}

	app, err := h.apps.GetByID(r.Context(), appID)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "APP_NOT_FOUND", "Application not found")
		return
	}
	allowed, err := h.apps.EvaluateAccess(r.Context(), app, user.ID)
	if err != nil || !allowed {
		web.WriteError(w, http.StatusForbidden, "ACCESS_DENIED", "Account created but not authorized for this application")
		return
	}

	redirectTo, err := h.establishSessionAndComplete(w, r, ar, user.ID, []string{"pwd"}, auth.ClientIP(r, h.trustProxy))
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SESSION_ERROR", "Failed to establish SSO session")
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]string{"redirectTo": redirectTo})
}

func (h *Handler) establishSessionAndComplete(w http.ResponseWriter, r *http.Request, ar *oidcprovider.AuthRequest, userID string, amr []string, ip string) (string, error) {
	oidcCfg, err := h.settings.GetOIDCConfig(r.Context())
	if err != nil {
		return "", err
	}
	ttl := time.Duration(oidcCfg.SessionTTLDays) * 24 * time.Hour
	if ttl <= 0 {
		ttl = 14 * 24 * time.Hour
	}
	now := time.Now().UTC()
	sess, err := h.sessions.Create(r.Context(), userID, now, amr, r.UserAgent(), ip, ttl)
	if err != nil {
		return "", err
	}
	// Rotate the scs session ID after login to prevent session fixation.
	if err := h.ssoManager.RenewToken(r.Context()); err != nil {
		return "", err
	}
	h.ssoManager.Put(r.Context(), auth.SessionKeyUserSessionID, sess.ID)

	if _, err := h.queries.CompleteOIDCAuthRequest(r.Context(), db.CompleteOIDCAuthRequestParams{
		ID:        ar.GetID(),
		SessionID: &sess.ID,
		UserID:    &userID,
		AuthTime:  &now,
		Amr:       amr,
	}); err != nil {
		return "", err
	}
	return "/oidc/auth/callback?id=" + url.QueryEscape(ar.GetID()), nil
}

var errBrowserBindingMismatch = errors.New("browser binding mismatch")
var errAuthRequestInvalid = errors.New("invalid or expired auth request")

func (h *Handler) loadBoundAuthRequest(r *http.Request, authReqID string) (*oidcprovider.AuthRequest, error) {
	authReqID = strings.TrimSpace(authReqID)
	if authReqID == "" {
		return nil, errAuthRequestInvalid
	}
	reqObj, err := h.runtime.Storage.AuthRequestByID(r.Context(), authReqID)
	if err != nil {
		return nil, errAuthRequestInvalid
	}
	ar := reqObj.(*oidcprovider.AuthRequest)
	if !auth.VerifyBrowserBinding(r, ar.Row().BrowserBindingHash) {
		return nil, errBrowserBindingMismatch
	}
	return ar, nil
}

func handleBoundError(w http.ResponseWriter, err error) {
	if errors.Is(err, errBrowserBindingMismatch) {
		http.Error(w, "browser binding mismatch", http.StatusForbidden)
		return
	}
	http.Error(w, "invalid or expired auth request", http.StatusBadRequest)
}

func writeBoundJSONError(w http.ResponseWriter, err error) {
	if errors.Is(err, errBrowserBindingMismatch) {
		web.WriteError(w, http.StatusForbidden, "BROWSER_BINDING_MISMATCH", "Interaction must be completed in the originating browser")
		return
	}
	web.WriteError(w, http.StatusBadRequest, "INVALID_AUTH_REQUEST", "Invalid or expired authorization request")
}

func hasPrompt(prompts []string, target string) bool {
	for _, p := range prompts {
		if strings.EqualFold(p, target) {
			return true
		}
	}
	return false
}

func satisfiesMaxAge(authTime time.Time, maxAge *int64) bool {
	if maxAge == nil {
		return true
	}
	return time.Since(authTime) <= time.Duration(*maxAge)*time.Second
}
