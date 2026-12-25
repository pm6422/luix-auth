-- +goose Up
CREATE TABLE verification_codes (
    id           TEXT PRIMARY KEY,
    identifier   TEXT NOT NULL,
    purpose      TEXT NOT NULL CHECK (purpose IN ('sign_in', 'register', 'forgot_password', 'bind_email', 'mfa')),
    code_hash    TEXT NOT NULL,
    attempts     INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 5,
    expires_at   TIMESTAMPTZ NOT NULL,
    consumed_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_verification_codes_lookup ON verification_codes (lower(identifier), purpose, created_at DESC);
CREATE INDEX idx_verification_codes_expires_at ON verification_codes (expires_at);

-- +goose Down
DROP TABLE IF EXISTS verification_codes;
