# Отзыв VLESS-клиента — sequence diagram

```mermaid
sequenceDiagram
    participant Admin as Браузер (admin)
    participant FE as Frontend
    participant BE as Backend
    participant DB as PostgreSQL
    participant CFG as xray/config.json
    participant XR as XRay container
    participant Stranger as Внешний клиент<br/>(с старым sub-token)

    Admin->>FE: Клик "Отозвать"
    FE->>FE: useConfirm() — диалог подтверждения
    Admin->>FE: Подтверждение
    FE->>BE: POST /api/v1/xray/clients/:id/revoke (JWT)
    BE->>BE: JWTAuth + RequireRole(admin)
    BE->>DB: GetXrayClientByID
    BE->>BE: Проверка status != "revoked"
    BE->>CFG: RemoveClientByID под sync.Mutex
    BE->>XR: POST /containers/xray/restart?t=2
    XR-->>BE: 204
    BE->>DB: RevokeXrayClient (status=revoked, revoked_at=NOW())
    BE->>DB: CreateAuditEvent (client_revoked)
    BE-->>FE: 200 + XrayClientDTO
    FE-->>Admin: Toast "Отозван"

    Note over Stranger,XR: После рестарта XRay
    Stranger->>XR: VLESS-handshake с отозванным client_uuid
    XR-->>Stranger: Connection denied
    Stranger->>BE: GET /sub/:token (старый токен)
    BE->>DB: GetXrayClientByToken → status=revoked
    BE-->>Stranger: 404 Not Found
```

## Эффект для конечного клиента

- В `xray/config.json` элемент с `client_uuid` исчезает мгновенно после
  записи бэком. Активные TCP-соединения сбрасываются при рестарте XRay
  (≈1 сек downtime для всех клиентов на этом inbound).
- Subscription URL по старому токену становится недоступен (`/sub/:token`
  → 404), приложения с авто-обновлением подписки потеряют конфигурацию.
- Запись в БД остаётся — это нужно для аудита и истории. Удаление никогда
  не выполняется (журнал и связи иммутабельны).
