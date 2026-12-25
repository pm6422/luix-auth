-- +goose Up
CREATE TABLE audit_logs (
    id             TEXT PRIMARY KEY,
    event_key      TEXT NOT NULL,
    result         TEXT NOT NULL CHECK (result IN ('success', 'failed')),
    actor_type     TEXT NOT NULL DEFAULT 'user' CHECK (actor_type IN ('user', 'admin', 'system', 'm2m')),
    actor_id       TEXT NOT NULL DEFAULT '',
    user_id        TEXT REFERENCES users(id) ON DELETE SET NULL,
    application_id TEXT REFERENCES applications(id) ON DELETE SET NULL,
    ip_address     TEXT NOT NULL DEFAULT '',
    user_agent     TEXT NOT NULL DEFAULT '',
    payload        JSONB NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_audit_logs_created_at ON audit_logs (created_at DESC);
CREATE INDEX idx_audit_logs_user_created ON audit_logs (user_id, created_at DESC) WHERE user_id IS NOT NULL;
CREATE INDEX idx_audit_logs_app_created ON audit_logs (application_id, created_at DESC) WHERE application_id IS NOT NULL;
CREATE INDEX idx_audit_logs_event_created ON audit_logs (event_key, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS audit_logs;
