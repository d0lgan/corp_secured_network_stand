# Материалы для отчёта по преддипломной практике

> Этот файл — единый источник фактов для написания текста отчёта по
> преддипломной практике. Собран автоматически из репозитория
> `corp_secured_network_stand` (ветка `main`). Все цифры получены
> прогонкой стенда и анализом кода, без выдумок.
>
> Дата сборки: **2026-05-18**.
> Дата последнего e2e-прогона: **2026-05-17**.
>
> После загрузки этого файла в Project Knowledge нового чата у того
> чата есть всё необходимое для написания 7 подразделов Основной части,
> Введения, Заключения и Приложений — без обращения к другим файлам
> репозитория.

## Оглавление

- [1. Контекст и реквизиты](#1-контекст-и-реквизиты)
- [2. Стек и версии](#2-стек-и-версии)
- [3. Архитектура (для подраздела 2.1)](#3-архитектура-для-подраздела-21)
- [4. Модель данных (для подраздела 2.2)](#4-модель-данных-для-подраздела-22)
- [5. REST API и безопасность (для подраздела 2.3)](#5-rest-api-и-безопасность-для-подраздела-23)
- [6. Интеграция с XRay (для подраздела 2.4)](#6-интеграция-с-xray-для-подраздела-24)
- [7. Журнал событий (для подраздела 2.5)](#7-журнал-событий-для-подраздела-25)
- [8. Веб-интерфейс (для подраздела 2.6)](#8-веб-интерфейс-для-подраздела-26)
- [9. Тестирование (для подраздела 2.7)](#9-тестирование-для-подраздела-27)
- [10. Известные ограничения](#10-известные-ограничения)
- [11. Маппинг скриншотов на подразделы](#11-маппинг-скриншотов-на-подразделы)
- [12. Маппинг листингов на Приложение А](#12-маппинг-листингов-на-приложение-а)
- [13. Структура репозитория](#13-структура-репозитория)
- [14. Окружение (env-переменные)](#14-окружение-env-переменные)
- [15. Миграции](#15-миграции)
- [16. Зависимости](#16-зависимости)
- [17. Диаграммы (mermaid)](#17-диаграммы-mermaid)
- [18. Полные тексты листингов кода](#18-полные-тексты-листингов-кода)
- [19. Что попросить у студента (недостающее)](#19-что-попросить-у-студента-недостающее)

---

## 1. Контекст и реквизиты

- **Тема стенда**: «Программный модуль централизованного управления
  защищённым удалённым доступом» (прототип для корпоративной сети
  ООО «РУССКОНСАЛТИНГ»).
- **Цель практики**: реализовать end-to-end-стенд, демонстрирующий
  жизненный цикл VPN-доступа (заявка → согласование → выпуск
  VLESS-клиента → отзыв) с журналированием каждой операции.
- **Связка с ВКР**: материалы используются дословно в Главе 4
  (см. `03_VKR_THEORY_AND_PRAKTIKI.md`).

**Поля, которые не извлекаются из репозитория** (см. раздел 19):

- Период практики (даты «с …» / «по …»).
- ФИО руководителя практики от кафедры.
- ФИО руководителя практики от организации (если есть).
- Полное название места прохождения (юридический полный реквизит
  ООО «РУССКОНСАЛТИНГ»).
- Точная формулировка темы ВКР по приказу.
- Номер группы и учебный план (РИБО-04-22 — упоминается в README,
  уточнить актуальность).
- Подписи / даты на титульном и заключительном листах.

---

## 2. Стек и версии

Полная таблица стека. Каждая строка — реальная версия, взятая из
`go.mod`, `frontend/package.json`, `docker-compose.yml`,
`Dockerfile.*` и `docker compose exec xray xray version`.

| Компонент            | Технология                              | Версия                       | Назначение в проекте |
|----------------------|------------------------------------------|------------------------------|----------------------|
| Язык backend         | Go                                       | 1.22                         | Бэк-сервис, бинарь `-s -w -trimpath` |
| HTTP-фреймворк       | Fiber                                    | v2.52.5                      | Роутер + middleware + Ctx |
| БД-драйвер           | pgx                                      | v5.7.1                       | PostgreSQL driver под sqlc |
| Генератор SQL-кода   | sqlc (внешний CLI через docker)          | latest                       | Кодогенерация типобезопасного слоя |
| Миграции             | pressly/goose                            | v3.22.1                      | SQL-миграции через `//go:embed` |
| JWT                  | golang-jwt/jwt                           | v5.2.1                       | HS256 access-токены |
| UUID                 | google/uuid                              | v1.6.0                       | UUID v4 для users.id, client_uuid и т.п. |
| Argon2id             | golang.org/x/crypto/argon2               | v0.27.0                      | Хеширование паролей (PHC, OWASP 2024) |
| QR                   | skip2/go-qrcode                          | v0.0.0-20200617195104        | PNG-QR для subscription URL |
| Загрузка .env        | joho/godotenv                            | v1.5.1                       | Локальный запуск вне Docker |
| СУБД                 | PostgreSQL                               | 16-alpine                    | Основное хранилище |
| VPN-движок           | XRay-core (teddysun/xray)                | 26.5.9 (`1bdb488`, `go1.26.3`) | VLESS+Reality+XTLS-Vision сервер |
| Протокол             | VLESS + Reality + XTLS-Vision            | —                            | Бесшифрованный transport + TLS под DPI |
| Frontend (язык)      | TypeScript                               | 5.6.3                        | Типизация фронта |
| Frontend (фреймворк) | Vue                                      | 3.5.12                       | Composition API + `<script setup>` |
| State management     | Pinia                                    | 2.2.4                        | Auth store (token, user, hydrate) |
| Роутинг              | vue-router                               | 4.4.5                        | SPA-роутинг + role-гварды |
| UI-кит               | PrimeVue (тема Aura)                     | 4.1.1                        | DataTable, Dialog, Dropdown, Tag |
| Стили                | Tailwind CSS                             | 3.4.14                       | Утилитарные стили |
| HTTP-клиент          | axios                                    | 1.7.7                        | Request/response-interceptor для JWT |
| Сборщик/dev-server   | Vite                                     | 5.4.10                       | Dev-сервер + HMR + сборка |
| Runtime фронта       | Node.js                                  | 20-alpine                    | Среда исполнения Vite |
| Оркестрация          | Docker                                   | 29.1.5 (build `0e6fee6`)     | Контейнеризация |
| Compose              | Docker Compose                           | v5.0.2                       | 4 сервиса в одном файле |
| Хост-ОС              | Ubuntu                                   | 24.04.3 LTS (kernel 6.17)    | Среда прогона стенда |

### Размер кодовой базы

| Часть                                        | Строк |
|----------------------------------------------|-------|
| Go-код (без `internal/repository/db/`)       | 3168  |
| Сгенерированный sqlc-код                     | 1058  |
| Frontend `*.vue` + `*.ts` (без node_modules) | 1522  |
| Миграции SQL                                 | 117   |
| e2e-скрипты bash                             | 640   |
| Листинги для приложений отчёта               | ≈1200 |

---

## 3. Архитектура (для подраздела 2.1)

**Четыре контейнерных компонента** (см. `docker-compose.yml`):

| Контейнер       | Технология                     | Роль |
|-----------------|--------------------------------|------|
| `csns_postgres` | PostgreSQL 16-alpine           | Хранение users/roles/policies/access_requests/xray_clients/audit_log |
| `xray`          | teddysun/xray:latest (XRay 26.5.9) | VLESS+Reality VPN-сервер на 8443/tcp |
| `csns_backend`  | Go 1.22 + Fiber v2.52.5        | REST API на 8080/tcp, оркестрация XRay |
| `csns_frontend` | Node 20-alpine + Vite          | SPA на 5173/tcp, dev-сервер с proxy `/api/v1 → backend` |

**Разделение управленческого и транспортного уровней**:

- управленческий уровень — backend↔БД↔веб-интерфейс — никогда не
  касается пользовательского трафика;
- транспортный уровень — XRay-core — изолирован, бэк меняет его
  только через файл `config.json` + рестарт контейнера через
  unix-сокет `docker.sock` (read-only mount).

**Поток данных при выпуске VLESS-клиента**:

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
7. `Auditor.Log` пишет событие `client_created` с `evt-YYYY-NNNNNN`
   идентификатором.
8. Если шаги 5/6 падают — best-effort rollback: revoke в БД + remove
   из конфига.

**Ключевые архитектурные решения**:

- **Управление XRay через `config.json`**, а не gRPC API — простота и
  стабильность стенда. Цена — ~1 сек downtime на reload. В Заключении
  ВКР заявлено как направление развития
  (`HandlerService.AlterInbound`).
- **Sqlc**: SQL — источник истины, Go-код генерируется. Это упрощает
  audit-логику и аналитические запросы.
- **Audit fail-soft**: `services/audit.Log` не возвращает error.
  Журнал важен для отчётности, но падение записи не должно валить
  выпуск клиента или согласование заявки. В проде целевая модель —
  fail-closed.
- **JWT stateless**: logout на сервере — это просто audit-событие;
  токен живёт до истечения TTL (24 ч по умолчанию).
- **In-process mutex** в `ConfigManager` достаточно: бэк работает в
  одном экземпляре, других писателей `config.json` нет.

> Диаграмма компонентов: см. раздел [17.1](#171-компонентная-диаграмма).
> Сетевая схема: см. раздел [17.2](#172-сетевая-схема).

---

## 4. Модель данных (для подраздела 2.2)

- **Таблиц**: 6 — `roles`, `users`, `policies`, `access_requests`,
  `xray_clients`, `audit_log`.
- **Миграций**: 5 (`migrations/001_init.sql` … `005_audit_log.sql`),
  инструмент — **goose v3.22.1** (`pressly/goose/v3`), миграции
  встраиваются в бинарь через `//go:embed` (`migrations/embed.go`).
- **Особенности**:
  - расширение `pgcrypto` для `gen_random_uuid()`;
  - функция `update_updated_at_column()` + триггер
    `trg_users_updated_at` (автообновление `updated_at`);
  - последовательность `audit_seq` (источник сквозного номера для
    `event_id` в `audit_log`);
  - JSONB-поля: `policies.allowed_networks`,
    `access_requests.requested_resources`, `audit_log.details`;
  - CHECK-ограничения на `status` (active/suspended/revoked,
    pending/approved/rejected/expired, active/revoked, success/denied/error);
  - индексы под журналирование: `idx_audit_event_time DESC`,
    `idx_audit_event_type`, `idx_audit_target_user`;
  - индекс под список заявок: `idx_access_requests_status_created`;
  - индекс под выборку клиентов: `idx_xray_clients_user_id`.

**Сущности (одна фраза на каждую)**:

1. `roles` — справочник ролей (`admin`, `manager`, `auditor`, `user`).
2. `users` — учётная запись (UUID, Argon2id-хеш пароля, soft-delete
   через `status=revoked`).
3. `policies` — описание политик доступа (для будущего применения —
   `allowed_networks` в JSONB).
4. `access_requests` — заявка пользователя на доступ (purpose, период
   действия, статус согласования).
5. `xray_clients` — выданный VLESS-клиент (`client_uuid`, `flow`,
   `subscription_token`, статус).
6. `audit_log` — иммутабельный журнал событий с детализацией в JSONB.

**Описание ключевых полей**:

- `users.password_hash` — Argon2id PHC:
  `$argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>`.
- `xray_clients.client_uuid` — UUID v4, попадает в XRay config как `id`.
- `xray_clients.subscription_token` — 32 байта `crypto/rand` →
  `base64.RawURLEncoding`, уникальный, используется для публичного
  `/sub/:token`.
- `audit_log.event_id` — текстовый PK формата `evt-YYYY-NNNNNN`,
  где `NNNNNN` — сквозной номер из последовательности `audit_seq`.
- `audit_log.result` ∈ { `success`, `denied`, `error` }.
- `audit_log.details` — произвольный JSON (контекст события).

> ER-диаграмма: см. раздел [17.3](#173-er-диаграмма).
> Полные тексты миграций: см. раздел [15](#15-миграции) и
> раздел [18](#18-полные-тексты-листингов-кода) (Листинг А.2).

---

## 5. REST API и безопасность (для подраздела 2.3)

- **Всего эндпоинтов**: 24 (полный реестр ниже).
- **Группы маршрутов** (`internal/handlers/router.go`):

  | Группа           | Кол-во | Доступ |
  |------------------|--------|--------|
  | health           | 1      | public |
  | auth             | 3      | 1 public + 2 auth (`/auth/me`, `/auth/logout`) |
  | users            | 5      | admin (кроме `GET /users/:id` — admin/manager/self) |
  | access-requests  | 4      | разные роли (см. ниже) |
  | policies         | 3      | admin (mutation) / admin+manager+auditor (list) |
  | xray             | 6      | admin (mutation), self (`/me`, `/url`, `/qr`) |
  | audit            | 1      | admin/auditor |
  | public sub       | 1      | без JWT, по разовому токену |

- **JWT**: HS256, TTL **24 часа** (`JWT_TTL_HOURS=24`), claims:
  `sub` (UUID пользователя), `iat`, `exp`, `username`, `role`
  (`internal/services/auth/jwt.go:JWTService.Generate`).
- **Argon2id** (`internal/services/auth/password.go`) — параметры
  **OWASP 2024**:
  - `time = 1`
  - `memory = 64 MiB` (64 \* 1024)
  - `parallelism = 4`
  - `keyLen = 32`
  - `saltLen = 16`
  - формат хранения — PHC:
    `$argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>` (base64 RawStd).
  - сравнение — `subtle.ConstantTimeCompare` (защита от
    timing-атак).
- **RBAC**: 4 роли — `admin`, `manager`, `auditor`, `user`. Проверка
  выполняется в middleware `middleware.RequireRole(...)` после
  middleware JWT, который кладёт claims в `c.Locals`. Примеры:
  - `auth.Post("/users", middleware.RequireRole("admin"), ...)`;
  - `auth.Post("/access-requests/:id/approve",
    middleware.RequireRole("admin","manager"), ...)`;
  - `auth.Get("/audit", middleware.RequireRole("admin","auditor"), ...)`.
- **Подход sqlc + pgx/v5**: SQL хранится в
  `internal/repository/queries/*.sql` (всего **30 именованных
  запросов**: users 9, policies 5, access_requests 5, audit 5,
  xray_clients 6), Go-код генерируется в `internal/repository/db/`
  (read-only, ~1058 строк). Никакого ORM — типобезопасность
  гарантируется схемой и компилятором. Конфигурация генератора —
  `sqlc.yaml`.

### Полная таблица REST API

Базовый URL: `http://localhost:8080/api/v1`.
Авторизация: `Authorization: Bearer <JWT>` (получить через
`POST /auth/login`). Все запросы и ответы — JSON, кроме явно
отмеченных (QR — `image/png`, URL — `text/plain`).

Коды ошибок: `400` (bad request), `401` (unauthenticated), `403`
(forbidden), `404` (not found), `409` (conflict), `500` (internal).
Тело ошибки — `{"error":"..."}`.

#### Health

| Метод | Путь      | Доступ  | Описание                  |
|-------|-----------|---------|---------------------------|
| GET   | `/health` | public  | Проверка живости бэкенда |

```bash
curl http://localhost:8080/api/v1/health
# {"status":"ok","time":"2026-05-12T..."}
```

#### Аутентификация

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

#### Пользователи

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

#### Заявки на доступ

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

#### VLESS-клиенты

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

#### Политики

| Метод | Путь            | Доступ                | Описание           |
|-------|-----------------|------------------------|--------------------|
| GET   | `/policies`     | admin/manager/auditor  | Список политик     |
| POST  | `/policies`     | admin                  | Создать политику   |
| PATCH | `/policies/:id` | admin                  | Обновить           |

#### Журнал

| Метод | Путь      | Доступ          | Описание                          |
|-------|-----------|------------------|-----------------------------------|
| GET   | `/audit`  | admin/auditor    | События с фильтрами и пагинацией  |

Query-параметры: `event_type`, `actor`, `target_user_id`, `from`
(RFC3339), `to` (RFC3339), `limit` (default 50, max 500), `offset`.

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

#### Публичные эндпоинты (без JWT)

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

**Листинги для приложений**:

- [Листинг А.4](#листинг-а4--04-argon2go) (`04-argon2.go`) — хеширование
  Argon2id и PHC-формат.
- [Листинг А.5](#листинг-а5--05-jwt-middlewarego) (`05-jwt-middleware.go`)
  — выдача и проверка JWT, middleware-разбор Authorization.
- [Листинг А.3](#листинг-а3--03-sqlc-query-userssql) (`03-sqlc-query-users.sql`)
  — образец SQL для генерации sqlc.
- [Листинг А.11](#листинг-а11--11-handler-xraygo) (`11-handler-xray.go`)
  — пример HTTP-обработчика на Fiber.

---

## 6. Интеграция с XRay (для подраздела 2.4)

- **XRay-core**: версия **26.5.9** (commit `1bdb488`, собрана
  `go1.26.3`), образ `teddysun/xray:latest`.
- **Протокол**: **VLESS + Reality + XTLS-Vision**:
  - VLESS — лёгкий transport без шифрования полезной нагрузки на
    транспортном уровне (шифрование берёт TLS), без mux-overhead;
  - Reality — TLS-handshake к «реальному» сайту-донору
    (`XRAY_SNI=www.microsoft.com`), под DPI неотличим от обычного
    обращения к этому сайту;
  - XTLS-Vision (`flow=xtls-rprx-vision`) — нулевая копия TLS-данных
    после рукопожатия, экономия CPU.
- **Архитектура управления XRay**:
  - Перезапись `xray/config.json` (массив
    `inbounds[0].settings.clients`) под `sync.Mutex` в
    `internal/services/xray/config.go:ConfigManager`.
  - Reload — перезапуск контейнера XRay через **unix-сокет Docker**
    (`/var/run/docker.sock`, монтируется в backend как **read-only**),
    HTTP-запрос `POST /containers/xray/restart?t=2`, ожидаемые ответы
    `204 No Content` / `304 Not Modified`.

### Ключевое архитектурное решение № 1 — in-place truncate-write

`internal/services/xray/config.go:164`:

```go
// WHY: config.json — bind-mounted single file, os.Rename упирается
// в "device or resource busy". Пишем in-place под mu, фактическая
// атомарность не нужна (внешних читателей нет, XRay читает после restart).
f, err := os.OpenFile(m.path, os.O_WRONLY|os.O_TRUNC, 0o644)
```

**Причина**: bind-mount Docker в Linux формирует жёсткую привязку к
inode исходного файла. `os.Rename` создаёт новый inode и ломает
mount-контракт (контейнер видит «device busy»). При этом конкурентных
читателей у файла нет (XRay читает только при старте), а параллельные
записи защищены `sync.Mutex`. Compromise приемлем для стенда; в проде
путь развития — переключение на gRPC API XRay
(`HandlerService.AlterInbound`).

### Ключевое архитектурное решение № 2 — reload через unix-сокет без Docker SDK

Использован `net/http` поверх кастомного `Transport.DialContext`,
который дёргает unix-сокет
(`internal/services/xray/reload.go:Reloader.Restart`). Это убирает из
зависимостей `docker/docker` и упрощает образ.

### Subscription token и URL

- **Формат `subscription_token`**: 32 байта `crypto/rand` →
  `base64.RawURLEncoding`
  (`internal/services/xray/service.go:158-163`). Используется в
  публичном `GET /sub/:token` (без JWT) для импорта в клиенты.
- **Формат subscription URL**
  (`internal/services/xray/subscription.go:BuildVlessURL`):

  ```
  vless://<client_uuid>@<host>:<port>?type=tcp&security=reality
       &pbk=<public_key>&fp=chrome&sni=<sni>&sid=<short_id>
       &spx=/&flow=xtls-rprx-vision#<name>
  ```

- **QR-генерация**: библиотека `github.com/skip2/go-qrcode` (стабильная
  версия `v0.0.0-20200617195104`), уровень коррекции Medium, PNG-байты
  отдаются как `image/png` (`internal/services/xray/qr.go`).

> Sequence-диаграммы issue/revoke: см. разделы
> [17.4](#174-sequence--выпуск-vless-клиента) и
> [17.5](#175-sequence--отзыв-vless-клиента).
> Листинги: см. раздел [18](#18-полные-тексты-листингов-кода)
> (Листинги А.6–А.9).

---

## 7. Журнал событий (для подраздела 2.5)

- **Подход**: OWASP Logging Cheat Sheet — отдельная таблица
  `audit_log`, без участия в основной транзакции, append-only.
- **Формат event_id**: `evt-YYYY-NNNNNN`, где `YYYY` — год по UTC,
  `NNNNNN` — `nextval('audit_seq')` (PostgreSQL-последовательность),
  склейка через `fmt.Sprintf("evt-%d-%06d", ...)`
  (`internal/services/audit.go:42`).
- **8 типов событий** (по фактическому распределению из e2e-прогона):
  `login_success`, `login_failed`, `user_created`, `access_requested`,
  `access_approved`, `client_created`, `client_revoked`,
  `config_downloaded`.
- **Структура записи**: `event_id` (PK, TEXT), `event_time`
  (TIMESTAMPTZ), `actor` (TEXT), `target_user_id` (UUID FK),
  `event_type`, `result` (`success` / `denied` / `error`), `details`
  (JSONB — произвольный контекст события).
- **Append-only**: ни одна функция приложения не имеет UPDATE/DELETE
  на `audit_log` (в `internal/repository/queries/audit.sql` — только
  `INSERT` и `SELECT`).
- **Fail-soft**: ошибка `auditor.Log()` не валит основную операцию —
  пишется через `slog.Error` (`internal/services/audit.go:67`). Это
  компромисс для стенда. **Направление развития (в Заключение ВКР)**:
  в проде следует перейти на fail-closed с outbox-таблицей и фоновым
  worker'ом, чтобы недоступность лога не «теряла» событий, но и не
  тормозила основной запрос.

### Фактическое распределение событий по типам (последний прогон)

Источник: `SELECT event_type, COUNT(*) FROM audit_log GROUP BY
event_type ORDER BY 1` после прогона `e2e-final.sh` 2026-05-17.

| event_type          | count |
|---------------------|-------|
| `access_approved`   | 1     |
| `access_requested`  | 1     |
| `client_created`    | 1     |
| `client_revoked`    | 1     |
| `config_downloaded` | 1     |
| `login_failed`      | 1     |
| `login_success`     | 3     |
| `user_created`      | 2     |

**Итого**: 11 записей, 8 различных типов событий, что соответствует
требованию ≥ 6 типов из e2e-final.sh.

> Листинг сервиса аудита: см. раздел
> [18](#18-полные-тексты-листингов-кода) (Листинг А.10).

---

## 8. Веб-интерфейс (для подраздела 2.6)

- **Стек**: Vue 3.5 + Composition API + `<script setup>` + Pinia 2.2 +
  Vue Router 4.4 + PrimeVue 4.1 (тема Aura, `@primevue/themes`) +
  Tailwind 3.4 + Vite 5.4 + TypeScript 5.6.
- **Views — 9 страниц** в `frontend/src/views/`:
  - `LoginView.vue` — экран входа (логин/пароль, gradient-фон).
  - `UsersView.vue` — управление пользователями (admin).
  - `AccessRequestsView.vue` — заявки на доступ (user создаёт,
    manager/admin согласует).
  - `PoliciesView.vue` — список политик доступа.
  - `XrayClientsView.vue` — управление VLESS-клиентами (admin),
    выпуск/отзыв, диалог с QR.
  - `MyClientView.vue` — self-service: QR + URL + ссылки на v2rayN /
    NekoBox / Hiddify (роль user).
  - `AuditView.vue` — журнал событий (admin / auditor) с фильтрацией.
  - `ForbiddenView.vue` — заглушка `403`.
  - `NotFoundView.vue` — заглушка `404`.
- **Pinia auth store** (`frontend/src/stores/auth.ts`):
  - hydrate из `localStorage` (ключи `token`, `user`) при
    инициализации;
  - JWT прокидывается через axios request-interceptor
    (`frontend/src/api/client.ts`) в заголовок
    `Authorization: Bearer <token>`;
  - response-interceptor: на `401` — logout + redirect на `/login`.
- **Vue Router** (`frontend/src/router/index.ts`):
  - `meta.requiresAuth` — глобальный `beforeEach`-гард, проверяет
    наличие токена;
  - `meta.roles: ['admin']` (и т.д.) — гард проверяет роль из claims,
    при несоответствии — редирект на `/forbidden`.
- **Layouts**: `AuthLayout.vue` (для login) и `AppLayout.vue`
  (с боковым меню `AppSidebar.vue` для всех остальных страниц).
- **Типы** (`frontend/src/types/api.ts`) — TypeScript-интерфейсы под
  DTO бэкенда.

> Скриншоты: см. раздел [11](#11-маппинг-скриншотов-на-подразделы) и
> файлы `docs/screenshots/*.png`.
> Листинги: см. раздел [18](#18-полные-тексты-листингов-кода)
> (Листинги А.12–А.15).

---

## 9. Тестирование (для подраздела 2.7)

- **Подход**: e2e через bash-скрипты, реальные HTTP-запросы через
  `curl` к запущенным контейнерам. Никаких моков и `httptest`:
  тесты гоняются на боевой связке backend↔Postgres↔XRay↔frontend в
  Docker Compose. Это намеренный выбор: типобезопасность даёт sqlc, а
  end-to-end проверяет фактическое взаимодействие компонентов и
  side-effects (запись в `config.json`, рестарт контейнера).

### Перечень e2e-скриптов

Все скрипты — bash + `curl`, без моков, бьют по реальному запущенному
Docker-стенду. Хранятся в `scripts/`.

| Скрипт              | Строк | Что проверяет |
|---------------------|-------|----------------|
| `e2e-step3.sh`      | 185   | Аутентификация + RBAC + CRUD users (admin/admin, создание manager1/user1, 401 при неверном пароле, 403 при попытке user1 создать пользователя). |
| `e2e-step4.sh`      | 215   | Жизненный цикл `access_requests`: создание, list под разными ролями, approve/reject, контроль доступа. |
| `e2e-step5.sh`      | 50    | Выпуск VLESS-клиента, синхронизация `xray/config.json`, subscription URL, QR-PNG, revoke. |
| `e2e-final.sh`      | 190   | Итоговый сценарий «всё подряд»: от пересборки контейнеров до проверки сводных счётчиков в БД и `config.json`. |

### Сценарий e2e-final.sh (по шагам)

1. **Очистка и сборка стенда.** `docker compose down -v` → сброс
   `xray/config.json` до `clients: []` через `jq` → `docker compose
   up -d --build` → ожидание 30 секунд (vite и xray стартуют дольше
   всех).
2. **Health-чек инфраструктуры.** `GET /api/v1/health` → 200;
   фронтенд `GET /` → 200; `docker compose ps` показывает все 4
   контейнера в состоянии `running` (postgres — `healthy`).
3. **Auth + Users.** Вход admin/admin → 200 + JWT. Создание manager1
   (role=manager) → 201. Создание user1 (role=user) → 201. Вход
   user1 → 200. Вход с неверным паролем → 401. Запрос `POST /users`
   под user1 → 403.
4. **Access-request flow.** Под user1: `POST /access-requests` → 201.
   Под manager1: `POST /access-requests/:id/approve` → 200. В БД
   `SELECT COUNT(*) FROM access_requests WHERE status='approved'`
   ≥ 1.
5. **XRay issue + sub + revoke.** Под admin: `POST
   /xray/clients/issue/:user1_id` → 201. В `xray/config.json`
   появилась запись с `client_uuid`. `GET /xray/clients/:id/url` →
   строка `vless://...`. `GET /xray/clients/:id/qr` → `image/png`
   (1186 байт). `GET /sub/:token` **без JWT** → 200 (публичная
   подписка). `POST /xray/clients/:id/revoke` → 200. `xray/config.json`
   пуст. Повторный `GET /sub/:token` → 404.
6. **Audit с фильтром.** `GET /audit?event_type=client_created` →
   200, ровно одна запись.
7. **Sanity-чек данных в БД.** `users=3`, `audit_log: events=11,
   distinct types=8`, `xray_clients active=0` (синхронно с
   `config.json`).

### Результаты последнего прогона (фактические цифры)

#### Журнал событий

`SELECT COUNT(*) FROM audit_log` = **11 записей**.

| event_type          | count |
|---------------------|-------|
| `access_approved`   | 1     |
| `access_requested`  | 1     |
| `client_created`    | 1     |
| `client_revoked`    | 1     |
| `config_downloaded` | 1     |
| `login_failed`      | 1     |
| `login_success`     | 3     |
| `user_created`      | 2     |

**Итого**: 8 различных типов событий, что соответствует требованию
≥ 6 типов из `e2e-final.sh`.

#### Пользователи

`SELECT COUNT(*) FROM users` = **3**.

| Роль    | Кол-во |
|---------|--------|
| admin   | 1      |
| manager | 1      |
| user    | 1      |

#### Клиенты VLESS

| Метрика                                                         | Значение |
|-----------------------------------------------------------------|----------|
| `SELECT COUNT(*) FROM xray_clients`                             | 1        |
| `SELECT COUNT(*) FROM xray_clients WHERE status='active'`       | 0        |
| `SELECT COUNT(*) FROM xray_clients WHERE status='revoked'`      | 1        |
| `jq '.inbounds[0].settings.clients \| length' xray/config.json` | 0        |

**Синхронизация БД ↔ конфиг XRay**: ✅ (active в БД = clients в
`config.json`).

#### Статус контейнеров (после прогона)

| Контейнер       | Состояние             | Порты на хосте |
|-----------------|-----------------------|----------------|
| `csns_postgres` | Up, **healthy**       | 5432           |
| `xray`          | Up                    | 8443           |
| `csns_backend`  | Up                    | 8080           |
| `csns_frontend` | Up                    | 5173           |

### Окружение прогона

| Параметр                     | Значение                                                       |
|------------------------------|----------------------------------------------------------------|
| Docker                       | 29.1.5 (build `0e6fee6`)                                       |
| Docker Compose               | v5.0.2                                                         |
| Хост-ОС                      | Ubuntu 24.04.3 LTS, kernel 6.17.0-23-generic                   |
| Архитектура                  | x86_64                                                          |
| PostgreSQL (контейнер)       | postgres:16-alpine                                              |
| XRay (контейнер)             | teddysun/xray:latest → Xray 26.5.9 (`1bdb488`, `go1.26.3`)      |
| Backend (контейнер)          | golang:1.22-alpine, бинарь `-s -w -trimpath`                    |
| Frontend (контейнер)         | node:20-alpine, Vite 5.4 dev-сервер                             |

Итог прогона: **`✅ Стенд готов к защите`** (вывод `e2e-final.sh`).

> Скриншоты сценариев тестирования: см. раздел
> [11](#11-маппинг-скриншотов-на-подразделы).

---

## 10. Известные ограничения

Эти ограничения зафиксированы намеренно — стенд демонстрационный,
для прода они становятся направлениями развития (Заключение ВКР):

1. **MFA не реализована** (TOTP/WebAuthn) — реализовано только
   парольное прохождение; для прода требуется второй фактор.
2. **LDAP/AD-интеграция отсутствует** — пользователи живут в локальной
   БД, в корп. контуре требуется federation.
3. **Управление XRay — через `config.json`, не через gRPC** — даёт
   ~1 сек downtime на reload; направление развития:
   `HandlerService.AlterInbound`.
4. **In-place truncate-write вместо транзакционной записи** —
   приемлемо для стенда, в проде лучше двойной буфер + symlink swap
   или прямой gRPC.
5. **Кластеризация не поддерживается** — стенд однонодовый, нет
   репликации Postgres, нет HA-балансировки XRay.
6. **Эндпоинт `GET /access-requests` для роли `user` возвращает 403**
   вместо фильтрованного списка собственных заявок (обнаружено при
   автоматической съёмке скриншотов). Направление развития в рамках
   ВКР: дописать `WHERE user_id = current_user` для роли `user`.

### WireGuard-policy

В тексте отчёта **WireGuard упоминается только в списке литературы** —
как изученная альтернатива. В Основной части и Главе 4 ВКР речь идёт
исключительно о **VLESS + Reality + XTLS-Vision** на **XRay-core**.
Не выстраивать нарратив «было WG → стало XRay», на стенде WG никогда
не разворачивался.

---

## 11. Маппинг скриншотов на подразделы

Все 13 PNG лежат в `docs/screenshots/`. Разрешение 1920×1080,
viewport браузера 1920×1080, формат — fullPage:false (видимая
область). Размеры от 55 КБ до 298 КБ.

| Имя файла                       | Что на скриншоте                                                                                       | Подраздел отчёта | Подпись для Word                                       |
|---------------------------------|---------------------------------------------------------------------------------------------------------|------------------|--------------------------------------------------------|
| `01-login.png`                  | Login-экран с введённым `admin`/`admin`, gradient-фон                                                  | 2.6              | Рисунок 2.6.1 — Экран авторизации                       |
| `02-users-list.png`             | `/users` — таблица из 3 пользователей (admin, manager1, user1)                                          | 2.6              | Рисунок 2.6.2 — Управление пользователями              |
| `03-create-user.png`            | Dialog «Новый пользователь» с заполненными полями (manager1)                                            | 2.6              | Рисунок 2.6.3 — Создание пользователя                   |
| `04-access-requests.png`        | `/access-requests` под manager1: одна строка `status=pending` от user1, purpose «доступ к 1С»          | 2.6, 2.7         | Рисунок 2.6.4 — Список заявок на доступ                 |
| `05-approve-confirm.png`        | (под manager1) ConfirmDialog «Согласовать заявку?»                                                      | 2.6, 2.7         | Рисунок 2.6.5 — Согласование заявки                     |
| `06-clients-list.png`           | (под admin) `/clients`: одна строка с active клиентом для user1                                         | 2.4, 2.6         | Рисунок 2.4.1 — Список VLESS-клиентов                   |
| `07-issue-client.png`           | Dialog «Выпустить VLESS-клиента» с выбранным user1 в Dropdown                                          | 2.4, 2.6         | Рисунок 2.4.2 — Выпуск VLESS-клиента                    |
| `08-qr-dialog.png`              | Модалка после выпуска: QR + `vless://...` в Textarea + кнопка «Скопировать»                            | 2.4, 2.6         | Рисунок 2.4.3 — QR и subscription URL                   |
| `09-my-client.png`              | (под user1) `/my-client`: QR + URL + ссылки на v2rayN/NekoBox/Hiddify                                  | 2.4, 2.6         | Рисунок 2.4.4 — Личный кабинет пользователя             |
| `10-audit-list.png`             | `/audit` под admin: события `login_success`, `user_created`, `access_*`, `client_created`              | 2.5, 2.6         | Рисунок 2.5.1 — Журнал событий                          |
| `11-audit-detail.png`           | Dialog «Детали события» с JSON для `client_created` (client_id, client_uuid, email)                    | 2.5              | Рисунок 2.5.2 — Детали события `client_created`         |
| `12-revoke-confirm.png`         | ConfirmDialog «Отозвать VLESS-клиента для user1?»                                                      | 2.4, 2.6         | Рисунок 2.4.5 — Подтверждение отзыва клиента            |
| `13-audit-after-revoke.png`     | `/audit` после отзыва: вверху списка `client_revoked` со свежим event_time                              | 2.4, 2.5, 2.7    | Рисунок 2.5.3 — Журнал после отзыва клиента             |

### Опциональные скриншоты (для Приложений / Введения ВКР)

| Имя файла                          | Что снимать                                                                       | Когда нужны                       |
|------------------------------------|------------------------------------------------------------------------------------|-----------------------------------|
| `14-v2rayn-import.png`             | Скриншот импорта URL в v2rayN/Hiddify на телефоне или ПК                          | Если идёт демо внешнего клиента   |
| `15-v2rayn-connected.png`          | Состояние «connected» в VPN-клиенте                                                | Подтверждение работающего туннеля |
| `16-db-schema-pgadmin.png`         | (необязательно) Структура БД в pgAdmin/DBeaver                                     | Можно заменить mermaid из 17.3   |

### Технические требования к снимкам

- Формат: **PNG**, не JPG.
- Разрешение экрана ≥ 1920×1080, F11 (без панелей закладок).
- Имена файлов: только латиница, цифры, дефисы, **точно** как в
  таблице.
- Без замазывания `admin/admin` — это учётка-демо, не секрет.
- Если случайно попадает приватный ключ Reality — замазать. Публичный
  ключ показывать можно.

---

## 12. Маппинг листингов на Приложение А

Содержимое `docs/listings/` — выдержки исходного кода для Приложения
А отчёта и Главы 4 ВКР. Полные тексты приведены в разделе
[18](#18-полные-тексты-листингов-кода).

Рекомендации по оформлению:

- Шрифт **Liberation Mono / Consolas 10 pt**, межстрочный 1,0.
- Заголовок над листингом: «Приложение N. Листинг M. \<имя файла\>».
- Если листинг > 80 строк — разбить на 2 страницы.

| Номер | Имя файла                       | Что иллюстрирует                                      | Подраздел отчёта    | Строк |
|-------|----------------------------------|--------------------------------------------------------|---------------------|-------|
| А.1   | `01-docker-compose.yml`          | Композиция 4 контейнеров                              | 2.1, 2.7            | 67    |
| А.2   | `02-migration-users.sql`         | Схема users + roles                                   | 2.2                 | 37    |
| А.3   | `03-sqlc-query-users.sql`        | Запросы sqlc для users                                | 2.2, 2.3            | 39    |
| А.4   | `04-argon2.go`                   | Хеширование паролей (Argon2id PHC)                   | 2.3                 | 77    |
| А.5   | `05-jwt-middleware.go`           | JWT-аутентификация и RBAC                             | 2.3                 | 79    |
| А.6   | `06-xray-config-manager.go`      | Управление XRay: конфиг-менеджер (in-place TW)       | 2.4                 | 181   |
| А.7   | `07-xray-reload.go`              | Reload через `docker.sock`                            | 2.4                 | 56    |
| А.8   | `08-xray-subscription.go`        | Subscription URL для VLESS+Reality                    | 2.4                 | 37    |
| А.9   | `09-xray-service-issue.go`       | Оркестрация выпуска клиента                           | 2.4                 | 62    |
| А.10  | `10-audit-service.go`            | Журнал событий (fail-soft audit)                      | 2.5                 | 69    |
| А.11  | `11-handler-xray.go`             | REST API для управления клиентами                     | 2.3, 2.4            | 193   |
| А.12  | `12-auth-store.ts`               | Frontend: Pinia auth store                            | 2.6                 | 70    |
| А.13  | `13-api-client.ts`               | Axios-клиент и интерсепторы                           | 2.6                 | 32    |
| А.14  | `14-login-view.vue`              | Экран входа                                           | 2.6                 | 56    |
| А.15  | `15-clients-view.vue`            | Экран управления VLESS-клиентами                      | 2.6                 | 162   |

Итого: ~1200 строк кода. На приложения вынести **выборочно** —
целесообразно взять А.4, А.6, А.7, А.8, А.9, А.10, А.11, А.15
(ключевые для технической новизны), а А.12–А.14 оставить для
упоминания в тексте без полного листинга.

---

## 13. Структура репозитория

Реальное дерево, собранное `find ... -maxdepth 3`. Подписи справа —
ручные пояснения для отчёта.

```
corp_secured_network_stand/
├── README.md                          # описание стенда (вход для приёма)
├── LICENSE
├── Makefile                           # цели up/down/psql/migrate-up/e2e-step*/e2e-final
├── docker-compose.yml                 # 4 сервиса: postgres, xray, backend, frontend
├── Dockerfile.backend                 # multi-stage: golang:1.22-alpine → runtime с goose
├── Dockerfile.frontend                # node:20-alpine + Vite dev-сервер
├── go.mod                             # Go-зависимости (Fiber, pgx, goose, jwt, ...)
├── sqlc.yaml                          # конфиг генератора sqlc
├── .env.example                       # шаблон env-переменных (см. ENV-REFERENCE.md)
├── 04_STAND_DESIGN.md                 # ТЗ на стенд (artifact-история)
│
├── cmd/
│   └── server/
│       └── main.go                    # точка входа: загрузка config, миграции, DI Fiber-app
│
├── internal/
│   ├── config/
│   │   └── config.go                  # парсинг env в типизированный struct
│   ├── domain/
│   │   ├── access.go                  # DTO для access_requests
│   │   ├── audit.go                   # DTO для audit_log
│   │   ├── auth.go                    # DTO login/logout
│   │   ├── helpers.go                 # PgText/PgUUID-конвертеры
│   │   ├── policy.go                  # DTO policies
│   │   ├── user.go                    # DTO users (без password_hash)
│   │   └── xray.go                    # DTO xray_clients
│   ├── handlers/                      # HTTP-обработчики Fiber
│   │   ├── access.go
│   │   ├── audit.go
│   │   ├── auth.go
│   │   ├── errors.go                  # унификация ответов на ошибки
│   │   ├── policies.go
│   │   ├── router.go                  # маршрутизатор всех групп (24 эндпоинта)
│   │   ├── users.go
│   │   └── xray.go                    # issue/revoke/url/qr/list/me
│   ├── middleware/
│   │   ├── cors.go                    # CORS для dev (vite ↔ backend)
│   │   ├── jwt.go                     # парс Authorization Bearer, кладёт claims в Locals
│   │   └── logger.go                  # slog access-log
│   ├── repository/
│   │   ├── queries/                   # SQL-запросы для sqlc (исходники, 30 named queries)
│   │   │   ├── users.sql
│   │   │   ├── policies.sql
│   │   │   ├── access_requests.sql
│   │   │   ├── xray_clients.sql
│   │   │   └── audit.sql
│   │   └── db/                        # сгенерированный sqlc код (read-only, ~1058 LOC)
│   └── services/
│       ├── audit.go                   # AuditService.Log() — fail-soft, event_id = evt-YYYY-NNNNNN
│       ├── seed.go                    # сидер: создаёт admin/admin при пустой БД
│       ├── auth/
│       │   ├── password.go            # Argon2id (OWASP 2024: t=1, m=64MiB, p=4)
│       │   └── jwt.go                 # JWTService.Generate/Parse, HS256, TTL=24h
│       └── xray/
│           ├── config.go              # ConfigManager: AddClient/RemoveClient под Mutex, in-place truncate-write
│           ├── reload.go              # Reloader: restart контейнера через unix-сокет docker
│           ├── service.go             # высокоуровневая оркестрация Issue/Revoke + rollback
│           ├── subscription.go        # BuildVlessURL — собирает vless://... строку
│           └── qr.go                  # PNG-QR через skip2/go-qrcode
│
├── migrations/                        # goose-миграции (встроены через //go:embed)
│   ├── embed.go
│   ├── 001_init.sql                   # pgcrypto, update_updated_at_column, audit_seq
│   ├── 002_users_roles.sql            # roles, policies, users + триггер updated_at
│   ├── 003_access_requests.sql        # access_requests + индекс по status,created_at
│   ├── 004_xray_clients.sql           # xray_clients + индекс по user_id
│   └── 005_audit_log.sql              # audit_log + 3 индекса (event_time, event_type, target_user)
│
├── frontend/                          # Vue 3 SPA
│   ├── package.json                   # зависимости (см. раздел 16)
│   ├── tsconfig.json
│   ├── vite.config.ts                 # proxy /api/v1 → http://backend:8080
│   └── src/
│       ├── App.vue                    # корневой компонент с RouterView
│       ├── main.ts                    # bootstrap: pinia, router, PrimeVue/Aura, Tailwind
│       ├── api/
│       │   ├── client.ts              # axios + interceptors (JWT, 401→logout)
│       │   └── index.ts               # типизированные функции запросов
│       ├── stores/
│       │   └── auth.ts                # Pinia: token, user, hydrate из localStorage
│       ├── router/
│       │   └── index.ts               # маршруты + гварды requiresAuth/roles
│       ├── layouts/
│       │   ├── AppLayout.vue          # каркас с сайдбаром
│       │   └── AuthLayout.vue         # gradient-фон для /login
│       ├── components/
│       │   └── AppSidebar.vue         # навигация (фильтр по role)
│       ├── types/
│       │   └── api.ts                 # TypeScript-интерфейсы под DTO бэка
│       └── views/                     # 9 страниц (см. раздел 8)
│           ├── LoginView.vue
│           ├── UsersView.vue
│           ├── AccessRequestsView.vue
│           ├── PoliciesView.vue
│           ├── XrayClientsView.vue
│           ├── MyClientView.vue
│           ├── AuditView.vue
│           ├── ForbiddenView.vue
│           └── NotFoundView.vue
│
├── xray/
│   ├── config.json                    # шаблон inbounds[0] (VLESS+Reality), clients=[] на старте
│   ├── entrypoint.sh                  # подставляет XRAY_REALITY_PRIVATE_KEY в config
│   └── README.md                      # как сгенерировать пару ключей
│
├── scripts/                           # e2e-сценарии (см. раздел 9)
│   ├── e2e-step3.sh
│   ├── e2e-step4.sh
│   ├── e2e-step5.sh
│   └── e2e-final.sh
│
└── docs/                              # документация для отчёта/ВКР
    ├── architecture.md                # компонентная диаграмма (mermaid)
    ├── network-diagram.md             # сетевая схема
    ├── db-schema.md                   # ER-диаграмма (mermaid)
    ├── api.md                         # полная таблица REST API
    ├── sequence-issue.md              # sequence-диаграмма выпуска VLESS
    ├── sequence-revoke.md             # sequence-диаграмма отзыва
    ├── demo-video-script.md           # сценарий для демо-видео
    ├── listings/                      # 15 листингов для приложений отчёта
    │   ├── README.md
    │   └── 01..15-*.{yml,sql,go,ts,vue}
    ├── screenshots/                   # 13 скриншотов веб-интерфейса
    │   └── README.md
    └── report-materials/              # пакет файлов-источников для PK
        ├── BRIEFING.md
        ├── ENV-REFERENCE.md
        ├── MIGRATIONS-SUMMARY.md
        ├── DEPENDENCIES.md
        ├── E2E-RESULTS.md
        ├── FILE-TREE.md
        └── UPLOAD-INDEX.md
```

### Каталоги, исключённые из дерева

- `.git/` — историю смотреть через `git log`.
- `frontend/node_modules/` — устанавливается `npm install` (см.
  `Dockerfile.frontend`).
- `bin/`, `dist/` — артефакты сборки, в репо не коммитятся.
- `internal/repository/db/*.go` — сгенерированный sqlc-код,
  read-only, в листинги отчёта не выносится.

---

## 14. Окружение (env-переменные)

Все переменные читаются из `.env` (Docker Compose загружает через
`env_file`). Шаблон — `.env.example`.

| Переменная                 | Назначение                                                         | Пример значения                                                              | Подсистема |
|----------------------------|--------------------------------------------------------------------|------------------------------------------------------------------------------|------------|
| `POSTGRES_USER`            | Имя суперпользователя БД при первом старте контейнера              | `postgres`                                                                   | БД |
| `POSTGRES_PASSWORD`        | Пароль суперпользователя БД                                        | `postgres`                                                                   | БД |
| `POSTGRES_DB`              | Имя создаваемой базы данных                                        | `vpn_admin`                                                                  | БД |
| `DATABASE_URL`             | DSN, по которому бэкенд подключается к Postgres                    | `postgres://postgres:postgres@postgres:5432/vpn_admin?sslmode=disable`        | бэк |
| `JWT_SECRET`               | Секрет для HMAC-SHA256 подписи JWT (минимум 32 символа)            | `change-me-in-prod-min-32-chars-please-1234567`                              | JWT |
| `JWT_TTL_HOURS`            | Время жизни выпускаемых JWT в часах                                | `24`                                                                         | JWT |
| `XRAY_CONFIG_PATH`         | Путь к `config.json` внутри backend-контейнера                     | `/etc/xray/config.json`                                                      | XRay |
| `XRAY_CONTAINER_NAME`      | Имя контейнера XRay, которое бэк дёргает через Docker API          | `xray`                                                                       | XRay |
| `XRAY_DOCKER_SOCK`         | Путь к unix-сокету Docker внутри backend-контейнера (read-only)    | `/var/run/docker.sock`                                                       | Docker |
| `XRAY_REALITY_PRIVATE_KEY` | Приватный ключ Reality (x25519). Перегенерируется `xray x25519`    | `UJlbBKjk93GxXqQO0pOQ5sH1c0xN4mZJZN1mF9R8aF0` (placeholder, не прод-секрет)   | XRay |
| `XRAY_REALITY_PUBLIC_KEY`  | Парный публичный ключ Reality (отдаётся клиенту в `pbk=...`)       | `Hc7fLDk1zVnW8hLh0OPzVZP6h1JZ5pP3rTzWuYqQXG8`                                | XRay |
| `XRAY_SERVER_HOST`         | Хост, который зашивается в subscription URL                        | `127.0.0.1`                                                                  | XRay |
| `XRAY_SERVER_PORT`         | Порт VLESS-сервера (`inbounds[0].port` в `config.json`)            | `8443`                                                                       | XRay |
| `XRAY_SNI`                 | SNI «реального» сайта-донора для Reality                           | `www.microsoft.com`                                                          | XRay |
| `XRAY_SHORT_ID`            | `shortId` Reality (может быть пустой строкой)                      | (пусто)                                                                      | XRay |

### Замечания

- Файл `.env` не коммитится (см. `.gitignore`).
- `.env.example` содержит placeholder-значения ключей Reality. **Перед
  развёртыванием в любой реальной среде ключи обязательно
  перегенерируются** командой
  `docker run --rm teddysun/xray xray x25519`.
- `JWT_SECRET` в проде должен подаваться через системы
  секрет-менеджмента (Vault, AWS Secrets Manager, sealed-secrets), а
  не через `.env`.
- Docker socket монтируется в backend **read-only**
  (`/var/run/docker.sock:/var/run/docker.sock:ro` в
  `docker-compose.yml`) — бэк может только дёргать API, не
  модифицировать состояние демона целиком.

---

## 15. Миграции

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

### Особенности

- `audit_seq` создаётся в первой миграции — нужна для генерации
  `event_id` формата `evt-YYYY-NNNNNN`
  (`internal/services/audit.go:42`,
  `internal/repository/queries/audit.sql:29`).
- `update_updated_at_column()` — generic-функция, повторно
  применяется только к `users` (других таблиц с `updated_at` в стенде
  нет).
- Все `_id` пользователей — `UUID` с `DEFAULT gen_random_uuid()`
  (`pgcrypto`); численные суррогатные ключи остались только для
  справочников `roles` и `policies`.
- В каждой миграции прописан `-- +goose Down` — миграции обратимые,
  стенд можно «откатить» через `make migrate-down`.
- Reverse-порядок DROP'ов в `Down` соблюдён (сначала индексы, потом
  таблицы) — `goose` это не делает автоматически, написано вручную.

---

## 16. Зависимости

Все версии — реальные, взятые из `go.mod`, `frontend/package.json`,
`docker-compose.yml`, `Dockerfile.backend`, `Dockerfile.frontend` и
`docker compose exec xray xray version`.

### Backend (Go)

Module: `corp_secured_network_stand`. Версия языка — `go 1.22`.
Прямые зависимости (`require` без `// indirect`):

| Пакет                                      | Версия                                | Назначение в проекте |
|--------------------------------------------|----------------------------------------|----------------------|
| `github.com/gofiber/fiber/v2`              | v2.52.5                               | HTTP-фреймворк (роутер, middleware, Ctx) |
| `github.com/golang-jwt/jwt/v5`             | v5.2.1                                | Выдача и проверка JWT (HS256) |
| `github.com/google/uuid`                   | v1.6.0                                | UUID-v4 для users.id, xray_clients.client_uuid и др. |
| `github.com/jackc/pgx/v5`                  | v5.7.1                                | Драйвер PostgreSQL (стандарт под sqlc) |
| `github.com/joho/godotenv`                 | v1.5.1                                | Загрузка `.env` (при локальном запуске вне Docker) |
| `github.com/pressly/goose/v3`              | v3.22.1                               | Миграции SQL (накатываются на старте бэкенда) |
| `github.com/skip2/go-qrcode`               | v0.0.0-20200617195104-da1b6568686e    | Рендеринг QR-PNG для subscription URL |
| `golang.org/x/crypto`                      | v0.27.0                               | Argon2id хеширование паролей (`x/crypto/argon2`) |

**Внешний инструмент (вне `go.mod`)**: `sqlc` — запускается через
`docker run --rm sqlc/sqlc generate` (см. `make sqlc-gen`),
сгенерированный код лежит в `internal/repository/db/` и не редактируется
вручную.

### Frontend (npm)

Стек на TypeScript, сборка через Vite. Из `frontend/package.json`:

| Пакет                          | Версия     | Назначение                                  |
|--------------------------------|------------|----------------------------------------------|
| **dependencies**               |            |                                              |
| `vue`                          | ^3.5.12    | Фреймворк UI                                 |
| `vue-router`                   | ^4.4.5     | SPA-роутинг + гварды по ролям                |
| `pinia`                        | ^2.2.4     | Стейт-менеджер (auth store с hydrate из localStorage) |
| `axios`                        | ^1.7.7     | HTTP-клиент с request/response-interceptor для JWT |
| `primevue`                     | ^4.1.1     | UI-компоненты (Button, DataTable, Dialog, Dropdown, Tag, ...) |
| `@primevue/themes`             | ^4.1.1     | Тема Aura для PrimeVue                       |
| `primeicons`                   | ^7.0.0     | Иконки PrimeVue                              |
| **devDependencies**            |            |                                              |
| `vite`                         | ^5.4.10    | Dev-сервер + сборщик                          |
| `@vitejs/plugin-vue`           | ^5.1.4     | Поддержка `.vue` в Vite                       |
| `typescript`                   | ^5.6.3     | Язык                                          |
| `vue-tsc`                      | ^2.1.10    | Type-check для `.vue`                         |
| `tailwindcss`                  | ^3.4.14    | Утилитарные стили                             |
| `tailwindcss-primeui`          | ^0.3.4     | Интеграция Tailwind ↔ PrimeVue                |
| `postcss`                      | ^8.4.47    | Постпроцессор CSS                             |
| `autoprefixer`                 | ^10.4.20   | Vendor-префиксы CSS                           |

### Инфраструктура

| Компонент          | Источник                  | Версия (фактическая на стенде)                    |
|--------------------|---------------------------|----------------------------------------------------|
| PostgreSQL         | `postgres:16-alpine`      | 16 (alpine-вариант)                                |
| XRay-core          | `teddysun/xray:latest`    | Xray 26.5.9 (commit `1bdb488`, собран `go1.26.3`)  |
| Node (frontend)    | `node:20-alpine`          | 20 (alpine-вариант)                                |
| Go (backend build) | `golang:1.22-alpine`      | 1.22                                               |
| Docker             | системный                 | 29.1.5 (build `0e6fee6`)                           |
| Docker Compose     | системный                 | v5.0.2                                             |
| Хост-ОС            | стенд                      | Ubuntu 24.04.3 LTS, kernel 6.17                   |

### Линковка между бэкендом и инфраструктурой

- Доступ к Docker daemon — через unix-сокет, монтируемый в backend
  как **read-only** (`/var/run/docker.sock:/var/run/docker.sock:ro` в
  `docker-compose.yml`). Бэк использует только `POST
  /containers/{id}/restart`.
- `xray/config.json` монтируется в backend как **rw**, чтобы
  `ConfigManager` мог переписывать `inbounds[0].settings.clients`
  через `os.OpenFile(... O_WRONLY|O_TRUNC ...)`.

---

## 17. Диаграммы (mermaid)

### 17.1 Компонентная диаграмма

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

Расшифровка компонентов:

| Компонент           | Технология                    | Роль                                                                 |
|---------------------|-------------------------------|----------------------------------------------------------------------|
| **Frontend SPA**    | Vue 3, Pinia, PrimeVue, Vite  | UI для всех ролей. JWT хранит в `localStorage`. Все HTTP идут на `/api/v1` через Vite-proxy. |
| **Backend API**     | Go 1.22, Fiber v2, slog       | REST-сервис: auth, users, access-requests, xray, policies, audit. JWT HS256. |
| **PostgreSQL 16**   | pgx/v5 + sqlc + goose         | Хранение users, roles, policies, access_requests, xray_clients, audit_log. |
| **XRay-core**       | teddysun/xray                 | VLESS + Reality сервер. Перечитывает `config.json` при рестарте контейнера. |
| **Docker socket**   | `/var/run/docker.sock`        | Канал управления XRay: бэк дёргает HTTP `POST /containers/xray/restart` через unix-socket. |

### 17.2 Сетевая схема

```mermaid
graph TB
    subgraph Host["Хост-машина (laptop / сервер)"]
        subgraph Docker["Docker-сеть corp_secured_network_stand_default"]
            FE["frontend<br/>vite :5173"]
            BE["backend<br/>fiber :8080"]
            DB[("postgres :5432")]
            XR["xray<br/>:8443"]
        end
    end
    subgraph External["Внешние"]
        Admin[Браузер админа]
        User[Браузер сотрудника]
        Phone[Телефон с Hiddify]
    end

    Admin -->|TCP :5173| FE
    User -->|TCP :5173| FE
    FE -->|proxy /api| BE
    BE --> DB
    BE -->|"write config.json (bind-mount)"| XR
    BE -.->|docker.sock restart| XR
    Phone -->|"VLESS+Reality :8443"| XR
```

**Открытые порты (на хосте)**:

| Порт | Сервис    | Протокол | Доступ                                                                 |
|------|-----------|----------|------------------------------------------------------------------------|
| 5173 | frontend  | HTTP     | Браузеры всех ролей (UI стенда)                                        |
| 8080 | backend   | HTTP     | Используется фронтом через proxy; снаружи нужен только для curl/тестов |
| 5432 | postgres  | TCP      | Локальный доступ к БД (для отладки/psql/DBeaver)                       |
| 8443 | xray      | TCP      | Входящий VLESS+Reality для конечных VPN-клиентов                       |

**Bind-mount-ы**:

- `./xray/config.json` ↔ `/etc/xray/config.json` (rw) — общий для
  backend и xray.
- `./frontend` ↔ `/app` + анонимный `/app/node_modules` — dev-режим с
  HMR.
- `/var/run/docker.sock` ↔ `/var/run/docker.sock` (ro) — только в
  backend.
- Volume `pg_data` — данные PostgreSQL.

**Замечания по безопасности**:

- `docker.sock` смонтирован в backend-контейнер. На стенде допустимо,
  в проде следует заменить на socket-proxy
  (`tecnativa/docker-socket-proxy` с whitelist `POST
  /containers/.../restart`).
- HTTP, не HTTPS. Для прода — frontdoor с TLS (nginx/Traefik) перед
  backend и vite/Nginx со статикой.
- В целевой архитектуре конечные VPN-клиенты подключаются к XRay по
  внешнему IP сервера, не к `127.0.0.1`. Параметр `XRAY_SERVER_HOST`
  меняется в `.env` перед раздачей URL.

### 17.3 ER-диаграмма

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

### 17.4 Sequence — выпуск VLESS-клиента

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

**Ключевые гарантии**:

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

### 17.5 Sequence — отзыв VLESS-клиента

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

**Эффект для конечного клиента**:

- В `xray/config.json` элемент с `client_uuid` исчезает мгновенно
  после записи бэком. Активные TCP-соединения сбрасываются при
  рестарте XRay (≈1 сек downtime для всех клиентов на этом inbound).
- Subscription URL по старому токену становится недоступен
  (`/sub/:token` → 404), приложения с авто-обновлением подписки
  потеряют конфигурацию.
- Запись в БД остаётся — это нужно для аудита и истории. Удаление
  никогда не выполняется (журнал и связи иммутабельны).

---

## 18. Полные тексты листингов кода

Здесь приведены полные тексты всех 15 листингов в том виде, как они
лежат в `docs/listings/`. На приложения отчёта вынести **выборочно**
(см. рекомендации в разделе [12](#12-маппинг-листингов-на-приложение-а)).

### Листинг А.1 — `01-docker-compose.yml`

```yaml
services:
  postgres:
    image: postgres:16-alpine
    container_name: csns_postgres
    restart: unless-stopped
    environment:
      POSTGRES_USER: ${POSTGRES_USER:-vpn}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-vpn}
      POSTGRES_DB: ${POSTGRES_DB:-vpn}
    ports:
      - "5432:5432"
    volumes:
      - pg_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER:-vpn} -d ${POSTGRES_DB:-vpn}"]
      interval: 5s
      timeout: 5s
      retries: 10

  xray:
    image: teddysun/xray:latest
    container_name: xray
    restart: unless-stopped
    environment:
      XRAY_REALITY_PRIVATE_KEY: ${XRAY_REALITY_PRIVATE_KEY}
    ports:
      - "8443:8443"
    volumes:
      - ./xray/config.json:/etc/xray/config.json:rw
      - ./xray/entrypoint.sh:/usr/local/bin/csns-entrypoint.sh:ro
    entrypoint: ["/bin/sh", "/usr/local/bin/csns-entrypoint.sh"]

  backend:
    build:
      context: .
      dockerfile: Dockerfile.backend
    container_name: csns_backend
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
      xray:
        condition: service_started
    env_file:
      - .env
    ports:
      - "8080:8080"
    volumes:
      - ./xray/config.json:/etc/xray/config.json:rw
      - /var/run/docker.sock:/var/run/docker.sock:ro

  frontend:
    build:
      context: .
      dockerfile: Dockerfile.frontend
    container_name: csns_frontend
    restart: unless-stopped
    depends_on:
      - backend
    ports:
      - "5173:5173"
    volumes:
      - ./frontend:/app
      - /app/node_modules

volumes:
  pg_data:
```

### Листинг А.2 — `02-migration-users.sql`

```sql
-- +goose Up
CREATE TABLE roles (
    id          SERIAL PRIMARY KEY,
    name        TEXT UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE policies (
    id               SERIAL PRIMARY KEY,
    name             TEXT NOT NULL,
    allowed_networks JSONB NOT NULL DEFAULT '[]'::jsonb,
    description      TEXT
);

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username      TEXT UNIQUE NOT NULL,
    email         TEXT,
    password_hash TEXT NOT NULL,
    role_id       INTEGER REFERENCES roles(id),
    department    TEXT,
    status        TEXT NOT NULL DEFAULT 'active'
                  CHECK (status IN ('active', 'suspended', 'revoked')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS policies;
DROP TABLE IF EXISTS roles;
```

### Листинг А.3 — `03-sqlc-query-users.sql`

```sql
-- name: CreateUser :one
INSERT INTO users (username, email, password_hash, role_id, department, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: ListUsers :many
SELECT
    u.id,
    u.username,
    u.email,
    r.name AS role_name,
    u.department,
    u.status,
    u.created_at
FROM users u
LEFT JOIN roles r ON u.role_id = r.id
ORDER BY u.created_at DESC;

-- name: UpdateUserStatus :exec
UPDATE users SET status = $2 WHERE id = $1;

-- name: CreateRole :one
INSERT INTO roles (name, description) VALUES ($1, $2)
RETURNING *;

-- name: GetRoleByName :one
SELECT * FROM roles WHERE name = $1;

-- name: GetRoleByID :one
SELECT * FROM roles WHERE id = $1;

-- name: ListRoles :many
SELECT * FROM roles ORDER BY id;
```

### Листинг А.4 — `04-argon2.go`

```go
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// OWASP 2024 параметры для Argon2id.
const (
	argonTime    uint32 = 1
	argonMemory  uint32 = 64 * 1024
	argonThreads uint8  = 4
	argonKeyLen  uint32 = 32
	argonSaltLen        = 16
)

var (
	ErrInvalidHash         = errors.New("invalid encoded hash")
	ErrIncompatibleVersion = errors.New("incompatible argon2 version")
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	encoded := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonTime,
		argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
	return encoded, nil
}

func VerifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, ErrInvalidHash
	}
	if version != argon2.Version {
		return false, ErrIncompatibleVersion
	}

	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHash
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidHash
	}

	actual := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(expected)))
	return subtle.ConstantTimeCompare(expected, actual) == 1, nil
}
```

### Листинг А.5 — `05-jwt-middleware.go`

```go
package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services/auth"
)

const (
	localsUser   = "user"
	localsRole   = "role"
	localsClaims = "claims"
)

func JWTAuth(svc *auth.JWTService, q *db.Queries) fiber.Handler {
	return func(c *fiber.Ctx) error {
		hdr := c.Get("Authorization")
		if hdr == "" || !strings.HasPrefix(hdr, "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "missing or malformed Authorization header")
		}
		raw := strings.TrimSpace(strings.TrimPrefix(hdr, "Bearer "))
		if raw == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "empty bearer token")
		}

		claims, err := svc.Parse(raw)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token subject")
		}

		user, err := q.GetUserByID(c.Context(), userID)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "user not found")
		}
		if user.Status != "active" {
			return fiber.NewError(fiber.StatusUnauthorized, "user not active")
		}

		c.Locals(localsUser, &user)
		c.Locals(localsRole, claims.Role)
		c.Locals(localsClaims, claims)
		return c.Next()
	}
}

func RequireRole(allowed ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := CurrentRole(c)
		for _, a := range allowed {
			if a == role {
				return c.Next()
			}
		}
		return fiber.NewError(fiber.StatusForbidden, "insufficient role")
	}
}

func CurrentUser(c *fiber.Ctx) *db.User {
	if v, ok := c.Locals(localsUser).(*db.User); ok {
		return v
	}
	return nil
}

func CurrentRole(c *fiber.Ctx) string {
	if v, ok := c.Locals(localsRole).(string); ok {
		return v
	}
	return ""
}
```

### Листинг А.6 — `06-xray-config-manager.go`

```go
package xray

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
)

type ClientEntry struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Flow  string `json:"flow"`
}

type ConfigManager struct {
	path string
	mu   sync.Mutex
	log  *slog.Logger
}

func NewConfigManager(path string, log *slog.Logger) *ConfigManager {
	return &ConfigManager{path: path, log: log}
}

func (m *ConfigManager) AddClient(c ClientEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.modify(func(clients []any) ([]any, error) {
		for _, raw := range clients {
			if obj, ok := raw.(map[string]any); ok {
				if id, _ := obj["id"].(string); id == c.ID {
					return nil, fmt.Errorf("client %s already in config", c.ID)
				}
			}
		}
		clients = append(clients, map[string]any{
			"id":    c.ID,
			"email": c.Email,
			"flow":  c.Flow,
		})
		return clients, nil
	})
}

func (m *ConfigManager) RemoveClientByID(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.modify(func(clients []any) ([]any, error) {
		out := make([]any, 0, len(clients))
		removed := false
		for _, raw := range clients {
			obj, ok := raw.(map[string]any)
			if !ok {
				out = append(out, raw)
				continue
			}
			if s, _ := obj["id"].(string); s == id {
				removed = true
				continue
			}
			out = append(out, raw)
		}
		if !removed {
			return nil, fmt.Errorf("client %s not found in config", id)
		}
		return out, nil
	})
}

func (m *ConfigManager) ListClients() ([]ClientEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	clients, _, err := m.readClients()
	if err != nil {
		return nil, err
	}
	out := make([]ClientEntry, 0, len(clients))
	for _, raw := range clients {
		obj, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		id, _ := obj["id"].(string)
		email, _ := obj["email"].(string)
		flow, _ := obj["flow"].(string)
		out = append(out, ClientEntry{ID: id, Email: email, Flow: flow})
	}
	return out, nil
}

func (m *ConfigManager) HasClient(id string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	clients, _, err := m.readClients()
	if err != nil {
		return false, err
	}
	for _, raw := range clients {
		obj, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if s, _ := obj["id"].(string); s == id {
			return true, nil
		}
	}
	return false, nil
}

func (m *ConfigManager) readClients() ([]any, map[string]any, error) {
	raw, err := os.ReadFile(m.path)
	if err != nil {
		return nil, nil, err
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, nil, fmt.Errorf("xray config: %w", err)
	}
	inbounds, ok := root["inbounds"].([]any)
	if !ok || len(inbounds) == 0 {
		return nil, nil, errors.New("xray config: invalid structure (inbounds)")
	}
	inb0, ok := inbounds[0].(map[string]any)
	if !ok {
		return nil, nil, errors.New("xray config: invalid structure (inbounds[0])")
	}
	settings, ok := inb0["settings"].(map[string]any)
	if !ok {
		return nil, nil, errors.New("xray config: invalid structure (settings)")
	}
	clients, _ := settings["clients"].([]any)
	if clients == nil {
		clients = []any{}
	}
	return clients, root, nil
}

func (m *ConfigManager) modify(fn func([]any) ([]any, error)) error {
	clients, root, err := m.readClients()
	if err != nil {
		return err
	}
	newClients, err := fn(clients)
	if err != nil {
		return err
	}

	inbounds := root["inbounds"].([]any)
	inb0 := inbounds[0].(map[string]any)
	settings := inb0["settings"].(map[string]any)
	settings["clients"] = newClients

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}

	// WHY: config.json — bind-mounted single file, os.Rename упирается
	// в "device or resource busy". Пишем in-place под mu, фактическая
	// атомарность не нужна (внешних читателей нет, XRay читает после restart).
	f, err := os.OpenFile(m.path, os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(out); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	m.log.Info("xray config updated", "path", m.path, "clients", len(newClients))
	return nil
}
```

### Листинг А.7 — `07-xray-reload.go`

```go
package xray

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type Reloader struct {
	socketPath    string
	containerName string
	client        *http.Client
	log           *slog.Logger
}

func NewReloader(socketPath, containerName string, log *slog.Logger) *Reloader {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socketPath)
		},
	}
	return &Reloader{
		socketPath:    socketPath,
		containerName: containerName,
		client:        &http.Client{Transport: transport, Timeout: 30 * time.Second},
		log:           log,
	}
}

func (r *Reloader) Restart(ctx context.Context) error {
	url := fmt.Sprintf("http://docker/containers/%s/restart?t=2", r.containerName)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	start := time.Now()
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("docker restart: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusNotModified:
		r.log.Info("xray container restarted", "container", r.containerName, "status", resp.StatusCode, "took_ms", time.Since(start).Milliseconds())
		return nil
	default:
		return fmt.Errorf("docker restart: status=%d body=%s", resp.StatusCode, string(body))
	}
}
```

### Листинг А.8 — `08-xray-subscription.go`

```go
package xray

import (
	"fmt"
	"net/url"
)

type URLParams struct {
	ClientUUID string
	ServerHost string
	ServerPort int
	PublicKey  string
	SNI        string
	ShortID    string
	Flow       string
	Name       string
}

func BuildVlessURL(p URLParams) string {
	q := url.Values{}
	q.Set("type", "tcp")
	q.Set("security", "reality")
	q.Set("pbk", p.PublicKey)
	q.Set("fp", "chrome")
	q.Set("sni", p.SNI)
	q.Set("sid", p.ShortID)
	q.Set("spx", "/")
	q.Set("flow", p.Flow)
	return fmt.Sprintf(
		"vless://%s@%s:%d?%s#%s",
		p.ClientUUID,
		p.ServerHost,
		p.ServerPort,
		q.Encode(),
		url.QueryEscape(p.Name),
	)
}
```

### Листинг А.9 — `09-xray-service-issue.go`

```go
func (s *Service) IssueClient(ctx context.Context, userID uuid.UUID, actor string) (db.XrayClient, error) {
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.XrayClient{}, fmt.Errorf("user not found")
		}
		return db.XrayClient{}, err
	}
	if user.Status != "active" {
		return db.XrayClient{}, fmt.Errorf("user not active")
	}

	if existing, err := s.q.GetXrayClientByUserID(ctx, domain.PgUUID(userID)); err == nil {
		_ = existing
		return db.XrayClient{}, fmt.Errorf("user already has active client")
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return db.XrayClient{}, err
	}

	clientUUID := uuid.New()
	token, err := generateToken(32)
	if err != nil {
		return db.XrayClient{}, err
	}
	email := user.Username + "@vpn"

	created, err := s.q.CreateXrayClient(ctx, db.CreateXrayClientParams{
		UserID:            domain.PgUUID(userID),
		ClientUuid:        clientUUID,
		Flow:              s.params.Flow,
		Email:             domain.PgText(email),
		ShortID:           domain.PgText(s.params.ShortID),
		SubscriptionToken: domain.PgText(token),
	})
	if err != nil {
		return db.XrayClient{}, err
	}

	if err := s.cfg.AddClient(ClientEntry{ID: clientUUID.String(), Email: email, Flow: s.params.Flow}); err != nil {
		s.rollback(ctx, created, clientUUID.String())
		return db.XrayClient{}, fmt.Errorf("update xray config: %w", err)
	}

	if err := s.reload.Restart(ctx); err != nil {
		s.rollback(ctx, created, clientUUID.String())
		return db.XrayClient{}, fmt.Errorf("reload xray: %w", err)
	}

	s.auditor.Log(ctx, services.Event{
		Actor:        actor,
		TargetUserID: &userID,
		EventType:    "client_created",
		Result:       "success",
		Details: map[string]any{
			"client_id":   created.ID.String(),
			"client_uuid": clientUUID.String(),
			"email":       email,
		},
	})

	return created, nil
}
```

### Листинг А.10 — `10-audit-service.go`

```go
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"corp_secured_network_stand/internal/repository/db"
)

type Auditor struct {
	q   *db.Queries
	log *slog.Logger
}

type Event struct {
	Actor        string
	TargetUserID *uuid.UUID
	EventType    string
	Result       string
	Details      map[string]any
}

func NewAuditor(q *db.Queries, log *slog.Logger) *Auditor {
	return &Auditor{q: q, log: log}
}

// Log пишет событие в audit_log. Если запись падает — логируем и идём
// дальше, основная операция не должна падать из-за журнала (компромисс
// для стенда; в проде fail-closed audit).
func (a *Auditor) Log(ctx context.Context, e Event) {
	seq, err := a.q.GetNextAuditSeq(ctx)
	if err != nil {
		a.log.Error("audit seq failed", "err", err, "event_type", e.EventType)
		return
	}
	eventID := fmt.Sprintf("evt-%d-%06d", time.Now().UTC().Year(), seq)

	var details []byte
	if e.Details != nil {
		details, _ = json.Marshal(e.Details)
	}

	actor := pgtype.Text{Valid: false}
	if e.Actor != "" {
		actor = pgtype.Text{String: e.Actor, Valid: true}
	}

	target := pgtype.UUID{Valid: false}
	if e.TargetUserID != nil {
		target = pgtype.UUID{Bytes: *e.TargetUserID, Valid: true}
	}

	if _, err := a.q.CreateAuditEvent(ctx, db.CreateAuditEventParams{
		EventID:      eventID,
		Actor:        actor,
		TargetUserID: target,
		EventType:    e.EventType,
		Result:       e.Result,
		Details:      details,
	}); err != nil {
		a.log.Error("audit write failed", "err", err, "event_id", eventID, "event_type", e.EventType)
	}
}
```

### Листинг А.11 — `11-handler-xray.go`

```go
package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"corp_secured_network_stand/internal/domain"
	"corp_secured_network_stand/internal/middleware"
	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services"
	xraysvc "corp_secured_network_stand/internal/services/xray"
)

type XrayHandler struct {
	q       *db.Queries
	svc     *xraysvc.Service
	auditor *services.Auditor
}

func NewXrayHandler(q *db.Queries, svc *xraysvc.Service, a *services.Auditor) *XrayHandler {
	return &XrayHandler{q: q, svc: svc, auditor: a}
}

func (h *XrayHandler) Issue(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("user_id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid user_id")
	}
	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}
	client, err := h.svc.IssueClient(c.Context(), userID, actorName)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	user, _ := h.q.GetUserByID(c.Context(), userID)
	dto := domain.ToXrayClientDTO(client, user.Username)
	dto.SubscriptionURL = h.svc.BuildURLForClient(client, user.Username)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"client": dto})
}

func (h *XrayHandler) Me(c *fiber.Ctx) error {
	user := middleware.CurrentUser(c)
	if user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "not authenticated")
	}
	client, err := h.q.GetXrayClientByUserID(c.Context(), domain.PgUUID(user.ID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "no active client")
		}
		return err
	}
	dto := domain.ToXrayClientDTO(client, user.Username)
	dto.SubscriptionURL = h.svc.BuildURLForClient(client, user.Username)
	return c.JSON(fiber.Map{"client": dto})
}

func (h *XrayHandler) List(c *fiber.Ctx) error {
	rows, err := h.q.ListXrayClients(c.Context())
	if err != nil {
		return err
	}
	out := make([]domain.XrayClientDTO, 0, len(rows))
	for _, r := range rows {
		dto := domain.ToXrayClientDTOFromList(r)
		dto.SubscriptionToken = ""
		out = append(out, dto)
	}
	return c.JSON(fiber.Map{"clients": out})
}

func (h *XrayHandler) Revoke(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}
	updated, err := h.svc.RevokeClient(c.Context(), id, actorName)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"client": domain.ToXrayClientDTO(updated, "")})
}

func (h *XrayHandler) URL(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	client, err := h.q.GetXrayClientByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "client not found")
		}
		return err
	}
	if !h.canAccessClient(c, client) {
		return fiber.NewError(fiber.StatusForbidden, "forbidden")
	}
	username := ""
	if client.UserID.Valid {
		if u, err := h.q.GetUserByID(c.Context(), uuid.UUID(client.UserID.Bytes)); err == nil {
			username = u.Username
		}
	}
	c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
	return c.SendString(h.svc.BuildURLForClient(client, username))
}

func (h *XrayHandler) QR(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	client, err := h.q.GetXrayClientByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "client not found")
		}
		return err
	}
	if !h.canAccessClient(c, client) {
		return fiber.NewError(fiber.StatusForbidden, "forbidden")
	}
	username := ""
	if client.UserID.Valid {
		if u, err := h.q.GetUserByID(c.Context(), uuid.UUID(client.UserID.Bytes)); err == nil {
			username = u.Username
		}
	}
	url := h.svc.BuildURLForClient(client, username)
	png, err := xraysvc.BuildQRPNG(url, 320)
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, "image/png")
	return c.Send(png)
}

func (h *XrayHandler) PublicSubscription(c *fiber.Ctx) error {
	token := c.Params("token")
	if token == "" {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}
	client, err := h.q.GetXrayClientByToken(c.Context(), domain.PgText(token))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "not found")
		}
		return err
	}
	if client.Status != "active" {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}
	username := ""
	target := domain.UUIDPtr(client.UserID)
	if client.UserID.Valid {
		if u, err := h.q.GetUserByID(c.Context(), uuid.UUID(client.UserID.Bytes)); err == nil {
			username = u.Username
		}
	}
	h.auditor.Log(c.Context(), services.Event{
		Actor:        "anonymous",
		TargetUserID: target,
		EventType:    "config_downloaded",
		Result:       "success",
		Details:      map[string]any{"client_id": client.ID.String()},
	})
	c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
	return c.SendString(h.svc.BuildURLForClient(client, username))
}

func (h *XrayHandler) canAccessClient(c *fiber.Ctx, client db.XrayClient) bool {
	if middleware.CurrentRole(c) == "admin" {
		return true
	}
	cur := middleware.CurrentUser(c)
	if cur == nil || !client.UserID.Valid {
		return false
	}
	return uuid.UUID(client.UserID.Bytes) == cur.ID
}
```

### Листинг А.12 — `12-auth-store.ts`

```typescript
import { defineStore } from 'pinia'
import { auth as authApi } from '@/api'
import type { User } from '@/types/api'

interface State {
  token: string | null
  user: User | null
}

export const useAuthStore = defineStore('auth', {
  state: (): State => ({
    token: localStorage.getItem('vpn_token'),
    user: null,
  }),
  getters: {
    isAuthenticated: (s) => !!s.token,
    role: (s) => s.user?.role ?? null,
    isAdmin: (s) => s.user?.role === 'admin',
    isManager: (s) => s.user?.role === 'manager',
    isAuditor: (s) => s.user?.role === 'auditor',
    isUser: (s) => s.user?.role === 'user',
  },
  actions: {
    async login(username: string, password: string) {
      const res = await authApi.login(username, password)
      this.token = res.token
      this.user = res.user
      localStorage.setItem('vpn_token', res.token)
      localStorage.setItem('vpn_user', JSON.stringify(res.user))
    },
    async fetchMe() {
      const res = await authApi.me()
      this.user = res.user
      localStorage.setItem('vpn_user', JSON.stringify(res.user))
    },
    async logout() {
      try {
        await authApi.logout()
      } catch (_) {
        // ignore
      }
      this.token = null
      this.user = null
      localStorage.removeItem('vpn_token')
      localStorage.removeItem('vpn_user')
    },
    hydrate() {
      const u = localStorage.getItem('vpn_user')
      if (u) {
        try {
          this.user = JSON.parse(u)
        } catch (_) {
          this.user = null
        }
      }
    },
    defaultRoute(): string {
      switch (this.user?.role) {
        case 'admin':
          return '/users'
        case 'manager':
          return '/access-requests'
        case 'auditor':
          return '/audit'
        default:
          return '/my-client'
      }
    },
  },
})
```

### Листинг А.13 — `13-api-client.ts`

```typescript
import axios, { type AxiosInstance } from 'axios'

const client: AxiosInstance = axios.create({
  baseURL: '/api/v1',
  headers: { 'Content-Type': 'application/json' },
})

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('vpn_token')
  if (token) {
    config.headers = config.headers ?? {}
    ;(config.headers as Record<string, string>)['Authorization'] = `Bearer ${token}`
  }
  return config
})

client.interceptors.response.use(
  (r) => r,
  (err) => {
    if (err?.response?.status === 401) {
      const path = window.location.pathname
      if (path !== '/login') {
        localStorage.removeItem('vpn_token')
        localStorage.removeItem('vpn_user')
        window.location.href = '/login'
      }
    }
    return Promise.reject(err)
  },
)

export default client
```

### Листинг А.14 — `14-login-view.vue`

```vue
<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useToast } from 'primevue/usetoast'
import { useAuthStore } from '@/stores/auth'

const username = ref('')
const password = ref('')
const loading = ref(false)
const auth = useAuthStore()
const router = useRouter()
const toast = useToast()

async function onSubmit() {
  if (!username.value || !password.value) {
    toast.add({ severity: 'warn', summary: 'Заполните поля', life: 2500 })
    return
  }
  loading.value = true
  try {
    await auth.login(username.value, password.value)
    router.push(auth.defaultRoute())
  } catch (err: any) {
    const msg = err?.response?.data?.error ?? 'Ошибка входа'
    toast.add({ severity: 'error', summary: 'Не удалось войти', detail: msg, life: 4000 })
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="w-full max-w-sm">
    <Card>
      <template #title>
        <div class="text-center">Вход в систему</div>
      </template>
      <template #content>
        <form class="flex flex-col gap-3" @submit.prevent="onSubmit">
          <div class="flex flex-col gap-1">
            <label class="text-sm">Логин</label>
            <InputText v-model="username" autofocus autocomplete="username" />
          </div>
          <div class="flex flex-col gap-1">
            <label class="text-sm">Пароль</label>
            <Password v-model="password" :feedback="false" toggle-mask input-class="w-full" class="w-full" />
          </div>
          <Button label="Войти" type="submit" :loading="loading" class="mt-2" />
          <p class="text-xs text-slate-500 text-center mt-2">
            По умолчанию <code>admin</code> / <code>admin</code>
          </p>
        </form>
      </template>
    </Card>
  </div>
</template>
```

### Листинг А.15 — `15-clients-view.vue`

```vue
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import { xray, users as usersApi } from '@/api'
import type { User, XrayClient } from '@/types/api'

const rows = ref<XrayClient[]>([])
const allUsers = ref<User[]>([])
const loading = ref(false)
const issueDialog = ref(false)
const qrDialog = ref(false)
const issuing = ref(false)
const selectedUserId = ref<string | null>(null)
const qrUrl = ref<string | null>(null)
const subUrl = ref('')
const toast = useToast()
const confirm = useConfirm()

const candidates = computed(() => {
  const haveActive = new Set(
    rows.value.filter((c) => c.status === 'active' && c.user_id).map((c) => c.user_id as string),
  )
  return allUsers.value
    .filter((u) => u.status === 'active' && u.role === 'user' && !haveActive.has(u.id))
    .map((u) => ({ label: `${u.username} (${u.department || '—'})`, value: u.id }))
})

async function refresh() {
  loading.value = true
  try {
    rows.value = await xray.list()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    loading.value = false
  }
}

async function openIssue() {
  try {
    allUsers.value = await usersApi.list()
  } catch (_) { /* ignore */ }
  selectedUserId.value = null
  issueDialog.value = true
}

async function issue() {
  if (!selectedUserId.value) return
  issuing.value = true
  try {
    await xray.issue(selectedUserId.value)
    toast.add({ severity: 'success', summary: 'Клиент выпущен', life: 2500 })
    issueDialog.value = false
    await refresh()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    issuing.value = false
  }
}

async function showQr(c: XrayClient) {
  try {
    subUrl.value = await xray.getUrl(c.id)
    qrUrl.value = await xray.getQrBlob(c.id)
    qrDialog.value = true
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  }
}

function revoke(c: XrayClient) {
  confirm.require({
    message: `Отозвать VLESS-клиента для ${c.username}?`,
    header: 'Подтверждение',
    acceptClass: 'p-button-danger',
    accept: async () => {
      try {
        await xray.revoke(c.id)
        toast.add({ severity: 'success', summary: 'Отозван', life: 2000 })
        await refresh()
      } catch (err: any) {
        toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
      }
    },
  })
}

async function copySub() {
  if (!subUrl.value) return
  await navigator.clipboard.writeText(subUrl.value)
  toast.add({ severity: 'success', summary: 'Скопировано', life: 1500 })
}

function trunc(s: string, n = 8) {
  return s ? s.slice(0, n) + '…' : ''
}

onMounted(refresh)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-xl font-semibold">VLESS-клиенты</h2>
      <Button label="Выпустить клиента" icon="pi pi-plus" @click="openIssue" />
    </div>

    <DataTable :value="rows" :loading="loading" striped-rows>
      <Column field="username" header="Пользователь" />
      <Column header="client_uuid">
        <template #body="{ data }">
          <code class="text-xs">{{ trunc(data.client_uuid, 8) }}</code>
        </template>
      </Column>
      <Column field="email" header="Email" />
      <Column header="Статус">
        <template #body="{ data }">
          <Tag :severity="data.status === 'active' ? 'success' : 'danger'" :value="data.status" />
        </template>
      </Column>
      <Column field="issued_at" header="Выпущен">
        <template #body="{ data }">
          {{ new Date(data.issued_at).toLocaleString('ru-RU') }}
        </template>
      </Column>
      <Column field="revoked_at" header="Отозван">
        <template #body="{ data }">
          {{ data.revoked_at ? new Date(data.revoked_at).toLocaleString('ru-RU') : '—' }}
        </template>
      </Column>
      <Column header="Действия">
        <template #body="{ data }">
          <div v-if="data.status === 'active'" class="flex gap-2">
            <Button size="small" outlined label="QR / URL" icon="pi pi-qrcode" @click="showQr(data)" />
            <Button size="small" severity="danger" outlined label="Отозвать" @click="revoke(data)" />
          </div>
        </template>
      </Column>
    </DataTable>

    <Dialog v-model:visible="issueDialog" header="Выпустить VLESS-клиента" modal style="width: 32rem">
      <div class="flex flex-col gap-3">
        <p class="text-sm text-slate-600">Выберите активного пользователя:</p>
        <Dropdown v-model="selectedUserId" :options="candidates" option-label="label" option-value="value" placeholder="Пользователь" filter />
      </div>
      <template #footer>
        <Button label="Отмена" severity="secondary" outlined @click="issueDialog = false" />
        <Button label="Выпустить" :loading="issuing" :disabled="!selectedUserId" @click="issue" />
      </template>
    </Dialog>

    <Dialog v-model:visible="qrDialog" header="VLESS-клиент" modal style="width: 36rem">
      <div class="flex flex-col items-center gap-4">
        <img v-if="qrUrl" :src="qrUrl" alt="QR" class="w-72 h-72 border" />
        <Textarea :model-value="subUrl" readonly rows="4" class="w-full font-mono text-xs" />
        <Button label="Скопировать URL" icon="pi pi-copy" outlined @click="copySub" />
      </div>
    </Dialog>
  </div>
</template>
```

---

## 19. Что попросить у студента (недостающее)

Эти факты не извлекаются из кода — нужно занести вручную в свой
промпт к чату, который будет писать текст отчёта:

- **Период практики** (даты «с …» / «по …»).
- **ФИО руководителя практики** от кафедры.
- **ФИО руководителя практики** от организации (если есть).
- **Полное название места прохождения** (ООО «РУССКОНСАЛТИНГ» — в
  репо упоминается, но юридический полный реквизит уточнить).
- **Тема ВКР** (точная формулировка по приказу).
- **Номер группы и учебный план** (РИБО-04-22 — упоминается в
  README, но уточнить актуальность).
- **Ожидаемые подписи / даты** на титульном и заключительном листах.
- **Дата защиты** (для оформления заключительного листа).
- **Кафедра** (полное название — для титульного листа).
- **Шифр специальности / направления подготовки**.

После того как все поля выше получены, у чата-писателя отчёта есть
вся фактура для написания всех 7 подразделов Основной части,
Введения, Заключения и оформления Приложений (А — листинги кода, Б —
скриншоты).
