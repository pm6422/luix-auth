package management_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	passport "github.com/pm6422/luix-passport"
	"github.com/pm6422/luix-passport/internal/api/admin"
	"github.com/pm6422/luix-passport/internal/api/management"
	"github.com/pm6422/luix-passport/internal/auth"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestAuditDashboardAndSessionsIntegration(t *testing.T) {
	ctx := context.Background()
	pgContainer, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("luix_passport_audit_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = pgContainer.Terminate(ctx) })

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	pool, err := db.NewPool(ctx, connStr)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool, passport.MigrationsFS); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	masterRaw := "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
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
	dashboardSvc := service.NewDashboardService(q)
	connectorSvc := service.NewConnectorService(pool, cipher, settingsSvc)

	if err := service.EnsureBootstrap(ctx, pool, settingsSvc, keySvc, adminSvc, service.BootstrapOptions{
		ManagementAPIIndicator: "https://passport.test/api",
		InitAdminUsername:      "admin",
		InitAdminPassword:      "SecurePass!9274",
	}); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	adminSession, stopAdmin := auth.NewAdminSessionManager(pool, false)
	defer stopAdmin()

	r := chi.NewRouter()
	r.Use(adminSession.LoadAndSave)
	admin.NewHandler(adminSvc, adminSession, "", false).WithAudit(auditSvc).RegisterRoutes(r)
	management.NewServer(management.Config{
		Issuer:        "https://passport.test/oidc",
		Endpoint:      "https://passport.test",
		MgmtIndicator: "https://passport.test/api",
		AdminSession:  adminSession,
		Admins:        adminSvc,
		Apps:          appSvc,
		Users:         userSvc,
		Sessions:      sessionSvc,
		Audit:         auditSvc,
		Dashboard:     dashboardSvc,
		RBAC:          rbacSvc,
		Connectors:    connectorSvc,
		Settings:      settingsSvc,
		Keys:          keySvc,
	}).RegisterRoutes(r)

	srv := httptest.NewServer(r)
	defer srv.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	// Sign in as admin to establish cookie session and generate an Admin.SignIn audit event.
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "SecurePass!9274"})
	resp, err := client.Post(srv.URL+"/api/admin/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("admin login: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on admin login, got %d", resp.StatusCode)
	}

	// 1. Verify GET /api/v1/meta
	resp, err = client.Get(srv.URL + "/api/v1/meta")
	if err != nil {
		t.Fatalf("get meta: %v", err)
	}
	var meta map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&meta)
	_ = resp.Body.Close()
	if meta["issuer"] != "https://passport.test/oidc" || meta["managementApiIndicator"] != "https://passport.test/api" {
		t.Fatalf("unexpected meta: %#v", meta)
	}

	// 2. Create a user and two active sessions.
	createUserBody, _ := json.Marshal(map[string]any{
		"username":      "alice",
		"email":         "alice@example.com",
		"emailVerified": true,
		"name":          "Alice",
		"password":      "CipherPass!8361",
	})
	resp, err = client.Post(srv.URL+"/api/v1/users", "application/json", bytes.NewReader(createUserBody))
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	var userResp struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&userResp)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || userResp.ID == "" {
		t.Fatalf("expected 201 create user, got %d", resp.StatusCode)
	}

	s1, err := sessionSvc.Create(ctx, userResp.ID, time.Now().UTC(), []string{"pwd"}, "Mozilla/5.0 Chrome/131", "127.0.0.1", 24*time.Hour)
	if err != nil {
		t.Fatalf("create session 1: %v", err)
	}
	s2, err := sessionSvc.Create(ctx, userResp.ID, time.Now().UTC(), []string{"social:google"}, "Mozilla/5.0 Safari/18", "127.0.0.2", 24*time.Hour)
	if err != nil {
		t.Fatalf("create session 2: %v", err)
	}

	// 3. List active sessions
	resp, err = client.Get(srv.URL + "/api/v1/users/" + userResp.ID + "/sessions")
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	var sessList struct {
		Items []service.UserSessionView `json:"items"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&sessList)
	_ = resp.Body.Close()
	if len(sessList.Items) != 2 {
		t.Fatalf("expected 2 active sessions, got %d", len(sessList.Items))
	}

	// 4. Revoke single session
	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/users/"+userResp.ID+"/sessions/"+s1.ID, nil)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("revoke single session: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on single revoke, got %d", resp.StatusCode)
	}
	if _, err := sessionSvc.GetActive(ctx, s1.ID); err == nil {
		t.Fatalf("expected session 1 to be revoked")
	}
	if _, err := sessionSvc.GetActive(ctx, s2.ID); err != nil {
		t.Fatalf("expected session 2 to remain active: %v", err)
	}

	// 5. Revoke all remaining sessions
	req, _ = http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/users/"+userResp.ID+"/sessions", nil)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("revoke all sessions: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on revoke all, got %d", resp.StatusCode)
	}
	if _, err := sessionSvc.GetActive(ctx, s2.ID); err == nil {
		t.Fatalf("expected session 2 to be revoked")
	}

	// 6. Verify audit logs filtering
	resp, err = client.Get(srv.URL + "/api/v1/audit-logs?eventKey=Management.User.RevokeSession&userId=" + userResp.ID)
	if err != nil {
		t.Fatalf("list audit logs: %v", err)
	}
	var logList struct {
		Items []service.AuditLogView `json:"items"`
		Total int64                  `json:"total"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&logList)
	_ = resp.Body.Close()
	if logList.Total != 2 || len(logList.Items) != 2 {
		t.Fatalf("expected 2 revoke audit logs, got total=%d len=%d", logList.Total, len(logList.Items))
	}

	// 7. Verify dashboard overview
	resp, err = client.Get(srv.URL + "/api/v1/dashboard")
	if err != nil {
		t.Fatalf("get dashboard: %v", err)
	}
	var overview service.DashboardOverview
	_ = json.NewDecoder(resp.Body).Decode(&overview)
	_ = resp.Body.Close()
	if overview.TotalUsers != 1 || overview.NewUsersToday != 1 || overview.DAU < 1 || len(overview.DAUSeries) != 30 {
		t.Fatalf("unexpected dashboard overview: total=%d newToday=%d dau=%d seriesLen=%d", overview.TotalUsers, overview.NewUsersToday, overview.DAU, len(overview.DAUSeries))
	}
}
