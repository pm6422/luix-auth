// Command passport is the single-binary entry point for Luix Passport, supporting serve (default), migrate, and init-admin.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/pm6422/luix-go/banner"
	"github.com/pm6422/luix-go/dev"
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
	"github.com/pm6422/luix-passport/internal/webstatic"
)

func main() {
	// Auto-load .env in local development (silently ignored if absent; production uses container env vars directly).
	_ = godotenv.Load()

	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = strings.ToLower(strings.TrimSpace(os.Args[1]))
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, cmd); err != nil {
		slog.Error("Luix Passport exited with error.", "cmd", cmd, "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	banner.InitLogger(cfg.LogLevel)

	maxConns := int32(10)
	if cfg.AppEnv == "prod" {
		maxConns = 5
	}
	pool, err := db.NewPoolWithMaxConns(ctx, cfg.DBURL, maxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool, passport.MigrationsFS); err != nil {
		return err
	}
	slog.Info("Applied database migrations.")

	if cmd == "migrate" {
		return nil
	}

	cipher, err := crypto.NewCipher(cfg.AppSecretKeyRaw)
	if err != nil {
		return err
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
	dashboardSvc := service.NewDashboardService(q)
	connectorSvc := service.NewConnectorService(pool, cipher, settingsSvc)
	verificationSvc := service.NewVerificationService(q, connectorSvc, settingsSvc)
	mfaSvc := service.NewMFAService(q, cipher, settingsSvc, cfg.Endpoint)

	if err := service.EnsureBootstrap(ctx, pool, settingsSvc, keySvc, adminSvc, service.BootstrapOptions{
		ManagementAPIIndicator: cfg.ManagementAPIIndicator(),
		InitAdminUsername:      cfg.InitAdminUsername,
		InitAdminPassword:      cfg.InitAdminPassword,
	}); err != nil {
		return err
	}

	switch cmd {
	case "init-admin":
		if cfg.InitAdminUsername == "" || cfg.InitAdminPassword == "" {
			return errors.New("INIT_ADMIN_USERNAME and INIT_ADMIN_PASSWORD are required for init-admin")
		}
		return nil
	case "serve":
		oidcCfg, err := settingsSvc.GetOIDCConfig(ctx)
		if err != nil {
			return err
		}
		ssoManager, stopSSOCleanup := auth.NewSSOSessionManager(pool, cfg.SecureCookies, oidcCfg.SessionTTLDays)
		defer stopSSOCleanup()

		adminSession, stopAdminCleanup := auth.NewAdminSessionManager(pool, cfg.SecureCookies)
		defer stopAdminCleanup()

		// Start background cleanup every 15 minutes (auth requests, auth codes, tokens, user sessions, lockouts).
		go runBackgroundCleanup(ctx, q, 15*time.Minute)

		oidcStorage := oidcprovider.NewStorage(pool, appSvc, userSvc, rbacSvc, sessionSvc, keySvc, settingsSvc)
		oidcRuntime, err := oidcprovider.NewRuntime(cfg, oidcStorage, appSvc, rbacSvc, keySvc, ssoManager)
		if err != nil {
			return err
		}
		expHandler := experience.NewHandler(q, oidcRuntime, appSvc, userSvc, sessionSvc, settingsSvc, ssoManager, cfg.TrustProxyHeader).
			WithSocial(connectorSvc, cfg.Endpoint).
			WithVerification(verificationSvc).
			WithMFA(mfaSvc, cfg.SecureCookies).
			WithAudit(auditSvc)

		adminHandler := admin.NewHandler(adminSvc, adminSession, cfg.AdminEndpoint, cfg.TrustProxyHeader).
			WithAudit(auditSvc)
		mgmtServer := management.NewServer(management.Config{
			Issuer:        cfg.IssuerURI(),
			Endpoint:      cfg.Endpoint,
			MgmtIndicator: cfg.ManagementAPIIndicator(),
			AdminEndpoint: cfg.AdminEndpoint,
			AdminSession:  adminSession,
			Admins:        adminSvc,
			Apps:          appSvc,
			Users:         userSvc,
			Sessions:      sessionSvc,
			MFA:           mfaSvc,
			Audit:         auditSvc,
			Dashboard:     dashboardSvc,
			RBAC:          rbacSvc,
			Connectors:    connectorSvc,
			Settings:      settingsSvc,
			Keys:          keySvc,
		})

		return serve(ctx, cfg, ssoManager, adminSession, oidcRuntime, expHandler, adminHandler, mgmtServer)
	default:
		return fmt.Errorf("unknown command %q (supported: serve, migrate, init-admin)", cmd)
	}
}

// serve starts both the public (:3011) and admin (:3012) HTTP servers and drains connections gracefully on shutdown signals.
func serve(
	ctx context.Context,
	cfg config.Config,
	ssoManager interface{ LoadAndSave(http.Handler) http.Handler },
	adminSession interface{ LoadAndSave(http.Handler) http.Handler },
	oidcRuntime *oidcprovider.Runtime,
	expHandler *experience.Handler,
	adminHandler *admin.Handler,
	mgmtServer *management.Server,
) error {
	publicMux := chi.NewRouter()
	publicMux.Use(middleware.Recoverer)
	publicMux.Get("/healthz", healthHandler("public"))

	// SSO sessions apply only to the public :3011 entry point, fully isolated from :3012 admin sessions.
	publicMux.Group(func(r chi.Router) {
		r.Use(ssoManager.LoadAndSave)
		r.Mount("/oidc", oidcRuntime.Handler)
		expHandler.RegisterRoutes(r)
	})
	// Mount static assets and SPA routes outside session middleware so asset requests never touch the session table.
	experienceSPA := webstatic.NewSPAHandler(passport.StaticFS, cfg.StaticDir, "experience")
	publicMux.NotFound(experienceSPA.ServeHTTP)

	adminMux := chi.NewRouter()
	adminMux.Use(middleware.Recoverer)
	adminMux.Get("/healthz", healthHandler("admin"))

	// Admin console sessions and the Management API are exposed exclusively on :3012.
	adminMux.Group(func(r chi.Router) {
		r.Use(adminSession.LoadAndSave)
		adminHandler.RegisterRoutes(r)
		mgmtServer.RegisterRoutes(r)
	})
	consoleSPA := webstatic.NewSPAHandler(passport.StaticFS, cfg.StaticDir, "console")
	adminMux.NotFound(consoleSPA.ServeHTTP)

	publicSrv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           publicMux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	adminSrv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.AdminPort),
		Handler:           adminMux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Bind ports synchronously first so the backend is ready before Vite starts and port conflicts fail fast.
	publicLn, err := net.Listen("tcp", publicSrv.Addr)
	if err != nil {
		return fmt.Errorf("bind public server %s: %w", publicSrv.Addr, err)
	}
	adminLn, err := net.Listen("tcp", adminSrv.Addr)
	if err != nil {
		_ = publicLn.Close()
		return fmt.Errorf("bind admin server %s: %w", adminSrv.Addr, err)
	}

	errCh := make(chan error, 2)
	go func() {
		slog.Info("Starting public HTTP server...", "addr", publicSrv.Addr, "issuer", cfg.IssuerURI())
		if err := publicSrv.Serve(publicLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("public server: %w", err)
		}
	}()
	go func() {
		slog.Info("Starting admin HTTP server...", "addr", adminSrv.Addr, "adminEndpoint", cfg.AdminEndpoint)
		if err := adminSrv.Serve(adminLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("admin server: %w", err)
		}
	}()

	banner.LogStartup(banner.StartupInfo{
		AppName:  "luix-passport",
		Port:     cfg.Port,
		Profiles: cfg.AppEnv,
		AuthMode: "oidc-provider",
		LogLevel: cfg.LogLevel,
	})

	// In local dev mode, reuse luix-go/dev.ViteLauncher to start both frontend HMR servers (aligned with luix-scheduler).
	if cfg.AppEnv != "prod" && cfg.DevViteEnabled {
		expVite := dev.NewViteLauncher(dev.ViteConfig{
			Enabled: true,
			Dir:     cfg.DevViteDir,
			Port:    3013,
			Command: []string{"npm", "run", "dev:experience"},
		})
		expVite.Start()
		defer expVite.Stop()

		consoleVite := dev.NewViteLauncher(dev.ViteConfig{
			Enabled: true,
			Dir:     cfg.DevViteDir,
			Port:    3014,
			Command: []string{"npm", "run", "dev:console"},
		})
		consoleVite.Start()
		defer consoleVite.Stop()
	}

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("Shutting down HTTP servers...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			_ = publicSrv.Shutdown(shutdownCtx)
		}()
		go func() {
			defer wg.Done()
			_ = adminSrv.Shutdown(shutdownCtx)
		}()
		wg.Wait()
		slog.Info("Stopped HTTP servers.")
		return nil
	}
}

