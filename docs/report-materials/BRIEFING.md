# Преддипломная практика: материалы для отчёта

> Документ собран автоматически из репозитория `corp_secured_network_stand`
> (ветка `main`). Все цифры получены прогонкой и анализом кода, без выдумок.
> Дата сборки: 2026-05-17.

## 0. Контекст

- **Тема**: «Программный модуль централизованного управления защищённым
  удалённым доступом» (прототип для корпоративной сети ООО
  «РУССКОНСАЛТИНГ»).
- **Период практики**, **руководитель практики**, **место прохождения**:
  уточнить у студента — в репозитории не зафиксировано.
- **Цель**: реализовать end-to-end-стенд, демонстрирующий жизненный цикл
  VPN-доступа (заявка → согласование → выпуск VLESS-клиента → отзыв) с
  журналированием каждой операции.
- **Связка с ВКР**: материалы используются дословно в Главе 4
  (см. `03_VKR_THEORY_AND_PRAKTIKI.md`, фрагмент в Project Knowledge).

## 1. Архитектура (для подраздела 2.1)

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

**Готовые диаграммы**:
- Компонентная: [docs/architecture.md](../architecture.md) (mermaid).
- Сетевая: [docs/network-diagram.md](../network-diagram.md).

## 2. Модель данных (для подраздела 2.2)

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

**Готовые материалы**:
- ER-диаграмма: [docs/db-schema.md](../db-schema.md).
- Листинг миграции пользователей: [docs/listings/02-migration-users.sql](../listings/02-migration-users.sql).

## 3. REST API и безопасность (для подраздела 2.3)

- **Всего эндпоинтов**: 24 (полный реестр в [docs/api.md](../api.md)).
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
  - сравнение — `subtle.ConstantTimeCompare` (защита от timing-атак).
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
  (read-only, ~1058 строк). Никакого ORM — типобезопасность гарантируется
  схемой и компилятором. Конфигурация генератора — `sqlc.yaml`.

**Листинги для приложений**:
- [docs/listings/04-argon2.go](../listings/04-argon2.go) (77 строк) —
  хеширование Argon2id и PHC-формат.
- [docs/listings/05-jwt-middleware.go](../listings/05-jwt-middleware.go)
  (79 строк) — выдача и проверка JWT, middleware-разбор Authorization.
- [docs/listings/03-sqlc-query-users.sql](../listings/03-sqlc-query-users.sql)
  — образец SQL для генерации sqlc.
- [docs/listings/11-handler-xray.go](../listings/11-handler-xray.go)
  — пример HTTP-обработчика на Fiber.

## 4. Интеграция с XRay (для подраздела 2.4)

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
  - Перезапись `xray/config.json` (массив `inbounds[0].settings.clients`)
    под `sync.Mutex` в `internal/services/xray/config.go:ConfigManager`.
  - Reload — перезапуск контейнера XRay через **unix-сокет Docker**
    (`/var/run/docker.sock`, монтируется в backend как **read-only**),
    HTTP-запрос `POST /containers/xray/restart?t=2`, ожидаемые ответы
    `204 No Content` / `304 Not Modified`.
- **Ключевое архитектурное решение — in-place truncate-write**
  (`internal/services/xray/config.go:164`):
  ```
  // WHY: config.json — bind-mounted single file, os.Rename упирается
  // в "device or resource busy". Пишем in-place под mu, фактическая
  // атомарность не нужна (внешних читателей нет, XRay читает после restart).
  f, err := os.OpenFile(m.path, os.O_WRONLY|os.O_TRUNC, 0o644)
  ```
  Причина: bind-mount Docker в Linux формирует жёсткую привязку к
  inode исходного файла. `os.Rename` создаёт новый inode и ломает
  mount-контракт (контейнер видит «device busy»). При этом конкурентных
  читателей у файла нет (XRay читает только при старте), а параллельные
  записи защищены `sync.Mutex`. Compromise приемлем для стенда; в проде
  путь развития — переключение на gRPC API XRay (`HandlerService.AlterInbound`).
- **Reload без Docker SDK**: использован `net/http` поверх кастомного
  `Transport.DialContext`, который дёргает unix-сокет
  (`internal/services/xray/reload.go:Reloader.Restart`). Это убирает из
  зависимостей `docker/docker` и упрощает образ.
- **Формат `subscription_token`**: 32 байта `crypto/rand` →
  `base64.RawURLEncoding`
  (`internal/services/xray/service.go:158-163`). Используется в
  публичном `GET /sub/:token` (без JWT) для импорта в клиенты.
- **Формат subscription URL** (`internal/services/xray/subscription.go:BuildVlessURL`):
  ```
  vless://<client_uuid>@<host>:<port>?type=tcp&security=reality
       &pbk=<public_key>&fp=chrome&sni=<sni>&sid=<short_id>
       &spx=/&flow=xtls-rprx-vision#<name>
  ```
