package management

import (
	"strings"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/pm6422/luix-passport/internal/service"
)

// Server holds all dependencies for the :3012 Management API (/api/v1/*).
type Server struct {
	issuer        string
	endpoint      string
	mgmtIndicator string
	adminEndpoint string
	adminSession  *scs.SessionManager
	admins        *service.AdminService
	apps          *service.ApplicationService
	users         *service.UserService
	sessions      *service.SessionService
	mfa           *service.MFAService
	audit         *service.AuditService
	dashboard     *service.DashboardService
	rbac          *service.RBACService
	connectors    *service.ConnectorService
	settings      *service.SettingsService
	keys          *service.KeyService
}

// Config defines the dependencies required to initialize a Management API Server.
type Config struct {
	Issuer        string
	Endpoint      string
	MgmtIndicator string
	AdminEndpoint string
	AdminSession  *scs.SessionManager
	Admins        *service.AdminService
	Apps          *service.ApplicationService
	Users         *service.UserService
	Sessions      *service.SessionService
	MFA           *service.MFAService
	Audit         *service.AuditService
	Dashboard     *service.DashboardService
	RBAC          *service.RBACService
	Connectors    *service.ConnectorService
	Settings      *service.SettingsService
	Keys          *service.KeyService
}

// NewServer creates a Management API Server instance.
func NewServer(cfg Config) *Server {
	return &Server{
		issuer:        strings.TrimRight(strings.TrimSpace(cfg.Issuer), "/"),
		endpoint:      strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/"),
		mgmtIndicator: strings.TrimRight(strings.TrimSpace(cfg.MgmtIndicator), "/"),
		adminEndpoint: strings.TrimRight(strings.TrimSpace(cfg.AdminEndpoint), "/"),
		adminSession:  cfg.AdminSession,
		admins:        cfg.Admins,
		apps:          cfg.Apps,
		users:         cfg.Users,
		sessions:      cfg.Sessions,
		mfa:           cfg.MFA,
		audit:         cfg.Audit,
		dashboard:     cfg.Dashboard,
		rbac:          cfg.RBAC,
		connectors:    cfg.Connectors,
		settings:      cfg.Settings,
		keys:          cfg.Keys,
	}
}

