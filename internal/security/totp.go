package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 TOTP defaults to HMAC-SHA1 for authenticator app compatibility.
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const totpPeriodSec = 30

var totpBase32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateTOTPSecret generates a 20-byte random secret encoded as unpadded Base32.
func GenerateTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("security: generate totp secret: %w", err)
	}
	return totpBase32.EncodeToString(buf), nil
}

// BuildTOTPURI constructs an otpauth://totp URI suitable for QR code provisioning.
func BuildTOTPURI(issuer, account, secret string) string {
	iss := strings.TrimSpace(issuer)
	if iss == "" {
		iss = "Luix Passport"
	}
	acc := strings.TrimSpace(account)
	if acc == "" {
		acc = "user"
	}
	label := url.PathEscape(iss + ":" + acc)
	q := url.Values{}
	q.Set("secret", strings.ToUpper(strings.TrimSpace(secret)))
	q.Set("issuer", iss)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// ComputeTOTP computes the 6-digit RFC 6238 TOTP code for secret at the specified instant.
func ComputeTOTP(secret string, at time.Time) (string, error) {
	key, err := totpBase32.DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return "", fmt.Errorf("security: decode totp secret: %w", err)
	}
	counter := uint64(at.Unix() / totpPeriodSec)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)

	mac := hmac.New(sha1.New, key) //nolint:gosec // RFC 6238 interoperability requires SHA-1.
	mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])
	return fmt.Sprintf("%06d", code%1_000_000), nil
}

// VerifyTOTP checks code against secret allowing +/- 1 time step (30s) of clock skew.
func VerifyTOTP(secret, code string, now time.Time) bool {
	trimmed := strings.TrimSpace(code)
	if len(trimmed) != 6 {
		return false
	}
	for _, step := range []int64{-1, 0, 1} {
		expected, err := ComputeTOTP(secret, now.Add(time.Duration(step*totpPeriodSec)*time.Second))
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(trimmed)) == 1 {
			return true
		}
	}
	return false
}
