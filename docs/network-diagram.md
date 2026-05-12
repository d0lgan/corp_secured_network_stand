# Сетевая схема стенда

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

## Открытые порты (на хосте)

| Порт | Сервис    | Протокол | Доступ                                                                 |
|------|-----------|----------|------------------------------------------------------------------------|
| 5173 | frontend  | HTTP     | Браузеры всех ролей (UI стенда)                                        |
| 8080 | backend   | HTTP     | Используется фронтом через proxy; снаружи нужен только для curl/тестов |
| 5432 | postgres  | TCP      | Локальный доступ к БД (для отладки/psql/DBeaver)                       |
| 8443 | xray      | TCP      | Входящий VLESS+Reality для конечных VPN-клиентов                       |

## Bind-mount-ы

- `./xray/config.json` ↔ `/etc/xray/config.json` (rw) — общий для backend и xray.
- `./frontend` ↔ `/app` + анонимный `/app/node_modules` — dev-режим с HMR.
- `/var/run/docker.sock` ↔ `/var/run/docker.sock` (ro) — только в backend.
- Volume `pg_data` — данные PostgreSQL.

## Замечания по безопасности

- `docker.sock` смонтирован в backend-контейнер. На стенде допустимо,
  в проде следует заменить на socket-proxy (`tecnativa/docker-socket-proxy`
  с whitelist `POST /containers/.../restart`).
- HTTP, не HTTPS. Для прода — frontdoor с TLS (nginx/Traefik) перед
  backend и vite/Nginx со статикой.
- В целевой архитектуре конечные VPN-клиенты подключаются к XRay по
  внешнему IP сервера, не к `127.0.0.1`. Параметр `XRAY_SERVER_HOST`
  меняется в `.env` перед раздачей URL.
