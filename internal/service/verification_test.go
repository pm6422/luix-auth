package service

import (
	"testing"

	"github.com/pm6422/luix-passport/internal/mailer"
)

func TestGenerateNumericCode(t *testing.T) {
	for range 20 {
		code, err := generateNumericCode()
		if err != nil {
			t.Fatalf("generateNumericCode: %v", err)
		}
		if len(code) != 6 {
			t.Fatalf("expected 6-digit code, got %q", code)
		}
		for _, ch := range code {
			if ch < '0' || ch > '9' {
				t.Fatalf("expected digits only, got %q", code)
			}
		}
	}
}

func TestHashVerificationCodeBinding(t *testing.T) {
	h1 := hashVerificationCode(VerifyPurposeSignIn, "Alice@Example.com", "123456")
	h2 := hashVerificationCode(VerifyPurposeSignIn, "alice@example.com", "123456")
	if h1 != h2 {
		t.Fatalf("expected case-insensitive normalized email to yield equal hash")
	}
	h3 := hashVerificationCode(VerifyPurposeRegister, "alice@example.com", "123456")
	if h1 == h3 {
		t.Fatalf("expected different purpose to yield different hash")
	}
	h4 := hashVerificationCode(VerifyPurposeSignIn, "bob@example.com", "123456")
	if h1 == h4 {
		t.Fatalf("expected different email to yield different hash")
	}
}

func TestPurposeToMailerUsage(t *testing.T) {
	cases := map[string]string{
		VerifyPurposeSignIn:         mailer.UsageSignIn,
		VerifyPurposeRegister:       mailer.UsageRegister,
		VerifyPurposeForgotPassword: mailer.UsageForgotPassword,
		VerifyPurposeBindEmail:      mailer.UsageBindNewIdentifier,
		VerifyPurposeMFA:            mailer.UsageMfaVerification,
	}
	for purpose, want := range cases {
		got, ok := purposeToMailerUsage(purpose)
		if !ok || got != want {
			t.Fatalf("purposeToMailerUsage(%q) = (%q, %v), want (%q, true)", purpose, got, ok, want)
		}
	}
	if _, ok := purposeToMailerUsage("unknown"); ok {
		t.Fatalf("expected unknown purpose to return false")
	}
}
