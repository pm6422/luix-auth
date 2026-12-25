package management

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/service"
)

type connectorPayload struct {
	Slug         string          `json:"slug"`
	ConnectorKey string          `json:"connectorKey"`
	Category     string          `json:"category"`
	Name         string          `json:"name"`
	Config       json.RawMessage `json:"config"`
	Enabled      bool            `json:"enabled"`
	SortOrder    int32           `json:"sortOrder"`
	Metadata     json.RawMessage `json:"metadata"`
}

func (s *Server) listConnectors(w http.ResponseWriter, r *http.Request) {
	items, err := s.connectors.List(r.Context(), r.URL.Query().Get("category"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) createConnector(w http.ResponseWriter, r *http.Request) {
	var body connectorPayload
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	view, err := s.connectors.Create(r.Context(), service.ConnectorInput{
		Slug:         body.Slug,
		ConnectorKey: body.ConnectorKey,
		Category:     body.Category,
		Name:         body.Name,
		Config:       body.Config,
		Enabled:      body.Enabled,
		SortOrder:    body.SortOrder,
		Metadata:     rawJSONString(body.Metadata),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusCreated, view)
}

func (s *Server) getConnector(w http.ResponseWriter, r *http.Request) {
	view, err := s.connectors.GetViewByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, view)
}

func (s *Server) updateConnector(w http.ResponseWriter, r *http.Request) {
	var body connectorPayload
	if err := web.DecodeJSON(r, &body); err != nil {
		web.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request payload")
		return
	}
	view, err := s.connectors.Update(r.Context(), chi.URLParam(r, "id"), service.ConnectorInput{
		Name:      body.Name,
		Config:    body.Config,
		Enabled:   body.Enabled,
		SortOrder: body.SortOrder,
		Metadata:  strings.TrimSpace(string(body.Metadata)),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, view)
}

func (s *Server) deleteConnector(w http.ResponseWriter, r *http.Request) {
	if err := s.connectors.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) sendTestEmail(w http.ResponseWriter, r *http.Request) {
	var body struct {
		To string `json:"to"`
	}
	if err := web.DecodeJSON(r, &body); err != nil || body.To == "" {
		web.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "recipient 'to' email is required")
		return
	}
	if err := s.connectors.SendTestEmail(r.Context(), chi.URLParam(r, "id"), body.To); err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
