// Package auth provides end-user SSO sessions, admin console sessions, interaction browser-binding cookies, and client IP extraction.
package auth

import (
	"net/http"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// SSOCookieName is the end-user SSO session cookie name on the public :3011 server.
	SSOCookieName = "luix_passport_sso"
	// AdminCookieName is the admin session cookie name on the :3012 console (isolated from the SSO cookie).
	AdminCookieName = "luix_passport_admin"

	// SessionKeyUserSessionID is the business session ID stored in scs sso_sessions (references user_sessions.id).
	SessionKeyUserSessionID = "user_session_id"
	// SessionKeyAdminUserID is the administrator ID stored in scs admin_sessions (references admin_users.id).
	SessionKeyAdminUserID = "admin_user_id"
)

// NewSSOSessionManager initializes the end-user SSO session manager backed by sso_sessions.
// Security: HashTokenInStore is enabled so a database leak cannot be used to forge session cookies.
func NewSSOSessionManager(pool *pgxpool.Pool, secureCookies bool, ttlDays int) (*scs.SessionManager, func()) {
	if ttlDays < 1 {
		ttlDays = 14
	}
	store := pgxstore.NewWithConfig(pool, pgxstore.Config{
		TableName:       "sso_sessions",
		CleanUpInterval: 10 * time.Minute,
	})
	sm := scs.New()
	sm.Store = store
	sm.Lifetime = time.Duration(ttlDays) * 24 * time.Hour
	sm.HashTokenInStore = true
	sm.Cookie.Name = SSOCookieName
	sm.Cookie.Path = "/"
	sm.Cookie.HttpOnly = true
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Secure = secureCookies
	return sm, store.StopCleanup
}

// NewAdminSessionManager initializes the admin console session manager backed by admin_sessions.
func NewAdminSessionManager(pool *pgxpool.Pool, secureCookies bool) (*scs.SessionManager, func()) {
	store := pgxstore.NewWithConfig(pool, pgxstore.Config{
		TableName:       "admin_sessions",
		CleanUpInterval: 10 * time.Minute,
	})
	sm := scs.New()
	sm.Store = store
	sm.Lifetime = 24 * time.Hour
	sm.IdleTimeout = 4 * time.Hour
	sm.HashTokenInStore = true
	sm.Cookie.Name = AdminCookieName
	sm.Cookie.Path = "/"
	sm.Cookie.HttpOnly = true
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Secure = secureCookies
	return sm, store.StopCleanup
}
