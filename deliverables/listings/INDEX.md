# Приложение А — листинги

Все листинги извлечены без сокращений из текущей версии репозитория
`a5426e9` (`git rev-parse --short HEAD`).
В шапке каждого файла указано имя листинга, исходный путь и git rev.

| Листинг | Файл | Исходный путь в репозитории | Строк (с шапкой) |
|---|---|---|---:|
| А.03 | `A03_users_queries.sql` | `internal/repository/queries/users.sql` | 43 |
| А.06 | `A06_config_manager.go` | `internal/services/xray/config.go` | 185 |
| А.07 | `A07_reloader.go` | `internal/services/xray/reload.go` | 60 |
| А.08 | `A08_subscription_builder.go` | `internal/services/xray/subscription.go` | 41 |
| А.09 | `A09_service.go` | `internal/services/xray/service.go` (методы `IssueClient`, `RevokeClient`) | 105 |
| А.10 | `A10_auditor.go` | `internal/services/audit.go` (метод `Auditor.Log`) | 41 |
| А.12 | `A12_auth_store.ts` | `frontend/src/stores/auth.ts` | 74 |
| А.13 | `A13_http_client.ts` | `frontend/src/api/client.ts` | 36 |
| А.14 | `A14_LoginView.vue` | `frontend/src/views/LoginView.vue` | 61 |
| А.15 | `A15_XrayClientsView.vue` | `frontend/src/views/XrayClientsView.vue` | 167 |

> Примечание: файл `A10_auditor.go` содержит только метод `Auditor.Log`
> и формирование `event_id`; вспомогательные типы `Event`, `Auditor`,
> `NewAuditor` находятся в том же файле `internal/services/audit.go`,
> но вынесены за пределы листинга по тексту отчёта.
