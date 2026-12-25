package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/db"
)

// RBACService manages API resources, scopes, user/M2M roles, and their bindings.
type RBACService struct {
	queries *db.Queries
}

// NewRBACService creates a new RBACService.
func NewRBACService(q *db.Queries) *RBACService {
	return &RBACService{queries: q}
}

// CreateResource creates a custom protected API resource.
func (s *RBACService) CreateResource(ctx context.Context, name, indicator string, ttlSec int32) (*db.ApiResource, error) {
	name = strings.TrimSpace(name)
	indicator = strings.TrimSpace(indicator)
	if name == "" || indicator == "" {
		return nil, fmt.Errorf("%w: resource name and indicator are required", ErrInvalidInput)
	}
	if ttlSec <= 0 {
		ttlSec = 3600
	}
	row, err := s.queries.CreateAPIResource(ctx, db.CreateAPIResourceParams{
		ID:                id.NextIDString(),
		Name:              name,
		Indicator:         indicator,
		AccessTokenTtlSec: ttlSec,
		IsBuiltin:         false,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: create API resource: %w", err)
	}
	return &row, nil
}

// GetResourceByIndicator fetches an API resource by RFC 8707 resource indicator.
func (s *RBACService) GetResourceByIndicator(ctx context.Context, indicator string) (*db.ApiResource, error) {
	row, err := s.queries.GetAPIResourceByIndicator(ctx, strings.TrimSpace(indicator))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get API resource by indicator: %w", err)
	}
	return &row, nil
}

// ListResources returns all API resources.
func (s *RBACService) ListResources(ctx context.Context) ([]db.ApiResource, error) {
	return s.queries.ListAPIResources(ctx)
}

