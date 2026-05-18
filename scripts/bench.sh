#!/usr/bin/env bash
# scripts/bench.sh — функциональные замеры производительности стенда.
# Использует hey (github.com/rakyll/hey), запускается через одноразовый
# контейнер golang:1.24-alpine — это снимает зависимость от установленного
# на хосте Go/hey. На входе ожидает работающий стенд (docker compose up -d).
set -euo pipefail

API="http://localhost:8080/api/v1"
OUT_DIR="$(cd "$(dirname "$0")/.." && pwd)/deliverables/bench"
RAW="$OUT_DIR/raw-output.txt"
GOPATH_DIR="/tmp/csns-gopath"

mkdir -p "$OUT_DIR" "$GOPATH_DIR"

# Установка hey (если ещё не установлена).
if [[ ! -x "$GOPATH_DIR/bin/hey" ]]; then
    echo "Устанавливаю hey..."
    docker run --rm -v "$GOPATH_DIR:/go" golang:1.24-alpine sh -c "go install github.com/rakyll/hey@latest"
fi

# Запуск hey через docker run --network host (чтобы видеть localhost:8080).
hey_run() {
    docker run --rm --network host -v "$GOPATH_DIR:/go" --entrypoint /go/bin/hey golang:1.24-alpine "$@"
}

echo "=== bench: $(date -u +%FT%TZ) ===" | tee "$RAW"

# 1. Получаем JWT-токен админа.
TOKEN=$(curl -sS -X POST "$API/auth/login" -H 'Content-Type: application/json' \
    -d '{"username":"admin","password":"admin"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
[[ -n "$TOKEN" ]] || { echo "не удалось получить токен"; exit 1; }

run() {
    local title="$1"; shift
    echo | tee -a "$RAW"
    echo "--- $title ---" | tee -a "$RAW"
    echo "command: hey $*" | tee -a "$RAW"
    hey_run "$@" | tee -a "$RAW"
}

run "GET /api/v1/health (без auth)" \
    -n 5000 -c 50 -m GET "$API/health"

run "GET /api/v1/users (admin token)" \
    -n 2000 -c 20 -m GET -H "Authorization: Bearer $TOKEN" "$API/users"

run "GET /api/v1/audit?limit=50 (admin token)" \
    -n 2000 -c 20 -m GET -H "Authorization: Bearer $TOKEN" "$API/audit?limit=50"

echo
echo "Raw → $RAW"
