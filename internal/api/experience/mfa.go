package experience

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/oidcprovider"
	"github.com/pm6422/luix-passport/internal/service"
)

const (
	pendingMFASessionPrefix     = "pending_mfa:"
	pendingTOTPSessionPrefix    = "pending_totp:"
	pendingWARegSessionPrefix   = "pending_wa_reg:"
	pendingWALoginSessionPrefix = "pending_wa_login:"
)

type pendingMFAState struct {
	UserID    string    `json:"userId"`
	AMR       []string  `json:"amr"`
	Stage     string    `json:"stage"` // "verify" | "enroll"
	CreatedAt time.Time `json:"createdAt"`
}

func (h *Handler) finishAuthOrMFA(
	w http.ResponseWriter,
	r *http.Request,
	ar *oidcprovider.AuthRequest,
	userID string,
	amr []string,
	ip string,
) {
	if h.mfa == nil {
		h.completeWithSession(w, r, ar, userID, amr, ip, nil)
		return
	}
	policy, err := h.settings.GetMFAPolicy(r.Context())
	if err != nil {
		h.completeWithSession(w, r, ar, userID, amr, ip, nil)
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "USER_LOAD_FAILED", "Failed to load user account")
		return
	}

	// Skip MFA when the browser presents a valid trusted-device cookie.
	if policy.TrustedDeviceEnabled {
		if c, cErr := r.Cookie(service.TrustedDeviceCookieName); cErr == nil && h.mfa.IsTrustedDevice(r.Context(), userID, c.Value, ip) {
			h.completeWithSession(w, r, ar, userID, amr, ip, nil)
			return
		}
	}

	factors, _ := h.mfa.ListUserFactors(r.Context(), userID)
	hasTOTP := false
	hasWebAuthn := false
	for _, f := range factors {
		if f.FactorType == service.MFAFactorTOTP {
			hasTOTP = true
		} else if f.FactorType == service.MFAFactorWebAuthn {
			hasWebAuthn = true
		}
	}
	hasEmailMFA := policy.EmailEnabled && user.EmailVerified && user.Email != nil && *user.Email != "" && h.verification != nil && h.verification.HasEmailConnector(r.Context())
	unusedBackups, _ := h.mfa.CountUnusedBackupCodes(r.Context(), userID)

	mandatory := policy.Policy == "mandatory" || user.MfaRequired

	var available []string
	if hasTOTP {
		available = append(available, service.MFAFactorTOTP)
	}
	if hasWebAuthn {
		available = append(available, service.MFAFactorWebAuthn)
	}
	if (mandatory || len(available) > 0) && hasEmailMFA {
		available = append(available, service.MFAFactorEmail)
	}
	if len(available) > 0 && policy.BackupCodesEnabled && unusedBackups > 0 {
		available = append(available, "backup_code")
	}

	if len(available) > 0 {
		h.savePendingMFA(r, ar.GetID(), pendingMFAState{
			UserID:    userID,
			AMR:       amr,
			Stage:     "verify",
			CreatedAt: time.Now().UTC(),
		})
		web.WriteJSON(w, http.StatusOK, map[string]any{
			"nextStep":             "mfa_verify",
			"availableMethods":     available,
			"trustedDeviceEnabled": policy.TrustedDeviceEnabled,
			"trustedDeviceTtlDays": policy.TrustedDeviceTTLDays,
		})
		return
	}

	if mandatory {
		var enrollable []string
		if policy.TotpEnabled {
			enrollable = append(enrollable, service.MFAFactorTOTP)
		}
		if policy.WebAuthnEnabled {
			enrollable = append(enrollable, service.MFAFactorWebAuthn)
		}
		if len(enrollable) > 0 {
			h.savePendingMFA(r, ar.GetID(), pendingMFAState{
				UserID:    userID,
				AMR:       amr,
				Stage:     "enroll",
				CreatedAt: time.Now().UTC(),
			})
			web.WriteJSON(w, http.StatusOK, map[string]any{
				"nextStep":             "mfa_enroll",
				"enrollableMethods":    enrollable,
				"trustedDeviceEnabled": policy.TrustedDeviceEnabled,
				"trustedDeviceTtlDays": policy.TrustedDeviceTTLDays,
			})
			return
		}
	}

	h.completeWithSession(w, r, ar, userID, amr, ip, nil)
}

