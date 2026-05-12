# 04 — Дизайн стенда (прототип программного модуля)

> Техническое задание на реализацию прототипа.
> Используется как при работе со стендом, так и при написании раздела «Реализация»
> в отчёте по преддипломной и в Главе 4 ВКР.

---

## Цели стенда

1. **Для преддипломной:** показать практическую реализацию концепции, описанной в техпрактике.
2. **Для ВКР:** дать рабочую демонстрацию на защите. Стенд должен запускаться на ноутбуке студента и показывать сценарий end-to-end.
3. **Для будущего:** код хранится в git, при необходимости расширяется до полноценного решения, развёртываемого в инфраструктуре ООО «РУССКОНСАЛТИНГ».

---

## Что должен уметь стенд (минимально достаточный набор)

Сценарий end-to-end, который должен запускаться без ручных манипуляций:

1. Администратор заходит в веб-админку.
2. Создаёт нового пользователя (заявка → согласование → активация).
3. Назначает ему роль и политику доступа.
4. Система генерирует VLESS-клиента: создаёт UUID, добавляет в конфигурацию XRay, формирует subscription URL вида `vless://UUID@server:port?...&security=reality&...#client-name`.
5. Конфигурация выдаётся пользователю (отображается в UI / QR-код / subscription URL для импорта в клиент типа V2RayN, NekoBox, Hiddify).
6. Каждое действие пишется в журнал.
7. Администратор отзывает доступ → UUID удаляется из конфигурации XRay → пользователь больше не может подключиться → событие в журнале.
8. Аудитор открывает журнал → видит все события с фильтрацией.

**Что НЕ нужно для преддипломной (можно оставить на будущее или вообще не делать):**
- Реальная MFA (упомянуть как направление развития)
- Интеграция с корпоративным LDAP/AD
- Кластеризация и отказоустойчивость
- Real-time мониторинг трафика
- Биллинг и квотирование
- Прямая интеграция с XRay gRPC API (используем перезапись config.json — проще и стабильнее)

---

## Стек

| Слой | Технология | Обоснование |
|---|---|---|
| Backend | **Go 1.22+ + Fiber v2** | Современный быстрый веб-фреймворк, Express-подобный API, идеален для prod |
| DB-layer | **sqlc + pgx/v5** | sqlc генерирует типобезопасный Go-код из SQL. Прод-стандарт 2024–2026, используется в Uber, GitHub |
| Миграции | **goose** | Стандарт индустрии, простой sql-based подход |
| База данных | **PostgreSQL 16** | Промышленный стандарт, поддержка JSON, надёжность |
| VPN-движок | **XRay-core (latest)** | Современная реализация V2Ray, написана на Go (архитектурная связка) |
| Протокол | **VLESS + Reality + XTLS-Vision** | Обфускация под TLS-handshake к реальному сайту, не идентифицируется DPI |
| Управление XRay | через перезапись `config.json` + atomic reload | Не пишем свой VPN-стек, не лезем в gRPC XRay для простоты |
| Frontend | **Vue 3 + Composition API + `<script setup>` + Pinia + Vue Router + Vite** | Современный SPA-стек, в проде стандарт |
| UI-кит | **PrimeVue** или **Naive UI** | Готовые компоненты, экономия времени |
| Аутентификация | **JWT + Argon2id для паролей** | Современный стандарт хеширования (Argon2 победил bcrypt в PHC) |
| Журнал событий | таблица в БД + endpoint для просмотра | Соответствует подходу из техпрактики и OWASP Logging Cheat Sheet |
| Деплой | **Docker + docker-compose** | Воспроизводимость, легко продемонстрировать командой `docker compose up` |
| Доп. | git репозиторий (приватный) | Для приложения к отчёту, листинги в Приложениях |

**Сильная архитектурная связка для защиты:**
«Бэкенд реализован на Go — том же языке, на котором написан XRay-core, что обеспечивает архитектурную целостность решения и допускает в будущем переход от управления XRay через перезапись конфигурационного файла к прямой интеграции через gRPC API XRay либо встраивание xray-core как библиотеки».

---

## Структура проекта (на диске и в git)

