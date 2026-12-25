package security

import (
	"strings"
	"testing"
	"time"
)

func TestTOTPRFC6238Vector(t *testing.T) {
	// RFC 6238 test secret: ASCII "12345678901234567890" encoded in Base32.
	secret := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	// At unix time 59s, RFC 6238 SHA-1 8-digit code is 94287082 -> 6-digit suffix 287082.
	code, err := ComputeTOTP(secret, time.Unix(59, 0).UTC())
	if err != nil {
		t.Fatalf("ComputeTOTP: %v", err)
	}
	if code != "287082" {
		t.Fatalf("got %q, want 287082", code)
	}
	if !VerifyTOTP(secret, "287082", time.Unix(59, 0).UTC()) {
		t.Fatalf("expected valid code at exact step")
	}
	if !VerifyTOTP(secret, "287082", time.Unix(89, 0).UTC()) {
		t.Fatalf("expected valid code with +30s skew")
	}
	if VerifyTOTP(secret, "000000", time.Unix(59, 0).UTC()) {
		t.Fatalf("expected wrong code rejected")
	}
	if VerifyTOTP(secret, "287082", time.Unix(200, 0).UTC()) {
		t.Fatalf("expected expired code rejected")
	}
}

func TestGenerateTOTPSecretAndURI(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret: %v", err)
	}
	if len(secret) < 24 {
		t.Fatalf("expected Base32 secret >= 24 chars, got %q", secret)
	}
	uri := BuildTOTPURI("Luix Passport", "alice@example.com", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected otpauth URI: %s", uri)
	}
}
