-- System settings
-- name: GetSetting :one
SELECT key, value, updated_at
FROM system_settings
WHERE key = $1;

-- name: UpsertSetting :one
INSERT INTO system_settings (key, value, updated_at)
VALUES ($1, $2, now())
ON CONFLICT (key) DO UPDATE
    SET value = EXCLUDED.value,
        updated_at = now()
RETURNING key, value, updated_at;

-- OIDC signing keys
-- name: GetActiveSigningKeyByAlg :one
SELECT id, alg, private_key_enc, public_jwk, status, created_at, rotated_at
FROM signing_keys
WHERE alg = $1 AND status = 'active'
LIMIT 1;

-- name: ListPublicSigningKeys :many
SELECT id, alg, public_jwk, status, created_at, rotated_at
FROM signing_keys
WHERE status IN ('active', 'previous')
ORDER BY CASE WHEN status = 'active' THEN 0 ELSE 1 END, created_at DESC;

-- name: InsertSigningKey :one
INSERT INTO signing_keys (id, alg, private_key_enc, public_jwk, status, created_at, rotated_at)
VALUES ($1, $2, $3, $4, $5, now(), $6)
RETURNING id, alg, private_key_enc, public_jwk, status, created_at, rotated_at;

-- name: DemoteActiveSigningKey :exec
UPDATE signing_keys
SET status = 'previous',
    rotated_at = now()
WHERE alg = $1 AND status = 'active';

-- name: RevokeExpiredPreviousSigningKeys :execrows
UPDATE signing_keys
SET status = 'revoked'
WHERE status = 'previous'
  AND rotated_at IS NOT NULL
  AND rotated_at < $1;

-- Cookie signing keys
-- name: GetActiveCookieKey :one
SELECT id, key_enc, status, created_at
FROM cookie_keys
WHERE status = 'active'
ORDER BY created_at DESC
LIMIT 1;

-- name: ListUsableCookieKeys :many
SELECT id, key_enc, status, created_at
FROM cookie_keys
WHERE status IN ('active', 'previous')
ORDER BY CASE WHEN status = 'active' THEN 0 ELSE 1 END, created_at DESC;

-- name: InsertCookieKey :one
INSERT INTO cookie_keys (id, key_enc, status, created_at)
VALUES ($1, $2, $3, now())
RETURNING id, key_enc, status, created_at;

-- name: DemoteActiveCookieKeys :exec
UPDATE cookie_keys
SET status = 'previous'
WHERE status = 'active';

-- Console administrators
-- name: CountAdminUsers :one
SELECT count(*) FROM admin_users;

-- name: GetAdminUserByID :one
SELECT id, username, email, password_hash, role, enabled, last_login_at, created_at, updated_at
FROM admin_users
WHERE id = $1;

-- name: GetAdminUserByUsername :one
SELECT id, username, email, password_hash, role, enabled, last_login_at, created_at, updated_at
FROM admin_users
WHERE lower(username) = lower($1);

-- name: ListAdminUsers :many
SELECT id, username, email, role, enabled, last_login_at, created_at, updated_at
FROM admin_users
ORDER BY created_at ASC;

-- name: CreateAdminUser :one
INSERT INTO admin_users (id, username, email, password_hash, role, enabled, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, now(), now())
RETURNING id, username, email, role, enabled, last_login_at, created_at, updated_at;

-- name: UpdateAdminLastLogin :exec
UPDATE admin_users
SET last_login_at = now(),
    updated_at = now()
WHERE id = $1;

-- name: UpdateAdminPassword :exec
UPDATE admin_users
SET password_hash = $2,
    updated_at = now()
WHERE id = $1;

-- name: UpdateAdminEnabled :exec
UPDATE admin_users
SET enabled = $2,
    updated_at = now()
WHERE id = $1;

-- Brute-force login lockouts
-- name: GetLoginLockout :one
SELECT identifier, failed_attempts, locked_until, updated_at
FROM login_lockouts
WHERE identifier = $1;

-- name: UpsertLoginLockout :one
INSERT INTO login_lockouts (identifier, failed_attempts, locked_until, updated_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (identifier) DO UPDATE
    SET failed_attempts = EXCLUDED.failed_attempts,
        locked_until = EXCLUDED.locked_until,
        updated_at = now()
RETURNING identifier, failed_attempts, locked_until, updated_at;

-- name: DeleteLoginLockout :exec
DELETE FROM login_lockouts WHERE identifier = $1;

-- name: DeleteExpiredLoginLockouts :execrows
DELETE FROM login_lockouts
WHERE locked_until IS NOT NULL AND locked_until < now()
   OR updated_at < $1;
