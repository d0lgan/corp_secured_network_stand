-- +goose Up
CREATE TABLE audit_log (
    event_id       TEXT PRIMARY KEY,
    event_time     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actor          TEXT,
    target_user_id UUID REFERENCES users(id),
    event_type     TEXT NOT NULL,
    result         TEXT NOT NULL
                   CHECK (result IN ('success', 'denied', 'error')),
    details        JSONB
);

CREATE INDEX idx_audit_event_time ON audit_log(event_time DESC);
CREATE INDEX idx_audit_event_type ON audit_log(event_type);
CREATE INDEX idx_audit_target_user ON audit_log(target_user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_audit_target_user;
DROP INDEX IF EXISTS idx_audit_event_type;
DROP INDEX IF EXISTS idx_audit_event_time;
DROP TABLE IF EXISTS audit_log;
