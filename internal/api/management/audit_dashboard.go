package management

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-go/web"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/service"
)

func (s *Server) getSystemMeta(w http.ResponseWriter, _ *http.Request) {
	endpoint := s.endpoint
	if endpoint == "" {
		endpoint = strings.TrimSuffix(s.issuer, "/oidc")
	}
	web.WriteJSON(w, http.StatusOK, map[string]string{
		"issuer":                 s.issuer,
		"endpoint":               endpoint,
		"adminEndpoint":          s.adminEndpoint,
		"managementApiIndicator": s.mgmtIndicator,
	})
}

func (s *Server) getDashboardOverview(w http.ResponseWriter, r *http.Request) {
	if s.dashboard == nil {
		web.WriteError(w, http.StatusServiceUnavailable, "DASHBOARD_UNAVAILABLE", "Dashboard service is not configured")
		return
	}
	endDate := time.Now().UTC()
	if rawDate := strings.TrimSpace(r.URL.Query().Get("date")); rawDate != "" {
		parsed, err := time.Parse("2006-01-02", rawDate)
		if err != nil {
			web.WriteError(w, http.StatusBadRequest, "INVALID_DATE", "date must use YYYY-MM-DD format")
			return
		}
		endDate = parsed.UTC()
	}
	overview, err := s.dashboard.GetOverview(r.Context(), endDate)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, overview)
}

func (s *Server) listAuditLogs(w http.ResponseWriter, r *http.Request) {
	if s.audit == nil {
		web.WriteJSON(w, http.StatusOK, map[string]any{
			"items":  []service.AuditLogView{},
			"total":  0,
			"limit":  20,
			"offset": 0,
		})
		return
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	var since, until *time.Time
	if rawSince := strings.TrimSpace(q.Get("since")); rawSince != "" {
		if t, err := parseAuditTimeParam(rawSince, false); err == nil {
			since = &t
		} else {
			web.WriteError(w, http.StatusBadRequest, "INVALID_TIME", "since must be RFC3339 or YYYY-MM-DD")
			return
		}
	}
	if rawUntil := strings.TrimSpace(q.Get("until")); rawUntil != "" {
		if t, err := parseAuditTimeParam(rawUntil, true); err == nil {
			until = &t
		} else {
			web.WriteError(w, http.StatusBadRequest, "INVALID_TIME", "until must be RFC3339 or YYYY-MM-DD")
			return
		}
	}

	items, total, err := s.audit.List(r.Context(), service.AuditFilter{
		EventKey:      q.Get("eventKey"),
		Result:        q.Get("result"),
		UserID:        q.Get("userId"),
		ApplicationID: q.Get("applicationId"),
		Since:         since,
		Until:         until,
		Limit:         int32(limit),
		Offset:        int32(offset),
	})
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

func (s *Server) getAuditLog(w http.ResponseWriter, r *http.Request) {
	if s.audit == nil {
		web.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Audit log not found")
		return
	}
	view, err := s.audit.GetByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	web.WriteJSON(w, http.StatusOK, view)
}

func parseAuditTimeParam(raw string, endOfDay bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	d, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, err
	}
	if endOfDay {
		return d.UTC().Add(24*time.Hour - time.Nanosecond), nil
	}
	return d.UTC(), nil
}

func (s *Server) recordAdminAudit(r *http.Request, eventKey, result, userID, appID string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	actorType := service.AuditActorAdmin
	actorID := ""
	if s.adminSession != nil {
		actorID = s.adminSession.GetString(r.Context(), auth.SessionKeyAdminUserID)
	}
	if actorID == "" {
		actorType = service.AuditActorM2M
	}
	s.audit.Record(r.Context(), service.AuditEntry{
		EventKey:      eventKey,
		Result:        result,
		ActorType:     actorType,
		ActorID:       actorID,
		UserID:        userID,
		ApplicationID: appID,
		IPAddress:     r.RemoteAddr,
		UserAgent:     r.UserAgent(),
		Payload:       payload,
	})
}
