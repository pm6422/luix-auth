package management

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
)

func (s *Server) listResources(w http.ResponseWriter, r *http.Request) {
	items, err := s.rbac.ListResources(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) createResource(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name              string `json:"name"`
		Indicator         string `json:"indicator"`
		AccessTokenTTLSec int32  `json:"accessTokenTtlSec"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	res, err := s.rbac.CreateResource(r.Context(), body.Name, body.Indicator, body.AccessTokenTTLSec)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, res)
}

func (s *Server) getResource(w http.ResponseWriter, r *http.Request) {
	res, err := s.rbac.GetResourceByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, res)
}

func (s *Server) updateResource(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name              string `json:"name"`
		AccessTokenTTLSec int32  `json:"accessTokenTtlSec"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	res, err := s.rbac.UpdateResource(r.Context(), chi.URLParam(r, "id"), body.Name, body.AccessTokenTTLSec)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, res)
}

func (s *Server) deleteResource(w http.ResponseWriter, r *http.Request) {
	if err := s.rbac.DeleteResource(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listScopes(w http.ResponseWriter, r *http.Request) {
	items, err := s.rbac.ListScopes(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) createScope(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	scope, err := s.rbac.CreateScope(r.Context(), chi.URLParam(r, "id"), body.Name, body.Description)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, scope)
}

func (s *Server) deleteScope(w http.ResponseWriter, r *http.Request) {
	if err := s.rbac.DeleteScope(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "scopeId")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) {
	items, err := s.rbac.ListRoles(r.Context(), r.URL.Query().Get("type"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) createRole(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Type        string `json:"type"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	role, err := s.rbac.CreateRole(r.Context(), body.Name, body.Description, body.Type)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, role)
}

func (s *Server) getRole(w http.ResponseWriter, r *http.Request) {
	role, err := s.rbac.GetRoleByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, role)
}

func (s *Server) updateRole(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	role, err := s.rbac.UpdateRole(r.Context(), chi.URLParam(r, "id"), body.Name, body.Description)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, role)
}

func (s *Server) deleteRole(w http.ResponseWriter, r *http.Request) {
	if err := s.rbac.DeleteRole(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) listRoleScopes(w http.ResponseWriter, r *http.Request) {
	items, err := s.rbac.ListRoleScopes(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) addRoleScope(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ScopeID string `json:"scopeId"`
	}
	if err := web.DecodeJSON(r, &body); err != nil || body.ScopeID == "" {
		web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "scopeId is required")
		return
	}
	if err := s.rbac.AddRoleScope(r.Context(), chi.URLParam(r, "id"), body.ScopeID); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (s *Server) removeRoleScope(w http.ResponseWriter, r *http.Request) {
	if err := s.rbac.RemoveRoleScope(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "scopeId")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
