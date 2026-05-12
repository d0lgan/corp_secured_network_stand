# Выпуск VLESS-клиента — sequence diagram

```mermaid
sequenceDiagram
    participant Admin as Браузер (admin)
    participant FE as Frontend (Vite)
    participant BE as Backend (Fiber)
    participant DB as PostgreSQL
    participant CFG as xray/config.json
    participant XR as XRay container

    Admin->>FE: Клик "Выпустить клиента"
    FE->>BE: POST /api/v1/xray/clients/issue/:user_id (JWT)
    BE->>BE: JWTAuth + RequireRole(admin)
    BE->>DB: GetUserByID(:user_id)
    BE->>DB: GetXrayClientByUserID (проверка дубля)
    BE->>BE: uuid.New() + crypto/rand → token
    BE->>DB: CreateXrayClient (status=active)
    BE->>CFG: AddClient под sync.Mutex<br/>(in-place truncate-write)
    BE->>XR: POST /containers/xray/restart?t=2<br/>(через /var/run/docker.sock)
    XR-->>BE: 204 No Content
    BE->>DB: CreateAuditEvent (client_created)
    BE-->>FE: 201 + XrayClientDTO (с subscription_token)
    FE->>BE: GET /xray/clients/:id/url
    FE->>BE: GET /xray/clients/:id/qr
    FE-->>Admin: Модалка с QR + URL + кнопкой "Скопировать"
```

## Ключевые гарантии

- **Идемпотентность по дублю**: повторный issue для того же `user_id`
  возвращает 400 "user already has active client".
- **Rollback при сбое**: если `AddClient` или `Restart` упали — бэк
  делает best-effort: `RevokeXrayClient` в БД + `RemoveClientByID`
  в конфиге. Audit с `result=error` пишется отдельно.
- **Audit fail-soft**: ошибка записи в `audit_log` логируется в
  slog, но не приводит к 5xx ответу.
- **Гонка между писателями**: невозможна — `sync.Mutex` в
  `ConfigManager` сериализует все правки `config.json` внутри
  процесса; внешних писателей нет.
