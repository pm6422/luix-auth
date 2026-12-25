package experience

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/oidcprovider"
	"github.com/pm6422/luix-passport/internal/security"
	"github.com/pm6422/luix-passport/internal/service"
)

func (h *Handler) verifyCaptchaIfEnabled(r *http.Request, token, ip, appID string) error {
	secPolicy, err := h.settings.GetSecurityPolicy(r.Context())
	if err != nil {
		return nil
	}
	if !secPolicy.Captcha.Enabled || strings.TrimSpace(secPolicy.Captcha.Provider) == "" {
		return nil
	}
	if err := security.VerifyCaptcha(r.Context(), secPolicy.Captcha, token, ip); err != nil {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventCaptchaFailed,
			Result:        service.AuditResultFailed,
			ApplicationID: appID,
			IPAddress:     ip,
			Payload:       map[string]any{"provider": secPolicy.Captcha.Provider},
		})
		return err
	}
	return nil
}

func (h *Handler) checkEmailBlocklist(r *http.Request, rawEmail, ip, appID string) (string, error) {
	secPolicy, err := h.settings.GetSecurityPolicy(r.Context())
	if err != nil {
		return strings.ToLower(strings.TrimSpace(rawEmail)), nil
	}
	if err := security.CheckEmailAllowed(rawEmail, secPolicy.Blocklist); err != nil {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventEmailBlocked,
			Result:        service.AuditResultFailed,
			ApplicationID: appID,
			IPAddress:     ip,
			Payload:       map[string]any{"email": strings.ToLower(strings.TrimSpace(rawEmail))},
		})
		return "", err
	}
	return security.NormalizeEmail(rawEmail, secPolicy.Blocklist.NormalizeGmailAliases), nil
}

func (h *Handler) checkBreachedIfEnabled(r *http.Request, password string) error {
	if password == "" {
		return nil
	}
	secPolicy, err := h.settings.GetSecurityPolicy(r.Context())
	if err != nil || !secPolicy.Password.CheckBreached {
		return nil
	}
	breached, err := security.CheckPasswordBreached(r.Context(), password)
	if err != nil {
		// Fail-open when HIBP is temporarily unreachable so upstream outages do not break sign-up.
		slog.Warn("Breached password check unavailable; failing open.", "err", err)
		return nil
	}
	if breached {
		return errors.New("password appears in known data breaches")
	}
	return nil
}

const pendingProfileSessionPrefix = "pending_profile:"

type pendingProfileState struct {
	UserID        string    `json:"userId"`
	AMR           []string  `json:"amr"`
	MissingFields []string  `json:"missingFields"`
	CreatedAt     time.Time `json:"createdAt"`
}

func (h *Handler) finishOrCollectProfile(
	w http.ResponseWriter,
	r *http.Request,
	ar *oidcprovider.AuthRequest,
	userID, userName string,
	username *string,
	amr []string,
	ip string,
	sie service.SignInExperience,
) {
	if sie.CollectProfileEnabled && len(sie.CollectProfileFields) > 0 {
		var missing []string
		for _, field := range sie.CollectProfileFields {
			switch field {
			case "name":
				if strings.TrimSpace(userName) == "" {
					missing = append(missing, "name")
				}
			case "username":
				if username == nil || strings.TrimSpace(*username) == "" {
					missing = append(missing, "username")
				}
			}
		}
		if len(missing) > 0 {
			raw, err := json.Marshal(pendingProfileState{
				UserID:        userID,
				AMR:           amr,
				MissingFields: missing,
				CreatedAt:     time.Now().UTC(),
			})
			if err == nil {
				h.ssoManager.Put(r.Context(), pendingProfileSessionPrefix+ar.GetID(), string(raw))
				web.WriteJSON(w, http.StatusOK, map[string]any{
					"nextStep":      "collect_profile",
					"missingFields": missing,
				})
				return
			}
		}
	}

	h.finishAuthOrMFA(w, r, ar, userID, amr, ip)
}

