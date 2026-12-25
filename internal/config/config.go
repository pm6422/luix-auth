// Package config parses and validates Luix Passport runtime configuration from environment variables.
package config

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const (
	// DefaultPort is the default listening port for the public server (avoids Logto default 3001 for parallel verification).
	DefaultPort = 3011
	// DefaultAdminPort is the default listening port for the admin console and Management API (avoids Logto default 3002).
	DefaultAdminPort = 3012
	// MinSecretKeyBytes is the minimum byte length for the master encryption key (AES-256 requires at least 32 bytes).
	MinSecretKeyBytes = 32
)

// Config holds all configuration options required to start Luix Passport.
type Config struct {
	// DBURL is the PostgreSQL 18 connection string.
	DBURL string
	// AppSecretKey holds the decoded raw master encryption key bytes (>= 32 bytes).
	AppSecretKey []byte
	// AppSecretKeyRaw holds the original master encryption key string (passed to luix-go/crypto).
	AppSecretKeyRaw string
	// Endpoint is the public service base URL without a trailing slash; OIDC Issuer is Endpoint + "/oidc".
	Endpoint string
	// AdminEndpoint is the external URL for the admin console without a trailing slash.
	AdminEndpoint string
	// Port is the listening port for the public server (/oidc/*, sign-in experience, social callbacks).
	Port int
	// AdminPort is the listening port for the admin console and Management API.
	AdminPort int
	// TrustProxyHeader controls whether real IP and protocol headers from reverse proxies or Cloudflare are trusted.
	// Security note: these headers can be spoofed; enable only when the port is not directly reachable from the public internet.
	TrustProxyHeader bool
	// SecureCookies enforces the Secure attribute on cookies (true for production HTTPS, false for local HTTP).
	SecureCookies bool
	// InitAdminUsername is the initial console administrator username created on first boot (optional).
	InitAdminUsername string
	// InitAdminPassword is the initial console administrator password created on first boot (optional).
	InitAdminPassword string
	// LogLevel sets the logging verbosity (debug / info / warn / error).
	LogLevel string
	// StaticDir optionally overrides the frontend static assets directory (uses embedded assets when empty).
	StaticDir string
	// AppEnv specifies the runtime environment (dev / prod); non-prod starts Vite dev servers automatically by default.
	AppEnv string
	// DevViteEnabled controls whether the backend starts the Experience and Console Vite dev servers in local dev.
	DevViteEnabled bool
	// DevViteDir is the frontend project directory relative to the repo root (defaults to web).
	DevViteDir string
}

// IssuerURI returns the Logto-compatible OIDC Issuer URL (${ENDPOINT}/oidc).
func (c Config) IssuerURI() string {
	return c.Endpoint + "/oidc"
}

// ManagementAPIIndicator returns the Resource Indicator for the built-in Management API (${ENDPOINT}/api).
func (c Config) ManagementAPIIndicator() string {
	return c.Endpoint + "/api"
}

// Load reads and validates configuration from environment variables, aggregating all issues into a single error.
func Load() (Config, error) {
	return LoadFromLookup(os.LookupEnv)
}

