package experience

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/connector"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/service"
)

const socialStateSessionPrefix = "social_state:"

type socialStatePayload struct {
	AuthRequestID string    `json:"authRequestId"`
	Slug          string    `json:"slug"`
	CodeVerifier  string    `json:"codeVerifier"`
	RedirectURI   string    `json:"redirectUri"`
	CreatedAt     time.Time `json:"createdAt"`
}

type experienceConfigResponse struct {
	SiteName          string                          `json:"siteName"`
	BrandColorLight   string                          `json:"brandColorLight"`
	BrandColorDark    string                          `json:"brandColorDark"`
	LogoURL           string                          `json:"logoUrl"`
	DarkLogoURL       string                          `json:"darkLogoUrl"`
	FaviconURL        string                          `json:"faviconUrl"`
	DarkFaviconURL    string                          `json:"darkFaviconUrl"`
	DarkModeEnabled   bool                            `json:"darkModeEnabled"`
	AllowPublicSignUp         bool                            `json:"allowPublicSignUp"`
	PasswordSignIn            bool                            `json:"passwordSignIn"`
	EmailConnectorEnabled     bool                            `json:"emailConnectorEnabled"`
	EmailCodeSignIn           bool                            `json:"emailCodeSignIn"`
	EmailSignUp               bool                            `json:"emailSignUp"`
	ForgotPasswordEnabled     bool                            `json:"forgotPasswordEnabled"`
	UsernameSignUp            bool                            `json:"usernameSignUp"`
	CollectProfileEnabled     bool                            `json:"collectProfileEnabled"`
	CollectProfileFields      []string                        `json:"collectProfileFields"`
	UsernameMinLength         int                             `json:"usernameMinLength"`
	UsernameMaxLength         int                             `json:"usernameMaxLength"`
	UnknownSessionRedirectURL string                          `json:"unknownSessionRedirectUrl"`
	CaptchaEnabled            bool                            `json:"captchaEnabled"`
	CaptchaProvider           string                          `json:"captchaProvider,omitempty"`
	CaptchaSiteKey            string                          `json:"captchaSiteKey,omitempty"`
	CaptchaEndpoint           string                          `json:"captchaEndpoint,omitempty"`
	TermsOfUseURL             string                          `json:"termsOfUseUrl"`
	PrivacyPolicyURL  string                          `json:"privacyPolicyUrl"`
	SupportEmail      string                          `json:"supportEmail"`
	SupportWebsiteURL string                          `json:"supportWebsiteUrl"`
	DefaultLocale     string                          `json:"defaultLocale"`
	AutoDetectLocale  bool                            `json:"autoDetectLocale"`
	AppName           string                          `json:"appName,omitempty"`
	BrandingOverrode  bool                            `json:"brandingOverrode"`
	SocialConnectors  []service.SocialConnectorPublic `json:"socialConnectors"`
}

