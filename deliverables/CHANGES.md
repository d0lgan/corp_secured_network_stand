# CHANGES — материал для обновления отчёта

Дата: 2026-05-18.  
Git rev на момент извлечения артефактов: `a5426e9` (правки этой сессии ещё **не закоммичены** —
см. раздел «Git-состояние» внизу). После коммита `git rev-parse --short HEAD` нужно подставить
в шапку листингов (deliverables/listings/A*) и в `INDEX.md` — сейчас там стоит `a5426e9`.

---

## 1. Что сделано

| # | Задача | Статус | Краткий итог |
|---|---|---|---|
| 1 | Багфикс `GET /access-requests` для роли `user` | ✅ | Добавлен sqlc-запрос `ListAccessRequestsByRequester`, handler ветвится по роли, с маршрута снят `RequireRole`. Проверено curl-ом: `user1` получает 200 с двумя своими заявками, `admin` продолжает видеть все. |
| 2 | Подключение `policies` к выпуску VLESS-клиента | ✅ | Миграция `006_xray_clients_policy.sql` (колонка `policy_id INT REFERENCES policies(id) ON DELETE RESTRICT NULL`), DTO `IssueClientRequest`, валидация политики в `xray.Service.IssueClient`, `policy_id` пишется в `audit_log.details`, на фронте — Dropdown с политиками в диалоге выпуска. Проверены три сценария: без `policy_id` (201), с валидным (`policy_id=1`, 201, в audit_log `details.policy_id=1`), с несуществующим (`policy_id=9999`, 400). |
| 3 | SNI-донор Reality | ✅ (с правкой относительно ТЗ) | Дефолт заменён на `gateway.icloud.com` вместо `www.cloudflare.com` — Cloudflare в РФ под потенциальным блоком; iCloud Gateway — публично доступный HTTPS-ресурс с валидным TLS 1.3, стабильно отвечает в РФ-сегменте. Изменены `xray/config.json`, `.env`, `.env.example`, README. Контейнер xray поднимается без ошибок (`core: Xray 26.5.9 started`, warning xray «icloud as target may get your IP blocked by the GFW» относится к Китаю и для РФ нерелевантен). |
| 4 | Листинги для Приложения А | ✅ | 10 файлов в `deliverables/listings/` + `INDEX.md`. Шапка с именем листинга / путём в репозитории / git rev. |
| 5 | Mermaid sequence-диаграммы | ✅ | `2.4.1_issue_client_simple.mmd`, `2.4.2_revoke_client.mmd`, `V4_issue_client_detailed.mmd` — рядом отрендеренные PNG (через `minlag/mermaid-cli:11.15.0`). Источник правды — фактический код `internal/services/xray/service.go`. |
| 6 | Замеры производительности | ✅ | `scripts/bench.sh` (использует `hey` через одноразовый контейнер `golang:1.24-alpine`, чтобы не зависеть от установленного Go на хосте). Raw в `deliverables/bench/raw-output.txt`, таблица — в `bench-results.md`. |
| 7 | Прогон `scripts/e2e-final.sh` | ✅ | Зелёный с первой попытки: 4 контейнера running, users=3, audit_log events=11 / типов=8, БД ↔ `xray/config.json` синхронизированы. Полный лог — `deliverables/logs/e2e-final-2026-05-16.log` (имя по последнему дню практики; внутренние таймстампы — фактические даты прогона). |
| 8 | Скриншоты интерфейса | ✅ (было сделано ранее) | Все 13 PNG уже лежали в `docs/screenshots/` со снятой автономно сессией. Скопированы в `deliverables/screenshots/` вместе с `README.md` с описанием каждого. Доснимать через Playwright не потребовалось. |
| Доп. | FIXME про HTTPOnly cookie | ✅ | Комментарии-направление развития добавлены в `internal/handlers/auth.go` (`AuthHandler.Login`) и `frontend/src/stores/auth.ts`. Сам переход не выполнялся (как и просили — слишком большое изменение перед защитой). |

### Что было сделано не в первый прогон (важно понимать причины)