// LoadFromLookup loads configuration via a custom lookup function for isolated unit testing.
func LoadFromLookup(lookup func(string) (string, bool)) (Config, error) {
	get := func(key, fallback string) string {
		if v, ok := lookup(key); ok {
			trimmed := strings.TrimSpace(v)
			if trimmed != "" {
				return trimmed
			}
		}
		return fallback
	}

	var problems []string

	appEnv := strings.ToLower(get("APP_ENV", "dev"))
	defaultVite := "false"
	if appEnv != "prod" {
		defaultVite = "true"
	}
	devViteEnabled, err := parseBool(get("DEV_VITE_ENABLED", defaultVite), "DEV_VITE_ENABLED")
	if err != nil {
		problems = append(problems, err.Error())
	}

	dbURL := get("DB_URL", get("DATABASE_URL", ""))
	if dbURL == "" {
		pgHost := get("POSTGRES_HOST", "")
		pgPass := get("POSTGRES_PASSWORD", "")
		if pgPass != "" || pgHost != "" {
			if pgHost == "" {
				pgHost = "postgres"
			}
			// Match luix-scheduler: resolve Compose hostname "postgres" to localhost outside Docker in local dev.
			if appEnv != "prod" && pgHost == "postgres" && !inDocker() {
				pgHost = "localhost"
			}
			pgPort := get("POSTGRES_PORT", "5432")
			pgDB := get("POSTGRES_DB", "luix_passport")
			pgUser := get("POSTGRES_USER", "postgres")
			pgSSLMode := get("POSTGRES_SSLMODE", "disable")
			u := &url.URL{
				Scheme:   "postgres",
				User:     url.UserPassword(pgUser, pgPass),
				Host:     net.JoinHostPort(pgHost, pgPort),
				Path:     "/" + pgDB,
				RawQuery: url.Values{"sslmode": {pgSSLMode}}.Encode(),
			}
			dbURL = u.String()
		} else {
			problems = append(problems, "DB_URL is required")
		}
	}

	secretRaw := get("APP_SECRET_KEY", get("PASSPORT_SECRET_KEY", ""))
	var secretBytes []byte
	if secretRaw == "" {
		problems = append(problems, "APP_SECRET_KEY is required")
	} else {
		decoded, err := decodeSecretKey(secretRaw)
		if err != nil {
			problems = append(problems, fmt.Sprintf("APP_SECRET_KEY invalid: %v", err))
		} else {
			secretBytes = decoded
		}
	}

	endpoint := strings.TrimRight(get("ENDPOINT", ""), "/")
	if err := validateHTTPURL("ENDPOINT", endpoint); err != nil {
		problems = append(problems, err.Error())
	}

	adminEndpoint := strings.TrimRight(get("ADMIN_ENDPOINT", get("PASSPORT_ADMIN_ENDPOINT", "")), "/")
	if err := validateHTTPURL("ADMIN_ENDPOINT", adminEndpoint); err != nil {
		problems = append(problems, err.Error())
	}

	port, err := parsePort(get("PORT", strconv.Itoa(DefaultPort)), "PORT")
	if err != nil {
		problems = append(problems, err.Error())
	}
	adminPort, err := parsePort(get("ADMIN_PORT", strconv.Itoa(DefaultAdminPort)), "ADMIN_PORT")
	if err != nil {
		problems = append(problems, err.Error())
	}
	if port == adminPort && port > 0 {
		problems = append(problems, "PORT and ADMIN_PORT must be different")
	}

	trustProxy, err := parseBool(get("TRUST_PROXY_HEADER", "false"), "TRUST_PROXY_HEADER")
	if err != nil {
		problems = append(problems, err.Error())
	}
	secureCookies, err := parseBool(get("SECURE_COOKIES", "true"), "SECURE_COOKIES")
	if err != nil {
		problems = append(problems, err.Error())
	}

	if len(problems) > 0 {
		return Config{}, fmt.Errorf("config: invalid configuration: %s", strings.Join(problems, "; "))
	}

	return Config{
		DBURL:             dbURL,
		AppSecretKey:      secretBytes,
		AppSecretKeyRaw:   secretRaw,
		Endpoint:          endpoint,
		AdminEndpoint:     adminEndpoint,
		Port:              port,
		AdminPort:         adminPort,
		TrustProxyHeader:  trustProxy,
		SecureCookies:     secureCookies,
		InitAdminUsername: get("INIT_ADMIN_USERNAME", get("PASSPORT_INIT_ADMIN_USERNAME", "")),
		InitAdminPassword: get("INIT_ADMIN_PASSWORD", get("PASSPORT_INIT_ADMIN_PASSWORD", "")),
		LogLevel:          strings.ToLower(get("LOG_LEVEL", "info")),
		StaticDir:         get("STATIC_DIR", ""),
		AppEnv:            appEnv,
		DevViteEnabled:    devViteEnabled,
		DevViteDir:        get("DEV_VITE_DIR", "web"),
	}, nil
}

// decodeSecretKey accepts hex (checked first so a 64-char hex key is not misread as 48-byte Base64), standard Base64, or RawURL Base64.
func decodeSecretKey(raw string) ([]byte, error) {
	if b, err := hex.DecodeString(raw); err == nil && len(b) >= MinSecretKeyBytes {
		return b, nil
	}
	if b, err := base64.StdEncoding.DecodeString(raw); err == nil && len(b) >= MinSecretKeyBytes {
		return b, nil
	}
	if b, err := base64.RawURLEncoding.DecodeString(raw); err == nil && len(b) >= MinSecretKeyBytes {
		return b, nil
	}
	return nil, errors.New("must be base64 or hex encoding of at least 32 bytes")
}

func validateHTTPURL(name, raw string) error {
	if raw == "" {
		return fmt.Errorf("%s is required", name)
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%s must be a valid http:// or https:// URL", name)
	}
	return nil
}

func parsePort(raw, name string) (int, error) {
	p, err := strconv.Atoi(raw)
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("%s must be a port number between 1 and 65535", name)
	}
	return p, nil
}

func parseBool(raw, name string) (bool, error) {
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", name)
	}
	return b, nil
}

func inDocker() bool {
	_, err := os.Stat("/.dockerenv")
	return err == nil
}
