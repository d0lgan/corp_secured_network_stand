# XRay (VLESS + Reality)

В этом каталоге — шаблон конфигурации XRay-core и entrypoint-скрипт,
подставляющий приватный ключ Reality из переменной окружения в шаблон.

## Файлы

- `config.json` — шаблон конфигурации XRay (одна inbound-секция VLESS+Reality).
  `settings.clients` пустой — записи появляются при выпуске VLESS-клиентов
  через backend. Поле `privateKey` содержит плейсхолдер `${XRAY_REALITY_PRIVATE_KEY}`,
  который подменяет `entrypoint.sh`.
- `entrypoint.sh` — `sed` подставляет ключ в копию конфига `/tmp/xray-config.json`
  (чтобы не мутировать смонтированный с хоста файл) и запускает `xray run -c`.

## Параметры Reality в шаблоне

- `dest`: `www.microsoft.com:443` — реальный TLS-сайт, под который маскируемся.
- `serverNames`: `["www.microsoft.com"]` — SNI, который клиент должен указать в запросе.
- `shortIds`: `[""]` — пустой short ID для упрощения стенда (1 значение).
- `privateKey`: подставляется из `XRAY_REALITY_PRIVATE_KEY` (см. `.env.example`).

## Генерация ключей Reality

```bash
docker run --rm teddysun/xray xray x25519
```

Команда напечатает пару ключей:

```
Private key: cP...
Public key:  Hc...
```

- `Private key` (43 символа base64) → положить в `.env` как `XRAY_REALITY_PRIVATE_KEY`.
  Никогда не публиковать.
- `Public key` (43 символа base64) → положить в `.env` как `XRAY_REALITY_PUBLIC_KEY`.
  Этот ключ нужно отдавать клиенту в составе `vless://...?pbk=<public-key>`.
- `shortIds` — массив коротких идентификаторов (hex, длина 0..16 символов).
  Для стенда достаточно одного пустого `""`.
- `SNI` — имя хоста, под который маскируемся. Должно совпадать с `serverNames`
  в `config.json`.

## Subscription URL для клиента

После выпуска клиента бэкенд генерирует URL вида:

```
vless://<client-uuid>@<XRAY_SERVER_HOST>:<XRAY_SERVER_PORT>?type=tcp&security=reality&pbk=<XRAY_REALITY_PUBLIC_KEY>&fp=chrome&sni=<XRAY_SNI>&sid=<XRAY_SHORT_ID>&spx=%2F&flow=xtls-rprx-vision#<name>
```

Импортируется в V2RayN, NekoBox, Hiddify и т.п.

## Reload XRay после изменения config.json

На стенде применяется простой подход: backend перезапускает контейнер `xray`
через `docker.sock` (`docker restart xray`). Минус — около 1 секунды downtime.
В прод-варианте — gRPC `HandlerService.AlterInbound`.