func (h *Handler) savePendingMFA(r *http.Request, authReqID string, st pendingMFAState) {
	if raw, err := json.Marshal(st); err == nil {
		h.ssoManager.Put(r.Context(), pendingMFASessionPrefix+authReqID, string(raw))
	}
}

func (h *Handler) loadPendingMFA(r *http.Request, authReqID string) (*pendingMFAState, bool) {
	raw := h.ssoManager.GetString(r.Context(), pendingMFASessionPrefix+authReqID)
	if raw == "" {
		return nil, false
	}
	var st pendingMFAState
	if err := json.Unmarshal([]byte(raw), &st); err != nil || time.Since(st.CreatedAt) > 15*time.Minute {
		h.ssoManager.Remove(r.Context(), pendingMFASessionPrefix+authReqID)
		return nil, false
	}
	return &st, true
}

func (h *Handler) clearPendingMFA(r *http.Request, authReqID string) {
	h.ssoManager.Remove(r.Context(), pendingMFASessionPrefix+authReqID)
	h.ssoManager.Remove(r.Context(), pendingTOTPSessionPrefix+authReqID)
	h.ssoManager.Remove(r.Context(), pendingWARegSessionPrefix+authReqID)
	h.ssoManager.Remove(r.Context(), pendingWALoginSessionPrefix+authReqID)
}

func (h *Handler) maybeIssueTrustedDeviceCookie(w http.ResponseWriter, r *http.Request, userID, ip string, trustDevice bool) {
	if !trustDevice || h.mfa == nil {
		return
	}
	policy, err := h.settings.GetMFAPolicy(r.Context())
	if err != nil || !policy.TrustedDeviceEnabled {
		return
	}
	ttlDays := policy.TrustedDeviceTTLDays
	if ttlDays < 1 {
		ttlDays = 30
	}
	token, err := h.mfa.CreateTrustedDevice(r.Context(), userID, r.UserAgent(), ip, ttlDays)
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     service.TrustedDeviceCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   ttlDays * 86400,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) completeWithSession(
	w http.ResponseWriter,
	r *http.Request,
	ar *oidcprovider.AuthRequest,
	userID string,
	amr []string,
	ip string,
	backupCodes []string,
) {
	redirectTo, err := h.establishSessionAndComplete(w, r, ar, userID, amr, ip)
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "SESSION_ERROR", "Failed to establish SSO session")
		return
	}
	resp := map[string]any{"redirectTo": redirectTo}
	if len(backupCodes) > 0 {
		resp["backupCodes"] = backupCodes
	}
	web.WriteJSON(w, http.StatusOK, resp)
}

func appendAMR(base []string, extra string) []string {
	for _, a := range base {
		if a == extra {
			return base
		}
	}
	out := make([]string, len(base), len(base)+1)
	copy(out, base)
	return append(out, extra)
}

// HandleMFATOTPSetup generates a TOTP secret and QR code for the pending MFA enrollment session.
func (h *Handler) HandleMFATOTPSetup(w http.ResponseWriter, r *http.Request) {
	if h.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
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
	pending, ok := h.loadPendingMFA(r, ar.GetID())
	if !ok {
		web.WriteError(w, http.StatusBadRequest, "MFA_SESSION_EXPIRED", "MFA session expired; please sign in again")
		return
	}
	user, err := h.users.GetByID(r.Context(), pending.UserID)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "USER_NOT_FOUND", "User not found")
		return
	}
	sie, _ := h.settings.GetSignInExperience(r.Context())
	setup, err := h.mfa.BeginTOTPEnrollment(user, sie.SiteName)
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "TOTP_SETUP_FAILED", "Failed to initialize TOTP setup")
		return
	}
	h.ssoManager.Put(r.Context(), pendingTOTPSessionPrefix+ar.GetID(), setup.Secret)
	web.WriteJSON(w, http.StatusOK, setup)
}

