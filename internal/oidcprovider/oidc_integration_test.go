package oidcprovider_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-chi/chi/v5"
	"github.com/go-jose/go-jose/v4"
	passport "github.com/pm6422/luix-passport"
	"github.com/pm6422/luix-passport/internal/api/experience"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/config"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/oidcprovider"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"golang.org/x/oauth2"
)

type testEnv struct {
	ctx      context.Context
	server   *httptest.Server
	issuer   string
	apiInd   string
	q        *db.Queries
	apps     *service.ApplicationService
	users    *service.UserService
	rbac     *service.RBACService
	keys     *service.KeyService
	settings *service.SettingsService
}

func setupOIDCTestEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("luix_passport_oidc_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() { _ = pgContainer.Terminate(context.Background()) })

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("conn string: %v", err)
	}
	pool, err := db.NewPool(ctx, connStr)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := db.Migrate(ctx, pool, passport.MigrationsFS); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	masterRaw := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	masterBytes, _ := base64.StdEncoding.DecodeString(masterRaw)
	cipher, err := crypto.NewCipher(masterRaw)
	if err != nil {
		t.Fatalf("NewCipher: %v", err)
	}
	q := db.New(pool)
	settingsSvc := service.NewSettingsService(q)
	keySvc := service.NewKeyService(pool, cipher)
	hasher := crypto.NewPasswordHasher()
	adminSvc := service.NewAdminService(q, hasher, settingsSvc)
	appSvc := service.NewApplicationService(q, cipher)
	userSvc := service.NewUserService(q, hasher, settingsSvc)
	rbacSvc := service.NewRBACService(q)
	sessionSvc := service.NewSessionService(q)

	var srv *httptest.Server
	mux := chi.NewRouter()
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	cfg := config.Config{
		AppSecretKey:    masterBytes,
		AppSecretKeyRaw: masterRaw,
		Endpoint:        srv.URL,
		AdminEndpoint:   srv.URL,
		SecureCookies:   false,
	}
	if err := service.EnsureBootstrap(ctx, pool, settingsSvc, keySvc, adminSvc, service.BootstrapOptions{
		ManagementAPIIndicator: cfg.ManagementAPIIndicator(),
	}); err != nil {
		t.Fatalf("EnsureBootstrap: %v", err)
	}

	ssoManager, stopCleanup := auth.NewSSOSessionManager(pool, false, 14)
	t.Cleanup(stopCleanup)

	oidcStorage := oidcprovider.NewStorage(pool, appSvc, userSvc, rbacSvc, sessionSvc, keySvc, settingsSvc)
	runtime, err := oidcprovider.NewRuntime(cfg, oidcStorage, appSvc, rbacSvc, keySvc, ssoManager)
	if err != nil {
		t.Fatalf("NewRuntime: %v", err)
	}
	expHandler := experience.NewHandler(q, runtime, appSvc, userSvc, sessionSvc, settingsSvc, ssoManager, false)

	mux.Group(func(r chi.Router) {
		r.Use(ssoManager.LoadAndSave)
		r.Mount("/oidc", runtime.Handler)
		expHandler.RegisterRoutes(r)
	})

	return &testEnv{
		ctx:      ctx,
		server:   srv,
		issuer:   cfg.IssuerURI(),
		apiInd:   cfg.ManagementAPIIndicator(),
		q:        q,
		apps:     appSvc,
		users:    userSvc,
		rbac:     rbacSvc,
		keys:     keySvc,
		settings: settingsSvc,
	}
}

func newBrowserClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	return &http.Client{
		Jar: jar,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func pkcePair() (verifier, challenge string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return
}

func followToSignInOrCallback(t *testing.T, client *http.Client, startURL string) (finalLoc string) {
	t.Helper()
	curr := startURL
	for i := 0; i < 6; i++ {
		resp, err := client.Get(curr)
		if err != nil {
			t.Fatalf("GET %s: %v", curr, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("expected redirect from %s, got status %d", curr, resp.StatusCode)
		}
		loc := resp.Header.Get("Location")
		if strings.HasPrefix(loc, "/sign-in") || strings.HasPrefix(loc, "/access-denied") || strings.Contains(loc, "://client.example") {
			return loc
		}
		if strings.HasPrefix(loc, "/") {
			curr = startURL[:strings.Index(startURL, "/oidc")] + loc
		} else {
			curr = loc
		}
	}
	t.Fatalf("too many redirects starting from %s", startURL)
	return ""
}

func TestSliceBOIDCFullFlowSSOAndSecurityRegressions(t *testing.T) {
	env := setupOIDCTestEnv(t)

	// 1. Set up roles, users, and applications (video / read / skytrading / spa / m2m)
	dozzleRole, err := env.rbac.CreateRole(env.ctx, "dozzle_all", "Dozzle admin", "user")
	if err != nil {
		t.Fatalf("CreateRole: %v", err)
	}
	userAllowed, err := env.users.Create(env.ctx, service.CreateUserInput{
		Username:      "alice",
		Email:         "alice@luixtech.com",
		EmailVerified: true,
		Name:          "Alice",
		Password:      "V7#kP2mQ9x",
	})
	if err != nil {
		t.Fatalf("Create user alice: %v", err)
	}
	if err := env.users.AssignRole(env.ctx, userAllowed.ID, dozzleRole.ID); err != nil {
		t.Fatalf("AssignRole: %v", err)
	}
	userDenied, err := env.users.Create(env.ctx, service.CreateUserInput{
		Username:      "bob",
		Email:         "bob@luixtech.com",
		EmailVerified: true,
		Name:          "Bob",
		Password:      "Z4#nW8pL2y",
	})
	if err != nil {
		t.Fatalf("Create user bob: %v", err)
	}

	videoApp, videoSecret, err := env.apps.Create(env.ctx, service.ApplicationInput{
		Name:                   "luix-video",
		Type:                   service.AppTypeTraditionalWeb,
		RedirectURIs:           []string{"https://client.example/video/cb"},
		PostLogoutRedirectURIs: []string{"https://client.example/video/"},
		RotateRefreshToken:     true,
		AlwaysIssueRefreshToken: true,
	})
	if err != nil {
		t.Fatalf("Create video app: %v", err)
	}
	readApp, readSecret, err := env.apps.Create(env.ctx, service.ApplicationInput{
		Name:         "luix-read",
		Type:         service.AppTypeTraditionalWeb,
		RedirectURIs: []string{"https://client.example/read/cb"},
	})
	if err != nil {
		t.Fatalf("Create read app: %v", err)
	}
	skyApp, _, err := env.apps.Create(env.ctx, service.ApplicationInput{
		Name:                 "skytrading",
		Type:                 service.AppTypeTraditionalWeb,
		RedirectURIs:         []string{"https://client.example/sky/cb"},
		AccessControlEnabled: true,
	})
	if err != nil {
		t.Fatalf("Create skytrading app: %v", err)
	}
	if _, err := env.apps.AddAccessRule(env.ctx, skyApp.ID, service.AccessRuleUserRole, dozzleRole.ID, nil); err != nil {
		t.Fatalf("AddAccessRule: %v", err)
	}
	_, _, err = env.apps.Create(env.ctx, service.ApplicationInput{
		Name:               "spa-test",
		Type:               service.AppTypeSPA,
		RedirectURIs:       []string{"https://spa.luixtech.com/callback"},
		CORSAllowedOrigins: []string{"https://spa.luixtech.com"},
	})
	if err != nil {
		t.Fatalf("Create SPA app: %v", err)
	}
	m2mApp, m2mSecret, err := env.apps.Create(env.ctx, service.ApplicationInput{
		Name: "scheduler-m2m",
		Type: service.AppTypeM2M,
	})
	if err != nil {
		t.Fatalf("Create M2M app: %v", err)
	}
	m2mRole, err := env.q.GetRoleByName(env.ctx, service.BuiltinManagementAPIRoleName)
	if err != nil {
		t.Fatalf("Get builtin m2m role: %v", err)
	}
	if err := env.rbac.AddApplicationRole(env.ctx, m2mApp.ID, m2mRole.ID); err != nil {
		t.Fatalf("AddApplicationRole: %v", err)
	}

	// 2. Verify discovery and coreos/go-oidc/v3 client compatibility
	provider, err := oidc.NewProvider(env.ctx, env.issuer)
	if err != nil {
		t.Fatalf("oidc.NewProvider: %v", err)
	}
	if !strings.HasSuffix(provider.Endpoint().AuthURL, "/oidc/auth") ||
		!strings.HasSuffix(provider.Endpoint().TokenURL, "/oidc/token") ||
		!strings.HasSuffix(provider.UserInfoEndpoint(), "/oidc/me") {
		t.Fatalf("unexpected discovery endpoints: %+v userinfo=%s", provider.Endpoint(), provider.UserInfoEndpoint())
	}

	// 3. CORS regression: registered SPA origin is allowed; unregistered origin is denied
	checkCORS := func(origin string, wantAllow bool) {
		req, _ := http.NewRequest(http.MethodOptions, env.issuer+"/token", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("CORS preflight: %v", err)
		}
		_ = resp.Body.Close()
		got := resp.Header.Get("Access-Control-Allow-Origin")
		if wantAllow && got != origin {
			t.Fatalf("expected CORS allow for %s, got %q", origin, got)
		}
		if !wantAllow && got != "" {
			t.Fatalf("expected CORS deny for %s, got %q", origin, got)
		}
	}
	checkCORS("https://spa.luixtech.com", true)
	checkCORS("https://evil.example.com", false)

	// 4. prompt=none (unauthenticated -> login_required)
	browser := newBrowserClient(t)
	vNone, cNone := pkcePair()
	_ = vNone
	noneURL := env.issuer + "/auth?" + url.Values{
		"client_id":             {readApp.ID},
		"redirect_uri":          {"https://client.example/read/cb"},
		"response_type":         {"code"},
		"scope":                 {"openid profile email"},
		"state":                 {"st-none"},
		"prompt":                {"none"},
		"code_challenge":        {cNone},
		"code_challenge_method": {"S256"},
	}.Encode()
	loc := followToSignInOrCallback(t, browser, noneURL)
	if !strings.Contains(loc, "error=login_required") {
		t.Fatalf("expected login_required for unauthenticated prompt=none, got %s", loc)
	}

	// 5. Alice completes full PKCE S256 sign-in on luix-video
	_, challenge := pkcePair()
	authURL := env.issuer + "/auth?" + url.Values{
		"client_id":             {videoApp.ID},
		"redirect_uri":          {"https://client.example/video/cb"},
		"response_type":         {"code"},
		"scope":                 {"openid profile email roles"},
		"state":                 {"st-video"},
		"nonce":                 {"nonce-1"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}.Encode()
	signInLoc := followToSignInOrCallback(t, browser, authURL)
	if !strings.HasPrefix(signInLoc, "/sign-in?authRequestId=") {
		t.Fatalf("expected redirect to /sign-in, got %s", signInLoc)
	}
	u, _ := url.Parse(signInLoc)
	authReqID := u.Query().Get("authRequestId")

	// Password sign-in API
	loginPayload, _ := json.Marshal(map[string]string{
		"authRequestId": authReqID,
		"identifier":    "alice@luixtech.com",
		"password":      "V7#kP2mQ9x",
	})
	resp, err := browser.Post(env.server.URL+"/api/experience/sign-in/password", "application/json", bytes.NewReader(loginPayload))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("password sign-in failed: status=%d err=%v", resp.StatusCode, err)
	}
	var loginRes struct{ RedirectTo string `json:"redirectTo"` }
	_ = json.NewDecoder(resp.Body).Decode(&loginRes)
	_ = resp.Body.Close()

	// Security regression: another browser without the binding cookie must get 403 on the same /oidc/auth/callback
	attacker := newBrowserClient(t)
	atkResp, err := attacker.Get(env.server.URL + loginRes.RedirectTo)
	if err != nil {
		t.Fatalf("attacker callback request: %v", err)
	}
	_ = atkResp.Body.Close()
	if atkResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for browser binding mismatch, got %d", atkResp.StatusCode)
	}

	// Original browser completes the callback to obtain the authorization code
	cbLoc := followToSignInOrCallback(t, browser, env.server.URL+loginRes.RedirectTo)
	cbURL, _ := url.Parse(cbLoc)
	code := cbURL.Query().Get("code")
	if code == "" {
		t.Fatalf("expected authorization code, got %s", cbLoc)
	}

	// Security regression: PKCE downgrade test (confidential client sent code_challenge but omitted code_verifier; must be rejected)
	downgradeResp, err := http.PostForm(env.issuer+"/token", url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {"https://client.example/video/cb"},
		"client_id":     {videoApp.ID},
		"client_secret": {videoSecret.Value},
	})
	if err != nil {
		t.Fatalf("downgrade token request: %v", err)
	}
	_ = downgradeResp.Body.Close()
	if downgradeResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 rejecting PKCE downgrade, got %d", downgradeResp.StatusCode)
	}

	// The failed/replayed code is already consumed and should not be reused; start a fresh login to test full token exchange
	verifier2, challenge2 := pkcePair()
	authURL2 := env.issuer + "/auth?" + url.Values{
		"client_id":             {videoApp.ID},
		"redirect_uri":          {"https://client.example/video/cb"},
		"response_type":         {"code"},
		"scope":                 {"openid profile email roles"},
		"state":                 {"st-video-2"},
		"code_challenge":        {challenge2},
		"code_challenge_method": {"S256"},
	}.Encode()
	// With an active SSO session and no prompt=login, luix-video should silently issue a code
	cbLoc2 := followToSignInOrCallback(t, browser, authURL2)
	cbURL2, _ := url.Parse(cbLoc2)
	code2 := cbURL2.Query().Get("code")
	if code2 == "" {
		t.Fatalf("expected SSO silent code, got %s", cbLoc2)
	}

	oauthCfg := oauth2.Config{
		ClientID:     videoApp.ID,
		ClientSecret: videoSecret.Value,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  "https://client.example/video/cb",
		Scopes:       []string{"openid", "profile", "email", "roles"},
	}
	tok, err := oauthCfg.Exchange(env.ctx, code2, oauth2.VerifierOption(verifier2))
	if err != nil {
		t.Fatalf("oauth2 Exchange: %v", err)
	}
	rawIDToken := tok.Extra("id_token").(string)
	idVerifier := provider.Verifier(&oidc.Config{ClientID: videoApp.ID})
	idToken, err := idVerifier.Verify(env.ctx, rawIDToken)
	if err != nil {
		t.Fatalf("verify ES384 ID token: %v", err)
	}
	var claims struct {
		Email         string   `json:"email"`
		EmailVerified *bool    `json:"email_verified"`
		Roles         []string `json:"roles"`
	}
	if err := idToken.Claims(&claims); err != nil {
		t.Fatalf("decode claims: %v", err)
	}
	if claims.Email != "alice@luixtech.com" || claims.EmailVerified == nil || !*claims.EmailVerified {
		t.Fatalf("expected verified email in ID Token, got %+v", claims)
	}
	if len(claims.Roles) != 1 || claims.Roles[0] != "dozzle_all" {
		t.Fatalf("expected roles=[dozzle_all], got %+v", claims.Roles)
	}
	if tok.RefreshToken == "" {
		t.Fatal("expected refresh token due to AlwaysIssueRefreshToken=true")
	}

	// Verify /oidc/me UserInfo endpoint
	ui, err := provider.UserInfo(env.ctx, oauth2.StaticTokenSource(tok))
	if err != nil || !ui.EmailVerified || ui.Email != "alice@luixtech.com" {
		t.Fatalf("UserInfo unexpected: %+v err=%v", ui, err)
	}

	// 6. Cross-app SSO: after signing in to luix-video, accessing luix-read (without prompt=login) silently issues a code
	_, readChal := pkcePair()
	readAuthURL := env.issuer + "/auth?" + url.Values{
		"client_id":             {readApp.ID},
		"redirect_uri":          {"https://client.example/read/cb"},
		"response_type":         {"code"},
		"scope":                 {"openid profile email"},
		"state":                 {"st-read"},
		"code_challenge":        {readChal},
		"code_challenge_method": {"S256"},
	}.Encode()
	readLoc := followToSignInOrCallback(t, browser, readAuthURL)
	if !strings.Contains(readLoc, "code=") {
		t.Fatalf("expected seamless SSO code for luix-read, got %s", readLoc)
	}

	// Verify prompt=login forces redirect to /sign-in even with an active SSO session
	promptLoginLoc := followToSignInOrCallback(t, browser, readAuthURL+"&prompt=login")
	if !strings.HasPrefix(promptLoginLoc, "/sign-in?authRequestId=") {
		t.Fatalf("expected prompt=login to force /sign-in, got %s", promptLoginLoc)
	}

	// 7. App-level access control: Alice (with dozzle_all) is allowed on skytrading; Bob is denied
	skyURL := env.issuer + "/auth?" + url.Values{
		"client_id":     {skyApp.ID},
		"redirect_uri":  {"https://client.example/sky/cb"},
		"response_type": {"code"},
		"scope":         {"openid profile email"},
		"state":         {"st-sky"},
	}.Encode()
	if got := followToSignInOrCallback(t, browser, skyURL); !strings.Contains(got, "code=") {
		t.Fatalf("expected Alice allowed on skytrading, got %s", got)
	}
	bobBrowser := newBrowserClient(t)
	bobSignInLoc := followToSignInOrCallback(t, bobBrowser, skyURL)
	bobU, _ := url.Parse(bobSignInLoc)
	bobPayload, _ := json.Marshal(map[string]string{
		"authRequestId": bobU.Query().Get("authRequestId"),
		"identifier":    "bob",
		"password":      "Z4#nW8pL2y",
	})
	bobResp, err := bobBrowser.Post(env.server.URL+"/api/experience/sign-in/password", "application/json", bytes.NewReader(bobPayload))
	if err != nil {
		t.Fatalf("bob login request: %v", err)
	}
	_ = bobResp.Body.Close()
	if bobResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for Bob on skytrading, got %d (user=%s)", bobResp.StatusCode, userDenied.ID)
	}

	// 8. Key rotation: /oidc/jwks serves both public keys after rotation and old ID tokens remain verifiable
	if _, err := env.keys.RotateSigningKey(env.ctx); err != nil {
		t.Fatalf("RotateSigningKey: %v", err)
	}
	jwksResp, err := http.Get(env.issuer + "/jwks")
	if err != nil {
		t.Fatalf("GET /jwks: %v", err)
	}
	var jwks jose.JSONWebKeySet
	_ = json.NewDecoder(jwksResp.Body).Decode(&jwks)
	_ = jwksResp.Body.Close()
	if len(jwks.Keys) != 2 {
		t.Fatalf("expected 2 keys in JWKS after rotation, got %d", len(jwks.Keys))
	}
	if _, err := idVerifier.Verify(env.ctx, rawIDToken); err != nil {
		t.Fatalf("old ES384 ID token must remain verifiable after key rotation: %v", err)
	}

	// 9. RP-Initiated Logout (with ES384 id_token_hint) -> destroys SSO session -> prompt=none returns login_required again
	logoutURL := env.issuer + "/session/end?" + url.Values{
		"id_token_hint":            {rawIDToken},
		"post_logout_redirect_uri": {"https://client.example/video/"},
	}.Encode()
	logoutResp, err := browser.Get(logoutURL)
	if err != nil {
		t.Fatalf("GET /session/end: %v", err)
	}
	_ = logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusFound || logoutResp.Header.Get("Location") != "https://client.example/video/" {
		t.Fatalf("unexpected logout redirect: status=%d loc=%q", logoutResp.StatusCode, logoutResp.Header.Get("Location"))
	}
	afterLogout := followToSignInOrCallback(t, browser, noneURL)
	if !strings.Contains(afterLogout, "error=login_required") {
		t.Fatalf("expected login_required after logout, got %s", afterLogout)
	}

	// 10. Auth code replay regression: replaying code2 must fail and revoke the previously issued refresh token
	replayResp, err := http.PostForm(env.issuer+"/token", url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code2},
		"redirect_uri":  {"https://client.example/video/cb"},
		"client_id":     {videoApp.ID},
		"client_secret": {videoSecret.Value},
		"code_verifier": {verifier2},
	})
	if err != nil {
		t.Fatalf("replay request: %v", err)
	}
	_ = replayResp.Body.Close()
	if replayResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on replayed auth code, got %d", replayResp.StatusCode)
	}
	// Replay should have revoked the refresh token in the same token family
	rtResp, err := http.PostForm(env.issuer+"/token", url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {tok.RefreshToken},
		"client_id":     {videoApp.ID},
		"client_secret": {videoSecret.Value},
	})
	if err != nil {
		t.Fatalf("refresh after replay: %v", err)
	}
	_ = rtResp.Body.Close()
	if rtResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected revoked refresh token (400) after auth code replay, got %d", rtResp.StatusCode)
	}
	_ = readSecret

	// 11. M2M client_credentials (simulating luix-scheduler: Basic Auth + resource + scope -> ES384 at+jwt)
	m2mReq, _ := http.NewRequest(http.MethodPost, env.issuer+"/token", strings.NewReader(url.Values{
		"grant_type": {"client_credentials"},
		"resource":   {env.apiInd},
		"scope":      {"all unauthorized_scope"},
	}.Encode()))
	m2mReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	m2mReq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(url.QueryEscape(m2mApp.ID)+":"+url.QueryEscape(m2mSecret.Value))))
	m2mResp, err := http.DefaultClient.Do(m2mReq)
	if err != nil {
		t.Fatalf("M2M token request: %v", err)
	}
	bodyBytes, _ := io.ReadAll(m2mResp.Body)
	_ = m2mResp.Body.Close()
	if m2mResp.StatusCode != http.StatusOK {
		t.Fatalf("M2M token failed: status=%d body=%s", m2mResp.StatusCode, string(bodyBytes))
	}
	var m2mOut struct {
		AccessToken string `json:"access_token"`
		Scope       string `json:"scope"`
	}
	if err := json.Unmarshal(bodyBytes, &m2mOut); err != nil {
		t.Fatalf("decode M2M response: %v", err)
	}
	// Unauthorized scope is stripped, leaving only all
	if m2mOut.Scope != "all" {
		t.Fatalf("expected intersected scope 'all', got %q", m2mOut.Scope)
	}
	parsedJWS, err := jose.ParseSigned(m2mOut.AccessToken, []jose.SignatureAlgorithm{jose.ES384})
	if err != nil {
		t.Fatalf("parse M2M ES384 JWT: %v", err)
	}
	if typ, _ := parsedJWS.Signatures[0].Header.ExtraHeaders["typ"].(string); typ != "at+jwt" {
		t.Fatalf("expected RFC 9068 header typ=at+jwt, got %q", typ)
	}
	var atClaims struct {
		Aud   string `json:"aud"`
		Scope string `json:"scope"`
		Iss   string `json:"iss"`
	}
	if err := json.Unmarshal(parsedJWS.UnsafePayloadWithoutVerification(), &atClaims); err != nil {
		t.Fatalf("unmarshal at+jwt payload: %v", err)
	}
	if atClaims.Aud != env.apiInd || atClaims.Scope != "all" || atClaims.Iss != env.issuer {
		t.Fatalf("unexpected at+jwt claims: %+v", atClaims)
	}

	// Unregistered resource must return invalid_target
	badResReq, _ := http.NewRequest(http.MethodPost, env.issuer+"/token", strings.NewReader(url.Values{
		"grant_type": {"client_credentials"},
		"resource":   {"https://unknown.example/api"},
	}.Encode()))
	badResReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badResReq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(url.QueryEscape(m2mApp.ID)+":"+url.QueryEscape(m2mSecret.Value))))
	badResResp, err := http.DefaultClient.Do(badResReq)
	if err != nil {
		t.Fatalf("bad resource request: %v", err)
	}
	badBody, _ := io.ReadAll(badResResp.Body)
	_ = badResResp.Body.Close()
	if badResResp.StatusCode != http.StatusBadRequest || !strings.Contains(string(badBody), "invalid_target") {
		t.Fatalf("expected 400 invalid_target, got %d %s", badResResp.StatusCode, string(badBody))
	}
}
