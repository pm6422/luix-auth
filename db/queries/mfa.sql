-- name: CreateUserMFAFactor :one
INSERT INTO user_mfa_factors (
    id, user_id, factor_type, name, secret_enc,
    credential_id, public_key, sign_count, transports, verified, created_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10, now()
)
RETURNING *;

-- name: ListUserMFAFactors :many
SELECT * FROM user_mfa_factors
WHERE user_id = $1 AND verified = true
ORDER BY created_at ASC;

-- name: GetUserMFAFactorByID :one
SELECT * FROM user_mfa_factors WHERE id = $1;

-- name: UpdateUserMFAFactorUsage :exec
UPDATE user_mfa_factors
SET last_used_at = now(), sign_count = $2
WHERE id = $1;

-- name: DeleteUserMFAFactor :execrows
DELETE FROM user_mfa_factors
WHERE id = $1 AND user_id = $2;

-- name: DeleteAllUserMFAFactors :exec
DELETE FROM user_mfa_factors
WHERE user_id = $1;

-- name: CreateUserBackupCode :one
INSERT INTO user_backup_codes (id, user_id, code_hash, created_at)
VALUES ($1, $2, $3, now())
RETURNING *;

-- name: ListUnusedUserBackupCodes :many
SELECT * FROM user_backup_codes
WHERE user_id = $1 AND used_at IS NULL
ORDER BY created_at ASC;

-- name: CountUnusedUserBackupCodes :one
SELECT count(*) FROM user_backup_codes
WHERE user_id = $1 AND used_at IS NULL;

-- name: ConsumeUserBackupCode :execrows
UPDATE user_backup_codes
SET used_at = now()
WHERE id = $1 AND user_id = $2 AND used_at IS NULL;

-- name: DeleteUserBackupCodes :exec
DELETE FROM user_backup_codes
WHERE user_id = $1;

-- name: CreateTrustedDevice :one
INSERT INTO trusted_devices (
    id, user_id, token_hash, device_name, user_agent, ip_address,
    last_used_at, expires_at, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    now(), $7, now()
)
RETURNING *;

-- name: GetTrustedDeviceByTokenHash :one
SELECT * FROM trusted_devices
WHERE token_hash = $1 AND expires_at > now();

-- name: ListTrustedDevicesByUserID :many
SELECT * FROM trusted_devices
WHERE user_id = $1 AND expires_at > now()
ORDER BY last_used_at DESC;

-- name: TouchTrustedDevice :exec
UPDATE trusted_devices
SET last_used_at = now(), ip_address = $2
WHERE id = $1;

-- name: DeleteTrustedDevice :execrows
DELETE FROM trusted_devices
WHERE id = $1 AND user_id = $2;

-- name: DeleteAllTrustedDevicesForUser :exec
DELETE FROM trusted_devices
WHERE user_id = $1;

-- name: DeleteExpiredTrustedDevices :execrows
DELETE FROM trusted_devices
WHERE expires_at < now();