- **QR-генерация**: библиотека `github.com/skip2/go-qrcode` (стабильная
  версия `v0.0.0-20200617195104`), уровень коррекции Medium, PNG-байты
  отдаются как `image/png` (`internal/services/xray/qr.go`).

**Готовые материалы**:
- Sequence-диаграммы:
  [docs/sequence-issue.md](../sequence-issue.md),
  [docs/sequence-revoke.md](../sequence-revoke.md).
- Листинги:
  [06-xray-config-manager.go](../listings/06-xray-config-manager.go)
  (181 строка),
  [07-xray-reload.go](../listings/07-xray-reload.go) (56),
  [08-xray-subscription.go](../listings/08-xray-subscription.go) (37),
  [09-xray-service-issue.go](../listings/09-xray-service-issue.go) (62).

## 5. Журнал событий (для подраздела 2.5)

- **Подход**: OWASP Logging Cheat Sheet — отдельная таблица `audit_log`,
  без участия в основной транзакции, append-only.
- **Формат event_id**: `evt-YYYY-NNNNNN`, где `YYYY` — год по UTC,
  `NNNNNN` — `nextval('audit_seq')` (PostgreSQL-последовательность),
  склейка через `fmt.Sprintf("evt-%d-%06d", ...)`
  (`internal/services/audit.go:42`).
- **8 типов событий** (по фактическому распределению из e2e-прогона):
  `login_success`, `login_failed`, `user_created`, `access_requested`,
  `access_approved`, `client_created`, `client_revoked`,
  `config_downloaded`.
- **Структура записи**: `event_id` (PK, TEXT), `event_time` (TIMESTAMPTZ),
  `actor` (TEXT), `target_user_id` (UUID FK), `event_type`, `result`
  (`success` / `denied` / `error`), `details` (JSONB — произвольный
  контекст события).
- **Append-only**: ни одна функция приложения не имеет UPDATE/DELETE на
  `audit_log` (в `internal/repository/queries/audit.sql` — только
  `INSERT` и `SELECT`).
- **Fail-soft**: ошибка `auditor.Log()` не валит основную операцию —
  пишется через `slog.Error` (`internal/services/audit.go:67`). Это
  компромисс для стенда. **Направление развития (в Заключение ВКР)**:
  в проде следует перейти на fail-closed с outbox-таблицей и фоновым
  worker'ом, чтобы недоступность лога не «терял» событий, но и не
  тормозил основной запрос.

**Листинг**: [docs/listings/10-audit-service.go](../listings/10-audit-service.go) (69 строк).

## 6. Веб-интерфейс (для подраздела 2.6)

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
  - hydrate из `localStorage` (ключи `token`, `user`) при инициализации;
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

**Готовые материалы**:
- Скриншоты раздела «Веб-интерфейс»:
  `docs/screenshots/01-login.png`, `02-users-list.png`,
  `06-clients-list.png`, `08-qr-dialog.png`, `09-my-client.png`,
  `10-audit-list.png` (см. [docs/screenshots/README.md](../screenshots/README.md)).
- Листинги:
  [12-auth-store.ts](../listings/12-auth-store.ts) (70),
  [13-api-client.ts](../listings/13-api-client.ts) (32),
  [14-login-view.vue](../listings/14-login-view.vue) (56),
  [15-clients-view.vue](../listings/15-clients-view.vue) (162).

## 7. Тестирование (для подраздела 2.7)

- **Подход**: e2e через bash-скрипты, реальные HTTP-запросы через
  `curl` к запущенным контейнерам. Никаких моков и `httptest`: тесты
  гоняются на боевой связке backend↔Postgres↔XRay↔frontend в Docker
  Compose. Это намеренный выбор: типобезопасность даёт sqlc, а
  end-to-end проверяет фактическое взаимодействие компонентов и
  side-effects (запись в `config.json`, рестарт контейнера).
- **4 скрипта** (в `scripts/`):
  - `e2e-step3.sh` (185 строк) — Auth + RBAC + CRUD users
    (admin/admin → создание manager1/user1, проверка 401/403/409).
  - `e2e-step4.sh` (215 строк) — access-requests: создание, approve,
    reject, проверки доступа по ролям.
  - `e2e-step5.sh` (50 строк) — выпуск VLESS-клиента, синхронизация с
    `config.json`, subscription URL, QR-PNG, revoke.
  - `e2e-final.sh` (190 строк) — итоговый сценарий «всё подряд» от
    запуска контейнеров до проверки журнала и синхронизации.