// RegisterRoutes mounts all /api/v1/* management routes with the dual-auth middleware.
func (s *Server) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(s.AuthMiddleware)

		// Overview, metadata, and audit logs
		r.Get("/meta", s.getSystemMeta)
		r.Get("/dashboard", s.getDashboardOverview)
		r.Get("/audit-logs", s.listAuditLogs)
		r.Get("/audit-logs/{id}", s.getAuditLog)

		// Applications
		r.Get("/applications", s.listApplications)
		r.Post("/applications", s.createApplication)
		r.Get("/applications/{id}", s.getApplication)
		r.Put("/applications/{id}", s.updateApplication)
		r.Delete("/applications/{id}", s.deleteApplication)
		r.Get("/applications/{id}/secrets", s.listAppSecrets)
		r.Post("/applications/{id}/secrets", s.createAppSecret)
		r.Delete("/applications/{id}/secrets/{secretId}", s.deleteAppSecret)
		r.Get("/applications/{id}/access-rules", s.listAppAccessRules)
		r.Post("/applications/{id}/access-rules", s.addAppAccessRule)
		r.Delete("/applications/{id}/access-rules/{ruleId}", s.deleteAppAccessRule)
		r.Get("/applications/{id}/roles", s.listAppRoles)
		r.Post("/applications/{id}/roles", s.addAppRole)
		r.Delete("/applications/{id}/roles/{roleId}", s.removeAppRole)

		// Users
		r.Get("/users", s.listUsers)
		r.Post("/users", s.createUser)
		r.Get("/users/{id}", s.getUser)
		r.Put("/users/{id}", s.updateUser)
		r.Delete("/users/{id}", s.deleteUser)
		r.Put("/users/{id}/password", s.updateUserPassword)
		r.Put("/users/{id}/suspended", s.setUserSuspended)
		r.Get("/users/{id}/roles", s.listUserRoles)
		r.Post("/users/{id}/roles", s.assignUserRole)
		r.Delete("/users/{id}/roles/{roleId}", s.removeUserRole)
		r.Get("/users/{id}/identities", s.listUserIdentities)
		r.Delete("/users/{id}/identities/{identityId}", s.deleteUserIdentity)
		r.Get("/users/{id}/sessions", s.listUserSessions)
		r.Delete("/users/{id}/sessions/{sessionId}", s.revokeUserSession)
		r.Delete("/users/{id}/sessions", s.revokeAllUserSessions)
		r.Get("/users/{id}/mfa-factors", s.listUserMFAFactors)
		r.Delete("/users/{id}/mfa-factors/{factorId}", s.deleteUserMFAFactor)
		r.Delete("/users/{id}/mfa-factors", s.resetUserMFA)
		r.Get("/users/{id}/trusted-devices", s.listUserTrustedDevices)
		r.Delete("/users/{id}/trusted-devices/{deviceId}", s.revokeUserTrustedDevice)
		r.Delete("/users/{id}/trusted-devices", s.revokeAllUserTrustedDevices)

		// API resources, scopes, and roles
		r.Get("/resources", s.listResources)
		r.Post("/resources", s.createResource)
		r.Get("/resources/{id}", s.getResource)
		r.Put("/resources/{id}", s.updateResource)
		r.Delete("/resources/{id}", s.deleteResource)
		r.Get("/resources/{id}/scopes", s.listScopes)
		r.Post("/resources/{id}/scopes", s.createScope)
		r.Delete("/resources/{id}/scopes/{scopeId}", s.deleteScope)

		r.Get("/roles", s.listRoles)
		r.Post("/roles", s.createRole)
		r.Get("/roles/{id}", s.getRole)
		r.Put("/roles/{id}", s.updateRole)
		r.Delete("/roles/{id}", s.deleteRole)
		r.Get("/roles/{id}/scopes", s.listRoleScopes)
		r.Post("/roles/{id}/scopes", s.addRoleScope)
		r.Delete("/roles/{id}/scopes/{scopeId}", s.removeRoleScope)

		// Connectors (social / SMTP email)
		r.Get("/connectors", s.listConnectors)
		r.Post("/connectors", s.createConnector)
		r.Get("/connectors/{id}", s.getConnector)
		r.Put("/connectors/{id}", s.updateConnector)
		r.Delete("/connectors/{id}", s.deleteConnector)
		r.Post("/connectors/{id}/email/test", s.sendTestEmail)

		// System settings, key governance, and console administrators
		r.Get("/settings/oidc", s.getOIDCSettings)
		r.Put("/settings/oidc", s.saveOIDCSettings)
		r.Get("/settings/sign-in-experience", s.getSignInExperience)
		r.Put("/settings/sign-in-experience", s.saveSignInExperience)
		r.Get("/settings/custom-jwt", s.getCustomJWTConfig)
		r.Put("/settings/custom-jwt", s.saveCustomJWTConfig)
		r.Get("/settings/security", s.getSecurityPolicy)
		r.Put("/settings/security", s.saveSecurityPolicy)
		r.Get("/settings/mfa", s.getMFAPolicy)
		r.Put("/settings/mfa", s.saveMFAPolicy)

		r.Get("/signing-keys", s.listSigningKeys)
		r.Post("/signing-keys/rotate", s.rotateSigningKey)
		r.Post("/cookie-keys/rotate", s.rotateCookieKey)

		r.Get("/admins", s.listAdmins)
		r.Post("/admins", s.createAdmin)
		r.Put("/admins/{id}/password", s.changeAdminPassword)
		r.Put("/admins/{id}/enabled", s.setAdminEnabled)
	})
}