// HandleExperienceConfig returns the sign-in experience configuration and enabled public social connectors for the auth request.
// When the target app enables BrandingEnabled, app-level branding overrides global defaults; no secrets or credentials are ever returned.
func (h *Handler) HandleExperienceConfig(w http.ResponseWriter, r *http.Request) {
	sie, err := h.settings.GetSignInExperience(r.Context())
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SETTINGS_ERROR", "Failed to load sign-in experience settings")
		return
	}

	emailEnabled := h.verification != nil && h.verification.HasEmailConnector(r.Context())
	resp := experienceConfigResponse{
		SiteName:                  sie.SiteName,
		BrandColorLight:           sie.BrandColorLight,
		BrandColorDark:            sie.BrandColorDark,
		LogoURL:                   sie.LogoURL,
		DarkLogoURL:               sie.DarkLogoURL,
		FaviconURL:                sie.FaviconURL,
		DarkFaviconURL:            sie.DarkFaviconURL,
		DarkModeEnabled:           sie.DarkModeEnabled,
		AllowPublicSignUp:         sie.AllowPublicSignUp,
		PasswordSignIn:            sie.PasswordSignIn,
		EmailConnectorEnabled:     emailEnabled,
		EmailCodeSignIn:           sie.EmailCodeSignIn && emailEnabled,
		EmailSignUp:               sie.EmailSignUp && emailEnabled,
		ForgotPasswordEnabled:     sie.ForgotPasswordEnabled && emailEnabled,
		UsernameSignUp:            sie.UsernameSignUp,
		CollectProfileEnabled:     sie.CollectProfileEnabled,
		CollectProfileFields:      sie.CollectProfileFields,
		UsernameMinLength:         sie.UsernameMinLength,
		UsernameMaxLength:         sie.UsernameMaxLength,
		UnknownSessionRedirectURL: sie.UnknownSessionRedirectURL,
		TermsOfUseURL:             sie.TermsOfUseURL,
		PrivacyPolicyURL:          sie.PrivacyPolicyURL,
		SupportEmail:              sie.SupportEmail,
		SupportWebsiteURL:         sie.SupportWebsiteURL,
		DefaultLocale:             sie.DefaultLocale,
		AutoDetectLocale:          sie.AutoDetectLocale,
		SocialConnectors:          []service.SocialConnectorPublic{},
	}

	if secPolicy, sErr := h.settings.GetSecurityPolicy(r.Context()); sErr == nil && secPolicy.Captcha.Enabled && secPolicy.Captcha.Provider != "" {
		resp.CaptchaEnabled = true
		resp.CaptchaProvider = secPolicy.Captcha.Provider
		resp.CaptchaSiteKey = secPolicy.Captcha.SiteKey
		resp.CaptchaEndpoint = secPolicy.Captcha.Endpoint
	}

	if h.connectors != nil {
		if list, err := h.connectors.ListEnabledSocial(r.Context()); err == nil {
			resp.SocialConnectors = list
		}
	}

	if authReqID := strings.TrimSpace(r.URL.Query().Get("authRequestId")); authReqID != "" {
		if ar, err := h.loadBoundAuthRequest(r, authReqID); err == nil {
			if app, aErr := h.apps.GetByID(r.Context(), ar.Row().ApplicationID); aErr == nil {
				resp.AppName = app.Name
				if app.BrandingEnabled {
					mergeAppBranding(&resp, app.BrandingConfig)
					resp.BrandingOverrode = true
				}
			}
		}
	}

	web.WriteJSON(w, http.StatusOK, resp)
}

// HandleSocialStart initiates third-party social login:
//  1. Verifies the browser binding cookie for authRequestID;
//  2. Generates a 32-byte random state and PKCE S256 verifier, stored in the scs SSO session;
//  3. Redirects to the provider authorization endpoint (callback is always /callback/{slug}).
func (h *Handler) HandleSocialStart(w http.ResponseWriter, r *http.Request) {
	if h.connectors == nil {
		http.Error(w, "social connectors not configured", http.StatusServiceUnavailable)
		return
	}
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	authReqID := strings.TrimSpace(r.URL.Query().Get("authRequestId"))
	if authReqID == "" && r.Method == http.MethodPost {
		var body struct {
			AuthRequestID string `json:"authRequestId"`
		}
		if err := web.DecodeJSON(r, &body); err == nil {
			authReqID = strings.TrimSpace(body.AuthRequestID)
		}
	}

	ar, err := h.loadBoundAuthRequest(r, authReqID)
	if err != nil {
		if r.Method == http.MethodPost {
			writeBoundJSONError(w, err)
		} else {
			handleBoundError(w, err)
		}
		return
	}

	conn, err := h.connectors.GetBySlug(r.Context(), slug)
	if err != nil || !conn.Enabled || conn.Category != service.ConnectorCategorySocial {
		http.Error(w, "social connector not available", http.StatusNotFound)
		return
	}
	socialCfg, err := h.connectors.GetSocialConfig(conn)
	if err != nil {
		http.Error(w, "invalid connector configuration", http.StatusInternalServerError)
		return
	}
	provider, err := connector.NewSocialProvider(r.Context(), conn.ConnectorKey, socialCfg)
	if err != nil {
		http.Error(w, "failed to initialize social provider", http.StatusBadGateway)
		return
	}

	state, err := crypto.RandomToken(32)
	if err != nil {
		http.Error(w, "failed to generate state", http.StatusInternalServerError)
		return
	}
	verifier, err := crypto.RandomToken(32)
	if err != nil {
		http.Error(w, "failed to generate PKCE verifier", http.StatusInternalServerError)
		return
	}
	challengeSum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(challengeSum[:])

	redirectURI := h.socialCallbackURL(r, conn.Slug)
	rawState, err := json.Marshal(socialStatePayload{
		AuthRequestID: ar.GetID(),
		Slug:          conn.Slug,
		CodeVerifier:  verifier,
		RedirectURI:   redirectURI,
		CreatedAt:     time.Now().UTC(),
	})
	if err != nil {
		http.Error(w, "failed to persist social state", http.StatusInternalServerError)
		return
	}
	h.ssoManager.Put(r.Context(), socialStateSessionPrefix+state, string(rawState))

	authURL := provider.AuthURL(redirectURI, state, challenge)
	if r.Method == http.MethodPost {
		web.WriteJSON(w, http.StatusOK, map[string]string{"redirectTo": authURL})
		return
	}
	http.Redirect(w, r, authURL, http.StatusFound)
}

