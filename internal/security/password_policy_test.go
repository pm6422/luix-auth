package security

import (
	"strings"
	"testing"
)

func TestPasswordPolicyValidate(t *testing.T) {
	policy := PasswordPolicy{
		MinLength:                  10,
		MaxLength:                  24,
		MinCharTypes:               3,
		RejectRepeatedOrSequential: true,
		RejectUserInfo:             true,
		BannedWords:                []string{"luixtech"},
	}

	cases := []struct {
		name     string
		password string
		tokens   []string
		wantErr  string
	}{
		{"valid strong password", "V7#kP2mQ9x", []string{"alice", "alice@example.com"}, ""},
		{"too short", "A1!b", nil, "at least 10"},
		{"too long", "V7#kP2mQ9xV7#kP2mQ9xV7#kP2mQ9x", nil, "at most 24"},
		{"too few char types", "abcdefghijk", nil, "at least 3 character types"},
		{"repeated chars", "AAAA11!kPmQ", nil, "repeated characters"},
		{"sequential digits", "Ab!9876xPmQ", nil, "sequential characters"},
		{"sequential letters", "Abcdef!9PmQ", nil, "sequential characters"},
		{"contains email local", "MyAlice!992", []string{"alice@example.com"}, "personal account"},
		{"contains banned word", "LuiXTech!992", nil, "disallowed word"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := policy.Validate(tc.password, tc.tokens...)
			if tc.wantErr == "" && err != nil {
				t.Fatalf("expected valid, got error: %v", err)
			}
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got: %v", tc.wantErr, err)
				}
			}
		})
	}
}
