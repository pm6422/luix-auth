-- +goose Up
CREATE TABLE user_mfa_factors (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    factor_type   TEXT NOT NULL CHECK (factor_type IN ('totp', 'webauthn', 'email')),
    name          TEXT NOT NULL DEFAULT '',
    secret_enc    TEXT NOT NULL DEFAULT '',
    credential_id TEXT,
    public_key    BYTEA,
    sign_count    BIGINT NOT NULL DEFAULT 0,
    transports    TEXT[] NOT NULL DEFAULT '{}',
    verified      BOOLEAN NOT NULL DEFAULT true,
    last_used_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_user_mfa_factors_user ON user_mfa_factors (user_id, factor_type);
CREATE UNIQUE INDEX ux_user_mfa_factors_cred_id ON user_mfa_factors (credential_id) WHERE credential_id IS NOT NULL AND credential_id <> '';

CREATE TABLE user_backup_codes (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code_hash  TEXT NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_user_backup_codes_user ON user_backup_codes (user_id);

CREATE TABLE trusted_devices (
    id           TEXT PRIMARY KEY,
    user_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   TEXT NOT NULL UNIQUE,
    device_name  TEXT NOT NULL DEFAULT '',
    user_agent   TEXT NOT NULL DEFAULT '',
    ip_address   TEXT NOT NULL DEFAULT '',
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_trusted_devices_user ON trusted_devices (user_id, expires_at DESC);
CREATE INDEX idx_trusted_devices_expires ON trusted_devices (expires_at);

-- +goose Down
DROP TABLE IF EXISTS trusted_devices;
DROP TABLE IF EXISTS user_backup_codes;
DROP TABLE IF EXISTS user_mfa_factors;
