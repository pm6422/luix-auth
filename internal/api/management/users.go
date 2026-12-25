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
	web.WriteJSON(w, http.StatusOK, u)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	if err := s.users.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeServiceError(w, err)
		return
	}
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
	if err := s.users.UpdatePassword(r.Context(), chi.URLParam(r, "id"), body.Password); err != nil {
		writeServiceError(w, err)
		return
	}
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
	if err := s.users.SetSuspended(r.Context(), chi.URLParam(r, "id"), body.Suspended); err != nil {
		writeServiceError(w, err)
		return
	}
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