// HandleSocialCallback handles the third-party social login callback (/callback/{slug}):
//  1. Atomically pops (single-use) social_state:<state> from the scs session to prevent replay and CSRF;
//  2. Verifies the browser binding cookie for authRequestID;
//  3. Exchanges for external user info with anti-takeover checks (auto-links only when email_verified is true on both sides);
//  4. Evaluates app access rules, creates an SSO session, and redirects back to /oidc/auth/callback?id=....
func (h *Handler) HandleSocialCallback(w http.ResponseWriter, r *http.Request) {
	if h.connectors == nil {
		http.Error(w, "social connectors not configured", http.StatusServiceUnavailable)
		return
	}
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	state := strings.TrimSpace(r.FormValue("state"))
	code := strings.TrimSpace(r.FormValue("code"))
	if errParam := strings.TrimSpace(r.FormValue("error")); errParam != "" {
		redirectSignInError(w, r, "", errParam)
		return
	}
	if state == "" || code == "" {
		http.Error(w, "missing state or code", http.StatusBadRequest)
		return
	}

	// Single-use consumption: remove immediately on read to prevent state replay attacks.
	sessionKey := socialStateSessionPrefix + state
	rawState := h.ssoManager.PopString(r.Context(), sessionKey)
	if rawState == "" {
		http.Error(w, "invalid or expired social state", http.StatusForbidden)
		return
	}
	var payload socialStatePayload
	if err := json.Unmarshal([]byte(rawState), &payload); err != nil {
		http.Error(w, "corrupted social state", http.StatusBadRequest)
		return
	}
	if payload.Slug != slug {
		http.Error(w, "social connector mismatch", http.StatusForbidden)
		return
	}
	if time.Since(payload.CreatedAt) > 10*time.Minute {
		http.Error(w, "social login session expired", http.StatusBadRequest)
		return
	}

	ar, err := h.loadBoundAuthRequest(r, payload.AuthRequestID)
	if err != nil {
		handleBoundError(w, err)
		return
	}

	conn, err := h.connectors.GetBySlug(r.Context(), slug)
	if err != nil || !conn.Enabled || conn.Category != service.ConnectorCategorySocial {
		http.Error(w, "social connector not available", http.StatusNotFound)
		return
	}
	socialCfg, err := h.connectors.GetSocialConfig(conn)
	if err != nil {
		http.Error(w, "invalid connector configuration", http.StatusInternalServerError)
		return
	}
	provider, err := connector.NewSocialProvider(r.Context(), conn.ConnectorKey, socialCfg)
	if err != nil {
		http.Error(w, "failed to initialize social provider", http.StatusBadGateway)
		return
	}

	extUser, err := provider.Exchange(r.Context(), code, payload.RedirectURI, payload.CodeVerifier)
	if err != nil {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventSignInSocial,
			Result:        service.AuditResultFailed,
			ApplicationID: ar.Row().ApplicationID,
			Payload:       map[string]any{"connector": conn.Slug, "reason": "exchange_failed"},
		})
		redirectSignInError(w, r, ar.GetID(), "social_exchange_failed")
		return
	}

	appID := ar.Row().ApplicationID
	user, isNew, err := h.connectors.ResolveSocialLogin(r.Context(), conn, extUser, appID)
	if err != nil {
		reason := "social_login_failed"
		switch {
		case errors.Is(err, service.ErrConflict):
			reason = "email_link_rejected"
			redirectSignInError(w, r, ar.GetID(), "email_link_rejected")
		case errors.Is(err, service.ErrAccountDisabled):
			reason = "account_disabled"
			redirectSignInError(w, r, ar.GetID(), "account_disabled")
		case errors.Is(err, service.ErrSignUpDisabled):
			reason = "sign_up_disabled"
			redirectSignInError(w, r, ar.GetID(), "sign_up_disabled")
		default:
			redirectSignInError(w, r, ar.GetID(), "social_login_failed")
		}
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventSignInSocial,
			Result:        service.AuditResultFailed,
			ApplicationID: appID,
			Payload:       map[string]any{"connector": conn.Slug, "reason": reason},
		})
		return
	}

	app, err := h.apps.GetByID(r.Context(), appID)
	if err != nil {
		http.Error(w, "application not found", http.StatusBadRequest)
		return
	}
	allowed, err := h.apps.EvaluateAccess(r.Context(), app, user.ID)
	if err != nil {
		http.Error(w, "failed to evaluate access rules", http.StatusInternalServerError)
		return
	}
	if !allowed {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventAccessDenied,
			Result:        service.AuditResultFailed,
			ActorID:       user.ID,
			UserID:        user.ID,
			ApplicationID: app.ID,
			Payload:       map[string]any{"stage": "social_sign_in", "connector": conn.Slug},
		})
		http.Redirect(w, r, "/access-denied?app="+url.QueryEscape(app.Name), http.StatusFound)
		return
	}

	ip := auth.ClientIP(r, h.trustProxy)
	redirectTo, err := h.establishSessionAndComplete(w, r, ar, user.ID, []string{"social:" + conn.Slug}, ip)
	if err != nil {
		http.Error(w, "failed to establish SSO session", http.StatusInternalServerError)
		return
	}
	eventKey := service.AuditEventSignInSocial
	if isNew {
		eventKey = service.AuditEventRegisterSocial
	}
	h.recordAudit(r, service.AuditEntry{
		EventKey:      eventKey,
		Result:        service.AuditResultSuccess,
		ActorID:       user.ID,
		UserID:        user.ID,
		ApplicationID: app.ID,
		IPAddress:     ip,
		Payload:       map[string]any{"connector": conn.Slug},
	})
	http.Redirect(w, r, redirectTo, http.StatusFound)
}

