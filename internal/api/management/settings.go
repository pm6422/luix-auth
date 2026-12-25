package management

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/service"
)

func (s *Server) getOIDCSettings(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.settings.GetOIDCConfig(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, cfg)
}

func (s *Server) saveOIDCSettings(w http.ResponseWriter, r *http.Request) {
	var cfg service.OIDCConfig
	if err := web.DecodeJSON(r, &cfg); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	if err := s.settings.SaveOIDCConfig(r.Context(), cfg); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventSettingsUpdate, service.AuditResultSuccess, "", "", map[string]any{"setting": "oidc"})
	web.WriteJSON(w, http.StatusOK, cfg)
}

func (s *Server) getSignInExperience(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.settings.GetSignInExperience(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, cfg)
}

func (s *Server) saveSignInExperience(w http.ResponseWriter, r *http.Request) {
	var cfg service.SignInExperience
	if err := web.DecodeJSON(r, &cfg); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	if err := s.settings.SaveSignInExperience(r.Context(), cfg); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventSettingsUpdate, service.AuditResultSuccess, "", "", map[string]any{"setting": "sign_in_experience"})
	web.WriteJSON(w, http.StatusOK, cfg)
}

func (s *Server) getCustomJWTConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.settings.GetCustomJWTConfig(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, cfg)
}

func (s *Server) saveCustomJWTConfig(w http.ResponseWriter, r *http.Request) {
	var cfg service.CustomJWTConfig
	if err := web.DecodeJSON(r, &cfg); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	if err := s.settings.SaveCustomJWTConfig(r.Context(), cfg); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventSettingsUpdate, service.AuditResultSuccess, "", "", map[string]any{"setting": "custom_jwt"})
	web.WriteJSON(w, http.StatusOK, cfg)
}

func (s *Server) getSecurityPolicy(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.settings.GetSecurityPolicyView(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, cfg)
}

func (s *Server) saveSecurityPolicy(w http.ResponseWriter, r *http.Request) {
	var cfg service.SecurityPolicy
	if err := web.DecodeJSON(r, &cfg); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	if err := s.settings.SaveSecurityPolicy(r.Context(), cfg); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventSettingsUpdate, service.AuditResultSuccess, "", "", map[string]any{"setting": "security"})
	view, err := s.settings.GetSecurityPolicyView(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, view)
}

func (s *Server) getMFAPolicy(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.settings.GetMFAPolicy(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, cfg)
}

func (s *Server) saveMFAPolicy(w http.ResponseWriter, r *http.Request) {
	var cfg service.MFAPolicy
	if err := web.DecodeJSON(r, &cfg); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	if err := s.settings.SaveMFAPolicy(r.Context(), cfg); err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventSettingsUpdate, service.AuditResultSuccess, "", "", map[string]any{"setting": "mfa"})
	view, err := s.settings.GetMFAPolicy(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, view)
}

func (s *Server) listSigningKeys(w http.ResponseWriter, r *http.Request) {
	items, err := s.keys.ListSigningKeyMetadata(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) rotateSigningKey(w http.ResponseWriter, r *http.Request) {
	meta, err := s.keys.RotateSigningKey(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventKeyRotate, service.AuditResultSuccess, "", "", map[string]any{"kind": "signing_key", "kid": meta.ID})
	web.WriteJSON(w, http.StatusOK, meta)
}

func (s *Server) rotateCookieKey(w http.ResponseWriter, r *http.Request) {
	id, err := s.keys.RotateCookieKey(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	s.recordAdminAudit(r, service.AuditEventKeyRotate, service.AuditResultSuccess, "", "", map[string]any{"kind": "cookie_key", "id": id})
	web.WriteJSON(w, http.StatusOK, map[string]string{"id": id})
}

func (s *Server) listAdmins(w http.ResponseWriter, r *http.Request) {
	items, err := s.admins.ListAdmins(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) createAdmin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Email    string `json:"email"`
		Role     string `json:"role"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	adm, err := s.admins.CreateAdmin(r.Context(), body.Username, body.Password, body.Email, body.Role)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, adm)
}

func (s *Server) changeAdminPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	if err := s.admins.ChangePassword(r.Context(), chi.URLParam(r, "id"), body.Password); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) setAdminEnabled(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	if err := s.admins.SetEnabled(r.Context(), chi.URLParam(r, "id"), body.Enabled); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