// HandleSendVerificationCode sends a 6-digit email OTP for sign_in, register, or forgot_password.
// Uses anti-enumeration for sign_in and forgot_password by returning 200 even when no active user exists.
func (h *Handler) HandleSendVerificationCode(w http.ResponseWriter, r *http.Request) {
	if h.verification == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "EMAIL_NOT_CONFIGURED", "Email verification service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
		Email         string `json:"email"`
		Purpose       string `json:"purpose"`
		CaptchaToken  string `json:"captchaToken"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	ar, err := h.loadBoundAuthRequest(r, body.AuthRequestID)
	if err != nil {
		writeBoundJSONError(w, err)
		return
	}
	ip := auth.ClientIP(r, h.trustProxy)
	if err := h.verifyCaptchaIfEnabled(r, body.CaptchaToken, ip, ar.Row().ApplicationID); err != nil {
		web.WriteError(w, http.StatusBadRequest, "CAPTCHA_FAILED", "CAPTCHA verification failed; please try again")
		return
	}

	sie, err := h.settings.GetSignInExperience(r.Context())
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SETTINGS_ERROR", "Failed to load sign-in experience settings")
		return
	}
	if !h.verification.HasEmailConnector(r.Context()) {
		web.WriteError(w, http.StatusServiceUnavailable, "EMAIL_NOT_CONFIGURED", "No enabled SMTP email connector configured")
		return
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	purpose := strings.ToLower(strings.TrimSpace(body.Purpose))
	switch purpose {
	case service.VerifyPurposeSignIn:
		if !sie.EmailCodeSignIn {
			web.WriteError(w, http.StatusForbidden, "EMAIL_CODE_DISABLED", "Email verification code sign-in is disabled")
			return
		}
		u, err := h.users.FindByEmail(r.Context(), email)
		if err != nil || u.Suspended {
			// Anti-enumeration: report success without sending mail.
			web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
			return
		}
	case service.VerifyPurposeRegister:
		if !sie.AllowPublicSignUp || !sie.EmailSignUp {
			web.WriteError(w, http.StatusForbidden, "SIGN_UP_DISABLED", "Email registration is disabled")
			return
		}
		normalized, bErr := h.checkEmailBlocklist(r, email, ip, ar.Row().ApplicationID)
		if bErr != nil {
			web.WriteError(w, http.StatusForbidden, "EMAIL_BLOCKED", "This email address or domain is not allowed")
			return
		}
		email = normalized
		if _, err := h.users.FindByEmail(r.Context(), email); err == nil {
			web.WriteError(w, http.StatusConflict, "EMAIL_TAKEN", "Email address is already registered")
			return
		}
	case service.VerifyPurposeForgotPassword:
		if !sie.ForgotPasswordEnabled {
			web.WriteError(w, http.StatusForbidden, "FORGOT_PASSWORD_DISABLED", "Forgot password flow is disabled")
			return
		}
		u, err := h.users.FindByEmail(r.Context(), email)
		if err != nil || u.Suspended {
			// Anti-enumeration: report success without sending mail.
			web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
			return
		}
	default:
		web.WriteError(w, http.StatusBadRequest, "INVALID_PURPOSE", "Unsupported verification code purpose")
		return
	}

	if err := h.verification.SendEmailCode(r.Context(), email, purpose); err != nil {
		switch {
		case errors.Is(err, service.ErrRateLimited):
			web.WriteError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Please wait before requesting another code")
		case errors.Is(err, service.ErrEmailConnectorMissing):
			web.WriteError(w, http.StatusServiceUnavailable, "EMAIL_NOT_CONFIGURED", "No enabled SMTP email connector configured")
		case errors.Is(err, service.ErrInvalidInput):
			web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		default:
			web.WriteError(w, http.StatusBadGateway, "EMAIL_SEND_FAILED", "Failed to send verification email")
		}
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// HandleEmailCodeSignIn signs in an existing user using a verified email OTP code.
func (h *Handler) HandleEmailCodeSignIn(w http.ResponseWriter, r *http.Request) {
	if h.verification == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "EMAIL_NOT_CONFIGURED", "Email verification service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
		Email         string `json:"email"`
		Code          string `json:"code"`
	}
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
	if !sie.EmailCodeSignIn {
		web.WriteError(w, http.StatusForbidden, "EMAIL_CODE_DISABLED", "Email verification code sign-in is disabled")
		return
	}

	ip := auth.ClientIP(r, h.trustProxy)
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if err := h.verification.VerifyEmailCode(r.Context(), email, service.VerifyPurposeSignIn, body.Code); err != nil {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventSignInEmailCode,
			Result:        service.AuditResultFailed,
			ApplicationID: ar.Row().ApplicationID,
			IPAddress:     ip,
			Payload:       map[string]any{"email": email, "reason": "invalid_code"},
		})
		web.WriteError(w, http.StatusUnauthorized, "INVALID_CODE", "Invalid or expired verification code")
		return
	}

	user, err := h.users.FindByEmail(r.Context(), email)
	if err != nil {
		web.WriteError(w, http.StatusUnauthorized, "INVALID_CODE", "Invalid or expired verification code")
		return
	}
	if user.Suspended {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventSignInEmailCode,
			Result:        service.AuditResultFailed,
			ActorID:       user.ID,
			UserID:        user.ID,
			ApplicationID: ar.Row().ApplicationID,
			IPAddress:     ip,
			Payload:       map[string]any{"reason": "account_disabled"},
		})
		web.WriteError(w, http.StatusForbidden, "ACCOUNT_DISABLED", "This account has been suspended")
		return
	}

	app, err := h.apps.GetByID(r.Context(), ar.Row().ApplicationID)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "APP_NOT_FOUND", "Application not found")
		return
	}
	allowed, err := h.apps.EvaluateAccess(r.Context(), app, user.ID)
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "ACCESS_CHECK_FAILED", "Failed to evaluate application access rules")
		return
	}
	if !allowed {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventAccessDenied,
			Result:        service.AuditResultFailed,
			ActorID:       user.ID,
			UserID:        user.ID,
			ApplicationID: app.ID,
			IPAddress:     ip,
			Payload:       map[string]any{"stage": "email_code_sign_in"},
		})
		web.WriteError(w, http.StatusForbidden, "ACCESS_DENIED", "You do not have permission to access this application")
		return
	}

	_ = h.queries.UpdateUserLastSignIn(r.Context(), user.ID)
	h.recordAudit(r, service.AuditEntry{
		EventKey:      service.AuditEventSignInEmailCode,
		Result:        service.AuditResultSuccess,
		ActorID:       user.ID,
		UserID:        user.ID,
		ApplicationID: app.ID,
		IPAddress:     ip,
	})
	h.finishOrCollectProfile(w, r, ar, user.ID, user.Name, user.Username, []string{"otp"}, ip, sie)
}

// HandleEmailRegister creates a new user with email_verified=true after verifying the registration OTP code.
func (h *Handler) HandleEmailRegister(w http.ResponseWriter, r *http.Request) {
	if h.verification == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "EMAIL_NOT_CONFIGURED", "Email verification service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
		Email         string `json:"email"`
		Code          string `json:"code"`
		Name          string `json:"name"`
		Password      string `json:"password"`
	}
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
	if !sie.AllowPublicSignUp || !sie.EmailSignUp {
		web.WriteError(w, http.StatusForbidden, "SIGN_UP_DISABLED", "Email registration is disabled")
		return
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	ip := auth.ClientIP(r, h.trustProxy)
	appID := ar.Row().ApplicationID
	normalizedEmail, bErr := h.checkEmailBlocklist(r, email, ip, appID)
	if bErr != nil {
		web.WriteError(w, http.StatusForbidden, "EMAIL_BLOCKED", "This email address or domain is not allowed")
		return
	}
	email = normalizedEmail
	// Validate optional password BEFORE consuming the verification code so typos do not burn the OTP.
	if body.Password != "" {
		secPolicy, pErr := h.settings.GetSecurityPolicy(r.Context())
		if pErr != nil {
			web.WriteError(w, http.StatusInternalServerError, "SETTINGS_ERROR", "Failed to load security policy")
			return
		}
		if err := secPolicy.Password.Validate(body.Password, email, body.Name); err != nil {
			web.WriteError(w, http.StatusBadRequest, "INVALID_PASSWORD", err.Error())
			return
		}
		if err := h.checkBreachedIfEnabled(r, body.Password); err != nil {
			web.WriteError(w, http.StatusBadRequest, "PASSWORD_BREACHED", "This password appears in known data breaches; please choose another")
			return
		}
	}
	if err := h.verification.VerifyEmailCode(r.Context(), email, service.VerifyPurposeRegister, body.Code); err != nil {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventRegisterEmail,
			Result:        service.AuditResultFailed,
			ApplicationID: appID,
			IPAddress:     ip,
			Payload:       map[string]any{"email": email, "reason": "invalid_code"},
		})
		web.WriteError(w, http.StatusUnauthorized, "INVALID_CODE", "Invalid or expired verification code")
		return
	}

	user, err := h.users.Create(r.Context(), service.CreateUserInput{
		Email:           email,
		EmailVerified:   true,
		Name:            strings.TrimSpace(body.Name),
		Password:        body.Password,
		RegisteredAppID: &appID,
	})
	if err != nil {
		if errors.Is(err, service.ErrConflict) {
			web.WriteError(w, http.StatusConflict, "EMAIL_TAKEN", "Email address is already registered")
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
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventAccessDenied,
			Result:        service.AuditResultFailed,
			ActorID:       user.ID,
			UserID:        user.ID,
			ApplicationID: appID,
			IPAddress:     ip,
			Payload:       map[string]any{"stage": "email_register"},
		})
		web.WriteError(w, http.StatusForbidden, "ACCESS_DENIED", "Account created but not authorized for this application")
		return
	}

	amr := []string{"otp"}
	if body.Password != "" {
		amr = []string{"pwd", "otp"}
	}
	h.recordAudit(r, service.AuditEntry{
		EventKey:      service.AuditEventRegisterEmail,
		Result:        service.AuditResultSuccess,
		ActorID:       user.ID,
		UserID:        user.ID,
		ApplicationID: appID,
		IPAddress:     ip,
		Payload:       map[string]any{"email": email},
	})
	h.finishOrCollectProfile(w, r, ar, user.ID, user.Name, user.Username, amr, ip, sie)
}

// HandleForgotPasswordReset resets a user's password after verifying a forgot_password email OTP.
func (h *Handler) HandleForgotPasswordReset(w http.ResponseWriter, r *http.Request) {
	if h.verification == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "EMAIL_NOT_CONFIGURED", "Email verification service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
		Email         string `json:"email"`
		Code          string `json:"code"`
		NewPassword   string `json:"newPassword"`
	}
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
	if !sie.ForgotPasswordEnabled {
		web.WriteError(w, http.StatusForbidden, "FORGOT_PASSWORD_DISABLED", "Forgot password flow is disabled")
		return
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	// Validate new password BEFORE consuming the verification code so weak passwords do not burn the OTP.
	secPolicy, err := h.settings.GetSecurityPolicy(r.Context())
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SETTINGS_ERROR", "Failed to load security policy")
		return
	}
	if err := secPolicy.Password.Validate(body.NewPassword, email); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_PASSWORD", err.Error())
		return
	}
	if err := h.checkBreachedIfEnabled(r, body.NewPassword); err != nil {
		web.WriteError(w, http.StatusBadRequest, "PASSWORD_BREACHED", "This password appears in known data breaches; please choose another")
		return
	}

	ip := auth.ClientIP(r, h.trustProxy)
	if err := h.verification.VerifyEmailCode(r.Context(), email, service.VerifyPurposeForgotPassword, body.Code); err != nil {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventForgotPassword,
			Result:        service.AuditResultFailed,
			ApplicationID: ar.Row().ApplicationID,
			IPAddress:     ip,
			Payload:       map[string]any{"email": email, "reason": "invalid_code"},
		})
		web.WriteError(w, http.StatusUnauthorized, "INVALID_CODE", "Invalid or expired verification code")
		return
	}

	user, err := h.users.FindByEmail(r.Context(), email)
	if err != nil || user.Suspended {
		web.WriteError(w, http.StatusBadRequest, "INVALID_CODE", "Invalid or expired verification code")
		return
	}
	if err := h.users.UpdatePassword(r.Context(), user.ID, body.NewPassword); err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			web.WriteError(w, http.StatusBadRequest, "INVALID_PASSWORD", err.Error())
			return
		}
		web.WriteError(w, http.StatusInternalServerError, "RESET_PASSWORD_FAILED", "Failed to reset password")
		return
	}

	h.recordAudit(r, service.AuditEntry{
		EventKey:      service.AuditEventForgotPassword,
		Result:        service.AuditResultSuccess,
		ActorID:       user.ID,
		UserID:        user.ID,
		ApplicationID: ar.Row().ApplicationID,
		IPAddress:     ip,
	})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// HandleCompleteProfile collects missing profile fields (name/username) before completing SSO session creation.
func (h *Handler) HandleCompleteProfile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AuthRequestID string `json:"authRequestId"`
		Name          string `json:"name"`
		Username      string `json:"username"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	ar, err := h.loadBoundAuthRequest(r, body.AuthRequestID)
	if err != nil {
		writeBoundJSONError(w, err)
		return
	}

	key := pendingProfileSessionPrefix + ar.GetID()
	raw := h.ssoManager.GetString(r.Context(), key)
	if raw == "" {
		web.WriteError(w, http.StatusBadRequest, "PROFILE_SESSION_EXPIRED", "Profile collection session has expired; please sign in again")
		return
	}
	var pending pendingProfileState
	if err := json.Unmarshal([]byte(raw), &pending); err != nil || time.Since(pending.CreatedAt) > 15*time.Minute {
		h.ssoManager.Remove(r.Context(), key)
		web.WriteError(w, http.StatusBadRequest, "PROFILE_SESSION_EXPIRED", "Profile collection session has expired; please sign in again")
		return
	}

	sie, err := h.settings.GetSignInExperience(r.Context())
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SETTINGS_ERROR", "Failed to load sign-in experience settings")
		return
	}

	name := strings.TrimSpace(body.Name)
	username := strings.TrimSpace(body.Username)
	for _, f := range pending.MissingFields {
		if f == "name" && name == "" {
			web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "Display name is required")
			return
		}
		if f == "username" {
			if len(username) < sie.UsernameMinLength || len(username) > sie.UsernameMaxLength {
				web.WriteError(w, http.StatusBadRequest, "INVALID_USERNAME", "Username length violates policy")
				return
			}
		}
	}

	user, err := h.users.CompleteProfile(r.Context(), pending.UserID, name, username)
	if err != nil {
		if errors.Is(err, service.ErrConflict) {
			web.WriteError(w, http.StatusConflict, "USERNAME_TAKEN", "Username is already in use")
			return
		}
		web.WriteError(w, http.StatusInternalServerError, "UPDATE_PROFILE_FAILED", "Failed to update profile")
		return
	}

	h.ssoManager.Remove(r.Context(), key)
	ip := auth.ClientIP(r, h.trustProxy)
	h.recordAudit(r, service.AuditEntry{
		EventKey:      service.AuditEventProfileCollected,
		Result:        service.AuditResultSuccess,
		ActorID:       user.ID,
		UserID:        user.ID,
		ApplicationID: ar.Row().ApplicationID,
		IPAddress:     ip,
		Payload:       map[string]any{"fields": pending.MissingFields},
	})
	h.finishAuthOrMFA(w, r, ar, user.ID, pending.AMR, ip)
}
