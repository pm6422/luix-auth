package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/db"
)

const (
	// AuditResultSuccess indicates an operation completed successfully.
	AuditResultSuccess = "success"
	// AuditResultFailed indicates an operation was rejected or failed.
	AuditResultFailed = "failed"

	// AuditActorUser identifies an end-user actor.
	AuditActorUser = "user"
	// AuditActorAdmin identifies a console administrator actor.
	AuditActorAdmin = "admin"
	// AuditActorSystem identifies an automated system actor.
	AuditActorSystem = "system"
	// AuditActorM2M identifies a machine-to-machine client actor.
	AuditActorM2M = "m2m"

	// Interaction audit event keys.
	AuditEventSignInPassword   = "Interaction.SignIn.Password"
	AuditEventSignInEmailCode  = "Interaction.SignIn.EmailCode"
	AuditEventSignInSocial     = "Interaction.SignIn.Social"
	AuditEventSignInSSO        = "Interaction.SignIn.SSO"
	AuditEventRegisterUsername = "Interaction.Register.Username"
	AuditEventRegisterEmail    = "Interaction.Register.Email"
	AuditEventRegisterSocial   = "Interaction.Register.Social"
	AuditEventForgotPassword   = "Interaction.ForgotPassword"
	AuditEventProfileCollected = "Interaction.ProfileCollected"
	AuditEventAccessDenied     = "Interaction.AccessDenied"
	AuditEventCaptchaFailed    = "Interaction.CaptchaFailed"
	AuditEventEmailBlocked     = "Interaction.EmailBlocked"
	AuditEventMFAEnroll        = "Interaction.MFA.Enroll"
	AuditEventMFAVerify        = "Interaction.MFA.Verify"

	// Admin and Management API audit event keys.
	AuditEventAdminSignIn       = "Admin.SignIn"
	AuditEventUserCreate        = "Management.User.Create"
	AuditEventUserUpdate        = "Management.User.Update"
	AuditEventUserDelete        = "Management.User.Delete"
	AuditEventUserResetPassword = "Management.User.ResetPassword"
	AuditEventUserSuspend       = "Management.User.Suspend"
	AuditEventUserRevokeSession = "Management.User.RevokeSession"
	AuditEventUserMFARemoved    = "Management.User.RemoveMFA"
	AuditEventUserDeviceRevoked = "Management.User.RevokeTrustedDevice"
	AuditEventAppCreate         = "Management.Application.Create"
	AuditEventAppDelete         = "Management.Application.Delete"
	AuditEventKeyRotate         = "Management.Key.Rotate"
	AuditEventSettingsUpdate    = "Management.Settings.Update"
)

// AuditEntry describes an event to be persisted in audit_logs.
type AuditEntry struct {
	EventKey      string
	Result        string
	ActorType     string
	ActorID       string
	UserID        string
	ApplicationID string
	IPAddress     string
	UserAgent     string
	Payload       map[string]any
}

// AuditFilter defines query filters and pagination for listing audit logs.
type AuditFilter struct {
	EventKey      string
	Result        string
	UserID        string
	ApplicationID string
	Since         *time.Time
	Until         *time.Time
	Limit         int32
	Offset        int32
}

// AuditLogView is the API representation of a persisted audit log entry.
type AuditLogView struct {
	ID            string         `json:"id"`
	EventKey      string         `json:"eventKey"`
	Result        string         `json:"result"`
	ActorType     string         `json:"actorType"`
	ActorID       string         `json:"actorId"`
	UserID        *string        `json:"userId,omitempty"`
	ApplicationID *string        `json:"applicationId,omitempty"`
	IPAddress     string         `json:"ipAddress"`
	UserAgent     string         `json:"userAgent"`
	Payload       map[string]any `json:"payload"`
	CreatedAt     time.Time      `json:"createdAt"`
}

// AuditService persists and queries security/business audit logs with recursive payload redaction.
type AuditService struct {
	queries *db.Queries
}

// NewAuditService creates a new AuditService.
func NewAuditService(q *db.Queries) *AuditService {
	return &AuditService{queries: q}
}