```
vpn-admin/
├── docker-compose.yml
├── Dockerfile.backend
├── Dockerfile.frontend
├── README.md                      # как запустить, для приложения к отчёту
├── go.mod
├── go.sum
├── sqlc.yaml                      # конфиг sqlc
├── .env.example
├── cmd/
│   └── server/
│       └── main.go                # entry point — Fiber app, миграции, DI
├── internal/
│   ├── config/                    # настройки из env (через viper или просто os.Getenv)
│   ├── handlers/                  # HTTP handlers (Fiber)
│   │   ├── auth.go
│   │   ├── users.go
│   │   ├── access.go
│   │   ├── policies.go
│   │   ├── xray.go
│   │   └── audit.go
│   ├── services/                  # бизнес-логика
│   │   ├── auth.go
│   │   ├── access.go
│   │   ├── xray.go                # генерация UUID, обновление config.json, reload XRay
│   │   └── audit.go
│   ├── repository/
│   │   ├── db/                    # сгенерированный sqlc код (НЕ редактируется вручную)
│   │   │   ├── db.go
│   │   │   ├── models.go
│   │   │   └── queries.sql.go
│   │   └── queries/               # SQL-запросы (исходники для sqlc)
│   │       ├── users.sql
│   │       ├── access_requests.sql
│   │       ├── policies.sql
│   │       ├── xray_clients.sql
│   │       └── audit.sql
│   ├── middleware/                # JWT, logging, CORS
│   │   ├── jwt.go
│   │   └── logger.go
│   └── domain/                    # доменные типы (DTO для API)
├── migrations/                    # goose миграции
│   ├── 001_init.sql
│   ├── 002_users_roles.sql
│   ├── 003_access_requests.sql
│   ├── 004_xray_clients.sql
│   └── 005_audit_log.sql
├── frontend/                      # Vue 3 SPA
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── index.html
│   └── src/
│       ├── main.ts
│       ├── App.vue
│       ├── router/                # Vue Router
│       │   └── index.ts
│       ├── stores/                # Pinia stores
│       │   ├── auth.ts
│       │   └── ...
│       ├── views/                 # страницы
│       │   ├── LoginView.vue
│       │   ├── UsersView.vue
│       │   ├── AccessRequestsView.vue
│       │   ├── PoliciesView.vue
│       │   ├── AuditView.vue
│       │   └── XrayClientsView.vue
│       ├── components/            # переиспользуемые компоненты
│       ├── composables/           # composition functions
│       └── api/                   # HTTP-клиент (axios)
├── xray/
│   ├── config.json                # шаблон конфигурации XRay (initial)
│   └── README.md                  # как сгенерировать ключи Reality (xray x25519)
└── tests/
    └── integration/
        └── e2e_test.go            # хотя бы один интеграционный тест на сценарий end-to-end
```

---

## Модель данных (для реализации)

Соответствует тому, что было запроектировано в техпрактике, но `vpn_configs` переименован в `xray_clients` с учётом специфики VLESS.

### Таблица `users`
- `id` UUID PRIMARY KEY DEFAULT gen_random_uuid()
- `username` TEXT UNIQUE NOT NULL
- `email` TEXT
- `password_hash` TEXT NOT NULL (Argon2id)
- `role_id` INT REFERENCES roles(id)
- `department` TEXT
- `status` TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','revoked'))
- `created_at` TIMESTAMPTZ NOT NULL DEFAULT NOW()
- `updated_at` TIMESTAMPTZ NOT NULL DEFAULT NOW()

### Таблица `roles`
- `id` SERIAL PRIMARY KEY
- `name` TEXT UNIQUE NOT NULL ('admin' / 'manager' / 'auditor' / 'user')
- `description` TEXT

### Таблица `access_requests`
- `id` UUID PRIMARY KEY DEFAULT gen_random_uuid()
- `user_id` UUID REFERENCES users(id) — кто запрашивает
- `requested_by` UUID REFERENCES users(id)
- `approved_by` UUID REFERENCES users(id) — кто согласовал (nullable)
- `purpose` TEXT — основание выдачи
- `requested_resources` JSONB — какие ресурсы запрашиваются
- `valid_from` TIMESTAMPTZ
- `valid_until` TIMESTAMPTZ
- `status` TEXT CHECK (status IN ('pending','approved','rejected','expired'))
- `created_at` TIMESTAMPTZ NOT NULL DEFAULT NOW()

### Таблица `policies`
- `id` SERIAL PRIMARY KEY
- `name` TEXT NOT NULL
- `allowed_networks` JSONB — массив CIDR
- `description` TEXT

