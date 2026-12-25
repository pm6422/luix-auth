package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	passport "github.com/pm6422/luix-passport"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/service"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func setupTestDB(t *testing.T) (context.Context, *db.Queries, *service.SettingsService, *service.KeyService, *service.AdminService) {
	t.Helper()
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("luix_passport_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres:18-alpine container: %v", err)
	}
	t.Cleanup(func() {
		_ = pgContainer.Terminate(context.Background())
	})

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	pool, err := db.NewPool(ctx, connStr)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := db.Migrate(ctx, pool, passport.MigrationsFS); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	cipher, err := crypto.NewCipher("integration-test-master-secret-32b")
	if err != nil {
		t.Fatalf("NewCipher: %v", err)
	}
	q := db.New(pool)
	settings := service.NewSettingsService(q)
	keys := service.NewKeyService(pool, cipher)
	admins := service.NewAdminService(q, crypto.NewPasswordHasher(), settings)

	opts := service.BootstrapOptions{
		ManagementAPIIndicator: "https://passport.luixtech.com/api",
		InitAdminUsername:      "admin",
		InitAdminPassword:      "Str0ngVault!2026",
	}
	if err := service.EnsureBootstrap(ctx, pool, settings, keys, admins, opts); err != nil {
		t.Fatalf("EnsureBootstrap first run: %v", err)
	}
	// The second run must be idempotent with no duplicate key errors.
	if err := service.EnsureBootstrap(ctx, pool, settings, keys, admins, opts); err != nil {
		t.Fatalf("EnsureBootstrap second run: %v", err)
	}
	return ctx, q, settings, keys, admins
}

