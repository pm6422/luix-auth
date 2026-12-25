package config

import (
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"
)

func mapLookup(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestLoadDefaultsAndHelpers(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"DB_URL":         "postgres://u:p@localhost:5432/luix_passport",
		"APP_SECRET_KEY": key,
		"ENDPOINT":       "https://passport.luixtech.com/",
		"ADMIN_ENDPOINT": "https://passport-admin.luixtech.com/",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 3011 || cfg.AdminPort != 3012 {
		t.Fatalf("expected default ports 3011/3012, got %d/%d", cfg.Port, cfg.AdminPort)
	}
	if cfg.TrustProxyHeader {
		t.Fatal("expected TrustProxyHeader default false")
	}
	if !cfg.SecureCookies {
		t.Fatal("expected SecureCookies default true")
	}
	if cfg.AppEnv != "dev" || !cfg.DevViteEnabled || cfg.DevViteDir != "web" {
		t.Fatalf("unexpected dev vite defaults: env=%q enabled=%v dir=%q", cfg.AppEnv, cfg.DevViteEnabled, cfg.DevViteDir)
	}
	if got := cfg.IssuerURI(); got != "https://passport.luixtech.com/oidc" {
		t.Fatalf("unexpected IssuerURI: %s", got)
	}
	if got := cfg.ManagementAPIIndicator(); got != "https://passport.luixtech.com/api" {
		t.Fatalf("unexpected ManagementAPIIndicator: %s", got)
	}
}

func TestLoadHexSecretKey(t *testing.T) {
	key := hex.EncodeToString(make([]byte, 32))
	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"DB_URL":         "postgres://u:p@localhost:5432/luix_passport",
		"APP_SECRET_KEY": key,
		"ENDPOINT":       "http://localhost:3011",
		"ADMIN_ENDPOINT": "http://localhost:3012",
		"SECURE_COOKIES": "false",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.AppSecretKey) != 32 || cfg.SecureCookies {
		t.Fatalf("unexpected config: keyLen=%d secure=%v", len(cfg.AppSecretKey), cfg.SecureCookies)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	_, err := LoadFromLookup(mapLookup(map[string]string{
		"APP_SECRET_KEY": "too-short",
		"ENDPOINT":       "ftp://invalid",
		"ADMIN_ENDPOINT": "http://localhost:3012",
		"PORT":           "3012",
		"ADMIN_PORT":     "3012",
	}))
	if err == nil {
		t.Fatal("expected validation error")
	}
	msg := err.Error()
	for _, want := range []string{"DB_URL", "APP_SECRET_KEY", "ENDPOINT", "must be different"} {
		if !strings.Contains(msg, want) {
			t.Errorf("expected error to mention %q, got: %s", want, msg)
		}
	}
}

func TestLoadDiscretePostgresWithSpecialCharsPassword(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	rawPass := "p@ss:w#rd/?%123"
	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"APP_ENV":           "prod",
		"POSTGRES_HOST":     "postgres",
		"POSTGRES_PORT":     "5432",
		"POSTGRES_DB":       "luix_passport",
		"POSTGRES_USER":     "postgres",
		"POSTGRES_PASSWORD": rawPass,
		"APP_SECRET_KEY":    key,
		"ENDPOINT":          "https://auth.luixtech.com",
		"ADMIN_ENDPOINT":    "https://auth-admin.luixtech.com",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	parsed, err := url.Parse(cfg.DBURL)
	if err != nil {
		t.Fatalf("failed to parse constructed DB_URL: %v", err)
	}
	if parsed.Host != "postgres:5432" {
		t.Fatalf("expected host postgres:5432, got %q", parsed.Host)
	}
	gotPass, ok := parsed.User.Password()
	if !ok || gotPass != rawPass {
		t.Fatalf("expected password %q, got %q (ok=%v)", rawPass, gotPass, ok)
	}
}

func TestLoadAliasesAndDatabaseURLFallback(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"DATABASE_URL":                 "postgres://u:p@localhost:5432/luix_passport?sslmode=disable",
		"PASSPORT_SECRET_KEY":          key,
		"ENDPOINT":                     "https://auth.luixtech.com",
		"PASSPORT_ADMIN_ENDPOINT":      "https://auth-admin.luixtech.com",
		"PASSPORT_INIT_ADMIN_USERNAME": "rootadmin",
		"PASSPORT_INIT_ADMIN_PASSWORD": "StrongPassword!9",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DBURL == "" || cfg.AdminEndpoint != "https://auth-admin.luixtech.com" {
		t.Fatalf("unexpected alias resolution: db=%q admin=%q", cfg.DBURL, cfg.AdminEndpoint)
	}
	if cfg.InitAdminUsername != "rootadmin" || cfg.InitAdminPassword != "StrongPassword!9" {
		t.Fatalf("unexpected init admin alias values: user=%q", cfg.InitAdminUsername)
	}
}

func TestLoadDevPostgresHostResolvesToLocalhostOutsideDocker(t *testing.T) {
	if inDocker() {
		t.Skip("running inside Docker container")
	}
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"APP_ENV":           "dev",
		"POSTGRES_HOST":     "postgres",
		"POSTGRES_PASSWORD": "devpassword",
		"APP_SECRET_KEY":    key,
		"ENDPOINT":          "http://localhost:3011",
		"ADMIN_ENDPOINT":    "http://localhost:3012",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	parsed, err := url.Parse(cfg.DBURL)
	if err != nil {
		t.Fatalf("parse DBURL: %v", err)
	}
	if parsed.Host != "localhost:5432" {
		t.Fatalf("expected localhost:5432 in dev outside Docker, got %q", parsed.Host)
	}
}
