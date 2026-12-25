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
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	passport "github.com/pm6422/luix-passport"
	"github.com/pm6422/luix-passport/internal/api/experience"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/config"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/oidcprovider"
	"github.com/pm6422/luix-passport/internal/security"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestMFAEnrollTrustedDeviceAndBackupCodeIntegration(t *testing.T) {
	ctx := context.Background()
	pgContainer, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("luix_passport_mfa_test"),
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
	settingsSvc := service.NewSettingsService(q).WithCipher(cipher)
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

	// Enforce mandatory TOTP with backup codes and trusted devices.
	if err := settingsSvc.SaveMFAPolicy(ctx, service.MFAPolicy{
		Policy:               "mandatory",
		TotpEnabled:          true,
		WebAuthnEnabled:      true,
		EmailEnabled:         false,
		BackupCodesEnabled:   true,
		TrustedDeviceEnabled: true,
		TrustedDeviceTTLDays: 30,
	}); err != nil {
		t.Fatalf("save mfa policy: %v", err)
	}

	user, err := userSvc.Create(ctx, service.CreateUserInput{
		Username:      "carol",
		Email:         "carol@example.com",
		EmailVerified: true,
		Name:          "Carol",
		Password:      "CipherPass!8361",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	app, _, err := appSvc.Create(ctx, service.ApplicationInput{
		Name:         "MFA App",
		Type:         "traditional_web",
		RedirectURIs: []string{"http://localhost:9998/callback"},
	})
	if err != nil {
		t.Fatalf("create app: %v", err)
	}

	ssoManager, stopSSO := auth.NewSSOSessionManager(pool, false, 14)
	defer stopSSO()

	r := chi.NewRouter()
	srv := httptest.NewServer(r)
	defer srv.Close()

	cfg := config.Config{
		AppSecretKeyRaw: masterRaw,
		AppSecretKey:    masterBytes,
		Endpoint:        srv.URL,
		AdminEndpoint:   "http://127.0.0.1:3012",
		SecureCookies:   false,
	}
	mfaSvc := service.NewMFAService(q, cipher, settingsSvc, srv.URL)
	oidcStorage := oidcprovider.NewStorage(pool, appSvc, userSvc, rbacSvc, sessionSvc, keySvc, settingsSvc)
	oidcRuntime, err := oidcprovider.NewRuntime(cfg, oidcStorage, appSvc, rbacSvc, keySvc, ssoManager)
	if err != nil {
		t.Fatalf("oidc runtime: %v", err)
	}
	r.Use(ssoManager.LoadAndSave)
	r.Mount("/oidc", oidcRuntime.Handler)
	experience.NewHandler(q, oidcRuntime, appSvc, userSvc, sessionSvc, settingsSvc, ssoManager, false).
		WithSocial(connectorSvc, srv.URL).
		WithMFA(mfaSvc, false).
		WithAudit(auditSvc).
		RegisterRoutes(r)

	startAuth := func(client *http.Client) string {
		t.Helper()
		sum := sha256.Sum256([]byte("mfa-verifier-1234567890-abcdef"))
		challenge := base64.RawURLEncoding.EncodeToString(sum[:])
		authURL := srv.URL + "/oidc/auth?response_type=code&client_id=" + url.QueryEscape(app.ID) +
			"&redirect_uri=" + url.QueryEscape("http://localhost:9998/callback") +
			"&scope=openid+profile+email&state=st-mfa&prompt=login&code_challenge=" + url.QueryEscape(challenge) +
			"&code_challenge_method=S256"
		resp, err := client.Get(authURL)
		if err != nil {
			t.Fatalf("start auth: %v", err)
		}
		_ = resp.Body.Close()
		loc := resp.Header.Get("Location")
		if strings.HasPrefix(loc, "/interaction/") {
			resp2, err := client.Get(srv.URL + loc)
			if err != nil {
				t.Fatalf("follow interaction: %v", err)
			}
			_ = resp2.Body.Close()
			loc = resp2.Header.Get("Location")
		}
		u, _ := url.Parse(loc)
		authReqID := u.Query().Get("authRequestId")
		if authReqID == "" {
			t.Fatalf("expected authRequestId, got %q", loc)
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

	// 1. First login on trusted browser -> mfa_enroll
	jar1, _ := cookiejar.New(nil)
	client1 := &http.Client{
		Jar: jar1,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	authReq1 := startAuth(client1)
	status, loginResp := postJSON(client1, "/api/experience/sign-in/password", map[string]string{
		"authRequestId": authReq1,
		"identifier":    "carol@example.com",
		"password":      "CipherPass!8361",
	})
	if status != http.StatusOK || loginResp["nextStep"] != "mfa_enroll" {
		t.Fatalf("expected mfa_enroll, got status=%d body=%#v", status, loginResp)
	}

	status, setupResp := postJSON(client1, "/api/experience/mfa/totp/setup", map[string]string{
		"authRequestId": authReq1,
	})
	if status != http.StatusOK {
		t.Fatalf("totp setup failed: status=%d body=%#v", status, setupResp)
	}
	secret, _ := setupResp["secret"].(string)
	code, err := security.ComputeTOTP(secret, time.Now().UTC())
	if err != nil {
		t.Fatalf("compute totp: %v", err)
	}

	status, confirmResp := postJSON(client1, "/api/experience/mfa/totp/confirm", map[string]any{
		"authRequestId": authReq1,
		"name":          "Test Authenticator",
		"code":          code,
		"trustDevice":   true,
	})
	if status != http.StatusOK || !strings.HasPrefix(confirmResp["redirectTo"].(string), "/oidc/auth/callback") {
		t.Fatalf("expected callback after totp confirm, got status=%d body=%#v", status, confirmResp)
	}
	rawCodes, ok := confirmResp["backupCodes"].([]any)
	if !ok || len(rawCodes) != 10 {
		t.Fatalf("expected 10 backup codes, got %#v", confirmResp["backupCodes"])
	}
	firstBackup := rawCodes[0].(string)

	// 2. Second login on the same trusted browser -> bypasses MFA directly to redirectTo
	authReq2 := startAuth(client1)
	status, trustedResp := postJSON(client1, "/api/experience/sign-in/password", map[string]string{
		"authRequestId": authReq2,
		"identifier":    "carol@example.com",
		"password":      "CipherPass!8361",
	})
	if status != http.StatusOK || !strings.HasPrefix(trustedResp["redirectTo"].(string), "/oidc/auth/callback") {
		t.Fatalf("expected trusted device to skip MFA, got status=%d body=%#v", status, trustedResp)
	}

	// 3. Login on a fresh untrusted browser -> mfa_verify -> consume one backup code
	jar2, _ := cookiejar.New(nil)
	client2 := &http.Client{
		Jar: jar2,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	authReq3 := startAuth(client2)
	status, verifyPrompt := postJSON(client2, "/api/experience/sign-in/password", map[string]string{
		"authRequestId": authReq3,
		"identifier":    "carol@example.com",
		"password":      "CipherPass!8361",
	})
	if status != http.StatusOK || verifyPrompt["nextStep"] != "mfa_verify" {
		t.Fatalf("expected mfa_verify on untrusted device, got status=%d body=%#v", status, verifyPrompt)
	}

	status, verifyResp := postJSON(client2, "/api/experience/mfa/verify", map[string]any{
		"authRequestId": authReq3,
		"method":        "backup_code",
		"code":          firstBackup,
		"trustDevice":   false,
	})
	if status != http.StatusOK || !strings.HasPrefix(verifyResp["redirectTo"].(string), "/oidc/auth/callback") {
		t.Fatalf("expected backup code verification success, got status=%d body=%#v", status, verifyResp)
	}

	remaining, err := mfaSvc.CountUnusedBackupCodes(ctx, user.ID)
	if err != nil || remaining != 9 {
		t.Fatalf("expected 9 remaining backup codes, got %d (err=%v)", remaining, err)
	}
}
