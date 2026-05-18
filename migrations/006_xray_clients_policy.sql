-- +goose Up
-- Добавляем опциональную привязку выпущенного клиента к политике доступа.
-- NULL допустим для существующих записей. ON DELETE RESTRICT: политику,
-- к которой привязан хотя бы один клиент, нельзя удалить случайно.
ALTER TABLE xray_clients
    ADD COLUMN policy_id INTEGER REFERENCES policies(id) ON DELETE RESTRICT NULL;

CREATE INDEX idx_xray_clients_policy_id ON xray_clients(policy_id);

-- +goose Down
DROP INDEX IF EXISTS idx_xray_clients_policy_id;
ALTER TABLE xray_clients DROP COLUMN IF EXISTS policy_id;
