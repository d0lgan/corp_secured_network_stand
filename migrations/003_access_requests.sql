-- +goose Up
CREATE TABLE access_requests (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID REFERENCES users(id),
    requested_by        UUID REFERENCES users(id),
    approved_by         UUID REFERENCES users(id),
    purpose             TEXT,
    requested_resources JSONB,
    valid_from          TIMESTAMPTZ,
    valid_until         TIMESTAMPTZ,
    status              TEXT NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'approved', 'rejected', 'expired')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_access_requests_status_created
    ON access_requests(status, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_access_requests_status_created;
DROP TABLE IF EXISTS access_requests;
