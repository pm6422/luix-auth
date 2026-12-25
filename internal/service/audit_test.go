package service

import (
	"context"
	"testing"
)

func TestSanitizeAuditPayload(t *testing.T) {
	raw := map[string]any{
		"username":     "alice",
		"password":     "super-secret",
		"clientSecret": "shh",
		"access_token": "tok_123",
		"apiKey":       "key_456",
		"verifyCode":   "123456",
		"nested": map[string]any{
			"reason":       "invalid_credentials",
			"refreshToken": "rt_abc",
		},
		"items": []any{
			map[string]any{
				"label":    "item1",
				"password": "nested-password",
			},
		},
	}

	got := sanitizeAuditPayload(raw)

	if got["username"] != "alice" {
		t.Fatalf("expected username alice, got %v", got["username"])
	}
	for _, k := range []string{"password", "clientSecret", "access_token", "apiKey", "verifyCode"} {
		if got[k] != "[REDACTED]" {
			t.Fatalf("expected %s to be redacted, got %v", k, got[k])
		}
	}

	nested := got["nested"].(map[string]any)
	if nested["reason"] != "invalid_credentials" {
		t.Fatalf("expected nested reason preserved, got %v", nested["reason"])
	}
	if nested["refreshToken"] != "[REDACTED]" {
		t.Fatalf("expected nested refreshToken redacted, got %v", nested["refreshToken"])
	}

	items := got["items"].([]any)
	item0 := items[0].(map[string]any)
	if item0["label"] != "item1" || item0["password"] != "[REDACTED]" {
		t.Fatalf("unexpected sanitized slice element: %#v", item0)
	}
}

func TestAuditServiceNilSafe(t *testing.T) {
	var svc *AuditService
	svc.Record(context.Background(), AuditEntry{
		EventKey: AuditEventSignInPassword,
		Result:   AuditResultSuccess,
	})
}
