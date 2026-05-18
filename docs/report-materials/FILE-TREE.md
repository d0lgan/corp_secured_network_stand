# Аннотированное дерево репозитория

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
│   ├── package.json                   # зависимости (см. DEPENDENCIES.md)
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
│       └── views/                     # 9 страниц (см. BRIEFING §6)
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
├── scripts/                           # e2e-сценарии (см. E2E-RESULTS.md)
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
    └── report-materials/              # ← ЭТА ПАПКА: пакет для PK нового чата
        ├── BRIEFING.md
        ├── ENV-REFERENCE.md
        ├── MIGRATIONS-SUMMARY.md
        ├── DEPENDENCIES.md
        ├── E2E-RESULTS.md
        ├── FILE-TREE.md
        └── UPLOAD-INDEX.md
```

## Каталоги, исключённые из дерева

- `.git/` — историю смотреть через `git log`.
- `frontend/node_modules/` — устанавливается `npm install` (см. Dockerfile.frontend).
- `bin/`, `dist/` — артефакты сборки, в репо не коммитятся.
- `internal/repository/db/*.go` — сгенерированный sqlc-код,
  read-only, в листинги отчёта не выносится.
