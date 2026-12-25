-- API resources
-- name: CreateAPIResource :one
INSERT INTO api_resources (id, name, indicator, access_token_ttl_sec, is_builtin, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, now(), now())
RETURNING *;

-- name: GetAPIResourceByID :one
SELECT * FROM api_resources WHERE id = $1;

-- name: GetAPIResourceByIndicator :one
SELECT * FROM api_resources WHERE indicator = $1;

-- name: ListAPIResources :many
SELECT * FROM api_resources ORDER BY is_builtin DESC, created_at ASC;

-- name: UpdateAPIResource :one
UPDATE api_resources
SET name = $2,
    access_token_ttl_sec = $3,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteAPIResource :execrows
DELETE FROM api_resources WHERE id = $1 AND is_builtin = false;

-- API permission scopes
-- name: CreateAPIScope :one
INSERT INTO api_scopes (id, resource_id, name, description, created_at)
VALUES ($1, $2, $3, $4, now())
RETURNING *;

-- name: GetAPIScopeByResourceAndName :one
SELECT * FROM api_scopes WHERE resource_id = $1 AND name = $2;

-- name: ListAPIScopesByResource :many
SELECT * FROM api_scopes WHERE resource_id = $1 ORDER BY name ASC;

-- name: DeleteAPIScope :execrows
DELETE FROM api_scopes WHERE id = $1 AND resource_id = $2;

-- Roles
-- name: CreateRole :one
INSERT INTO roles (id, name, description, type, created_at, updated_at)
VALUES ($1, $2, $3, $4, now(), now())
RETURNING *;

-- name: GetRoleByID :one
SELECT * FROM roles WHERE id = $1;

-- name: GetRoleByName :one
SELECT * FROM roles WHERE name = $1;

-- name: ListRoles :many
SELECT * FROM roles
WHERE ($1::text = '' OR type = $1)
ORDER BY created_at ASC;

-- name: UpdateRole :one
UPDATE roles
SET name = $2,
    description = $3,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteRole :execrows
DELETE FROM roles WHERE id = $1;

-- Role mappings with scopes, users, and M2M applications
-- name: AddRoleScope :exec
INSERT INTO role_scopes (role_id, scope_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveRoleScope :exec
DELETE FROM role_scopes WHERE role_id = $1 AND scope_id = $2;

-- name: ListRoleScopes :many
SELECT s.*, r.name AS resource_name, r.indicator AS resource_indicator
FROM role_scopes rs
JOIN api_scopes s ON s.id = rs.scope_id
JOIN api_resources r ON r.id = s.resource_id
WHERE rs.role_id = $1
ORDER BY r.name ASC, s.name ASC;

-- name: AddUserRole :exec
INSERT INTO user_roles (user_id, role_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveUserRole :exec
DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2;

-- name: ListRoleNamesByUserID :many
SELECT r.name
FROM user_roles ur
JOIN roles r ON r.id = ur.role_id
WHERE ur.user_id = $1 AND r.type = 'user'
ORDER BY r.name ASC;

-- name: ListRolesByUserID :many
SELECT r.*
FROM user_roles ur
JOIN roles r ON r.id = ur.role_id
WHERE ur.user_id = $1
ORDER BY r.name ASC;

-- name: ListRoleIDsByUserID :many
SELECT role_id FROM user_roles WHERE user_id = $1;

-- name: AddApplicationRole :exec
INSERT INTO application_roles (application_id, role_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveApplicationRole :exec
DELETE FROM application_roles WHERE application_id = $1 AND role_id = $2;

-- name: ListRolesByApplicationID :many
SELECT r.*
FROM application_roles ar
JOIN roles r ON r.id = ar.role_id
WHERE ar.application_id = $1
ORDER BY r.name ASC;

-- name: ListAllowedScopesForAppAndResource :many
SELECT DISTINCT s.name
FROM application_roles ar
JOIN roles r ON r.id = ar.role_id AND r.type = 'm2m'
JOIN role_scopes rs ON rs.role_id = r.id
JOIN api_scopes s ON s.id = rs.scope_id
JOIN api_resources res ON res.id = s.resource_id
WHERE ar.application_id = $1
  AND res.indicator = $2
ORDER BY s.name ASC;
