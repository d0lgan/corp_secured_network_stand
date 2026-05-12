# REST API

Базовый URL: `http://localhost:8080/api/v1`.
Авторизация: `Authorization: Bearer <JWT>` (получить через `POST /auth/login`).
Все запросы и ответы — JSON, кроме явно отмеченных (QR — `image/png`, URL — `text/plain`).

Коды ошибок: `400` (bad request), `401` (unauthenticated), `403` (forbidden),
`404` (not found), `409` (conflict), `500` (internal). Тело ошибки —
`{"error":"..."}`.

## Health

| Метод | Путь      | Доступ  | Описание                  |
|-------|-----------|---------|---------------------------|
| GET   | `/health` | public  | Проверка живости бэкенда |

```bash
curl http://localhost:8080/api/v1/health
# {"status":"ok","time":"2026-05-12T..."}
```

## Аутентификация

| Метод | Путь          | Доступ  | Описание                            |
|-------|---------------|---------|-------------------------------------|
| POST  | `/auth/login` | public  | Получить JWT по логину/паролю       |
| GET   | `/auth/me`    | auth    | Текущий пользователь                |
| POST  | `/auth/logout`| auth    | Logout (stateless — audit-событие)  |

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}'
```
Ответ:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "3fd27f85-00e9-4b8b-975d-c801a6c59a65",
    "username": "admin",
    "email": "admin@localhost",
    "role": "admin",
    "department": "IT",
    "status": "active",
    "created_at": "2026-05-12T..."
  }
}
```

## Пользователи

| Метод  | Путь          | Доступ                       | Описание                       |
|--------|---------------|-------------------------------|--------------------------------|
| GET    | `/users`      | admin                         | Список пользователей           |
| POST   | `/users`      | admin                         | Создать пользователя           |
| GET    | `/users/:id`  | admin/manager или сам         | Карточка пользователя          |
| PATCH  | `/users/:id`  | admin                         | Сменить status                 |
| DELETE | `/users/:id`  | admin                         | Soft-delete (`status=revoked`) |

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"username":"user1","email":"u1@local","password":"user","role":"user","department":"Sales"}'
```

## Заявки на доступ

| Метод | Путь                                     | Доступ                 | Описание                |
|-------|------------------------------------------|------------------------|-------------------------|
| POST  | `/access-requests`                       | любой auth             | Создать заявку          |
| GET   | `/access-requests` (`?status=...`)       | admin/manager/auditor  | Список с фильтром       |
| POST  | `/access-requests/:id/approve`           | admin/manager          | Согласовать             |
| POST  | `/access-requests/:id/reject`            | admin/manager          | Отклонить               |

```bash
curl -X POST http://localhost:8080/api/v1/access-requests \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "purpose":"доступ к 1С",
    "requested_resources":["10.0.0.0/24"],
    "valid_from":"2026-05-12T00:00:00Z",
    "valid_until":"2026-05-13T00:00:00Z"
  }'
```

## VLESS-клиенты

| Метод | Путь                                  | Доступ                | Описание                                     |
|-------|---------------------------------------|------------------------|----------------------------------------------|
| POST  | `/xray/clients/issue/:user_id`        | admin                  | Выпустить клиента для пользователя           |
| GET   | `/xray/clients/me`                    | любой auth             | Свой активный клиент или 404                  |
| GET   | `/xray/clients`                       | admin                  | Список всех клиентов                          |
| POST  | `/xray/clients/:id/revoke`            | admin                  | Отозвать                                     |
| GET   | `/xray/clients/:id/url`               | admin или владелец     | `text/plain` с `vless://...`                  |
| GET   | `/xray/clients/:id/qr`                | admin или владелец     | `image/png` QR-код                            |

```bash
# выпуск
curl -X POST http://localhost:8080/api/v1/xray/clients/issue/$USER_ID \
  -H "Authorization: Bearer $ADMIN_TOKEN"

# URL
curl http://localhost:8080/api/v1/xray/clients/$CLIENT_ID/url \
  -H "Authorization: Bearer $ADMIN_TOKEN"

# QR (сохраняем как файл)
curl -o /tmp/qr.png http://localhost:8080/api/v1/xray/clients/$CLIENT_ID/qr \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## Политики

| Метод | Путь            | Доступ                | Описание           |
|-------|-----------------|------------------------|--------------------|
| GET   | `/policies`     | admin/manager/auditor  | Список политик     |
| POST  | `/policies`     | admin                  | Создать политику   |
| PATCH | `/policies/:id` | admin                  | Обновить           |

## Журнал

| Метод | Путь      | Доступ          | Описание                          |
|-------|-----------|------------------|-----------------------------------|
| GET   | `/audit`  | admin/auditor    | События с фильтрами и пагинацией  |

Query-параметры: `event_type`, `actor`, `target_user_id`, `from` (RFC3339),
`to` (RFC3339), `limit` (default 50, max 500), `offset`.

```bash
curl "http://localhost:8080/api/v1/audit?event_type=client_created&limit=50" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```
Ответ:
```json
{
  "events": [
    {
      "event_id": "evt-2026-000007",
      "event_time": "2026-05-12T06:09:15.5Z",
      "actor": "admin",
      "target_user_id": "47c92b5d-...",
      "event_type": "client_created",
      "result": "success",
      "details": {"client_id":"...","client_uuid":"...","email":"user1@vpn"}
    }
  ],
  "total": 12,
  "limit": 50,
  "offset": 0
}
```

## Публичные эндпоинты (без JWT)

| Метод | Путь            | Доступ  | Описание                                        |
|-------|-----------------|---------|-------------------------------------------------|
| GET   | `/sub/:token`   | public  | Subscription URL по токену (для импорта в клиент)|
| GET   | `/health`       | public  | Health-чек                                      |

```bash
# импорт подписки в VPN-клиенте
curl http://localhost:8080/api/v1/sub/<subscription_token>
# vless://<uuid>@127.0.0.1:8443?type=tcp&security=reality&pbk=...&fp=chrome&sni=www.microsoft.com&sid=&spx=%2F&flow=xtls-rprx-vision#user1
```

Если клиент отозван — `404 Not Found`. Каждый успешный запрос пишет
`config_downloaded` в audit_log с `actor='anonymous'`.
