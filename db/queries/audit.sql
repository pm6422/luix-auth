-- name: CreateAuditLog :one
INSERT INTO audit_logs (
    id, event_key, result, actor_type, actor_id,
    user_id, application_id, ip_address, user_agent, payload, created_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10, now()
)
RETURNING *;

-- name: GetAuditLogByID :one
SELECT * FROM audit_logs WHERE id = $1;

-- name: ListAuditLogs :many
SELECT * FROM audit_logs
WHERE ($1::text = '' OR event_key = $1)
  AND ($2::text = '' OR result = $2)
  AND ($3::text = '' OR user_id = $3)
  AND ($4::text = '' OR application_id = $4)
  AND (NOT $5::boolean OR created_at >= $6::timestamptz)
  AND (NOT $7::boolean OR created_at <= $8::timestamptz)
ORDER BY created_at DESC
LIMIT $9 OFFSET $10;

-- name: CountAuditLogs :one
SELECT count(*) FROM audit_logs
WHERE ($1::text = '' OR event_key = $1)
  AND ($2::text = '' OR result = $2)
  AND ($3::text = '' OR user_id = $3)
  AND ($4::text = '' OR application_id = $4)
  AND (NOT $5::boolean OR created_at >= $6::timestamptz)
  AND (NOT $7::boolean OR created_at <= $8::timestamptz);

-- name: DeleteOldAuditLogs :execrows
DELETE FROM audit_logs WHERE created_at < $1;

-- Dashboard aggregate queries
-- name: CountTotalUsers :one
SELECT count(*) FROM users;

-- name: CountUsersCreatedBetween :one
SELECT count(*) FROM users
WHERE created_at >= $1 AND created_at < $2;

-- name: CountActiveUsersBetween :one
SELECT count(DISTINCT uid)::bigint FROM (
    SELECT user_id AS uid FROM user_sessions
    WHERE last_active_at >= $1 AND last_active_at < $2
    UNION
    SELECT user_id AS uid FROM audit_logs
    WHERE user_id IS NOT NULL AND result = 'success'
      AND created_at >= $1 AND created_at < $2
    UNION
    SELECT id AS uid FROM users
    WHERE last_sign_in_at IS NOT NULL
      AND last_sign_in_at >= $1 AND last_sign_in_at < $2
) active_users;

-- name: ListDailyActiveUsers :many
SELECT
    to_char(date_trunc('day', d AT TIME ZONE 'UTC'), 'YYYY-MM-DD')::text AS day,
    count(DISTINCT uid)::bigint AS active_count
FROM generate_series($1::timestamptz, $2::timestamptz, interval '1 day') AS d
LEFT JOIN (
    SELECT user_id AS uid, date_trunc('day', last_active_at AT TIME ZONE 'UTC') AS active_day
    FROM user_sessions
    WHERE last_active_at >= $1 AND last_active_at < ($2::timestamptz + interval '1 day')
    UNION
    SELECT user_id AS uid, date_trunc('day', created_at AT TIME ZONE 'UTC') AS active_day
    FROM audit_logs
    WHERE user_id IS NOT NULL AND result = 'success'
      AND created_at >= $1 AND created_at < ($2::timestamptz + interval '1 day')
    UNION
    SELECT id AS uid, date_trunc('day', last_sign_in_at AT TIME ZONE 'UTC') AS active_day
    FROM users
    WHERE last_sign_in_at IS NOT NULL
      AND last_sign_in_at >= $1 AND last_sign_in_at < ($2::timestamptz + interval '1 day')
) ev ON ev.active_day = date_trunc('day', d AT TIME ZONE 'UTC')
GROUP BY day
ORDER BY day ASC;