func (h *Handler) socialCallbackURL(r *http.Request, slug string) string {
	base := h.endpoint
	if base == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + r.Host
	}
	return base + "/callback/" + url.PathEscape(slug)
}

func redirectSignInError(w http.ResponseWriter, r *http.Request, authRequestID, errCode string) {
	q := url.Values{}
	if authRequestID != "" {
		q.Set("authRequestId", authRequestID)
	}
	q.Set("error", errCode)
	http.Redirect(w, r, "/sign-in?"+q.Encode(), http.StatusFound)
}

func mergeAppBranding(resp *experienceConfigResponse, rawJSON string) {
	if strings.TrimSpace(rawJSON) == "" {
		return
	}
	var b struct {
		SiteName        string `json:"siteName"`
		BrandColorLight string `json:"brandColorLight"`
		BrandColorDark  string `json:"brandColorDark"`
		LogoURL         string `json:"logoUrl"`
		DarkLogoURL     string `json:"darkLogoUrl"`
		FaviconURL      string `json:"faviconUrl"`
		DarkFaviconURL  string `json:"darkFaviconUrl"`
		DarkModeEnabled *bool  `json:"darkModeEnabled"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &b); err != nil {
		return
	}
	if b.SiteName != "" {
		resp.SiteName = b.SiteName
	}
	if b.BrandColorLight != "" {
		resp.BrandColorLight = b.BrandColorLight
	}
	if b.BrandColorDark != "" {
		resp.BrandColorDark = b.BrandColorDark
	}
	if b.LogoURL != "" {
		resp.LogoURL = b.LogoURL
	}
	if b.DarkLogoURL != "" {
		resp.DarkLogoURL = b.DarkLogoURL
	}
	if b.FaviconURL != "" {
		resp.FaviconURL = b.FaviconURL
	}
	if b.DarkFaviconURL != "" {
		resp.DarkFaviconURL = b.DarkFaviconURL
	}
	if b.DarkModeEnabled != nil {
		resp.DarkModeEnabled = *b.DarkModeEnabled
	}
}
