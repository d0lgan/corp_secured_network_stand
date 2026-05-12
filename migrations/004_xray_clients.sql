-- +goose Up
CREATE TABLE xray_clients (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID REFERENCES users(id),
    client_uuid         UUID NOT NULL UNIQUE,
    flow                TEXT NOT NULL DEFAULT 'xtls-rprx-vision',
    email               TEXT,
    short_id            TEXT,
    subscription_token  TEXT UNIQUE,
    status              TEXT NOT NULL DEFAULT 'active'
                        CHECK (status IN ('active', 'revoked')),
    issued_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at          TIMESTAMPTZ
);

CREATE INDEX idx_xray_clients_user_id ON xray_clients(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_xray_clients_user_id;
DROP TABLE IF EXISTS xray_clients;
