package management_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-jose/go-jose/v4"
	passport "github.com/pm6422/luix-passport"
	"github.com/pm6422/luix-passport/internal/api/admin"
	"github.com/pm6422/luix-passport/internal/api/experience"
	"github.com/pm6422/luix-passport/internal/api/management"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/config"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/oidcprovider"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

type mockSocialUser struct {
	Sub           string
	Email         string
	EmailVerified bool
	Name          string
}

// mockGoogleOIDC starts a minimal signed mock OIDC provider for testing social sign-in and account takeover protection.
type mockGoogleOIDC struct {
	server *httptest.Server
	key    *rsa.PrivateKey
	kid    string
	mu     sync.Mutex
	codes  map[string]mockSocialUser
	next   mockSocialUser
}

func newMockGoogleOIDC(t *testing.T) *mockGoogleOIDC {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate mock RSA key: %v", err)
	}
	m := &mockGoogleOIDC{
		key:   key,
		kid:   "mock-google-1",
		codes: make(map[string]mockSocialUser),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		base := m.server.URL
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                base,
			"authorization_endpoint":                base + "/auth",
			"token_endpoint":                        base + "/token",
			"userinfo_endpoint":                     base + "/userinfo",
			"jwks_uri":                              base + "/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		jwk := jose.JSONWebKey{Key: &m.key.PublicKey, KeyID: m.kid, Algorithm: string(jose.RS256), Use: "sig"}
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{jwk}})
	})
	mux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		code := "mock-code-" + r.URL.Query().Get("state")[:8]
		m.codes[code] = m.next
		m.mu.Unlock()
		redir := r.URL.Query().Get("redirect_uri")
		u, _ := url.Parse(redir)
		q := u.Query()
		q.Set("code", code)
		q.Set("state", r.URL.Query().Get("state"))
		u.RawQuery = q.Encode()
		http.Redirect(w, r, u.String(), http.StatusFound)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		code := r.FormValue("code")
		m.mu.Lock()
		u, ok := m.codes[code]
		delete(m.codes, code)
		m.mu.Unlock()
		if !ok {
			http.Error(w, "bad code", http.StatusBadRequest)
			return
		}
		clientID, _, _ := r.BasicAuth()
		if clientID == "" {
			clientID = r.FormValue("client_id")
		}
		signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: m.key}, (&jose.SignerOptions{}).WithHeader("kid", m.kid))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		now := time.Now().UTC()
		payload, _ := json.Marshal(map[string]any{
			"iss":            m.server.URL,
			"sub":            u.Sub,
			"aud":            clientID,
			"iat":            now.Unix(),
			"exp":            now.Add(10 * time.Minute).Unix(),
			"email":          u.Email,
			"email_verified": u.EmailVerified,
			"name":           u.Name,
		})
		jws, err := signer.Sign(payload)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		idToken, _ := jws.CompactSerialize()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "mock-at",
			"token_type":   "Bearer",
			"expires_in":   600,
			"id_token":     idToken,
		})
	})
	m.server = httptest.NewServer(mux)
	t.Cleanup(m.server.Close)
	return m
}

func (m *mockGoogleOIDC) setNextUser(u mockSocialUser) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.next = u
}