// HandleMFATOTPConfirm verifies the user's first TOTP code, saves the factor, optionally trusts the device, and completes SSO.
func (h *Handler) HandleMFATOTPConfirm(w http.ResponseWriter, r *http.Request) {
	if h.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
		Name          string `json:"name"`
		Code          string `json:"code"`
		TrustDevice   bool   `json:"trustDevice"`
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
	pending, ok := h.loadPendingMFA(r, ar.GetID())
	if !ok {
		web.WriteError(w, http.StatusBadRequest, "MFA_SESSION_EXPIRED", "MFA session expired; please sign in again")
		return
	}
	secret := h.ssoManager.GetString(r.Context(), pendingTOTPSessionPrefix+ar.GetID())
	if secret == "" {
		web.WriteError(w, http.StatusBadRequest, "TOTP_NOT_STARTED", "Please start TOTP setup first")
		return
	}
	backupCodes, err := h.mfa.ConfirmTOTPEnrollment(r.Context(), pending.UserID, body.Name, secret, body.Code)
	if err != nil {
		if errors.Is(err, service.ErrInvalidMFACode) {
			web.WriteError(w, http.StatusUnauthorized, "INVALID_MFA_CODE", "Invalid authenticator code")
			return
		}
		web.WriteError(w, http.StatusInternalServerError, "MFA_ENROLL_FAILED", "Failed to save TOTP factor")
		return
	}
	ip := auth.ClientIP(r, h.trustProxy)
	h.clearPendingMFA(r, ar.GetID())
	h.maybeIssueTrustedDeviceCookie(w, r, pending.UserID, ip, body.TrustDevice)
	h.recordAudit(r, service.AuditEntry{
		EventKey:      service.AuditEventMFAEnroll,
		Result:        service.AuditResultSuccess,
		ActorID:       pending.UserID,
		UserID:        pending.UserID,
		ApplicationID: ar.Row().ApplicationID,
		IPAddress:     ip,
		Payload:       map[string]any{"method": "totp"},
	})
	h.completeWithSession(w, r, ar, pending.UserID, appendAMR(pending.AMR, "mfa"), ip, backupCodes)
}

// HandleMFAWebAuthnRegisterStart begins Passkey registration for a pending MFA session.
func (h *Handler) HandleMFAWebAuthnRegisterStart(w http.ResponseWriter, r *http.Request) {
	if h.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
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
	pending, ok := h.loadPendingMFA(r, ar.GetID())
	if !ok {
		web.WriteError(w, http.StatusBadRequest, "MFA_SESSION_EXPIRED", "MFA session expired; please sign in again")
		return
	}
	user, err := h.users.GetByID(r.Context(), pending.UserID)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "USER_NOT_FOUND", "User not found")
		return
	}
	sie, _ := h.settings.GetSignInExperience(r.Context())
	options, sessData, err := h.mfa.BeginPasskeyRegistration(r.Context(), user, sie.SiteName)
	if err != nil {
		web.WriteError(w, http.StatusInternalServerError, "WEBAUTHN_INIT_FAILED", "Failed to start Passkey registration")
		return
	}
	raw, _ := json.Marshal(sessData)
	h.ssoManager.Put(r.Context(), pendingWARegSessionPrefix+ar.GetID(), string(raw))
	web.WriteJSON(w, http.StatusOK, options)
}

// HandleMFAWebAuthnRegisterFinish completes Passkey registration (params passed via query string so body stays raw WebAuthn JSON).
func (h *Handler) HandleMFAWebAuthnRegisterFinish(w http.ResponseWriter, r *http.Request) {
	if h.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	ar, err := h.loadBoundAuthRequest(r, r.URL.Query().Get("authRequestId"))
	if err != nil {
		writeBoundJSONError(w, err)
		return
	}
	pending, ok := h.loadPendingMFA(r, ar.GetID())
	if !ok {
		web.WriteError(w, http.StatusBadRequest, "MFA_SESSION_EXPIRED", "MFA session expired; please sign in again")
		return
	}
	rawSess := h.ssoManager.PopString(r.Context(), pendingWARegSessionPrefix+ar.GetID())
	var sessData webauthn.SessionData
	if rawSess == "" || json.Unmarshal([]byte(rawSess), &sessData) != nil {
		web.WriteError(w, http.StatusBadRequest, "WEBAUTHN_SESSION_EXPIRED", "Passkey registration session expired")
		return
	}
	user, err := h.users.GetByID(r.Context(), pending.UserID)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "USER_NOT_FOUND", "User not found")
		return
	}
	sie, _ := h.settings.GetSignInExperience(r.Context())
	backupCodes, err := h.mfa.FinishPasskeyRegistration(r.Context(), user, sie.SiteName, r.URL.Query().Get("name"), &sessData, r)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "WEBAUTHN_VERIFY_FAILED", err.Error())
		return
	}
	trustDevice := strings.EqualFold(r.URL.Query().Get("trustDevice"), "true")
	ip := auth.ClientIP(r, h.trustProxy)
	h.clearPendingMFA(r, ar.GetID())
	h.maybeIssueTrustedDeviceCookie(w, r, pending.UserID, ip, trustDevice)
	h.recordAudit(r, service.AuditEntry{
		EventKey:      service.AuditEventMFAEnroll,
		Result:        service.AuditResultSuccess,
		ActorID:       pending.UserID,
		UserID:        pending.UserID,
		ApplicationID: ar.Row().ApplicationID,
		IPAddress:     ip,
		Payload:       map[string]any{"method": "webauthn"},
	})
	h.completeWithSession(w, r, ar, pending.UserID, appendAMR(pending.AMR, "mfa"), ip, backupCodes)
}

