-- name: CreateVerificationCode :one
INSERT INTO verification_codes (
    id, identifier, purpose, code_hash, attempts, max_attempts, expires_at, created_at
) VALUES (
    $1, $2, $3, $4, 0, $5, $6, now()
)
RETURNING *;

-- name: GetLatestActiveVerificationCode :one
SELECT * FROM verification_codes
WHERE lower(identifier) = lower($1) AND purpose = $2
  AND consumed_at IS NULL AND expires_at > now()
ORDER BY created_at DESC
LIMIT 1;

-- name: CountRecentVerificationCodes :one
SELECT count(*) FROM verification_codes
WHERE lower(identifier) = lower($1) AND purpose = $2 AND created_at >= $3;

-- name: IncrementVerificationCodeAttempts :one
UPDATE verification_codes
SET attempts = attempts + 1
WHERE id = $1
RETURNING *;

-- name: ConsumeVerificationCode :execrows
UPDATE verification_codes
SET consumed_at = now()
WHERE id = $1 AND consumed_at IS NULL AND expires_at > now() AND attempts < max_attempts;

-- name: InvalidateVerificationCodesForTarget :exec
UPDATE verification_codes
SET consumed_at = now()
WHERE lower(identifier) = lower($1) AND purpose = $2 AND consumed_at IS NULL;

-- name: DeleteExpiredVerificationCodes :execrows
DELETE FROM verification_codes
WHERE expires_at < now() OR (consumed_at IS NOT NULL AND consumed_at < $1);
