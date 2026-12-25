package management

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/service"
)

type applicationPayload struct {
	Name                             string          `json:"name"`
	Description                      string          `json:"description"`
	Type                             string          `json:"type"`
	RedirectURIs                     []string        `json:"redirectUris"`
	PostLogoutRedirectURIs           []string        `json:"postLogoutRedirectUris"`
	CORSAllowedOrigins               []string        `json:"corsAllowedOrigins"`
	CustomData                       json.RawMessage `json:"customData"`
	IDTokenTTLSec                    int32           `json:"idTokenTtlSec"`
	RefreshTokenTTLSec               int32           `json:"refreshTokenTtlSec"`
	RotateRefreshToken               bool            `json:"rotateRefreshToken"`
	AlwaysIssueRefreshToken          bool            `json:"alwaysIssueRefreshToken"`
	BackchannelLogoutURI             *string         `json:"backchannelLogoutUri"`
	BackchannelLogoutSessionRequired bool            `json:"backchannelLogoutSessionRequired"`
	BrandingEnabled                  bool            `json:"brandingEnabled"`
	BrandingConfig                   json.RawMessage `json:"brandingConfig"`
	AccessControlEnabled             bool            `json:"accessControlEnabled"`
}

func (p applicationPayload) toInput() service.ApplicationInput {
	return service.ApplicationInput{
		Name:                             p.Name,
		Description:                      p.Description,
		Type:                             p.Type,
		RedirectURIs:                     p.RedirectURIs,
		PostLogoutRedirectURIs:           p.PostLogoutRedirectURIs,
		CORSAllowedOrigins:               p.CORSAllowedOrigins,
		CustomData:                       rawJSONString(p.CustomData),
		IDTokenTTLSec:                    p.IDTokenTTLSec,
		RefreshTokenTTLSec:               p.RefreshTokenTTLSec,
		RotateRefreshToken:               p.RotateRefreshToken,
		AlwaysIssueRefreshToken:          p.AlwaysIssueRefreshToken,
		BackchannelLogoutURI:             p.BackchannelLogoutURI,
		BackchannelLogoutSessionRequired: p.BackchannelLogoutSessionRequired,
		BrandingEnabled:                  p.BrandingEnabled,
		BrandingConfig:                   rawJSONString(p.BrandingConfig),
		AccessControlEnabled:             p.AccessControlEnabled,
	}
}

func (s *Server) listApplications(w http.ResponseWriter, r *http.Request) {
	list, err := s.apps.List(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(list)})
}

func (s *Server) createApplication(w http.ResponseWriter, r *http.Request) {
	var body applicationPayload
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	app, defaultSecret, err := s.apps.Create(r.Context(), body.toInput())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventAppCreate, service.AuditResultSuccess, "", app.ID, map[string]any{
		"name": app.Name,
		"type": app.Type,
	})
	resp := map[string]any{"application": app}
	if defaultSecret != nil {
		resp["defaultSecret"] = defaultSecret
	}
	web.WriteJSON(w, http.StatusCreated, resp)
}

func (s *Server) getApplication(w http.ResponseWriter, r *http.Request) {
	app, err := s.apps.GetByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, app)
}

func (s *Server) updateApplication(w http.ResponseWriter, r *http.Request) {
	var body applicationPayload
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	app, err := s.apps.Update(r.Context(), chi.URLParam(r, "id"), body.toInput())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, app)
}

func (s *Server) deleteApplication(w http.ResponseWriter, r *http.Request) {
	appID := chi.URLParam(r, "id")
	if err := s.apps.Delete(r.Context(), appID); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventAppDelete, service.AuditResultSuccess, "", "", map[string]any{"deletedApplicationId": appID})
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listAppSecrets(w http.ResponseWriter, r *http.Request) {
	secrets, err := s.apps.ListSecrets(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(secrets)})
}

func (s *Server) createAppSecret(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name      string     `json:"name"`
		ExpiresAt *time.Time `json:"expiresAt"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	sec, err := s.apps.CreateSecret(r.Context(), chi.URLParam(r, "id"), body.Name, body.ExpiresAt)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, sec)
}

func (s *Server) deleteAppSecret(w http.ResponseWriter, r *http.Request) {
	if err := s.apps.DeleteSecret(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "secretId")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listAppAccessRules(w http.ResponseWriter, r *http.Request) {
	rules, err := s.apps.ListAccessRules(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(rules)})
}

func (s *Server) addAppAccessRule(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RuleType       string  `json:"ruleType"`
		TargetID       string  `json:"targetId"`
		OrganizationID *string `json:"organizationId"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	rule, err := s.apps.AddAccessRule(r.Context(), chi.URLParam(r, "id"), body.RuleType, body.TargetID, body.OrganizationID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, rule)
}

func (s *Server) deleteAppAccessRule(w http.ResponseWriter, r *http.Request) {
	if err := s.apps.DeleteAccessRule(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "ruleId")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listAppRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := s.rbac.ListRolesByApplicationID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(roles)})
}

func (s *Server) addAppRole(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RoleID string `json:"roleId"`
	}
	if err := web.DecodeJSON(r, &body); err != nil || body.RoleID == "" {
		web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "roleId is required")
		return
	}
	if err := s.rbac.AddApplicationRole(r.Context(), chi.URLParam(r, "id"), body.RoleID); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (s *Server) removeAppRole(w http.ResponseWriter, r *http.Request) {
	if err := s.rbac.RemoveApplicationRole(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "roleId")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func rawJSONString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "{}"
	}
	return string(raw)
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

// Kept solely for type constraint verification.
var _ db.Application
