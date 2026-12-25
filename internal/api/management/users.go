package management

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/service"
)

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	items, total, err := s.users.List(r.Context(), q, int32(limit), int32(offset))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{
		"items":  nonNil(items),
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username        string          `json:"username"`
		Email           string          `json:"email"`
		EmailVerified   bool            `json:"emailVerified"`
		Phone           string          `json:"phone"`
		PhoneVerified   bool            `json:"phoneVerified"`
		Name            string          `json:"name"`
		AvatarURL       string          `json:"avatarUrl"`
		Password        string          `json:"password"`
		Profile         json.RawMessage `json:"profile"`
		CustomData      json.RawMessage `json:"customData"`
		RegisteredAppID *string         `json:"registeredAppId"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	u, err := s.users.Create(r.Context(), service.CreateUserInput{
		Username:        body.Username,
		Email:           body.Email,
		EmailVerified:   body.EmailVerified,
		Phone:           body.Phone,
		PhoneVerified:   body.PhoneVerified,
		Name:            body.Name,
		AvatarURL:       body.AvatarURL,
		Password:        body.Password,
		Profile:         rawJSONString(body.Profile),
		CustomData:      rawJSONString(body.CustomData),
		RegisteredAppID: body.RegisteredAppID,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserCreate, service.AuditResultSuccess, u.ID, "", map[string]any{
		"username": u.Username,
		"email":    u.Email,
	})
	web.WriteJSON(w, http.StatusCreated, u)
}

func (s *Server) getUser(w http.ResponseWriter, r *http.Request) {
	u, err := s.users.GetViewByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, u)
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username      string          `json:"username"`
		Email         string          `json:"email"`
		EmailVerified bool            `json:"emailVerified"`
		Phone         string          `json:"phone"`
		PhoneVerified bool            `json:"phoneVerified"`
		Name          string          `json:"name"`
		AvatarURL     string          `json:"avatarUrl"`
		MFARequired   bool            `json:"mfaRequired"`
		Profile       json.RawMessage `json:"profile"`
		CustomData    json.RawMessage `json:"customData"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	u, err := s.users.Update(r.Context(), chi.URLParam(r, "id"), service.UpdateUserInput{
		Username:      body.Username,
		Email:         body.Email,
		EmailVerified: body.EmailVerified,
		Phone:         body.Phone,
		PhoneVerified: body.PhoneVerified,
		Name:          body.Name,
		AvatarURL:     body.AvatarURL,
		MFARequired:   body.MFARequired,
		Profile:       rawJSONString(body.Profile),
		CustomData:    rawJSONString(body.CustomData),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserUpdate, service.AuditResultSuccess, u.ID, "", map[string]any{
		"mfaRequired": u.MFARequired,
	})
	web.WriteJSON(w, http.StatusOK, u)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	if err := s.users.Delete(r.Context(), userID); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserDelete, service.AuditResultSuccess, "", "", map[string]any{"deletedUserId": userID})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) updateUserPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	userID := chi.URLParam(r, "id")
	if err := s.users.UpdatePassword(r.Context(), userID, body.Password); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserResetPassword, service.AuditResultSuccess, userID, "", nil)
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) setUserSuspended(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Suspended bool `json:"suspended"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	userID := chi.URLParam(r, "id")
	if err := s.users.SetSuspended(r.Context(), userID, body.Suspended); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserSuspend, service.AuditResultSuccess, userID, "", map[string]any{"suspended": body.Suspended})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listUserRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := s.users.ListRoles(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(roles)})
}

func (s *Server) assignUserRole(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RoleID string `json:"roleId"`
	}
	if err := web.DecodeJSON(r, &body); err != nil || body.RoleID == "" {
		web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "roleId is required")
		return
	}
	if err := s.users.AssignRole(r.Context(), chi.URLParam(r, "id"), body.RoleID); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (s *Server) removeUserRole(w http.ResponseWriter, r *http.Request) {
	if err := s.users.RemoveRole(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "roleId")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listUserIdentities(w http.ResponseWriter, r *http.Request) {
	idents, err := s.users.ListIdentities(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(idents)})
}

func (s *Server) deleteUserIdentity(w http.ResponseWriter, r *http.Request) {
	if err := s.users.DeleteIdentity(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "identityId")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listUserSessions(w http.ResponseWriter, r *http.Request) {
	if s.sessions == nil {
		web.WriteJSON(w, http.StatusOK, map[string]any{"items": []service.UserSessionView{}})
		return
	}
	items, err := s.sessions.ListActiveByUser(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) revokeUserSession(w http.ResponseWriter, r *http.Request) {
	if s.sessions == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "SESSION_SERVICE_UNAVAILABLE", "Session service is not configured")
		return
	}
	userID := chi.URLParam(r, "id")
	sessionID := chi.URLParam(r, "sessionId")
	if err := s.sessions.RevokeForUser(r.Context(), userID, sessionID); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserRevokeSession, service.AuditResultSuccess, userID, "", map[string]any{
		"scope":     "single",
		"sessionId": sessionID,
	})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) revokeAllUserSessions(w http.ResponseWriter, r *http.Request) {
	if s.sessions == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "SESSION_SERVICE_UNAVAILABLE", "Session service is not configured")
		return
	}
	userID := chi.URLParam(r, "id")
	if err := s.sessions.RevokeAllForUser(r.Context(), userID); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserRevokeSession, service.AuditResultSuccess, userID, "", map[string]any{
		"scope": "all",
	})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listUserMFAFactors(w http.ResponseWriter, r *http.Request) {
	if s.mfa == nil {
		web.WriteJSON(w, http.StatusOK, map[string]any{"items": []service.MFAFactorView{}, "unusedBackupCodes": 0})
		return
	}
	userID := chi.URLParam(r, "id")
	items, err := s.mfa.ListUserFactors(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	backups, _ := s.mfa.CountUnusedBackupCodes(r.Context(), userID)
	web.WriteJSON(w, http.StatusOK, map[string]any{
		"items":             nonNil(items),
		"unusedBackupCodes": backups,
	})
}

func (s *Server) deleteUserMFAFactor(w http.ResponseWriter, r *http.Request) {
	if s.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	userID := chi.URLParam(r, "id")
	factorID := chi.URLParam(r, "factorId")
	if err := s.mfa.DeleteUserFactor(r.Context(), userID, factorID); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserMFARemoved, service.AuditResultSuccess, userID, "", map[string]any{
		"scope":    "single",
		"factorId": factorID,
	})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) resetUserMFA(w http.ResponseWriter, r *http.Request) {
	if s.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	userID := chi.URLParam(r, "id")
	if err := s.mfa.ResetUserMFA(r.Context(), userID); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserMFARemoved, service.AuditResultSuccess, userID, "", map[string]any{
		"scope": "all",
	})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listUserTrustedDevices(w http.ResponseWriter, r *http.Request) {
	if s.mfa == nil {
		web.WriteJSON(w, http.StatusOK, map[string]any{"items": []service.TrustedDeviceView{}})
		return
	}
	items, err := s.mfa.ListTrustedDevices(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) revokeUserTrustedDevice(w http.ResponseWriter, r *http.Request) {
	if s.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	userID := chi.URLParam(r, "id")
	deviceID := chi.URLParam(r, "deviceId")
	if err := s.mfa.RevokeTrustedDevice(r.Context(), userID, deviceID); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserDeviceRevoked, service.AuditResultSuccess, userID, "", map[string]any{
		"scope":    "single",
		"deviceId": deviceID,
	})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) revokeAllUserTrustedDevices(w http.ResponseWriter, r *http.Request) {
	if s.mfa == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "MFA_UNAVAILABLE", "MFA service is not configured")
		return
	}
	userID := chi.URLParam(r, "id")
	if err := s.mfa.RevokeAllTrustedDevices(r.Context(), userID); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventUserDeviceRevoked, service.AuditResultSuccess, userID, "", map[string]any{
		"scope": "all",
	})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
