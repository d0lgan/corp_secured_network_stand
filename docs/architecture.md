# Архитектура стенда

## Компонентная диаграмма

```mermaid
graph LR
    Browser[Браузер<br/>Vue 3 SPA]
    Vite[Vite dev server<br/>:5173]
    Backend[Fiber backend<br/>:8080]
    PG[(PostgreSQL 16<br/>:5432)]
    XRay[XRay-core<br/>:8443<br/>VLESS+Reality]
    DSock[/Docker socket/]
    Client[VPN-клиент<br/>V2RayN/Hiddify]

    Browser -->|HTTP /api/v1/*| Vite
    Vite -->|proxy| Backend
    Backend --> PG
    Backend -->|write config.json| XRay
    Backend -.->|restart| DSock
    DSock -.-> XRay
    Client -.->|VLESS+Reality| XRay
```

## Компоненты

| Компонент           | Технология                    | Роль                                                                 |
|---------------------|-------------------------------|----------------------------------------------------------------------|
| **Frontend SPA**    | Vue 3, Pinia, PrimeVue, Vite  | UI для всех ролей. JWT хранит в `localStorage`. Все HTTP идут на `/api/v1` через Vite-proxy. |
| **Backend API**     | Go 1.22, Fiber v2, slog       | REST-сервис: auth, users, access-requests, xray, policies, audit. JWT HS256. |
| **PostgreSQL 16**   | pgx/v5 + sqlc + goose         | Хранение users, roles, policies, access_requests, xray_clients, audit_log. |
| **XRay-core**       | teddysun/xray                 | VLESS + Reality сервер. Перечитывает `config.json` при рестарте контейнера. |
| **Docker socket**   | `/var/run/docker.sock`        | Канал управления XRay: бэк дёргает HTTP `POST /containers/xray/restart` через unix-socket. |

## Поток данных при выпуске VLESS-клиента

1. Браузер админа отправляет `POST /api/v1/xray/clients/issue/:user_id`
   с JWT.
2. Бэк проверяет роль (admin), наличие пользователя со status=active,
   отсутствие дубль-клиента.
3. Генерируется `client_uuid` (UUID v4) и 32-байтный subscription token
   (`base64.RawURLEncoding`).
4. Запись добавляется в `xray_clients` с status=active.
5. `ConfigManager.AddClient` под `sync.Mutex` читает `xray/config.json`,
   добавляет элемент в `inbounds[0].settings.clients`, in-place
   truncate-write (bind-mounted single file → `os.Rename` не работает).
6. `Reloader.Restart` через `http://unix:/var/run/docker.sock`
   делает `POST /containers/xray/restart?t=2` — ожидается 204 / 304.
7. `Auditor.Log` пишет событие `client_created` с `evt-YYYY-NNNNNN`-идентификатором.
8. Если шаги 5/6 падают — best-effort rollback: revoke в БД + remove
   из конфига.

Подробнее: [sequence-issue.md](sequence-issue.md), [sequence-revoke.md](sequence-revoke.md).

## Ключевые архитектурные решения

- **Управление XRay через `config.json`**, а не gRPC API — простота и
  стабильность стенда. Цена — ~1 сек downtime на reload. В Заключении
  ВКР заявлено как направление развития (`HandlerService.AlterInbound`).
- **Sqlc**: SQL — источник истины, Go-код генерируется. Это упрощает
  audit-логику и аналитические запросы.
- **Audit fail-soft**: `services/audit.Log` не возвращает error. Журнал
  важен для отчётности, но падение записи не должно валить выпуск
  клиента или согласование заявки. В проде целевая модель — fail-closed.
- **JWT stateless**: logout на сервере — это просто audit-событие;
  токен живёт до истечения TTL (24 ч по умолчанию).
- **In-process mutex** в `ConfigManager` достаточно: бэк работает в одном
  экземпляре, других писателей `config.json` нет.
