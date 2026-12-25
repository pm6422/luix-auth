-- Authorization requests
-- name: CreateOIDCAuthRequest :one
INSERT INTO oidc_auth_requests (
    id, application_id, redirect_uri, state, nonce, scopes,
    response_type, code_challenge, code_challenge_method, response_mode,
    prompt, max_age, login_hint, ui_locales, resources,
    browser_binding_hash, expires_at, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10,
    $11, $12, $13, $14, $15,
    $16, $17, now()
)
RETURNING *;

-- name: GetOIDCAuthRequestByID :one
SELECT * FROM oidc_auth_requests WHERE id = $1;

-- name: CompleteOIDCAuthRequest :one
UPDATE oidc_auth_requests
SET session_id = $2,
    user_id = $3,
    auth_time = $4,
    amr = $5,
    done_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteOIDCAuthRequest :exec
DELETE FROM oidc_auth_requests WHERE id = $1;

-- name: DeleteExpiredOIDCAuthRequests :execrows
DELETE FROM oidc_auth_requests WHERE expires_at < now();

-- Authorization codes (atomic consumption + replay detection)
-- name: CreateOIDCAuthCode :one
INSERT INTO oidc_auth_codes (code_hash, auth_request_id, token_family_id, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetOIDCAuthCode :one
SELECT * FROM oidc_auth_codes WHERE code_hash = $1;

-- name: ConsumeOIDCAuthCode :one
-- Single UPDATE atomically sets consumed_at to prevent concurrent code-exchange replay attacks
UPDATE oidc_auth_codes
SET consumed_at = now()
WHERE code_hash = $1
  AND consumed_at IS NULL
  AND expires_at > now()
RETURNING *;

-- name: DeleteExpiredOIDCAuthCodes :execrows
DELETE FROM oidc_auth_codes WHERE expires_at < now();

-- Tokens (Access / Refresh)
-- name: CreateOIDCToken :one
INSERT INTO oidc_tokens (
    id, token_hash, token_type, token_family_id, session_id,
    application_id, user_id, scopes, resources,
    auth_time, amr, expires_at, created_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9,
    $10, $11, $12, now()
)
RETURNING *;

-- name: GetOIDCTokenByID :one
SELECT * FROM oidc_tokens WHERE id = $1;

-- name: GetOIDCTokenByHash :one
SELECT * FROM oidc_tokens WHERE token_hash = $1;

-- name: MarkRefreshTokenRotated :exec
UPDATE oidc_tokens
SET rotated_at = now()
WHERE id = $1 AND rotated_at IS NULL;

-- name: RevokeOIDCTokenByID :exec
UPDATE oidc_tokens
SET revoked_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeOIDCTokenFamily :execrows
UPDATE oidc_tokens
SET revoked_at = now()
WHERE token_family_id = $1 AND revoked_at IS NULL;

-- name: RevokeOIDCTokensBySessionID :execrows
UPDATE oidc_tokens
SET revoked_at = now()
WHERE session_id = $1 AND revoked_at IS NULL;

-- name: RevokeOIDCTokensByUserID :execrows
UPDATE oidc_tokens
SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredOIDCTokens :execrows
DELETE FROM oidc_tokens WHERE expires_at < now();
