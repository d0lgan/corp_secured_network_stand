# Модель данных

## ER-диаграмма

```mermaid
erDiagram
    roles ||--o{ users : has
    users ||--o{ access_requests : "requested_by"
    users ||--o{ xray_clients : owns
    users ||--o{ audit_log : "target_user"

    roles {
        int id PK
        text name UK
        text description
    }
    users {
        uuid id PK
        text username UK
        text email
        text password_hash
        int role_id FK
        text department
        text status
        timestamptz created_at
        timestamptz updated_at
    }
    policies {
        int id PK
        text name
        jsonb allowed_networks
        text description
    }
    access_requests {
        uuid id PK
        uuid user_id FK
        uuid requested_by FK
        uuid approved_by FK
        text purpose
        jsonb requested_resources
        timestamptz valid_from
        timestamptz valid_until
        text status
        timestamptz created_at
    }
    xray_clients {
        uuid id PK
        uuid user_id FK
        uuid client_uuid UK
        text flow
        text email
        text short_id
        text subscription_token UK
        text status
        timestamptz issued_at
        timestamptz revoked_at
    }
    audit_log {
        text event_id PK
        timestamptz event_time
        text actor
        uuid target_user_id FK
        text event_type
        text result
        jsonb details
    }
```

## Описание сущностей

### `roles`
Справочник ролей: `admin`, `manager`, `auditor`, `user`. Создаётся сидером.

### `users`
Учётные записи. `status ∈ { active, suspended, revoked }` (CHECK). Пароль —
Argon2id PHC: `$argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>`. Триггер
`trg_users_updated_at` ставит `updated_at = NOW()` при UPDATE.

### `policies`
Преднастроенные политики разрешённых сетей (`allowed_networks` — массив
строк-CIDR в JSONB). Используется для подсказок и валидации заявок;
проброс в XRay-routing — направление развития.

### `access_requests`
Заявки на доступ. `status ∈ { pending, approved, rejected, expired }`
(CHECK). При CREATE автоматически проставляется `status='pending'`
(`COALESCE(sqlc.narg('status'), 'pending')`).

### `xray_clients`
Выпущенные VLESS-клиенты. `client_uuid` — UUID v4, попадает в XRay
config как `id`. `flow='xtls-rprx-vision'`. `subscription_token` —
32 байта rand → base64.RawURLEncoding, уникальный, используется для
публичного `/sub/:token`. `status ∈ { active, revoked }`. Поле
`revoked_at` ставится в момент отзыва.

### `audit_log`
Иммутабельный журнал. `event_id` — текстовый PK формата
`evt-YYYY-NNNNNN`, где `NNNNNN` — сквозной номер из последовательности
`audit_seq` (миграция 001). `event_type` — например `login_success`,
`login_failed`, `user_created`, `user_updated`, `user_deleted`,
`access_requested`, `access_approved`, `access_rejected`,
`client_created`, `client_revoked`, `config_downloaded`. `result ∈ {
success, denied, error }`. `details` — произвольный JSON.

Индексы: `idx_audit_event_time DESC`, `idx_audit_event_type`,
`idx_audit_actor`.

## Миграции

| №   | Файл                         | Что делает                                          |
|-----|------------------------------|------------------------------------------------------|
| 001 | `001_init.sql`               | `pgcrypto`, `update_updated_at_column()`, `audit_seq` |
| 002 | `002_users_roles.sql`        | `roles`, `policies`, `users` + триггер updated_at    |
| 003 | `003_access_requests.sql`    | `access_requests` + индекс по `(status, created_at DESC)` |
| 004 | `004_xray_clients.sql`       | `xray_clients` + UNIQUE на `client_uuid`/`subscription_token` |
| 005 | `005_audit_log.sql`          | `audit_log` + 3 индекса                              |

Все миграции встроены через `embed.FS` в бинарь бэка и применяются
автоматически при старте (см. `cmd/server/main.go` → `applyMigrations`).