### Таблица `xray_clients`
- `id` UUID PRIMARY KEY DEFAULT gen_random_uuid()
- `user_id` UUID REFERENCES users(id)
- `client_uuid` UUID NOT NULL UNIQUE — UUID для VLESS-клиента
- `flow` TEXT DEFAULT 'xtls-rprx-vision' — flow для XTLS-Vision
- `email` TEXT — метка в XRay для идентификации (формат: `username@vpn`)
- `short_id` TEXT — короткий ID для Reality (одно из значений из sids в config.json)
- `subscription_token` TEXT UNIQUE — токен для получения URL без авторизации
- `status` TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','revoked'))
- `issued_at` TIMESTAMPTZ NOT NULL DEFAULT NOW()
- `revoked_at` TIMESTAMPTZ

### Таблица `audit_log`
Структура из Приложения Б техпрактики, адаптирована под VLESS:
- `event_id` TEXT PRIMARY KEY (формат `evt-YYYY-NNNNNN`)
- `event_time` TIMESTAMPTZ NOT NULL DEFAULT NOW()
- `actor` TEXT — username или 'system'
- `target_user_id` UUID REFERENCES users(id)
- `event_type` TEXT — `access_issued`, `access_revoked`, `login_success`, `login_failed`, `policy_changed`, `client_created`, `client_revoked`, `config_downloaded`, `user_created`, `user_deleted`, ...
- `result` TEXT CHECK (result IN ('success','denied','error'))
- `details` JSONB — доп. контекст

---

## API эндпоинты

```
POST   /api/v1/auth/login                         — вход (возвращает JWT)
POST   /api/v1/auth/logout                        — выход

GET    /api/v1/users                              — список (admin only)
POST   /api/v1/users                              — создание (admin only)
GET    /api/v1/users/:id
PATCH  /api/v1/users/:id
DELETE /api/v1/users/:id

POST   /api/v1/access-requests                    — создать заявку
GET    /api/v1/access-requests                    — список (с фильтрацией по статусу)
POST   /api/v1/access-requests/:id/approve        — согласовать (manager/admin)
POST   /api/v1/access-requests/:id/reject         — отклонить

POST   /api/v1/xray/clients/issue/:user_id        — выпустить VLESS-клиента
GET    /api/v1/xray/clients/me                    — получить свой клиент (subscription URL)
GET    /api/v1/xray/clients                       — список всех клиентов (admin)
POST   /api/v1/xray/clients/:id/revoke            — отозвать (admin)
GET    /api/v1/xray/clients/:id/url               — получить subscription URL
GET    /api/v1/xray/clients/:id/qr                — получить QR-код (PNG)
GET    /api/v1/sub/:token                         — publicly accessible subscription URL (по токену)

GET    /api/v1/policies                           — список политик
POST   /api/v1/policies                           — создать политику
PATCH  /api/v1/policies/:id

GET    /api/v1/audit                              — журнал событий (с фильтрацией и пагинацией)
GET    /api/v1/audit/export                       — экспорт в JSON/CSV
```

---

## Интеграция с XRay

### Базовая схема

1. На стенде поднят контейнер `xray-core` с конфигом по умолчанию (`xray/config.json`).
2. В конфиге одна inbound-секция VLESS+Reality:
   - `port`: 443 (или нестандартный, например 8443 для стенда)
   - `protocol`: `vless`
   - `settings.clients`: массив клиентов (изначально пустой)
   - `streamSettings.security`: `reality`
   - `streamSettings.realitySettings`:
     - `dest`: `www.microsoft.com:443` (под кого маскируемся)
     - `serverNames`: `["www.microsoft.com"]`
     - `privateKey`: сгенерировать через `xray x25519`
     - `shortIds`: массив коротких ID (можно один пустой `""` для упрощения)
3. Сервис `internal/services/xray.go` умеет:
   - **Добавить клиента:** прочитать config.json → добавить объект `{id: <uuid>, email: <username@vpn>, flow: "xtls-rprx-vision"}` в массив `clients` → atomically записать config.json → послать XRay сигнал SIGHUP или `xray run -c config.json` reload (или просто перезапустить контейнер — для стенда норм)
   - **Удалить клиента:** прочитать config.json → удалить объект по `id` → atomic write → reload
   - **Сгенерировать subscription URL:**  
     `vless://<uuid>@<server-host>:<port>?type=tcp&security=reality&pbk=<public-key>&fp=chrome&sni=<sni>&sid=<short-id>&spx=%2F&flow=xtls-rprx-vision#<name>`
   - **Сгенерировать QR-код:** обычная библиотека Go типа `github.com/skip2/go-qrcode`
4. Все операции пишутся в `audit_log`.

### Альтернативы