// HandleMFAWebAuthnVerifyStart begins Passkey assertion verification for a pending MFA challenge.
func (h *Handler) HandleMFAWebAuthnVerifyStart(w http.ResponseWriter, r *http.Request) {
	if h.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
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
	pending, ok := h.loadPendingMFA(r, ar.GetID())
	if !ok {
		web.WriteError(w, http.StatusBadRequest, "MFA_SESSION_EXPIRED", "MFA session expired; please sign in again")
		return
	}
	user, err := h.users.GetByID(r.Context(), pending.UserID)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "USER_NOT_FOUND", "User not found")
		return
	}
	sie, _ := h.settings.GetSignInExperience(r.Context())
	options, sessData, err := h.mfa.BeginPasskeyLogin(r.Context(), user, sie.SiteName)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "WEBAUTHN_NOT_AVAILABLE", "No registered Passkeys found for this user")
		return
	}
	raw, _ := json.Marshal(sessData)
	h.ssoManager.Put(r.Context(), pendingWALoginSessionPrefix+ar.GetID(), string(raw))
	web.WriteJSON(w, http.StatusOK, options)
}

// HandleMFAWebAuthnVerifyFinish completes Passkey MFA verification.
func (h *Handler) HandleMFAWebAuthnVerifyFinish(w http.ResponseWriter, r *http.Request) {
	if h.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	ar, err := h.loadBoundAuthRequest(r, r.URL.Query().Get("authRequestId"))
	if err != nil {
		writeBoundJSONError(w, err)
		return
	}
	pending, ok := h.loadPendingMFA(r, ar.GetID())
	if !ok {
		web.WriteError(w, http.StatusBadRequest, "MFA_SESSION_EXPIRED", "MFA session expired; please sign in again")
		return
	}
	rawSess := h.ssoManager.PopString(r.Context(), pendingWALoginSessionPrefix+ar.GetID())
	var sessData webauthn.SessionData
	if rawSess == "" || json.Unmarshal([]byte(rawSess), &sessData) != nil {
		web.WriteError(w, http.StatusBadRequest, "WEBAUTHN_SESSION_EXPIRED", "Passkey verification session expired")
		return
	}
	user, err := h.users.GetByID(r.Context(), pending.UserID)
	if err != nil {
		web.WriteError(w, http.StatusBadRequest, "USER_NOT_FOUND", "User not found")
		return
	}
	sie, _ := h.settings.GetSignInExperience(r.Context())
	ip := auth.ClientIP(r, h.trustProxy)
	if err := h.mfa.FinishPasskeyLogin(r.Context(), user, sie.SiteName, &sessData, r); err != nil {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventMFAVerify,
			Result:        service.AuditResultFailed,
			ActorID:       pending.UserID,
			UserID:        pending.UserID,
			ApplicationID: ar.Row().ApplicationID,
			IPAddress:     ip,
			Payload:       map[string]any{"method": "webauthn"},
		})
		web.WriteError(w, http.StatusUnauthorized, "INVALID_MFA_CODE", "Passkey verification failed")
		return
	}
	trustDevice := strings.EqualFold(r.URL.Query().Get("trustDevice"), "true")
	h.clearPendingMFA(r, ar.GetID())
	h.maybeIssueTrustedDeviceCookie(w, r, pending.UserID, ip, trustDevice)
	h.recordAudit(r, service.AuditEntry{
		EventKey:      service.AuditEventMFAVerify,
		Result:        service.AuditResultSuccess,
		ActorID:       pending.UserID,
		UserID:        pending.UserID,
		ApplicationID: ar.Row().ApplicationID,
		IPAddress:     ip,
		Payload:       map[string]any{"method": "webauthn"},
	})
	h.completeWithSession(w, r, ar, pending.UserID, appendAMR(pending.AMR, "mfa"), ip, nil)
}

