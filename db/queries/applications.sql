-- name: CreateApplication :one
INSERT INTO applications (
    id, name, description, type,
    redirect_uris, post_logout_redirect_uris, cors_allowed_origins,
    custom_data, id_token_ttl_sec, refresh_token_ttl_sec,
    rotate_refresh_token, always_issue_refresh_token,
    backchannel_logout_uri, backchannel_logout_session_required,
    branding_enabled, branding_config, access_control_enabled,
    created_at, updated_at
) VALUES (
    $1, $2, $3, $4,
    $5, $6, $7,
    $8, $9, $10,
    $11, $12,
    $13, $14,
    $15, $16, $17,
    now(), now()
)
RETURNING *;

-- name: GetApplicationByID :one
SELECT * FROM applications WHERE id = $1;

-- name: ListApplications :many
SELECT * FROM applications ORDER BY created_at DESC;

-- name: ListAllCORSAllowedOrigins :many
SELECT DISTINCT unnest(cors_allowed_origins)::text AS origin
FROM applications
WHERE array_length(cors_allowed_origins, 1) > 0;

-- name: UpdateApplication :one
UPDATE applications
SET name = $2,
    description = $3,
    redirect_uris = $4,
    post_logout_redirect_uris = $5,
    cors_allowed_origins = $6,
    custom_data = $7,
    id_token_ttl_sec = $8,
    refresh_token_ttl_sec = $9,
    rotate_refresh_token = $10,
    always_issue_refresh_token = $11,
    backchannel_logout_uri = $12,
    backchannel_logout_session_required = $13,
    branding_enabled = $14,
    branding_config = $15,
    access_control_enabled = $16,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteApplication :execrows
DELETE FROM applications WHERE id = $1;

-- Application secrets
-- name: CreateApplicationSecret :one
INSERT INTO application_secrets (id, application_id, name, secret_enc, secret_hash, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, now())
RETURNING *;

-- name: ListApplicationSecrets :many
SELECT * FROM application_secrets
WHERE application_id = $1
ORDER BY created_at DESC;

-- name: DeleteApplicationSecret :execrows
DELETE FROM application_secrets WHERE id = $1 AND application_id = $2;

-- Application-level access control rules
-- name: AddApplicationAccessRule :one
INSERT INTO application_access_rules (id, application_id, rule_type, target_id, organization_id, created_at)
VALUES ($1, $2, $3, $4, $5, now())
ON CONFLICT (application_id, rule_type, target_id, organization_id) DO UPDATE
    SET target_id = EXCLUDED.target_id
RETURNING *;

-- name: ListApplicationAccessRules :many
SELECT * FROM application_access_rules
WHERE application_id = $1
ORDER BY created_at ASC;

-- name: DeleteApplicationAccessRule :execrows
DELETE FROM application_access_rules WHERE id = $1 AND application_id = $2;

-- name: ReplaceApplicationAccessRulesByType :exec
DELETE FROM application_access_rules
WHERE application_id = $1 AND rule_type = $2;