- **Простой вариант** (для стенда): перезапись config.json + restart XRay контейнера. Стабильно, не требует gRPC. Минус: ~1 сек downtime на reload. Для прототипа нормально.
- **Продвинутый вариант** (можно упомянуть в Заключении как направление развития): использовать XRay API через gRPC (`HandlerService.AlterInbound`) — добавлять/удалять клиентов на лету без перезапуска. Требует включения api-секции в config.json и работы с protobuf-моделями. Сложнее, но zero-downtime.

---

## Скриншоты, которые нужны для отчёта

Снимать заранее, в высоком разрешении (потом ужимать только при вставке):

1. Стартовый экран (логин)
2. Главная страница админки
3. Список пользователей
4. Форма создания пользователя
5. Список заявок на доступ
6. Окно согласования заявки
7. Сгенерированный VLESS-клиент в админке (с замазанными UUID и приватным ключом, но видна структура subscription URL)
8. QR-код subscription URL
9. Импорт URL в клиенте (V2RayN, NekoBox или Hiddify) — для иллюстрации применения
10. Успешное подключение (статус в клиенте)
11. Журнал событий (список)
12. Карточка отдельного события из журнала
13. Окно отзыва доступа
14. Запись об отзыве в журнале
15. Структура БД (можно через DBeaver/pgAdmin)
16. Сетевая схема стенда (отдельно нарисовать в draw.io или mermaid)

---

## Что демонстрировать на защите

5-минутное демо:
1. Запуск стенда: `docker compose up -d` (запуск **заранее**, чтобы не ждать загрузки)
2. Открыть админку
3. Создать пользователя
4. Согласовать заявку
5. Выпустить VLESS-клиента → показать QR/subscription URL
6. (Опционально) импортировать URL в клиент на телефоне, подключиться, показать что работает
7. Показать журнал
8. Отозвать доступ
9. Показать что отзыв тоже в журнале
10. (Опционально) показать что клиент больше не подключается

**Резерв:** записать видео всего сценария заранее. Если стенд не запустится — показать видео.

---

## Что писать в Главе 4 ВКР про стенд

После того как стенд готов:
- Архитектура реализации (схема компонентов: backend, frontend, БД, XRay, nginx)
- Описание модели данных (ER-диаграмма через `pgAdmin` или `dbdiagram.io`)
- Описание API (таблица эндпоинтов)
- Описание ключевых модулей (с фрагментами кода в приложении):
  - sqlc-сгенерированные query-функции (для иллюстрации type-safe подхода)
  - Сервис управления XRay (генерация UUID, обновление config.json, reload)
  - JWT middleware и Argon2id хеширование паролей
- Описание интеграции с XRay (через perезапись config.json)
- Описание журнала событий (с примерами JSON-записей)
- Сценарии тестирования (5–7 сценариев): выпуск клиента, отзыв клиента, попытка повторного использования отозванного UUID, проверка прав ролей, попытка несанкционированного доступа
- Результаты тестирования (что работает, какие ограничения)
- Скриншоты в каждом разделе

Объём раздела по стенду в ВКР: 15–25 страниц + приложения с листингами.

---

## Полезные ссылки и команды

```bash
# Генерация ключей Reality
docker run --rm teddysun/xray xray x25519

# Генерация UUID для VLESS
docker run --rm teddysun/xray xray uuid

# Установка sqlc
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Установка goose
go install github.com/pressly/goose/v3/cmd/goose@latest

# Генерация Go-кода из SQL после изменения queries/*.sql
sqlc generate

# Создание новой миграции
goose -dir migrations create add_xxx sql

# Применение миграций
goose -dir migrations postgres "$DATABASE_URL" up
```

**Документация:**
- Fiber: https://docs.gofiber.io/
- sqlc: https://docs.sqlc.dev/
- goose: https://github.com/pressly/goose
- pgx: https://github.com/jackc/pgx
- XRay-core: https://github.com/XTLS/Xray-core
- VLESS+Reality: https://github.com/XTLS/REALITY
- Vue 3: https://vuejs.org/
- Pinia: https://pinia.vuejs.org/
- PrimeVue: https://primevue.org/

---

## Клиенты для тестирования VLESS+Reality

Для тестирования с стороны клиента (подключение к стенду):

- **V2RayN** (Windows) — самый популярный
- **NekoBox** (Android, Windows) — современный, удобный
- **Hiddify** (iOS, Android, Windows, Mac, Linux) — кроссплатформенный, поддерживает subscription URL
- **Streisand** (iOS) — для iPhone
- **Nekoray** (Windows, Linux) — для разработчиков

Все они поддерживают импорт subscription URL вида `vless://...`, который генерируется нашим бэкендом.
