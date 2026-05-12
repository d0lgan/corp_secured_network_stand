#!/bin/sh
set -e

SRC="${XRAY_CONFIG_PATH:-/etc/xray/config.json}"
DST="/tmp/xray-config.json"

if [ -z "${XRAY_REALITY_PRIVATE_KEY:-}" ]; then
    echo "XRAY_REALITY_PRIVATE_KEY is not set" >&2
    exit 1
fi

# Подставляем приватный ключ Reality в шаблон конфигурации.
# Пишем в /tmp, чтобы не модифицировать смонтированный с хоста файл.
sed "s|\${XRAY_REALITY_PRIVATE_KEY}|${XRAY_REALITY_PRIVATE_KEY}|g" "$SRC" > "$DST"

exec xray run -c "$DST"