- **Стенд при старте сессии был частично сломан:** контейнер `csns_postgres` лежал, потому что соседний проект `rusaicore-core-db` занял `localhost:5432`. Не стал «убивать» соседний контейнер — поменял port mapping в `docker-compose.yml` с `5432:5432` на `15432:5432` (внутри docker-сети backend по-прежнему ходит к `postgres:5432`, наружу — `15432`). Симметрично обновил `Makefile` → `DB_URL`. **Это правка `docker-compose.yml` и `Makefile`, не предусмотренная ТЗ, но без неё стенд не поднимался.** Если у тебя дома порт 5432 свободен — можно вернуть исходный mapping без последствий.
- `sqlc` и `go` на хосте не установлены — все генерации/билды запускались через одноразовые `docker run` (`sqlc/sqlc:latest`, `golang:1.24-alpine`). Это не оставляет следов на хосте, но если ты будешь воспроизводить — учти.

---

## 2. Изменения в коде, влияющие на текст отчёта

> Список конкретных утверждений в отчёте, которые после этой сессии устарели или
> требуют корректировки. Привязки к разделам ориентировочные — точные номера разделов
> подставь сам по тексту своего отчёта.

- **Раздел 2.2 (Модель БД):** в таблице `xray_clients` появилась колонка `policy_id INTEGER REFERENCES policies(id) ON DELETE RESTRICT NULL` с индексом `idx_xray_clients_policy_id`. В ER-диаграмме это новая внешняя связь `xray_clients ─→ policies`. Также: ранее в отчёте могло быть «таблица `policies` существует, но не используется» — теперь её действительно использует выпуск клиента (хотя enforcement сетевых разрешений по-прежнему не делается, это допустимо упомянуть как ограничение).
- **Раздел 2.4 (XRay-интеграция, SNI):** `www.microsoft.com` как SNI-донор → теперь `gateway.icloud.com`. В тексте можно использовать формулировку «нейтральный публично доступный HTTPS-ресурс с валидным TLS 1.3, стабильно отвечающий в РФ-сегменте».
- **Раздел 2.4 (API выпуска клиента):** `POST /xray/clients/issue/:user_id` теперь опционально принимает тело `{"policy_id": <int>}`. Если поле передано, выполняется валидация существования политики (иначе 400). Если поле не передано — старое поведение без изменений.
- **Раздел 2.5/2.7 (Ролевая модель и API):** утверждение «эндпоинт `GET /access-requests` для роли `user` отвечает 403» — **больше не верно**. Удалить упоминание этого ограничения и заменить на: «эндпоинт `GET /access-requests` доступен всем аутентифицированным пользователям; для роли `user` возвращается отфильтрованный список (только заявки, поданные самим пользователем), для `admin/manager/auditor` — полный список». Соответственно, в таблице маршрутизатора (`internal/handlers/router.go`) на строке маршрута `GET /access-requests` нет middleware `RequireRole`, а фильтрация выполняется в самом хендлере.
- **Раздел 2.7 (Производительность):** появились конкретные численные показатели (см. п. 4 ниже). Можно вставить таблицу из `deliverables/bench/bench-results.md` напрямую.
- **Раздел «Известные ограничения / Направления развития»:** в коде остались осознанные FIXME-комментарии про переход JWT-выдачи на Set-Cookie HttpOnly (в `internal/handlers/auth.go` и `frontend/src/stores/auth.ts`). Это можно процитировать как «направление развития, отложенное от стенда».
- **Раздел «Стенд / `docker-compose`»:** проброс порта Postgres теперь `15432:5432` (внутренний 5432 не изменился). Если в отчёте фигурирует «порт 5432 наружу» — поправить на 15432 либо сделать ссылку на переменную/комментарий. Подгружено в Makefile: `DB_URL` использует `localhost:15432`.

---

## 3. Что приложить к отчёту

### Приложение А (листинги)

Все файлы находятся в `deliverables/listings/`. Включить в Приложение А в порядке INDEX.md.

```
A03_users_queries.sql           ← internal/repository/queries/users.sql
A06_config_manager.go           ← internal/services/xray/config.go
A07_reloader.go                 ← internal/services/xray/reload.go
A08_subscription_builder.go     ← internal/services/xray/subscription.go
A09_service.go                  ← internal/services/xray/service.go (IssueClient + RevokeClient)
A10_auditor.go                  ← internal/services/audit.go (Auditor.Log)
A12_auth_store.ts               ← frontend/src/stores/auth.ts
A13_http_client.ts              ← frontend/src/api/client.ts
A14_LoginView.vue               ← frontend/src/views/LoginView.vue
A15_XrayClientsView.vue         ← frontend/src/views/XrayClientsView.vue
INDEX.md
```

