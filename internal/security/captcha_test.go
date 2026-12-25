package security

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerifyCaptchaTurnstileAndCap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/turnstile":
			_ = r.ParseForm()
			ok := r.FormValue("secret") == "sec-t" && r.FormValue("response") == "good-tok"
			_ = json.NewEncoder(w).Encode(map[string]bool{"success": ok})
		case "/site-1/siteverify":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			ok := body["secret"] == "sec-c" && body["response"] == "good-cap"
			_ = json.NewEncoder(w).Encode(map[string]bool{"success": ok})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// Disabled policy passes immediately.
	if err := VerifyCaptchaWithClient(context.Background(), srv.Client(), srv.URL+"/turnstile", CaptchaPolicy{Enabled: false, Provider: "turnstile"}, "", ""); err != nil {
		t.Fatalf("disabled captcha should pass: %v", err)
	}

	turnstile := CaptchaPolicy{Enabled: true, Provider: "turnstile", SiteKey: "pk", SecretKey: "sec-t"}
	if err := VerifyCaptchaWithClient(context.Background(), srv.Client(), srv.URL+"/turnstile", turnstile, "", "1.2.3.4"); !errors.Is(err, ErrCaptchaRequired) {
		t.Fatalf("expected ErrCaptchaRequired, got %v", err)
	}
	if err := VerifyCaptchaWithClient(context.Background(), srv.Client(), srv.URL+"/turnstile", turnstile, "bad", "1.2.3.4"); !errors.Is(err, ErrCaptchaFailed) {
		t.Fatalf("expected ErrCaptchaFailed, got %v", err)
	}
	if err := VerifyCaptchaWithClient(context.Background(), srv.Client(), srv.URL+"/turnstile", turnstile, "good-tok", "1.2.3.4"); err != nil {
		t.Fatalf("expected turnstile success, got %v", err)
	}

	capPolicy := CaptchaPolicy{Enabled: true, Provider: "cap", SiteKey: "site-1", SecretKey: "sec-c", Endpoint: srv.URL}
	if err := VerifyCaptchaWithClient(context.Background(), srv.Client(), "", capPolicy, "good-cap", "1.2.3.4"); err != nil {
		t.Fatalf("expected cap success, got %v", err)
	}
	if err := VerifyCaptchaWithClient(context.Background(), srv.Client(), "", capPolicy, "bad-cap", "1.2.3.4"); !errors.Is(err, ErrCaptchaFailed) {
		t.Fatalf("expected ErrCaptchaFailed for cap, got %v", err)
	}
}
