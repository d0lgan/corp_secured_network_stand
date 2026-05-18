# Результаты прогона e2e-тестов

Прогон выполнен **2026-05-17** на чистом стенде (`docker compose down -v`
→ полная пересборка образов → `docker compose up -d --build` →
`bash scripts/e2e-final.sh`).

## 1. Перечень e2e-скриптов

Все скрипты — bash + `curl`, без моков, бьют по реальному запущенному
Docker-стенду. Хранятся в `scripts/`.

| Скрипт              | Строк | Что проверяет |
|---------------------|-------|----------------|
| `e2e-step3.sh`      | 185   | Аутентификация + RBAC + CRUD users (admin/admin, создание manager1/user1, 401 при неверном пароле, 403 при попытке user1 создать пользователя). |
| `e2e-step4.sh`      | 215   | Жизненный цикл `access_requests`: создание, list под разными ролями, approve/reject, контроль доступа. |
| `e2e-step5.sh`      | 50    | Выпуск VLESS-клиента, синхронизация `xray/config.json`, subscription URL, QR-PNG, revoke. |
| `e2e-final.sh`      | 190   | Итоговый сценарий «всё подряд»: от пересборки контейнеров до проверки сводных счётчиков в БД и `config.json`. |

## 2. Сценарий e2e-final.sh (по шагам)

1. **Очистка и сборка стенда.** `docker compose down -v` → сброс
   `xray/config.json` до `clients: []` через `jq` → `docker compose up
   -d --build` → ожидание 30 секунд (vite и xray стартуют дольше всех).
2. **Health-чек инфраструктуры.** `GET /api/v1/health` → 200; фронтенд
   `GET /` → 200; `docker compose ps` показывает все 4 контейнера в
   состоянии `running` (postgres — `healthy`).
3. **Auth + Users.** Вход admin/admin → 200 + JWT. Создание manager1
   (role=manager) → 201. Создание user1 (role=user) → 201. Вход user1
   → 200. Вход с неверным паролем → 401. Запрос `POST /users` под
   user1 → 403.
4. **Access-request flow.** Под user1: `POST /access-requests` → 201.
   Под manager1: `POST /access-requests/:id/approve` → 200. В БД
   `SELECT COUNT(*) FROM access_requests WHERE status='approved'` ≥ 1.
5. **XRay issue + sub + revoke.** Под admin: `POST
   /xray/clients/issue/:user1_id` → 201. В `xray/config.json` появилась
   запись с `client_uuid`. `GET /xray/clients/:id/url` → строка
   `vless://...`. `GET /xray/clients/:id/qr` → `image/png` (1186 байт).
   `GET /sub/:token` **без JWT** → 200 (публичная подписка). `POST
   /xray/clients/:id/revoke` → 200. `xray/config.json` пуст. Повторный
   `GET /sub/:token` → 404.
6. **Audit с фильтром.** `GET /audit?event_type=client_created` → 200,
   ровно одна запись.
7. **Sanity-чек данных в БД.** `users=3`, `audit_log: events=11,
   distinct types=8`, `xray_clients active=0` (синхронно с
   `config.json`).

## 3. Результаты последнего прогона (фактические цифры)

### Журнал событий

`SELECT COUNT(*) FROM audit_log` = **11 записей**.

Распределение по типам (`SELECT event_type, COUNT(*) FROM audit_log
GROUP BY event_type ORDER BY 1`):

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
≥ 6 типов из e2e-final.sh.

### Пользователи

`SELECT COUNT(*) FROM users` = **3**.

| Роль    | Кол-во |
|---------|--------|
| admin   | 1      |
| manager | 1      |
| user    | 1      |

### Клиенты VLESS

| Метрика                                                        | Значение |
|-----------------------------------------------------------------|----------|
| `SELECT COUNT(*) FROM xray_clients`                            | 1        |
| `SELECT COUNT(*) FROM xray_clients WHERE status='active'`      | 0        |
| `SELECT COUNT(*) FROM xray_clients WHERE status='revoked'`     | 1        |
| `jq '.inbounds[0].settings.clients \| length' xray/config.json` | 0        |

**Синхронизация БД ↔ конфиг XRay**: ✅ (active в БД = clients в
`config.json`).

### Статус контейнеров (после прогона)

| Контейнер       | Состояние                              | Порты на хосте |
|-----------------|----------------------------------------|----------------|
| `csns_postgres` | Up, **healthy**                        | 5432           |
| `xray`          | Up                                     | 8443           |
| `csns_backend`  | Up                                     | 8080           |
| `csns_frontend` | Up                                     | 5173           |

## 4. Окружение прогона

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
