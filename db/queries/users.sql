-- name: CreateUser :one
INSERT INTO users (
    id, username, email, email_verified, phone, phone_verified,
    name, avatar_url, password_hash, suspended, mfa_required,
    profile, custom_data, registered_app_id, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11,
    $12, $13, $14, now(), now()
)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email IS NOT NULL AND email <> '' AND lower(email) = lower($1);

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username IS NOT NULL AND username <> '' AND lower(username) = lower($1);

-- name: ListUsers :many
SELECT * FROM users
WHERE (
    $1::text = ''
    OR name ILIKE '%' || $1 || '%'
    OR coalesce(email, '') ILIKE '%' || $1 || '%'
    OR coalesce(username, '') ILIKE '%' || $1 || '%'
    OR coalesce(phone, '') ILIKE '%' || $1 || '%'
    OR id = $1
)
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountUsers :one
SELECT count(*) FROM users
WHERE (
    $1::text = ''
    OR name ILIKE '%' || $1 || '%'
    OR coalesce(email, '') ILIKE '%' || $1 || '%'
    OR coalesce(username, '') ILIKE '%' || $1 || '%'
    OR coalesce(phone, '') ILIKE '%' || $1 || '%'
    OR id = $1
);

-- name: UpdateUser :one
UPDATE users
SET username = $2,
    email = $3,
    email_verified = $4,
    phone = $5,
    phone_verified = $6,
    name = $7,
    avatar_url = $8,
    mfa_required = $9,
    profile = $10,
    custom_data = $11,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2,
    updated_at = now()
WHERE id = $1;

-- name: UpdateUserSuspended :exec
UPDATE users
SET suspended = $2,
    updated_at = now()
WHERE id = $1;

-- name: UpdateUserLastSignIn :exec
UPDATE users
SET last_sign_in_at = now(),
    updated_at = now()
WHERE id = $1;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = $1;

-- Social identity bindings
-- name: CreateUserIdentity :one
INSERT INTO user_identities (id, user_id, connector_id, provider_user_id, details, created_at)
VALUES ($1, $2, $3, $4, $5, now())
RETURNING *;

-- name: GetUserIdentityByProvider :one
SELECT * FROM user_identities
WHERE connector_id = $1 AND provider_user_id = $2;

-- name: ListUserIdentitiesByUserID :many
SELECT * FROM user_identities
WHERE user_id = $1
ORDER BY created_at ASC;

-- name: DeleteUserIdentity :execrows
DELETE FROM user_identities
WHERE id = $1 AND user_id = $2;

-- End-user business sessions (SSO)
-- name: CreateUserSession :one
INSERT INTO user_sessions (
    id, user_id, auth_time, amr, user_agent, ip_address,
    created_at, last_active_at, expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    now(), now(), $7
)
RETURNING *;

-- name: GetUserSessionByID :one
SELECT * FROM user_sessions WHERE id = $1;

-- name: ListActiveUserSessionsByUserID :many
SELECT * FROM user_sessions
WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()
ORDER BY last_active_at DESC;

-- name: TouchUserSession :exec
UPDATE user_sessions
SET last_active_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeUserSession :exec
UPDATE user_sessions
SET revoked_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeUserSessionForUser :execrows
UPDATE user_sessions
SET revoked_at = now()
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: RevokeAllUserSessions :exec
UPDATE user_sessions
SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredUserSessions :execrows
DELETE FROM user_sessions
WHERE expires_at < now() OR (revoked_at IS NOT NULL AND revoked_at < $1);
