package experience_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	passport "github.com/pm6422/luix-passport"
	"github.com/pm6422/luix-passport/internal/api/experience"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/config"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/mailer"
	"github.com/pm6422/luix-passport/internal/oidcprovider"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestEmailVerificationFlowsIntegration(t *testing.T) {
	ctx := context.Background()
	pgContainer, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("luix_passport_verify_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = pgContainer.Terminate(ctx) })

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool, passport.MigrationsFS); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	masterRaw := "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	masterBytes, _ := base64.StdEncoding.DecodeString(masterRaw)
	cipher, err := crypto.NewCipher(masterRaw)
	if err != nil {
		t.Fatalf("cipher: %v", err)
	}
	hasher := crypto.NewPasswordHasher()
	q := db.New(pool)
	settingsSvc := service.NewSettingsService(q)
	keySvc := service.NewKeyService(pool, cipher)
	adminSvc := service.NewAdminService(q, hasher, settingsSvc)
	appSvc := service.NewApplicationService(q, cipher)
	userSvc := service.NewUserService(q, hasher, settingsSvc)
	rbacSvc := service.NewRBACService(q)
	sessionSvc := service.NewSessionService(q)
	auditSvc := service.NewAuditService(q)
	connectorSvc := service.NewConnectorService(pool, cipher, settingsSvc)

	if err := service.EnsureBootstrap(ctx, pool, settingsSvc, keySvc, adminSvc, service.BootstrapOptions{
		ManagementAPIIndicator: "https://passport.test/api",
	}); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	// Capture sent OTP codes in memory instead of dialing SMTP.
	var mu sync.Mutex
	sentCodes := make(map[string]string)
	verificationSvc := service.NewVerificationService(q, connectorSvc, settingsSvc).
		WithSender(func(_ context.Context, _ mailer.SMTPConfig, toEmail, usageType string, vars map[string]string) error {
			mu.Lock()
			sentCodes[usageType+":"+strings.ToLower(toEmail)] = vars["code"]
			mu.Unlock()
			return nil
		})

	// Seed enabled SMTP connector.
	smtpCfgJSON, _ := json.Marshal(map[string]any{
		"host":      "smtp.example.com",
		"port":      465,
		"secure":    true,
		"fromEmail": "noreply@example.com",
		"fromName":  "Luix Passport",
	})
	if _, err := connectorSvc.Create(ctx, service.ConnectorInput{
		Slug:         "smtp",
		ConnectorKey: "smtp",
		Category:     service.ConnectorCategoryEmail,
		Name:         "SMTP",
		Config:       smtpCfgJSON,
		Enabled:      true,
	}); err != nil {
		t.Fatalf("create smtp connector: %v", err)
	}

	// Enable email flows + profile collection for missing display name.
	sie := service.DefaultSignInExperience()
	sie.CollectProfileEnabled = true
	sie.CollectProfileFields = []string{"name"}
	if err := settingsSvc.SaveSignInExperience(ctx, sie); err != nil {
		t.Fatalf("save sie: %v", err)
	}

	// Create a test OIDC web application.
	app, _, err := appSvc.Create(ctx, service.ApplicationInput{
		Name:         "Test Web",
		Type:         "traditional_web",
		RedirectURIs: []string{"http://localhost:9999/callback"},
	})
	if err != nil {
		t.Fatalf("create app: %v", err)
	}

	ssoManager, stopSSO := auth.NewSSOSessionManager(pool, false, 14)
	defer stopSSO()

	var srv *httptest.Server
	cfg := config.Config{
		AppSecretKeyRaw: masterRaw,
		AppSecretKey:    masterBytes,
		Endpoint:        "http://127.0.0.1",
		AdminEndpoint:   "http://127.0.0.1:3012",
		SecureCookies:   false,
	}
	r := chi.NewRouter()
	srv = httptest.NewServer(r)
	defer srv.Close()
	cfg.Endpoint = srv.URL

	oidcStorage := oidcprovider.NewStorage(pool, appSvc, userSvc, rbacSvc, sessionSvc, keySvc, settingsSvc)
	oidcRuntime, err := oidcprovider.NewRuntime(cfg, oidcStorage, appSvc, rbacSvc, keySvc, ssoManager)
	if err != nil {
		t.Fatalf("oidc runtime: %v", err)
	}
	r.Use(ssoManager.LoadAndSave)
	r.Mount("/oidc", oidcRuntime.Handler)
	experience.NewHandler(q, oidcRuntime, appSvc, userSvc, sessionSvc, settingsSvc, ssoManager, false).
		WithSocial(connectorSvc, srv.URL).
		WithVerification(verificationSvc).
		WithAudit(auditSvc).
		RegisterRoutes(r)

	startAuth := func(client *http.Client) string {
		t.Helper()
		sum := sha256.Sum256([]byte("test-verifier-1234567890-abcdef"))
		challenge := base64.RawURLEncoding.EncodeToString(sum[:])
		authURL := srv.URL + "/oidc/auth?response_type=code&client_id=" + url.QueryEscape(app.ID) +
			"&redirect_uri=" + url.QueryEscape("http://localhost:9999/callback") +
			"&scope=openid+profile+email&state=st1&code_challenge=" + url.QueryEscape(challenge) +
			"&code_challenge_method=S256"
		resp, err := client.Get(authURL)
		if err != nil {
			t.Fatalf("start auth: %v", err)
		}
		_ = resp.Body.Close()
		loc := resp.Header.Get("Location")
		u, _ := url.Parse(loc)
		authReqID := u.Query().Get("authRequestId")
		if authReqID == "" && strings.HasPrefix(loc, "/interaction/") {
			resp2, err := client.Get(srv.URL + loc)
			if err != nil {
				t.Fatalf("follow interaction: %v", err)
			}
			_ = resp2.Body.Close()
			u2, _ := url.Parse(resp2.Header.Get("Location"))
			authReqID = u2.Query().Get("authRequestId")
		}
		if authReqID == "" {
			t.Fatalf("expected authRequestId from redirect, got %q", loc)
		}
		return authReqID
	}

	postJSON := func(client *http.Client, path string, body any) (int, map[string]any) {
		t.Helper()
		b, _ := json.Marshal(body)
		resp, err := client.Post(srv.URL+path, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatalf("POST %s: %v", path, err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	jar1, _ := cookiejar.New(nil)
	noRedirect := &http.Client{
		Jar: jar1,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// 1. Register via email OTP without name -> should trigger collect_profile.
	authReqID := startAuth(noRedirect)
	status, _ := postJSON(noRedirect, "/api/experience/verification-code/send", map[string]string{
		"authRequestId": authReqID,
		"email":         "bob@example.com",
		"purpose":       "register",
	})
	if status != http.StatusOK {
		t.Fatalf("send register code status=%d", status)
	}
	mu.Lock()
	regCode := sentCodes[mailer.UsageRegister+":bob@example.com"]
	mu.Unlock()
	if len(regCode) != 6 {
		t.Fatalf("expected 6-digit register code, got %q", regCode)
	}

	status, regResp := postJSON(noRedirect, "/api/experience/register/email", map[string]string{
		"authRequestId": authReqID,
		"email":         "bob@example.com",
		"code":          regCode,
		"password":      "CipherPass!8361",
	})
	if status != http.StatusOK || regResp["nextStep"] != "collect_profile" {
		t.Fatalf("expected collect_profile, got status=%d body=%#v", status, regResp)
	}

	status, profResp := postJSON(noRedirect, "/api/experience/profile/complete", map[string]string{
		"authRequestId": authReqID,
		"name":          "Bob Builder",
	})
	if status != http.StatusOK || !strings.HasPrefix(profResp["redirectTo"].(string), "/oidc/auth/callback") {
		t.Fatalf("expected callback redirect after profile complete, got status=%d body=%#v", status, profResp)
	}

	bob, err := userSvc.FindByEmail(ctx, "bob@example.com")
	if err != nil || !bob.EmailVerified || bob.Name != "Bob Builder" {
		t.Fatalf("unexpected bob user: err=%v user=%#v", err, bob)
	}

	// 2. Passwordless email code sign-in.
	jar2, _ := cookiejar.New(nil)
	client2 := &http.Client{
		Jar: jar2,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	authReqID2 := startAuth(client2)
	status, _ = postJSON(client2, "/api/experience/verification-code/send", map[string]string{
		"authRequestId": authReqID2,
		"email":         "bob@example.com",
		"purpose":       "sign_in",
	})
	if status != http.StatusOK {
		t.Fatalf("send sign-in code status=%d", status)
	}
	mu.Lock()
	signInCode := sentCodes[mailer.UsageSignIn+":bob@example.com"]
	mu.Unlock()
	status, signInResp := postJSON(client2, "/api/experience/sign-in/email-code", map[string]string{
		"authRequestId": authReqID2,
		"email":         "bob@example.com",
		"code":          signInCode,
	})
	if status != http.StatusOK || !strings.HasPrefix(signInResp["redirectTo"].(string), "/oidc/auth/callback") {
		t.Fatalf("expected callback redirect on email code sign-in, got status=%d body=%#v", status, signInResp)
	}

	// 3. Forgot password reset & verify login with new password.
	jar3, _ := cookiejar.New(nil)
	client3 := &http.Client{
		Jar: jar3,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	authReqID3 := startAuth(client3)
	status, _ = postJSON(client3, "/api/experience/verification-code/send", map[string]string{
		"authRequestId": authReqID3,
		"email":         "bob@example.com",
		"purpose":       "forgot_password",
	})
	if status != http.StatusOK {
		t.Fatalf("send forgot code status=%d", status)
	}
	mu.Lock()
	forgotCode := sentCodes[mailer.UsageForgotPassword+":bob@example.com"]
	mu.Unlock()
	status, _ = postJSON(client3, "/api/experience/forgot-password/reset", map[string]string{
		"authRequestId": authReqID3,
		"email":         "bob@example.com",
		"code":          forgotCode,
		"newPassword":   "ResetPass!9472",
	})
	if status != http.StatusOK {
		t.Fatalf("expected 200 on forgot password reset, got %d", status)
	}
	status, pwdResp := postJSON(client3, "/api/experience/sign-in/password", map[string]string{
		"authRequestId": authReqID3,
		"identifier":    "bob@example.com",
		"password":      "ResetPass!9472",
	})
	if status != http.StatusOK || !strings.HasPrefix(pwdResp["redirectTo"].(string), "/oidc/auth/callback") {
		t.Fatalf("expected login with reset password to succeed, got status=%d body=%#v", status, pwdResp)
	}
}