func TestSliceCManagementDualAuthCSRFAndSocialAntiTakeover(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pgContainer, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("luix_passport_slicec"),
		postgres.WithUsername("passport"),
		postgres.WithPassword("passport_test_pw"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = pgContainer.Terminate(context.Background()) })

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("new pool: %v", err)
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
	connectorSvc := service.NewConnectorService(pool, cipher, settingsSvc)

	ssoManager, stopSSO := auth.NewSSOSessionManager(pool, false, 14)
	defer stopSSO()
	adminSession, stopAdmin := auth.NewAdminSessionManager(pool, false)
	defer stopAdmin()

	var publicSrv *httptest.Server
	var adminSrv *httptest.Server
	publicMux := chi.NewRouter()
	adminMux := chi.NewRouter()
	publicSrv = httptest.NewServer(publicMux)
	adminSrv = httptest.NewServer(adminMux)
	t.Cleanup(publicSrv.Close)
	t.Cleanup(adminSrv.Close)

	cfg := config.Config{
		AppSecretKey:    masterBytes,
		AppSecretKeyRaw: masterRaw,
		Endpoint:        publicSrv.URL,
		AdminEndpoint:   adminSrv.URL,
		SecureCookies:   false,
	}

	if err := service.EnsureBootstrap(ctx, pool, settingsSvc, keySvc, adminSvc, service.BootstrapOptions{
		ManagementAPIIndicator: cfg.ManagementAPIIndicator(),
		InitAdminUsername:      "boss",
		InitAdminPassword:      "VaultPass!2026",
	}); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	oidcStorage := oidcprovider.NewStorage(pool, appSvc, userSvc, rbacSvc, sessionSvc, keySvc, settingsSvc)
	oidcRuntime, err := oidcprovider.NewRuntime(cfg, oidcStorage, appSvc, rbacSvc, keySvc, ssoManager)
	if err != nil {
		t.Fatalf("oidc runtime: %v", err)
	}
	expHandler := experience.NewHandler(q, oidcRuntime, appSvc, userSvc, sessionSvc, settingsSvc, ssoManager, false).
		WithSocial(connectorSvc, cfg.Endpoint)

	publicMux.Group(func(r chi.Router) {
		r.Use(ssoManager.LoadAndSave)
		r.Mount("/oidc", oidcRuntime.Handler)
		expHandler.RegisterRoutes(r)
	})

	adminHandler := admin.NewHandler(adminSvc, adminSession, cfg.AdminEndpoint, false)
	mgmtServer := management.NewServer(management.Config{
		Issuer:        cfg.IssuerURI(),
		MgmtIndicator: cfg.ManagementAPIIndicator(),
		AdminEndpoint: cfg.AdminEndpoint,
		AdminSession:  adminSession,
		Admins:        adminSvc,
		Apps:          appSvc,
		Users:         userSvc,
		RBAC:          rbacSvc,
		Connectors:    connectorSvc,
		Settings:      settingsSvc,
		Keys:          keySvc,
	})
	adminMux.Group(func(r chi.Router) {
		r.Use(adminSession.LoadAndSave)
		adminHandler.RegisterRoutes(r)
		mgmtServer.RegisterRoutes(r)
	})

	// 1. Admin login + same-origin CSRF verification
	jar, _ := cookiejar.New(nil)
	adminClient := &http.Client{Jar: jar}

	resp := doJSON(t, adminClient, http.MethodPost, adminSrv.URL+"/api/admin/auth/login", map[string]string{
		"username": "boss",
		"password": "VaultPass!2026",
	}, map[string]string{"Origin": adminSrv.URL})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin login expected 200, got %d: %s", resp.StatusCode, readBody(resp))
	}
	_ = resp.Body.Close()

	// Cross-origin POST must be rejected by CSRF protection (403)
	csrfResp := doJSON(t, adminClient, http.MethodPost, adminSrv.URL+"/api/v1/applications", map[string]any{
		"name": "evil",
		"type": "spa",
	}, map[string]string{"Origin": "https://evil.example"})
	if csrfResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 CSRF rejection, got %d: %s", csrfResp.StatusCode, readBody(csrfResp))
	}
	_ = csrfResp.Body.Close()

	// 2. Admin session CRUD: applications, M2M, resources, roles, connectors, key rotation
	createAppResp := doJSON(t, adminClient, http.MethodPost, adminSrv.URL+"/api/v1/applications", map[string]any{
		"name":                 "Luix Read",
		"type":                 "spa",
		"redirectUris":         []string{"http://localhost:5173/callback"},
		"corsAllowedOrigins":   []string{"http://localhost:5173"},
		"brandingEnabled":      true,
		"brandingConfig":       map[string]any{"siteName": "Luix Read Brand"},
		"accessControlEnabled": false,
	}, map[string]string{"Origin": adminSrv.URL})
	if createAppResp.StatusCode != http.StatusCreated {
		t.Fatalf("create app expected 201, got %d: %s", createAppResp.StatusCode, readBody(createAppResp))
	}
	var appCreated struct {
		Application db.Application `json:"application"`
	}
	decodeResp(t, createAppResp, &appCreated)
	spaAppID := appCreated.Application.ID

	// Test signing key rotation
	rotResp := doJSON(t, adminClient, http.MethodPost, adminSrv.URL+"/api/v1/signing-keys/rotate", map[string]any{}, map[string]string{"Origin": adminSrv.URL})
	if rotResp.StatusCode != http.StatusOK {
		t.Fatalf("rotate key expected 200, got %d: %s", rotResp.StatusCode, readBody(rotResp))
	}
	_ = rotResp.Body.Close()

	keysResp, err := adminClient.Get(adminSrv.URL + "/api/v1/signing-keys")
	if err != nil {
		t.Fatalf("list keys: %v", err)
	}
	var keyList struct {
		Items []service.SigningKeyMetadata `json:"items"`
	}
	decodeResp(t, keysResp, &keyList)
	if len(keyList.Items) < 2 {
		t.Fatalf("expected active + previous signing keys after rotation, got %d", len(keyList.Items))
	}

	// 3. M2M dual-auth verification (valid -> 200/201, wrong aud -> 403, missing all scope -> 403, bad token -> 401)
	m2mFull, m2mFullSec, err := appSvc.Create(ctx, service.ApplicationInput{Name: "M2M Full", Type: service.AppTypeM2M})
	if err != nil {
		t.Fatalf("create m2m full: %v", err)
	}
	roles, err := rbacSvc.ListRoles(ctx, "m2m")
	if err != nil || len(roles) == 0 {
		t.Fatalf("expected builtin m2m role")
	}
	if err := rbacSvc.AddApplicationRole(ctx, m2mFull.ID, roles[0].ID); err != nil {
		t.Fatalf("bind m2m role: %v", err)
	}

	m2mNoScope, m2mNoScopeSec, err := appSvc.Create(ctx, service.ApplicationInput{Name: "M2M NoScope", Type: service.AppTypeM2M})
	if err != nil {
		t.Fatalf("create m2m no scope: %v", err)
	}
	otherRes, err := rbacSvc.CreateResource(ctx, "Other API", "https://other.luix.example/api", 3600)
	if err != nil {
		t.Fatalf("create other resource: %v", err)
	}

	fullTok := fetchClientCredentialsToken(t, publicSrv.URL+"/oidc/token", m2mFull.ID, m2mFullSec.Value, cfg.ManagementAPIIndicator(), "all")
	noScopeTok := fetchClientCredentialsToken(t, publicSrv.URL+"/oidc/token", m2mNoScope.ID, m2mNoScopeSec.Value, cfg.ManagementAPIIndicator(), "all")
	wrongAudTok := fetchClientCredentialsToken(t, publicSrv.URL+"/oidc/token", m2mFull.ID, m2mFullSec.Value, otherRes.Indicator, "")

	bareClient := &http.Client{}
	checkStatus(t, bareClient, http.MethodGet, adminSrv.URL+"/api/v1/applications", nil, map[string]string{"Authorization": "Bearer " + fullTok}, http.StatusOK)
	checkStatus(t, bareClient, http.MethodGet, adminSrv.URL+"/api/v1/applications", nil, map[string]string{"Authorization": "Bearer " + wrongAudTok}, http.StatusForbidden)
	checkStatus(t, bareClient, http.MethodGet, adminSrv.URL+"/api/v1/applications", nil, map[string]string{"Authorization": "Bearer " + noScopeTok}, http.StatusForbidden)
	checkStatus(t, bareClient, http.MethodGet, adminSrv.URL+"/api/v1/applications", nil, map[string]string{"Authorization": "Bearer not-a-real-jwt"}, http.StatusUnauthorized)

	// 4. Social connector secret masking and preservation on update
	mockGoogle := newMockGoogleOIDC(t)
	connResp := doJSON(t, adminClient, http.MethodPost, adminSrv.URL+"/api/v1/connectors", map[string]any{
		"slug":         "google",
		"connectorKey": "google",
		"category":     "social",
		"name":         "Google",
		"enabled":      true,
		"config": map[string]any{
			"clientId":     "mock-google-client-id",
			"clientSecret": "super-secret-value",
			"issuerUri":    mockGoogle.server.URL,
		},
	}, map[string]string{"Origin": adminSrv.URL})
	if connResp.StatusCode != http.StatusCreated {
		t.Fatalf("create connector expected 201, got %d: %s", connResp.StatusCode, readBody(connResp))
	}
	var connView service.ConnectorView
	decodeResp(t, connResp, &connView)
	if connView.Config["clientSecret"] != service.MaskedSecretValue {
		t.Fatalf("expected masked secret in connector view, got %v", connView.Config["clientSecret"])
	}
	// Submitting the masked placeholder on update must preserve the original secret.
	updResp := doJSON(t, adminClient, http.MethodPut, adminSrv.URL+"/api/v1/connectors/"+connView.ID, map[string]any{
		"name":    "Google OAuth",
		"enabled": true,
		"config": map[string]any{
			"clientId":     "mock-google-client-id",
			"clientSecret": service.MaskedSecretValue,
			"issuerUri":    mockGoogle.server.URL,
		},
	}, map[string]string{"Origin": adminSrv.URL})
	if updResp.StatusCode != http.StatusOK {
		t.Fatalf("update connector expected 200, got %d: %s", updResp.StatusCode, readBody(updResp))
	}
	_ = updResp.Body.Close()
	connRow, _ := connectorSvc.GetBySlug(ctx, "google")
	decCfg, err := connectorSvc.GetSocialConfig(connRow)
	if err != nil || decCfg.ClientSecret != "super-secret-value" {
		t.Fatalf("expected original secret preserved after masked update, got %q (err=%v)", decCfg.ClientSecret, err)
	}

	// 5. Social sign-in + experience config branding override + anti-takeover verification
	// 5a) New user signs in via mock Google
	mockGoogle.setNextUser(mockSocialUser{
		Sub:           "g-new-100",
		Email:         "newbie@example.com",
		EmailVerified: true,
		Name:          "Newbie",
	})
	browser := newNoRedirectClient(t)
	authReqID := startOIDCAuthAndGetRequestID(t, browser, publicSrv.URL, spaAppID, "http://localhost:5173/callback")

	// Verify experience config returns app-level branding override and leaks no secrets
	cfgResp, err := browser.Get(publicSrv.URL + "/api/experience/config?authRequestId=" + url.QueryEscape(authReqID))
	if err != nil {
		t.Fatalf("get experience config: %v", err)
	}
	cfgBody := readBody(cfgResp)
	_ = cfgResp.Body.Close()
	if !strings.Contains(cfgBody, "Luix Read Brand") || strings.Contains(cfgBody, "super-secret-value") {
		t.Fatalf("unexpected experience config: %s", cfgBody)
	}

	loc := runSocialFlow(t, browser, publicSrv.URL, "google", authReqID)
	if !strings.HasPrefix(loc, "/oidc/auth/callback?id=") {
		t.Fatalf("expected new social user redirect to /oidc/auth/callback, got %q", loc)
	}

	// 5b) Auto-link existing local user when email_verified=true on both sides
	verifiedLocal, err := userSvc.Create(ctx, service.CreateUserInput{
		Email:         "linked@example.com",
		EmailVerified: true,
		Name:          "Verified Local",
	})
	if err != nil {
		t.Fatalf("create verified local user: %v", err)
	}
	mockGoogle.setNextUser(mockSocialUser{
		Sub:           "g-link-200",
		Email:         "linked@example.com",
		EmailVerified: true,
		Name:          "Verified Google",
	})
	authReqID2 := startOIDCAuthAndGetRequestID(t, browser, publicSrv.URL, spaAppID, "http://localhost:5173/callback")
	loc2 := runSocialFlow(t, browser, publicSrv.URL, "google", authReqID2)
	if !strings.HasPrefix(loc2, "/oidc/auth/callback?id=") {
		t.Fatalf("expected verified auto-link redirect to callback, got %q", loc2)
	}
	idents, err := userSvc.ListIdentities(ctx, verifiedLocal.ID)
	if err != nil || len(idents) != 1 || idents[0].ProviderUserID != "g-link-200" {
		t.Fatalf("expected local user linked to g-link-200, got %+v (err=%v)", idents, err)
	}

	// 5c) Anti-takeover: local email_verified=false + provider email_verified=true -> must reject
	unverifiedLocal, err := userSvc.Create(ctx, service.CreateUserInput{
		Email:         "victim@example.com",
		EmailVerified: false,
		Name:          "Victim Unverified",
	})
	if err != nil {
		t.Fatalf("create unverified local user: %v", err)
	}
	mockGoogle.setNextUser(mockSocialUser{
		Sub:           "g-evil-300",
		Email:         "victim@example.com",
		EmailVerified: true,
		Name:          "Attacker",
	})
	authReqID3 := startOIDCAuthAndGetRequestID(t, browser, publicSrv.URL, spaAppID, "http://localhost:5173/callback")
	loc3 := runSocialFlow(t, browser, publicSrv.URL, "google", authReqID3)
	if !strings.Contains(loc3, "error=email_link_rejected") {
		t.Fatalf("expected anti-takeover rejection when local unverified, got %q", loc3)
	}
	if got, _ := userSvc.ListIdentities(ctx, unverifiedLocal.ID); len(got) != 0 {
		t.Fatalf("expected no identity linked to unverified local user, got %+v", got)
	}

	// 5d) Anti-takeover: local email_verified=true + provider email_verified=false -> must reject
	mockGoogle.setNextUser(mockSocialUser{
		Sub:           "g-evil-400",
		Email:         "linked@example.com",
		EmailVerified: false,
		Name:          "Attacker Unverified Provider",
	})
	authReqID4 := startOIDCAuthAndGetRequestID(t, browser, publicSrv.URL, spaAppID, "http://localhost:5173/callback")
	loc4 := runSocialFlow(t, browser, publicSrv.URL, "google", authReqID4)
	if !strings.Contains(loc4, "error=email_link_rejected") {
		t.Fatalf("expected anti-takeover rejection when provider unverified, got %q", loc4)
	}
}

