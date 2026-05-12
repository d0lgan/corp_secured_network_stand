-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_updated_at_column() RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE SEQUENCE IF NOT EXISTS audit_seq START 1 INCREMENT 1;

-- +goose Down
DROP SEQUENCE IF EXISTS audit_seq;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP EXTENSION IF EXISTS pgcrypto;