func TestSliceAIntegrationBootstrapKeysAdminAndAuthCodes(t *testing.T) {
	ctx, q, settings, keys, admins := setupTestDB(t)

	// 1. Verify default settings and built-in Management API resource/scope/role.
	oidcCfg, err := settings.GetOIDCConfig(ctx)
	if err != nil || oidcCfg.SessionTTLDays != 14 {
		t.Fatalf("expected default SessionTTLDays=14, got %+v err=%v", oidcCfg, err)
	}
	res, err := q.GetAPIResourceByIndicator(ctx, "https://passport.luixtech.com/api")
	if err != nil || !res.IsBuiltin {
		t.Fatalf("expected builtin Management API resource, got %+v err=%v", res, err)
	}
	role, err := q.GetRoleByName(ctx, service.BuiltinManagementAPIRoleName)
	if err != nil || role.Type != "m2m" {
		t.Fatalf("expected builtin m2m role, got %+v err=%v", role, err)
	}
	scopes, err := q.ListRoleScopes(ctx, role.ID)
	if err != nil || len(scopes) != 1 || scopes[0].Name != "all" {
		t.Fatalf("expected builtin role scope 'all', got %+v err=%v", scopes, err)
	}

	// 2. Verify ES384 signing key rotation (coexisting public keys and expiry guard).
	firstKey, err := keys.GetActiveSigningKey(ctx)
	if err != nil || firstKey.Alg != "ES384" {
		t.Fatalf("GetActiveSigningKey: %+v err=%v", firstKey, err)
	}
	meta2, err := keys.RotateSigningKey(ctx)
	if err != nil {
		t.Fatalf("RotateSigningKey: %v", err)
	}
	if meta2.ID == firstKey.KID {
		t.Fatal("rotated key must have a new KID")
	}
	jwks, err := keys.ListPublicJWKs(ctx)
	if err != nil || len(jwks) != 2 {
		t.Fatalf("expected 2 public JWKs after rotation (active + previous), got %d err=%v", len(jwks), err)
	}
	// A long TTL must not revoke the newly rotated previous key early.
	if revoked, err := keys.RevokeExpiredPreviousKeys(ctx, time.Hour); err != nil || revoked != 0 {
		t.Fatalf("expected 0 keys revoked within TTL, got %d err=%v", revoked, err)
	}
	// A negative TTL simulates rotation past max token lifetime and should revoke the previous key.
	if revoked, err := keys.RevokeExpiredPreviousKeys(ctx, -time.Second); err != nil || revoked != 1 {
		t.Fatalf("expected 1 previous key revoked, got %d err=%v", revoked, err)
	}
	jwksAfter, err := keys.ListPublicJWKs(ctx)
	if err != nil || len(jwksAfter) != 1 || jwksAfter[0].KeyID != meta2.ID {
		t.Fatalf("expected only new active JWK remaining, got %+v err=%v", jwksAfter, err)
	}

	// 3. Verify console admin authentication, disablement, and brute-force lockout.
	adm, err := admins.Authenticate(ctx, "admin", "Str0ngVault!2026", "127.0.0.1")
	if err != nil || adm.Username != "admin" {
		t.Fatalf("Authenticate success expected, got %+v err=%v", adm, err)
	}
	if _, err := admins.Authenticate(ctx, "nonexistent", "Str0ngVault!2026", "127.0.0.1"); !errors.Is(err, service.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for unknown admin, got %v", err)
	}
	// 5 consecutive wrong passwords should trigger lockout.
	for i := 0; i < 5; i++ {
		if _, err := admins.Authenticate(ctx, "admin", "WrongPass!2026", "10.0.0.9"); !errors.Is(err, service.ErrInvalidCredentials) {
			t.Fatalf("attempt %d: expected ErrInvalidCredentials, got %v", i+1, err)
		}
	}
	if _, err := admins.Authenticate(ctx, "admin", "Str0ngVault!2026", "10.0.0.9"); !errors.Is(err, service.ErrAccountLocked) {
		t.Fatalf("expected ErrAccountLocked from locked IP, got %v", err)
	}
	// A disabled admin must be rejected even from an unlocked IP.
	if err := admins.SetEnabled(ctx, adm.ID, false); err != nil {
		t.Fatalf("SetEnabled(false): %v", err)
	}
	if _, err := admins.Authenticate(ctx, "admin", "Str0ngVault!2026", "10.0.0.10"); !errors.Is(err, service.ErrAccountDisabled) {
		t.Fatalf("expected ErrAccountDisabled, got %v", err)
	}

	// 4. Verify atomic auth code consumption and retention after deleting oidc_auth_requests for replay detection.
	app, err := q.CreateApplication(ctx, db.CreateApplicationParams{
		ID:                     "app-test-1",
		Name:                   "Test App",
		Type:                   "traditional_web",
		RedirectUris:           []string{"https://app.example.com/callback"},
		PostLogoutRedirectUris: []string{},
		CorsAllowedOrigins:     []string{},
		CustomData:             "{}",
		IDTokenTtlSec:          3600,
		RefreshTokenTtlSec:     1209600,
		BrandingConfig:         "{}",
	})
	if err != nil {
		t.Fatalf("CreateApplication: %v", err)
	}
	req, err := q.CreateOIDCAuthRequest(ctx, db.CreateOIDCAuthRequestParams{
		ID:                 "ar-1",
		ApplicationID:      app.ID,
		RedirectUri:        "https://app.example.com/callback",
		Scopes:             []string{"openid"},
		ResponseType:       "code",
		Prompt:             []string{},
		UiLocales:          []string{},
		Resources:          []string{},
		BrowserBindingHash: crypto.SHA256Hex("browser-cookie-1"),
		ExpiresAt:          time.Now().UTC().Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("CreateOIDCAuthRequest: %v", err)
	}
	codeHash := crypto.SHA256Hex("raw-auth-code-xyz")
	if _, err := q.CreateOIDCAuthCode(ctx, db.CreateOIDCAuthCodeParams{
		CodeHash:      codeHash,
		AuthRequestID: req.ID,
		TokenFamilyID: "fam-1",
		ExpiresAt:     time.Now().UTC().Add(time.Minute),
	}); err != nil {
		t.Fatalf("CreateOIDCAuthCode: %v", err)
	}
	if _, err := q.ConsumeOIDCAuthCode(ctx, codeHash); err != nil {
		t.Fatalf("first ConsumeOIDCAuthCode failed: %v", err)
	}
	// Second consumption must fail (replay protection).
	if _, err := q.ConsumeOIDCAuthCode(ctx, codeHash); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected ErrNoRows on replayed auth code, got %v", err)
	}
	// Consumed auth code record must survive auth request deletion (no cascading FK).
	if err := q.DeleteOIDCAuthRequest(ctx, req.ID); err != nil {
		t.Fatalf("DeleteOIDCAuthRequest: %v", err)
	}
	savedCode, err := q.GetOIDCAuthCode(ctx, codeHash)
	if err != nil || savedCode.ConsumedAt == nil || savedCode.TokenFamilyID != "fam-1" {
		t.Fatalf("expected consumed auth code to survive auth request deletion, got %+v err=%v", savedCode, err)
	}
}
