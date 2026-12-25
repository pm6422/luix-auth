package mailer

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestFindTemplateFallbackAndCustom(t *testing.T) {
	tpl, err := FindTemplate(SMTPConfig{}, UsageSignIn)
	if err != nil {
		t.Fatalf("expected default SignIn template, got %v", err)
	}
	if !strings.Contains(tpl.Content, "{{code}}") {
		t.Fatalf("expected {{code}} placeholder in default SignIn template, got %q", tpl.Content)
	}

	custom := SMTPConfig{
		Templates: []EmailTemplate{
			{
				UsageType:   UsageSignIn,
				ContentType: "text/plain",
				Subject:     "Custom Login",
				Content:     "Code: {{code}}",
			},
		},
	}
	got, err := FindTemplate(custom, UsageSignIn)
	if err != nil {
		t.Fatalf("expected custom template, got %v", err)
	}
	if got.Subject != "Custom Login" || got.ContentType != "text/plain" {
		t.Fatalf("unexpected custom template: %+v", got)
	}

	if _, err := FindTemplate(SMTPConfig{}, "NonExistent"); !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("expected ErrTemplateNotFound, got %v", err)
	}
}

func TestRenderTemplateEscapesHTMLAndChecksCRLF(t *testing.T) {
	htmlTpl := EmailTemplate{
		UsageType:   UsageGeneric,
		ContentType: "text/html",
		Subject:     "Hello {{name}}",
		Content:     "<p>Hi {{name}}, code={{code}}</p>",
	}
	subj, body, err := RenderTemplate(htmlTpl, map[string]string{
		"name": `<script>alert(1)</script>`,
		"code": "889900",
	})
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if strings.Contains(body, "<script>") {
		t.Fatalf("expected HTML escaping in body, got %q", body)
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") || !strings.Contains(body, "889900") {
		t.Fatalf("unexpected rendered body: %q", body)
	}
	if !strings.Contains(subj, "<script>") {
		t.Fatalf("subject should not be HTML escaped: %q", subj)
	}

	if _, _, err := RenderTemplate(htmlTpl, map[string]string{"name": "bad\r\nBcc: evil@example.com"}); !errors.Is(err, ErrHeaderInjection) {
		t.Fatalf("expected ErrHeaderInjection for CRLF in subject, got %v", err)
	}
}

func TestSendRejectsHeaderInjectionAndReportsDialError(t *testing.T) {
	cfg := SMTPConfig{
		Host:      "127.0.0.1",
		Port:      1,
		FromEmail: "noreply@example.com",
		Secure:    false,
	}
	if err := Send(context.Background(), cfg, "victim@example.com\r\nBcc: evil@example.com", UsageGeneric, nil); !errors.Is(err, ErrHeaderInjection) {
		t.Fatalf("expected ErrHeaderInjection for recipient, got %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := SendTest(ctx, cfg, "user@example.com"); err == nil {
		t.Fatal("expected dial error on closed port")
	}
}
