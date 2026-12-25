-- name: CreateConnector :one
INSERT INTO connectors (
    id, slug, connector_key, category, name, config_enc,
    enabled, sort_order, metadata, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, now(), now()
)
RETURNING *;

-- name: GetConnectorByID :one
SELECT * FROM connectors WHERE id = $1;

-- name: GetConnectorBySlug :one
SELECT * FROM connectors WHERE slug = $1;

-- name: ListConnectors :many
SELECT * FROM connectors
WHERE ($1::text = '' OR category = $1)
ORDER BY sort_order ASC, created_at ASC;

-- name: ListEnabledSocialConnectors :many
SELECT * FROM connectors
WHERE category = 'social' AND enabled = true
ORDER BY sort_order ASC, created_at ASC;

-- name: UpdateConnector :one
UPDATE connectors
SET name = $2,
    config_enc = $3,
    enabled = $4,
    sort_order = $5,
    metadata = $6,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteConnector :execrows
DELETE FROM connectors WHERE id = $1;