// DeleteResource deletes a non-builtin API resource.
func (s *RBACService) DeleteResource(ctx context.Context, resourceID string) error {
	n, err := s.queries.DeleteAPIResource(ctx, resourceID)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateScope creates a permission scope under the specified API resource.
func (s *RBACService) CreateScope(ctx context.Context, resourceID, name, description string) (*db.ApiScope, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: scope name is required", ErrInvalidInput)
	}
	row, err := s.queries.CreateAPIScope(ctx, db.CreateAPIScopeParams{
		ID:          id.NextIDString(),
		ResourceID:  resourceID,
		Name:        name,
		Description: strings.TrimSpace(description),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: create API scope: %w", err)
	}
	return &row, nil
}

// ListScopes returns all scopes belonging to the specified API resource.
func (s *RBACService) ListScopes(ctx context.Context, resourceID string) ([]db.ApiScope, error) {
	return s.queries.ListAPIScopesByResource(ctx, resourceID)
}

// CreateRole creates a user role ("user") or machine-to-machine role ("m2m").
func (s *RBACService) CreateRole(ctx context.Context, name, description, roleType string) (*db.Role, error) {
	name = strings.TrimSpace(name)
	roleType = strings.TrimSpace(roleType)
	if name == "" {
		return nil, fmt.Errorf("%w: role name is required", ErrInvalidInput)
	}
	if roleType != "user" && roleType != "m2m" {
		return nil, fmt.Errorf("%w: invalid role type %q", ErrInvalidInput, roleType)
	}
	row, err := s.queries.CreateRole(ctx, db.CreateRoleParams{
		ID:          id.NextIDString(),
		Name:        name,
		Description: strings.TrimSpace(description),
		Type:        roleType,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: create role: %w", err)
	}
	return &row, nil
}

// ListRoles returns all roles, optionally filtered by role type.
func (s *RBACService) ListRoles(ctx context.Context, roleType string) ([]db.Role, error) {
	return s.queries.ListRoles(ctx, strings.TrimSpace(roleType))
}

// AddRoleScope binds an API scope to a role.
func (s *RBACService) AddRoleScope(ctx context.Context, roleID, scopeID string) error {
	return s.queries.AddRoleScope(ctx, db.AddRoleScopeParams{
		RoleID:  roleID,
		ScopeID: scopeID,
	})
}

// AddApplicationRole binds an M2M role to an M2M application.
func (s *RBACService) AddApplicationRole(ctx context.Context, appID, roleID string) error {
	return s.queries.AddApplicationRole(ctx, db.AddApplicationRoleParams{
		ApplicationID: appID,
		RoleID:        roleID,
	})
}

// GetResourceByID fetches an API resource by ID.
func (s *RBACService) GetResourceByID(ctx context.Context, resourceID string) (*db.ApiResource, error) {
	row, err := s.queries.GetAPIResourceByID(ctx, resourceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get API resource %s: %w", resourceID, err)
	}
	return &row, nil
}

// UpdateResource updates an API resource's name and access token TTL.
func (s *RBACService) UpdateResource(ctx context.Context, resourceID, name string, ttlSec int32) (*db.ApiResource, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: resource name is required", ErrInvalidInput)
	}
	if ttlSec <= 0 {
		ttlSec = 3600
	}
	row, err := s.queries.UpdateAPIResource(ctx, db.UpdateAPIResourceParams{
		ID:                resourceID,
		Name:              name,
		AccessTokenTtlSec: ttlSec,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: update API resource %s: %w", resourceID, err)
	}
	return &row, nil
}

// DeleteScope deletes a scope belonging to the specified API resource.
func (s *RBACService) DeleteScope(ctx context.Context, resourceID, scopeID string) error {
	n, err := s.queries.DeleteAPIScope(ctx, db.DeleteAPIScopeParams{
		ID:         scopeID,
		ResourceID: resourceID,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetRoleByID fetches a role by ID.
func (s *RBACService) GetRoleByID(ctx context.Context, roleID string) (*db.Role, error) {
	row, err := s.queries.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("service: get role %s: %w", roleID, err)
	}
	return &row, nil
}

// UpdateRole updates a role's name and description.
func (s *RBACService) UpdateRole(ctx context.Context, roleID, name, description string) (*db.Role, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: role name is required", ErrInvalidInput)
	}
	row, err := s.queries.UpdateRole(ctx, db.UpdateRoleParams{
		ID:          roleID,
		Name:        name,
		Description: strings.TrimSpace(description),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("service: update role %s: %w", roleID, err)
	}
	return &row, nil
}

// DeleteRole deletes a role.
func (s *RBACService) DeleteRole(ctx context.Context, roleID string) error {
	n, err := s.queries.DeleteRole(ctx, roleID)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// RemoveRoleScope unbinds an API scope from a role.
func (s *RBACService) RemoveRoleScope(ctx context.Context, roleID, scopeID string) error {
	return s.queries.RemoveRoleScope(ctx, db.RemoveRoleScopeParams{
		RoleID:  roleID,
		ScopeID: scopeID,
	})
}

// ListRoleScopes returns all API scopes bound to a role along with their resource metadata.
func (s *RBACService) ListRoleScopes(ctx context.Context, roleID string) ([]db.ListRoleScopesRow, error) {
	return s.queries.ListRoleScopes(ctx, roleID)
}

// RemoveApplicationRole unbinds a role from an M2M application.
func (s *RBACService) RemoveApplicationRole(ctx context.Context, appID, roleID string) error {
	return s.queries.RemoveApplicationRole(ctx, db.RemoveApplicationRoleParams{
		ApplicationID: appID,
		RoleID:        roleID,
	})
}

// ListRolesByApplicationID returns all roles bound to the specified M2M application.
func (s *RBACService) ListRolesByApplicationID(ctx context.Context, appID string) ([]db.Role, error) {
	return s.queries.ListRolesByApplicationID(ctx, appID)
}

// ListAllowedScopesForAppAndResource returns all scopes granted to an M2M application for the target API resource.
func (s *RBACService) ListAllowedScopesForAppAndResource(ctx context.Context, appID, indicator string) ([]string, error) {
	return s.queries.ListAllowedScopesForAppAndResource(ctx, db.ListAllowedScopesForAppAndResourceParams{
		ApplicationID: appID,
		Indicator:     strings.TrimSpace(indicator),
	})
}
