package security

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultTurnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

var (
	// ErrCaptchaRequired indicates the request did not supply a required CAPTCHA token.
	ErrCaptchaRequired = errors.New("security: captcha verification token is required")
	// ErrCaptchaFailed indicates the CAPTCHA provider rejected the submitted token.
	ErrCaptchaFailed = errors.New("security: captcha verification failed")
)

// CaptchaPolicy configures bot protection (Cloudflare Turnstile or self-hosted Cap PoW).
type CaptchaPolicy struct {
	Enabled      bool   `json:"enabled"`
	Provider     string `json:"provider"`
	SiteKey      string `json:"siteKey"`
	SecretKey    string `json:"secretKey,omitempty"`
	SecretKeyEnc string `json:"secretKeyEnc,omitempty"`
	Endpoint     string `json:"endpoint,omitempty"`
}

// VerifyCaptcha validates token with the configured CAPTCHA provider using a default HTTP client.
func VerifyCaptcha(ctx context.Context, policy CaptchaPolicy, token, remoteIP string) error {
	return VerifyCaptchaWithClient(ctx, &http.Client{Timeout: 5 * time.Second}, defaultTurnstileVerifyURL, policy, token, remoteIP)
}

// VerifyCaptchaWithClient validates token against Turnstile or Cap using an injectable HTTP client (for tests).
func VerifyCaptchaWithClient(ctx context.Context, client *http.Client, turnstileURL string, policy CaptchaPolicy, token, remoteIP string) error {
	provider := strings.ToLower(strings.TrimSpace(policy.Provider))
	if !policy.Enabled || provider == "" {
		return nil
	}
	tok := strings.TrimSpace(token)
	if tok == "" {
		return ErrCaptchaRequired
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}

	switch provider {
	case "turnstile":
		target := strings.TrimSpace(turnstileURL)
		if target == "" {
			target = defaultTurnstileVerifyURL
		}
		form := url.Values{}
		form.Set("secret", policy.SecretKey)
		form.Set("response", tok)
		if ip := strings.TrimSpace(remoteIP); ip != "" {
			form.Set("remoteip", ip)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(form.Encode()))
		if err != nil {
			return ErrCaptchaFailed
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return executeCaptchaRequest(client, req)

	case "cap":
		base := strings.TrimRight(strings.TrimSpace(policy.Endpoint), "/")
		siteKey := strings.TrimSpace(policy.SiteKey)
		if base == "" || siteKey == "" {
			return ErrCaptchaFailed
		}
		payload, err := json.Marshal(map[string]string{
			"secret":   policy.SecretKey,
			"response": tok,
		})
		if err != nil {
			return ErrCaptchaFailed
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/"+url.PathEscape(siteKey)+"/siteverify", bytes.NewReader(payload))
		if err != nil {
			return ErrCaptchaFailed
		}
		req.Header.Set("Content-Type", "application/json")
		return executeCaptchaRequest(client, req)

	default:
		return ErrCaptchaFailed
	}
}

func executeCaptchaRequest(client *http.Client, req *http.Request) error {
	resp, err := client.Do(req)
	if err != nil {
		return ErrCaptchaFailed
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return ErrCaptchaFailed
	}
	var out struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || !out.Success {
		return ErrCaptchaFailed
	}
	return nil
}
