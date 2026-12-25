// Package security provides security validation rules such as password strength policies and identifier normalization.
package security

import (
	"bufio"
	"context"
	"crypto/sha1" //nolint:gosec // HIBP k-anonymity API requires SHA-1 prefix lookup.
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// PasswordPolicy defines configurable password validation rules aligned with Logto's Security > Password Policy.
type PasswordPolicy struct {
	// MinLength is the minimum number of characters required (default 8).
	MinLength int `json:"minLength"`
	// MaxLength is the maximum number of characters allowed (default 128).
	MaxLength int `json:"maxLength"`
	// MinCharTypes is the minimum number of character classes required (1-4: uppercase, lowercase, digit, symbol).
	MinCharTypes int `json:"minCharTypes"`
	// RejectRepetition rejects obvious repeated characters (e.g. AAAA, 1111).
	RejectRepetition bool `json:"rejectRepetition"`
	// RejectSequential rejects obvious sequential characters (e.g. 1234, abcd).
	RejectSequential bool `json:"rejectSequential"`
	// RejectRepeatedOrSequential is kept for backward compatibility with older stored policies.
	RejectRepeatedOrSequential bool `json:"rejectRepeatedOrSequential,omitempty"`
	// RejectUserInfo rejects passwords containing user identifier tokens (username, email local part, etc.).
	RejectUserInfo bool `json:"rejectUserInfo"`
	// CheckBreached enables Have I Been Pwned k-anonymity password breach checking.
	CheckBreached bool `json:"checkBreached"`
	// BannedWords is a case-insensitive list of disallowed words.
	BannedWords []string `json:"bannedWords"`
}

// DefaultPasswordPolicy returns the default password policy (NIST minimum length 8 and basic character-class checks).
func DefaultPasswordPolicy() PasswordPolicy {
	return PasswordPolicy{
		MinLength:        8,
		MaxLength:        128,
		MinCharTypes:     1,
		RejectRepetition: true,
		RejectSequential: true,
		RejectUserInfo:   true,
		CheckBreached:    false,
	}
}

// Validate checks a password against the policy and returns an error describing all violations.
func (p PasswordPolicy) Validate(password string, userInfoTokens ...string) error {
	var reasons []string

	minLen := p.MinLength
	if minLen <= 0 {
		minLen = 8
	}
	runes := []rune(password)
	if len(runes) < minLen {
		reasons = append(reasons, fmt.Sprintf("password must be at least %d characters long", minLen))
	}
	if p.MaxLength > 0 && len(runes) > p.MaxLength {
		reasons = append(reasons, fmt.Sprintf("password must be at most %d characters long", p.MaxLength))
	}

	minTypes := p.MinCharTypes
	if minTypes < 1 {
		minTypes = 1
	}
	if minTypes > 4 {
		minTypes = 4
	}
	if countCharTypes(password) < minTypes {
		reasons = append(reasons, fmt.Sprintf("password must contain at least %d character types (uppercase, lowercase, digit, symbol)", minTypes))
	}

	checkRep := p.RejectRepetition || p.RejectRepeatedOrSequential
	checkSeq := p.RejectSequential || p.RejectRepeatedOrSequential
	if checkRep && hasRepeatedRun(runes, 4) {
		reasons = append(reasons, "password must not contain repeated characters (e.g. AAAA, 1111)")
	}
	if checkSeq && hasSequentialRun(runes, 4) {
		reasons = append(reasons, "password must not contain sequential characters (e.g. 1234, abcd)")
	}

	lower := strings.ToLower(password)
	if p.RejectUserInfo {
		for _, tok := range userInfoTokens {
			clean := strings.ToLower(strings.TrimSpace(tok))
			if len(clean) >= 3 && strings.Contains(lower, clean) {
				reasons = append(reasons, "password must not contain personal account information")
				break
			}
			// If an email address is provided, also check the local part before '@'.
			if local, _, ok := strings.Cut(clean, "@"); ok && len(local) >= 3 && strings.Contains(lower, local) {
				reasons = append(reasons, "password must not contain personal account information")
				break
			}
		}
	}

	for _, word := range p.BannedWords {
		clean := strings.ToLower(strings.TrimSpace(word))
		if clean != "" && strings.Contains(lower, clean) {
			reasons = append(reasons, "password contains a disallowed word")
			break
		}
	}

	if len(reasons) > 0 {
		return fmt.Errorf("password policy violation: %s", strings.Join(reasons, "; "))
	}
	return nil
}

func countCharTypes(s string) int {
	var hasUpper, hasLower, hasDigit, hasSymbol bool
	for _, r := range s {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		default:
			hasSymbol = true
		}
	}
	count := 0
	for _, b := range []bool{hasUpper, hasLower, hasDigit, hasSymbol} {
		if b {
			count++
		}
	}
	return count
}

func hasRepeatedRun(runes []rune, minRun int) bool {
	if len(runes) < minRun {
		return false
	}
	for i := 0; i <= len(runes)-minRun; i++ {
		if isRepeated(runes[i : i+minRun]) {
			return true
		}
	}
	return false
}

func hasSequentialRun(runes []rune, minRun int) bool {
	if len(runes) < minRun {
		return false
	}
	for i := 0; i <= len(runes)-minRun; i++ {
		if isSequential(runes[i : i+minRun]) {
			return true
		}
	}
	return false
}

// CheckPasswordBreached checks whether password appears in the Have I Been Pwned k-anonymity range database.
// Only the first 5 characters of the uppercase SHA-1 digest are sent over the network.
func CheckPasswordBreached(ctx context.Context, password string) (bool, error) {
	return checkPasswordBreachedWithClient(ctx, &http.Client{Timeout: 3 * time.Second}, "https://api.pwnedpasswords.com/range/", password)
}

func checkPasswordBreachedWithClient(ctx context.Context, client *http.Client, baseURL, password string) (bool, error) {
	sum := sha1.Sum([]byte(password)) //nolint:gosec // HIBP k-anonymity requires SHA-1.
	hexSum := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix := hexSum[:5]
	suffix := hexSum[5:]

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/"+prefix, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Add-Padding", "true")

	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("hibp returned status %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		cand, countStr, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(cand), suffix) {
			count, err := strconv.Atoi(strings.TrimSpace(countStr))
			if err == nil && count > 0 {
				return true, nil
			}
		}
	}
	return false, scanner.Err()
}

func isRepeated(seq []rune) bool {
	first := unicode.ToLower(seq[0])
	for _, r := range seq[1:] {
		if unicode.ToLower(r) != first {
			return false
		}
	}
	return true
}

func isSequential(seq []rune) bool {
	step := unicode.ToLower(seq[1]) - unicode.ToLower(seq[0])
	if step != 1 && step != -1 {
		return false
	}
	for i := 2; i < len(seq); i++ {
		if unicode.ToLower(seq[i])-unicode.ToLower(seq[i-1]) != step {
			return false
		}
	}
	return true
}
