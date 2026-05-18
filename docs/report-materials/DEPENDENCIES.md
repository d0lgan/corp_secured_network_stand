# Зависимости проекта

Все версии — реальные, взятые из `go.mod`, `frontend/package.json`,
`docker-compose.yml`, `Dockerfile.backend`, `Dockerfile.frontend` и
`docker compose exec xray xray version`.

## Backend (Go)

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

## Frontend (npm)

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

## Инфраструктура

| Компонент          | Источник                  | Версия (фактическая на стенде)                    |
|--------------------|---------------------------|----------------------------------------------------|
| PostgreSQL         | `postgres:16-alpine`      | 16 (alpine-вариант)                                |
| XRay-core          | `teddysun/xray:latest`    | Xray 26.5.9 (commit `1bdb488`, собран `go1.26.3`)  |
| Node (frontend)    | `node:20-alpine`          | 20 (alpine-вариант)                                |
| Go (backend build) | `golang:1.22-alpine`      | 1.22                                               |
| Docker             | системный                 | 29.1.5 (build `0e6fee6`)                           |
| Docker Compose     | системный                 | v5.0.2                                             |
| Хост-ОС            | стенд                      | Ubuntu 24.04.3 LTS, kernel 6.17                   |

## Линковка между бэкендом и инфраструктурой

- Доступ к Docker daemon — через unix-сокет, монтируемый в backend
  как **read-only** (`/var/run/docker.sock:/var/run/docker.sock:ro` в
  `docker-compose.yml`). Бэк использует только `POST /containers/{id}/restart`.
- `xray/config.json` монтируется в backend как **rw**, чтобы
  `ConfigManager` мог переписывать `inbounds[0].settings.clients` через
  `os.OpenFile(... O_WRONLY|O_TRUNC ...)`.