// Record stores an audit event on a best-effort basis without failing the caller.
// Sensitive keys in Payload are redacted recursively before persistence.
func (s *AuditService) Record(ctx context.Context, entry AuditEntry) {
	if s == nil || s.queries == nil {
		return
	}
	eventKey := strings.TrimSpace(entry.EventKey)
	if eventKey == "" {
		return
	}
	result := strings.ToLower(strings.TrimSpace(entry.Result))
	if result != AuditResultFailed {
		result = AuditResultSuccess
	}
	actorType := strings.ToLower(strings.TrimSpace(entry.ActorType))
	switch actorType {
	case AuditActorAdmin, AuditActorSystem, AuditActorM2M:
	default:
		actorType = AuditActorUser
	}

	payloadJSON := "{}"
	if len(entry.Payload) > 0 {
		sanitized := sanitizeAuditPayload(entry.Payload)
		if b, err := json.Marshal(sanitized); err == nil {
			payloadJSON = string(b)
		}
	}

	_, err := s.queries.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ID:            id.NextIDString(),
		EventKey:      eventKey,
		Result:        result,
		ActorType:     actorType,
		ActorID:       strings.TrimSpace(entry.ActorID),
		UserID:        nullableStr(entry.UserID),
		ApplicationID: nullableStr(entry.ApplicationID),
		IpAddress:     strings.TrimSpace(entry.IPAddress),
		UserAgent:     truncateString(strings.TrimSpace(entry.UserAgent), 512),
		Payload:       payloadJSON,
	})
	if err != nil {
		slog.Warn("Failed to record audit log.", "eventKey", eventKey, "err", err)
	}
}

// List queries audit logs matching the given filter and returns the page items plus total count.
func (s *AuditService) List(ctx context.Context, f AuditFilter) ([]AuditLogView, int64, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	eventKey := strings.TrimSpace(f.EventKey)
	result := strings.ToLower(strings.TrimSpace(f.Result))
	userID := strings.TrimSpace(f.UserID)
	appID := strings.TrimSpace(f.ApplicationID)

	hasSince := f.Since != nil
	var since time.Time
	if hasSince {
		since = f.Since.UTC()
	}
	hasUntil := f.Until != nil
	var until time.Time
	if hasUntil {
		until = f.Until.UTC()
	}

	rows, err := s.queries.ListAuditLogs(ctx, db.ListAuditLogsParams{
		Column1: eventKey,
		Column2: result,
		Column3: userID,
		Column4: appID,
		Column5: hasSince,
		Column6: since,
		Column7: hasUntil,
		Column8: until,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("service: list audit logs: %w", err)
	}
	total, err := s.queries.CountAuditLogs(ctx, db.CountAuditLogsParams{
		Column1: eventKey,
		Column2: result,
		Column3: userID,
		Column4: appID,
		Column5: hasSince,
		Column6: since,
		Column7: hasUntil,
		Column8: until,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("service: count audit logs: %w", err)
	}

	out := make([]AuditLogView, 0, len(rows))
	for _, r := range rows {
		out = append(out, toAuditLogView(r))
	}
	return out, total, nil
}

// GetByID fetches a single audit log entry by ID.
func (s *AuditService) GetByID(ctx context.Context, logID string) (*AuditLogView, error) {
	row, err := s.queries.GetAuditLogByID(ctx, strings.TrimSpace(logID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get audit log %s: %w", logID, err)
	}
	view := toAuditLogView(row)
	return &view, nil
}

// CleanupOlderThan deletes audit log records older than the supplied retention period.
func (s *AuditService) CleanupOlderThan(ctx context.Context, retention time.Duration) (int64, error) {
	if retention <= 0 {
		return 0, nil
	}
	cutoff := time.Now().UTC().Add(-retention)
	n, err := s.queries.DeleteOldAuditLogs(ctx, cutoff)
	if err != nil {
		return 0, fmt.Errorf("service: clean up old audit logs: %w", err)
	}
	return n, nil
}

func toAuditLogView(r db.AuditLog) AuditLogView {
	payload := map[string]any{}
	if strings.TrimSpace(r.Payload) != "" {
		_ = json.Unmarshal([]byte(r.Payload), &payload)
	}
	return AuditLogView{
		ID:            r.ID,
		EventKey:      r.EventKey,
		Result:        r.Result,
		ActorType:     r.ActorType,
		ActorID:       r.ActorID,
		UserID:        r.UserID,
		ApplicationID: r.ApplicationID,
		IPAddress:     r.IpAddress,
		UserAgent:     r.UserAgent,
		Payload:       payload,
		CreatedAt:     r.CreatedAt,
	}
}

func sanitizeAuditPayload(src map[string]any) map[string]any {
	if src == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(src))
	for k, v := range src {
		if isAuditSensitiveKey(k) {
			out[k] = "[REDACTED]"
			continue
		}
		out[k] = sanitizeAuditValue(v)
	}
	return out
}

func sanitizeAuditValue(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		return sanitizeAuditPayload(typed)
	case []any:
		res := make([]any, len(typed))
		for i, item := range typed {
			res[i] = sanitizeAuditValue(item)
		}
		return res
	default:
		return v
	}
}

func isAuditSensitiveKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, needle := range []string{"password", "secret", "token", "code", "apikey", "api_key"} {
		if strings.Contains(k, needle) {
			return true
		}
	}
	return false
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
