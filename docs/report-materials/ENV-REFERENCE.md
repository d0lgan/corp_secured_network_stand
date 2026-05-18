# Справочник переменных окружения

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

## Замечания

- Файл `.env` не коммитится (см. `.gitignore`).
- `.env.example` содержит placeholder-значения ключей Reality. **Перед
  развёртыванием в любой реальной среде ключи обязательно
  перегенерируются** командой
  `docker run --rm teddysun/xray xray x25519`.
- `JWT_SECRET` в проде должен подаваться через системы секрет-менеджмента
  (Vault, AWS Secrets Manager, sealed-secrets), а не через `.env`.
- Docker socket монтируется в backend **read-only**
  (`/var/run/docker.sock:/var/run/docker.sock:ro` в `docker-compose.yml`)
  — бэк может только дёргать API, не модифицировать состояние демона
  целиком.