- **Сценарий e2e-final.sh** (по шагам):
  1. `docker compose down -v` + сброс `xray/config.json` до
     `clients: []` + `docker compose up -d --build` + 30 сек ожидания.
  2. Health-чек: `GET /api/v1/health` → 200, фронтенд `GET /` → 200,
     все 4 контейнера в состоянии `running`.
  3. Auth: вход `admin/admin` → 200; создание manager1, user1 → 201;
     вход user1 → 200; вход с неверным паролем → 401; запрос на
     `POST /users` под user1 → 403.
  4. Access-requests: создать заявку под user1 → 201; вход manager1 →
     approve → 200; в БД `approved_requests >= 1`.
  5. XRay: выпуск VLESS-клиента под admin → 201; в `config.json`
     присутствует выпущенный UUID; `GET /xray/clients/:id/url` →
     `vless://...` строка; `GET /xray/clients/:id/qr` → `image/png`
     (1186 байт); `GET /sub/:token` без JWT → 200; revoke → 200;
     `config.json` пуст; повторный `GET /sub/:token` → 404.
  6. Audit-фильтр: `GET /audit?event_type=client_created` → 200, ровно
     одна запись.
  7. Sanity-чек БД: users = 3, audit_log ≥ 10 событий ≥ 6 типов,
     количество активных клиентов синхронизировано с `config.json`.
- **Результаты последнего прогона** (см. `E2E-RESULTS.md`):
  - 11 записей в `audit_log`, 8 различных типов событий;
  - 3 пользователя (admin, manager1, user1);
  - 1 выпущенный клиент, после revoke — 0 активных, 1 revoked;
  - `xray/config.json`: `clients=0` (синхронно с БД);
  - все 4 контейнера в статусе `Up ... (healthy для postgres)`.

**Известные ограничения / направления доработки** (в Заключение):
1. **MFA не реализована** (TOTP/WebAuthn) — реализовано только
   парольное прохождение; для прода требуется второй фактор.
2. **LDAP/AD-интеграция отсутствует** — пользователи живут в локальной
   БД, в корп. контуре требуется federation.
3. **Управление XRay — через `config.json`, не через gRPC** — даёт
   ~1 сек downtime на reload; направление развития:
   `HandlerService.AlterInbound`.
4. **In-place truncate-write вместо транзакционной записи** — приемлемо
   для стенда, в проде лучше двойной буфер + symlink swap или прямой
   gRPC.
5. **Кластеризация не поддерживается** — стенд однонодовый, нет
   репликации Postgres, нет HA-балансировки XRay.

## 8. Стек целиком (для введения и общего описания)

| Компонент            | Технология                              | Версия |
|----------------------|------------------------------------------|--------|
| Язык backend         | Go                                       | 1.22 |
| HTTP-фреймворк       | Fiber                                    | v2.52.5 |
| БД-драйвер           | pgx                                      | v5.7.1 |
| Генератор SQL-кода   | sqlc (внешний CLI через docker)          | latest |
| Миграции             | pressly/goose                            | v3.22.1 |
| JWT                  | golang-jwt/jwt                           | v5.2.1 |
| UUID                 | google/uuid                              | v1.6.0 |
| Argon2id             | golang.org/x/crypto/argon2               | v0.27.0 |
| QR                   | skip2/go-qrcode                          | v0.0.0-20200617195104 |
| Загрузка .env        | joho/godotenv                            | v1.5.1 |
| СУБД                 | PostgreSQL                               | 16-alpine |
| VPN-движок           | XRay-core (teddysun/xray)                | 26.5.9 |
| Протокол             | VLESS + Reality + XTLS-Vision            | — |
| Frontend (язык)      | TypeScript                               | 5.6.3 |
| Frontend (фреймворк) | Vue                                      | 3.5.12 |
| State management     | Pinia                                    | 2.2.4 |
| Роутинг              | vue-router                               | 4.4.5 |
| UI-кит               | PrimeVue (тема Aura)                     | 4.1.1 |
| Стили                | Tailwind CSS                             | 3.4.14 |
| HTTP-клиент          | axios                                    | 1.7.7 |
| Сборщик/dev-server   | Vite                                     | 5.4.10 |
| Runtime фронта       | Node.js                                  | 20-alpine |
| Оркестрация          | Docker                                   | 29.1.5 |
| Compose              | Docker Compose                           | v5.0.2 |
| Хост-ОС              | Ubuntu                                   | 24.04.3 LTS (kernel 6.17) |

## 9. WireGuard-policy

В тексте отчёта **WireGuard упоминается только в списке литературы** —
как изученная альтернатива. В Основной части и Главе 4 ВКР речь идёт
исключительно о **VLESS + Reality + XTLS-Vision** на **XRay-core**.
Не выстраивать нарратив «было WG → стало XRay», на стенде WG никогда
не разворачивался.

## 10. Размер кодовой базы

| Часть                                      | Строк |
|--------------------------------------------|-------|
| Go-код (без `internal/repository/db/`)     | 3168 |
| Сгенерированный sqlc-код                   | 1058 |
| Frontend `*.vue` + `*.ts` (без node_modules) | 1522 |
| Миграции SQL                               | 117 |
| e2e-скрипты bash                           | 640 |

Размер листингов для приложений отчёта — см.
[docs/listings/README.md](../listings/README.md) (≈1200 строк).
