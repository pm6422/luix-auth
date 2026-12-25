package security

import (
	"errors"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice.Smith+tag@GoogleMail.com ", true); got != "alicesmith@gmail.com" {
		t.Fatalf("got %q, want alicesmith@gmail.com", got)
	}
	if got := NormalizeEmail("Alice.Smith+tag@gmail.com", false); got != "alice.smith+tag@gmail.com" {
		t.Fatalf("got %q, want alice.smith+tag@gmail.com", got)
	}
	if got := NormalizeEmail("Alice.Smith+tag@example.com", true); got != "alice.smith+tag@example.com" {
		t.Fatalf("non-gmail domain should remain untouched, got %q", got)
	}
}

func TestCheckEmailAllowed(t *testing.T) {
	policy := BlocklistPolicy{
		BlockedEmails:         []string{"banned@gmail.com"},
		BlockedDomains:        []string{"evil.example"},
		RejectDisposableEmail: true,
		NormalizeGmailAliases: true,
	}

	cases := []struct {
		email   string
		blocked bool
	}{
		{"ok@example.com", false},
		{"b.anned+alias@gmail.com", true},
		{"user@evil.example", true},
		{"user@sub.evil.example", true},
		{"temp@mailinator.com", true},
		{"clean@goodevil.example", false},
	}

	for _, tc := range cases {
		err := CheckEmailAllowed(tc.email, policy)
		if tc.blocked && !errors.Is(err, ErrEmailBlocked) {
			t.Fatalf("expected %s to be blocked, got err=%v", tc.email, err)
		}
		if !tc.blocked && err != nil {
			t.Fatalf("expected %s to be allowed, got err=%v", tc.email, err)
		}
	}
}
