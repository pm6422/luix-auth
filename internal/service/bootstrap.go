package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/db"
)

const (
	// BuiltinManagementAPIName is the name of the built-in Management API resource.
	BuiltinManagementAPIName = "Management API"
	// BuiltinManagementAPIScopeAll is the full-access scope for the built-in Management API.
	BuiltinManagementAPIScopeAll = "all"
	// BuiltinManagementAPIRoleName is the built-in M2M role name for Management API access.
	BuiltinManagementAPIRoleName = "Management API access"
)

// BootstrapOptions defines parameters required for idempotent first-boot initialization.
type BootstrapOptions struct {
	ManagementAPIIndicator string
	InitAdminUsername      string
	InitAdminPassword      string
}

// EnsureBootstrap idempotently initializes default settings, ES384 signing and cookie keys,
// the built-in Management API resource/scope/M2M role, and an optional initial console administrator.
func EnsureBootstrap(
	ctx context.Context,
	pool *pgxpool.Pool,
	settings *SettingsService,
	keys *KeyService,
	admins *AdminService,
	opts BootstrapOptions,
) error {
	q := db.New(pool)

	// 1. Seed default system settings (only when absent; never overwrite existing changes).
	if err := seedDefaultSettings(ctx, q, settings); err != nil {
		return err
	}

	// 2. Ensure active ES384 OIDC signing and cookie keys exist.
	if err := keys.EnsureActiveKeys(ctx); err != nil {
		return err
	}

	// 3. Ensure the built-in Management API resource (${ENDPOINT}/api), 'all' scope, and M2M role exist.
	if err := ensureBuiltinManagementAPI(ctx, q, opts.ManagementAPIIndicator); err != nil {
		return err
	}

	// 4. Create the initial administrator if admin_users is empty and env credentials are configured.
	created, err := admins.EnsureInitialAdmin(ctx, opts.InitAdminUsername, opts.InitAdminPassword)
	if err != nil {
		return err
	}
	if created {
		slog.Info("Initialized default console administrator.", "username", opts.InitAdminUsername)
	}
	return nil
}

func seedDefaultSettings(ctx context.Context, q *db.Queries, settings *SettingsService) error {
	if _, err := q.GetSetting(ctx, SettingKeyOIDCConfig); errors.Is(err, pgx.ErrNoRows) {
		if err := settings.SaveOIDCConfig(ctx, DefaultOIDCConfig()); err != nil {
			return err
		}
	}
	if _, err := q.GetSetting(ctx, SettingKeySignInExperience); errors.Is(err, pgx.ErrNoRows) {
		if err := settings.SaveSignInExperience(ctx, DefaultSignInExperience()); err != nil {
			return err
		}
	}
	if _, err := q.GetSetting(ctx, SettingKeyCustomJWTConfig); errors.Is(err, pgx.ErrNoRows) {
		if err := settings.SaveCustomJWTConfig(ctx, DefaultCustomJWTConfig()); err != nil {
			return err
		}
	}
	if _, err := q.GetSetting(ctx, SettingKeySecurityPolicy); errors.Is(err, pgx.ErrNoRows) {
		if err := settings.SaveSecurityPolicy(ctx, DefaultSecurityPolicy()); err != nil {
			return err
		}
	}
	return nil
}

func ensureBuiltinManagementAPI(ctx context.Context, q *db.Queries, indicator string) error {
	if indicator == "" {
		return fmt.Errorf("%w: management API indicator is required", ErrInvalidInput)
	}

	res, err := q.GetAPIResourceByIndicator(ctx, indicator)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("service: load builtin management API resource: %w", err)
		}
		res, err = q.CreateAPIResource(ctx, db.CreateAPIResourceParams{
			ID:                id.NextIDString(),
			Name:              BuiltinManagementAPIName,
			Indicator:         indicator,
			AccessTokenTtlSec: 3600,
			IsBuiltin:         true,
		})
		if err != nil {
			return fmt.Errorf("service: create builtin management API resource: %w", err)
		}
	}

	scope, err := q.GetAPIScopeByResourceAndName(ctx, db.GetAPIScopeByResourceAndNameParams{
		ResourceID: res.ID,
		Name:       BuiltinManagementAPIScopeAll,
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("service: load builtin management API scope: %w", err)
		}
		scope, err = q.CreateAPIScope(ctx, db.CreateAPIScopeParams{
			ID:          id.NextIDString(),
			ResourceID:  res.ID,
			Name:        BuiltinManagementAPIScopeAll,
			Description: "Full access to Luix Passport Management API.",
		})
		if err != nil {
			return fmt.Errorf("service: create builtin management API scope: %w", err)
		}
	}

	role, err := q.GetRoleByName(ctx, BuiltinManagementAPIRoleName)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("service: load builtin management API role: %w", err)
		}
		role, err = q.CreateRole(ctx, db.CreateRoleParams{
			ID:          id.NextIDString(),
			Name:        BuiltinManagementAPIRoleName,
			Description: "Default M2M role granting full access to the Management API.",
			Type:        "m2m",
		})
		if err != nil {
			return fmt.Errorf("service: create builtin management API role: %w", err)
		}
	}

	if err := q.AddRoleScope(ctx, db.AddRoleScopeParams{
		RoleID:  role.ID,
		ScopeID: scope.ID,
	}); err != nil {
		return fmt.Errorf("service: bind builtin management API scope to role: %w", err)
	}
	return nil
}