func startOIDCAuthAndGetRequestID(t *testing.T, c *http.Client, baseURL, clientID, redirectURI string) string {
	t.Helper()
	sum := sha256.Sum256([]byte("test-verifier-123456789012345678901234567890"))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	q := url.Values{
		"client_id":             {clientID},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"scope":                 {"openid profile email"},
		"state":                 {"st-123"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"prompt":                {"login"},
	}
	resp, err := c.Get(baseURL + "/oidc/auth?" + q.Encode())
	if err != nil {
		t.Fatalf("GET /oidc/auth: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	loc := resp.Header.Get("Location")
	if !strings.Contains(loc, "/interaction/") {
		t.Fatalf("expected redirect to /interaction/, got status=%d location=%q", resp.StatusCode, loc)
	}
	u, _ := url.Parse(loc)
	return strings.TrimPrefix(u.Path, "/interaction/")
}

func runSocialFlow(t *testing.T, c *http.Client, baseURL, slug, authReqID string) string {
	t.Helper()
	startResp, err := c.Get(baseURL + "/api/experience/social/" + slug + "/start?authRequestId=" + url.QueryEscape(authReqID))
	if err != nil {
		t.Fatalf("start social: %v", err)
	}
	_ = startResp.Body.Close()
	mockAuthURL := startResp.Header.Get("Location")
	if mockAuthURL == "" {
		t.Fatalf("expected redirect to mock provider, got status=%d", startResp.StatusCode)
	}

	mockResp, err := c.Get(mockAuthURL)
	if err != nil {
		t.Fatalf("call mock provider auth: %v", err)
	}
	_ = mockResp.Body.Close()
	callbackURL := mockResp.Header.Get("Location")
	if !strings.Contains(callbackURL, "/callback/"+slug) {
		t.Fatalf("expected redirect to /callback/%s, got %q", slug, callbackURL)
	}

	cbResp, err := c.Get(callbackURL)
	if err != nil {
		t.Fatalf("call social callback: %v", err)
	}
	_ = cbResp.Body.Close()
	return cbResp.Header.Get("Location")
}

func fetchClientCredentialsToken(t *testing.T, tokenURL, clientID, clientSecret, resource, scope string) string {
	t.Helper()
	form := url.Values{
		"grant_type": {"client_credentials"},
		"resource":   {resource},
	}
	if scope != "" {
		form.Set("scope", scope)
	}
	req, err := http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatalf("new token req: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(clientID), url.QueryEscape(clientSecret))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("token exchange: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 token exchange, got %d: %s", resp.StatusCode, readBody(resp))
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode token: %v", err)
	}
	return out.AccessToken
}

func newNoRedirectClient(t *testing.T) *http.Client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Jar: jar,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func doJSON(t *testing.T, c *http.Client, method, endpoint string, body any, headers map[string]string) *http.Response {
	t.Helper()
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(method, endpoint, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, endpoint, err)
	}
	return resp
}

func checkStatus(t *testing.T, c *http.Client, method, endpoint string, body any, headers map[string]string, want int) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, endpoint, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, endpoint, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != want {
		t.Fatalf("%s %s expected status %d, got %d: %s", method, endpoint, want, resp.StatusCode, readBody(resp))
	}
}

func decodeResp(t *testing.T, resp *http.Response, out any) {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

func readBody(resp *http.Response) string {
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}
