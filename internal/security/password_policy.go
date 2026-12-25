// Package security provides security validation rules such as password strength policies and identifier normalization.
package security

import (
	"fmt"
	"strings"
	"unicode"
)

// PasswordPolicy defines configurable password validation rules aligned with Logto's Security > Password Policy.
type PasswordPolicy struct {
	// MinLength is the minimum number of characters required (default 8).
	MinLength int `json:"minLength"`
	// MinCharTypes is the minimum number of character classes required (1-4: uppercase, lowercase, digit, symbol).
	MinCharTypes int `json:"minCharTypes"`
	// RejectRepeatedOrSequential rejects obvious repeated or sequential characters (e.g. AAAA, 1234, abcd).
	RejectRepeatedOrSequential bool `json:"rejectRepeatedOrSequential"`
	// RejectUserInfo rejects passwords containing user identifier tokens (username, email local part, etc.).
	RejectUserInfo bool `json:"rejectUserInfo"`
	// BannedWords is a case-insensitive list of disallowed words.
	BannedWords []string `json:"bannedWords"`
}

// DefaultPasswordPolicy returns the default password policy (NIST minimum length 8 and basic character-class checks).
func DefaultPasswordPolicy() PasswordPolicy {
	return PasswordPolicy{
		MinLength:                  8,
		MinCharTypes:               1,
		RejectRepeatedOrSequential: true,
		RejectUserInfo:             true,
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

	if p.RejectRepeatedOrSequential && hasRepeatedOrSequentialRun(runes, 4) {
		reasons = append(reasons, "password must not contain repeated or sequential characters (e.g. AAAA, 1234, abcd)")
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

func hasRepeatedOrSequentialRun(runes []rune, minRun int) bool {
	if len(runes) < minRun {
		return false
	}
	for i := 0; i <= len(runes)-minRun; i++ {
		if isRepeated(runes[i:i+minRun]) || isSequential(runes[i:i+minRun]) {
			return true
		}
	}
	return false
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