func runBackgroundCleanup(ctx context.Context, q *db.Queries, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cutoff := time.Now().UTC().Add(-24 * time.Hour)
			if n, err := q.DeleteExpiredOIDCAuthRequests(ctx); err != nil {
				slog.Warn("Failed to clean up expired OIDC auth requests.", "err", err)
			} else if n > 0 {
				slog.Info("Cleaned up expired OIDC auth requests.", "count", n)
			}
			if n, err := q.DeleteExpiredOIDCAuthCodes(ctx); err != nil {
				slog.Warn("Failed to clean up expired OIDC auth codes.", "err", err)
			} else if n > 0 {
				slog.Info("Cleaned up expired OIDC auth codes.", "count", n)
			}
			if n, err := q.DeleteExpiredOIDCTokens(ctx); err != nil {
				slog.Warn("Failed to clean up expired OIDC tokens.", "err", err)
			} else if n > 0 {
				slog.Info("Cleaned up expired OIDC tokens.", "count", n)
			}
			if n, err := q.DeleteExpiredUserSessions(ctx, &cutoff); err != nil {
				slog.Warn("Failed to clean up expired user sessions.", "err", err)
			} else if n > 0 {
				slog.Info("Cleaned up expired user sessions.", "count", n)
			}
			if n, err := q.DeleteExpiredLoginLockouts(ctx, cutoff); err != nil {
				slog.Warn("Failed to clean up expired login lockouts.", "err", err)
			} else if n > 0 {
				slog.Info("Cleaned up expired login lockouts.", "count", n)
			}
			auditCutoff := time.Now().UTC().Add(-90 * 24 * time.Hour)
			if n, err := q.DeleteOldAuditLogs(ctx, auditCutoff); err != nil {
				slog.Warn("Failed to clean up expired audit logs.", "err", err)
			} else if n > 0 {
				slog.Info("Cleaned up expired audit logs.", "count", n)
			}
			if n, err := q.DeleteExpiredVerificationCodes(ctx, &cutoff); err != nil {
				slog.Warn("Failed to clean up expired verification codes.", "err", err)
			} else if n > 0 {
				slog.Info("Cleaned up expired verification codes.", "count", n)
			}
			if n, err := q.DeleteExpiredTrustedDevices(ctx); err != nil {
				slog.Warn("Failed to clean up expired trusted devices.", "err", err)
			} else if n > 0 {
				slog.Info("Cleaned up expired trusted devices.", "count", n)
			}
		}
	}
}

func healthHandler(role string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"status":"ok","service":"luix-passport","role":%q}`, role)
	}
}