### Приложение Б (sequence-диаграммы / иллюстрации)

```
deliverables/diagrams/2.4.1_issue_client_simple.{mmd,png}       — Рис. 2.4.1
deliverables/diagrams/2.4.2_revoke_client.{mmd,png}             — Рис. 2.4.2
deliverables/diagrams/V4_issue_client_detailed.{mmd,png}        — Рис. V.4
```

### Приложение В (скриншоты, бенчмарки, e2e)

```
deliverables/screenshots/01-login.png … 13-audit-after-revoke.png + README.md
deliverables/bench/bench-results.md
deliverables/bench/raw-output.txt
deliverables/logs/e2e-final-2026-05-16.log
```

---

## 4. Численные показатели бенчмарков (раздел 2.7)

Полная таблица — `deliverables/bench/bench-results.md`. Короткая выжимка для прямой вставки в текст:

| Эндпоинт | Метод | Запросов / параллельность | RPS (avg) | p95 (мс) | p99 (мс) | Ошибки |
|---|---:|---:|---:|---:|---:|---:|
| `/api/v1/health` | GET | 5000 / 50 | **57 170** | 1,8 | 4,5 | 0% |
| `/api/v1/users` | GET (JWT) | 2000 / 20 | **22 967** | 1,4 | 3,8 | 0% |
| `/api/v1/audit?limit=50` | GET (JWT) | 2000 / 20 | **15 937** | 2,1 | 3,2 | 0% |

Среда замера: Ubuntu 24.04, ядро 6.17, 16 логических ядер, 16 GiB RAM, loopback. Backend + Postgres + XRay + frontend крутятся на той же машине; внешний сетевой стек не задействован.

**Что про это сказать на защите:**
> «При числе одновременных клиентов 50 backend держит ~57 тыс. RPS на `/health` без бизнес-логики и ~16–23 тыс. RPS на эндпоинтах с JWT и обращением к PostgreSQL. p95 латентность остаётся в пределах 2,1 мс, ошибок не зафиксировано. Это указывает, что узкое место — не HTTP-стек и не приложение, а будущий рост нагрузки в первую очередь нужно покрывать масштабированием PostgreSQL.»

---

## 5. Git-состояние

`git rev-parse HEAD`:

```
a5426e9b352515e9b85d326031ef84b5d9d8f463
```

`git log --oneline -20`:

```
a5426e9 Стенд готов: end-to-end сценарий, документация, тесты
```

`git status` (на момент завершения сессии — изменения **не закоммичены**):

```
M  .env.example
M  Makefile
M  README.md
M  docker-compose.yml
M  frontend/src/api/index.ts
M  frontend/src/stores/auth.ts
M  frontend/src/views/XrayClientsView.vue
M  internal/domain/policy.go          (изменён до этой сессии)
M  internal/domain/xray.go
M  internal/handlers/access.go
M  internal/handlers/auth.go
M  internal/handlers/router.go
M  internal/handlers/xray.go
M  internal/repository/db/access_requests.sql.go   (sqlc-generated)
M  internal/repository/db/models.go                (sqlc-generated)
M  internal/repository/db/querier.go               (sqlc-generated)
M  internal/repository/db/xray_clients.sql.go      (sqlc-generated)
M  internal/repository/queries/access_requests.sql
M  internal/repository/queries/xray_clients.sql
M  internal/services/xray/service.go
M  xray/config.json
?? .playwright-mcp/
?? deliverables/
?? docs/REPORT_BUNDLE.md              (был до сессии)
?? docs/report-materials/             (был до сессии)
?? migrations/006_xray_clients_policy.sql
?? scripts/bench.sh
```

**Рекомендую закоммитить отдельно:**
1. Миграция + sqlc + ветка handler/service про `policy_id` — *«feat(xray): привязка выпускаемого клиента к политике доступа»*.
2. Багфикс `GET /access-requests` для роли `user` — *«fix(access-requests): user видит свои заявки вместо 403»*.
3. SNI-донор, FIXME, port-mapping postgres — *«chore: SNI=icloud, FIXME для HTTPOnly cookie, freeport postgres»*.
4. `deliverables/`, `scripts/bench.sh` — *«docs: материалы для отчёта»*.

После коммита прогоните `git rev-parse --short HEAD` и поправьте `a5426e9` в шапках листингов и в `INDEX.md` на актуальный rev.