// HandleMFAEmailSend sends an MFA verification code to the pending user's verified email address.
func (h *Handler) HandleMFAEmailSend(w http.ResponseWriter, r *http.Request) {
	if h.verification == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "EMAIL_NOT_CONFIGURED", "Email service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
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
	pending, ok := h.loadPendingMFA(r, ar.GetID())
	if !ok {
		web.WriteError(w, http.StatusBadRequest, "MFA_SESSION_EXPIRED", "MFA session expired; please sign in again")
		return
	}
	user, err := h.users.GetByID(r.Context(), pending.UserID)
	if err != nil || !user.EmailVerified || user.Email == nil || *user.Email == "" {
		web.WriteError(w, http.StatusBadRequest, "EMAIL_NOT_VERIFIED", "User does not have a verified email address")
		return
	}
	if err := h.verification.SendEmailCode(r.Context(), *user.Email, service.VerifyPurposeMFA); err != nil {
		if errors.Is(err, service.ErrRateLimited) {
			web.WriteError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Please wait before requesting another code")
			return
		}
		web.WriteError(w, http.StatusBadGateway, "EMAIL_SEND_FAILED", "Failed to send MFA verification email")
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// HandleMFAVerify verifies a TOTP, email OTP, or backup recovery code for a pending MFA challenge.
func (h *Handler) HandleMFAVerify(w http.ResponseWriter, r *http.Request) {
	if h.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	var body struct {
		AuthRequestID string `json:"authRequestId"`
		Method        string `json:"method"` // "totp" | "email" | "backup_code"
		Code          string `json:"code"`
		TrustDevice   bool   `json:"trustDevice"`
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
	pending, ok := h.loadPendingMFA(r, ar.GetID())
	if !ok {
		web.WriteError(w, http.StatusBadRequest, "MFA_SESSION_EXPIRED", "MFA session expired; please sign in again")
		return
	}
	ip := auth.ClientIP(r, h.trustProxy)
	method := strings.ToLower(strings.TrimSpace(body.Method))
	var verifyErr error
	switch method {
	case service.MFAFactorTOTP:
		verifyErr = h.mfa.VerifyUserTOTP(r.Context(), pending.UserID, body.Code)
	case "backup_code":
		verifyErr = h.mfa.VerifyAndConsumeBackupCode(r.Context(), pending.UserID, body.Code)
	case service.MFAFactorEmail:
		if h.verification == nil {
			verifyErr = service.ErrInvalidMFACode
			break
		}
		user, uErr := h.users.GetByID(r.Context(), pending.UserID)
		if uErr != nil || !user.EmailVerified || user.Email == nil || *user.Email == "" {
			verifyErr = service.ErrInvalidMFACode
			break
		}
		verifyErr = h.verification.VerifyEmailCode(r.Context(), *user.Email, service.VerifyPurposeMFA, body.Code)
	default:
		web.WriteError(w, http.StatusBadRequest, "INVALID_METHOD", "Unsupported MFA method")
		return
	}

	if verifyErr != nil {
		h.recordAudit(r, service.AuditEntry{
			EventKey:      service.AuditEventMFAVerify,
			Result:        service.AuditResultFailed,
			ActorID:       pending.UserID,
			UserID:        pending.UserID,
			ApplicationID: ar.Row().ApplicationID,
			IPAddress:     ip,
			Payload:       map[string]any{"method": method},
		})
		web.WriteError(w, http.StatusUnauthorized, "INVALID_MFA_CODE", "Invalid verification code")
		return
	}

	h.clearPendingMFA(r, ar.GetID())
	h.maybeIssueTrustedDeviceCookie(w, r, pending.UserID, ip, body.TrustDevice)
	h.recordAudit(r, service.AuditEntry{
		EventKey:      service.AuditEventMFAVerify,
		Result:        service.AuditResultSuccess,
		ActorID:       pending.UserID,
		UserID:        pending.UserID,
		ApplicationID: ar.Row().ApplicationID,
		IPAddress:     ip,
		Payload:       map[string]any{"method": method},
	})
	h.completeWithSession(w, r, ar, pending.UserID, appendAMR(pending.AMR, "mfa"), ip, nil)
}
