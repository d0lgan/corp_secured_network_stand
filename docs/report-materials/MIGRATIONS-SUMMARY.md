# Сводка по миграциям

Инструмент: **pressly/goose v3.22.1**. Миграции встраиваются в бинарь
через `//go:embed` (`migrations/embed.go`) и накатываются на старте
бэкенда. Всего файлов: **5**, общий объём — **117 строк SQL**.

| Файл                          | Назначение (в 1 фразе)                                                                                       | Создаёт объекты                                                                                                 | Включает индексы / триггеры                                                              |
|-------------------------------|---------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------|
| `001_init.sql`                | Базовые расширения и общие сервисные объекты схемы                                                            | `EXTENSION pgcrypto`, `FUNCTION update_updated_at_column()`, `SEQUENCE audit_seq`                              | — (триггер навешивается во 2-й миграции)                                                  |
| `002_users_roles.sql`         | Схема пользователей, ролей и политик доступа                                                                  | таблицы `roles`, `policies`, `users`; CHECK на `users.status`                                                  | `TRIGGER trg_users_updated_at` на `users` (BEFORE UPDATE)                                 |
| `003_access_requests.sql`     | Жизненный цикл заявок на доступ                                                                               | таблица `access_requests` (FK → users); CHECK на `status`                                                       | `idx_access_requests_status_created (status, created_at DESC)`                            |
| `004_xray_clients.sql`        | Выпущенные VLESS-клиенты, привязка к пользователю                                                             | таблица `xray_clients` (UNIQUE `client_uuid`, UNIQUE `subscription_token`); CHECK на `status`                  | `idx_xray_clients_user_id (user_id)`                                                      |
| `005_audit_log.sql`           | Иммутабельный журнал событий                                                                                  | таблица `audit_log` (PK TEXT `event_id`, JSONB `details`); CHECK на `result`                                    | `idx_audit_event_time (event_time DESC)`, `idx_audit_event_type`, `idx_audit_target_user` |

## Особенности

- `audit_seq` создаётся в первой миграции — нужна для генерации
  `event_id` формата `evt-YYYY-NNNNNN`
  (`internal/services/audit.go:42`, `internal/repository/queries/audit.sql:29`).
- `update_updated_at_column()` — generic-функция, повторно применяется
  только к `users` (других таблиц с `updated_at` в стенде нет).
- Все `_id` пользователей — `UUID` с `DEFAULT gen_random_uuid()`
  (`pgcrypto`); численные суррогатные ключи остались только для
  справочников `roles` и `policies`.
- В каждой миграции прописан `-- +goose Down` — миграции обратимые,
  стенд можно «откатить» через `make migrate-down`.
- Reverse-порядок DROP'ов в `Down` соблюдён (сначала индексы, потом
  таблицы) — `goose` это не делает автоматически, написано вручную.
