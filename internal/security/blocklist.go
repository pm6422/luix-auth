package security

import (
	"errors"
	"strings"
)

// ErrEmailBlocked indicates an email address is disallowed by the blocklist or disposable email policy.
var ErrEmailBlocked = errors.New("security: email address is blocked by security policy")

// BlocklistPolicy configures email/domain blocking and Gmail alias normalization.
type BlocklistPolicy struct {
	BlockedEmails         []string `json:"blockedEmails"`
	BlockedDomains        []string `json:"blockedDomains"`
	RejectDisposableEmail bool     `json:"rejectDisposableEmail"`
	NormalizeGmailAliases bool     `json:"normalizeGmailAliases"`
}

var disposableEmailDomains = map[string]struct{}{
	"mailinator.com":        {},
	"guerrillamail.com":     {},
	"guerrillamailblock.com": {},
	"sharklasers.com":       {},
	"10minutemail.com":      {},
	"tempmail.com":          {},
	"temp-mail.org":         {},
	"yopmail.com":           {},
	"trashmail.com":         {},
	"dispostable.com":       {},
	"getnada.com":           {},
	"maildrop.cc":           {},
	"fakeinbox.com":         {},
	"throwawaymail.com":     {},
	"mohmal.com":            {},
	"mintemail.com":         {},
	"tempail.com":           {},
	"burnermail.io":         {},
	"mailnesia.com":         {},
	"inboxbear.com":         {},
}

// NormalizeEmail lowercases and trims an email address. When normalizeGmail is true,
// Gmail/Googlemail dots and +tags in the local part are stripped and the domain becomes gmail.com.
func NormalizeEmail(raw string, normalizeGmail bool) string {
	email := strings.ToLower(strings.TrimSpace(raw))
	if !normalizeGmail {
		return email
	}
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || domain == "" {
		return email
	}
	if domain == "gmail.com" || domain == "googlemail.com" {
		if base, _, hasPlus := strings.Cut(local, "+"); hasPlus {
			local = base
		}
		local = strings.ReplaceAll(local, ".", "")
		return local + "@gmail.com"
	}
	return email
}

// CheckEmailAllowed verifies that rawEmail is not blocked by explicit emails, domains, or disposable email rules.
func CheckEmailAllowed(rawEmail string, policy BlocklistPolicy) error {
	raw := strings.ToLower(strings.TrimSpace(rawEmail))
	normalized := NormalizeEmail(raw, policy.NormalizeGmailAliases)
	_, domain, ok := strings.Cut(raw, "@")
	if !ok || domain == "" {
		return nil
	}

	for _, blocked := range policy.BlockedEmails {
		b := strings.ToLower(strings.TrimSpace(blocked))
		if b == "" {
			continue
		}
		if raw == b || normalized == NormalizeEmail(b, policy.NormalizeGmailAliases) {
			return ErrEmailBlocked
		}
	}

	for _, blocked := range policy.BlockedDomains {
		bd := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(blocked, "@")))
		if bd == "" {
			continue
		}
		if domain == bd || strings.HasSuffix(domain, "."+bd) {
			return ErrEmailBlocked
		}
	}

	if policy.RejectDisposableEmail {
		if _, found := disposableEmailDomains[domain]; found {
			return ErrEmailBlocked
		}
	}
	return nil
}
