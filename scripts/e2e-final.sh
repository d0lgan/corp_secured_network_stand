#!/usr/bin/env bash
set -euo pipefail

API="http://localhost:8080/api/v1"
WEB="http://localhost:5173"
CONFIG_JSON="xray/config.json"

c=$(tput setaf 6 2>/dev/null || true); g=$(tput setaf 2 2>/dev/null || true); r=$(tput setaf 1 2>/dev/null || true); y=$(tput setaf 3 2>/dev/null || true); n=$(tput sgr0 2>/dev/null || true)
step() { echo; echo "${c}=== $* ===${n}"; }
ok()   { echo "${g}✓ $*${n}"; }
warn() { echo "${y}! $*${n}"; }
fail() { echo "${r}✗ $*${n}"; exit 1; }

req() {
    local method="$1" path="$2" token="${3:-}" body="${4:-}"
    local args=(-sS -X "$method" "$API$path" -H "Content-Type: application/json")
    [[ -n "$token" ]] && args+=(-H "Authorization: Bearer $token")
    [[ -n "$body"  ]] && args+=(-d "$body")
    curl "${args[@]}" -w '\n%{http_code}'
}
extract() {
    BODY=$(printf '%s\n' "$1" | sed '$d')
    STATUS=$(printf '%s\n' "$1" | tail -n1)
}
assert_status() {
    [[ "$1" == "$2" ]] || fail "$3: ожидался $2, получен $1 — body: ${BODY:-}"
    ok "$3 (status=$1)"
}
psql_q() {
    docker compose exec -T postgres psql -U postgres -d vpn_admin -At -c "$1"
}

# ───────────────────────────────────────────────
step "1. Очистка и сборка стенда"
docker compose down -v >/dev/null 2>&1 || true
# WHY: xray/config.json — bind-mounted на хост, переживает `down -v`.
# Сбрасываем clients=[] чтобы счётчики в проверках были детерминированны.
tmp=$(mktemp)
jq '.inbounds[0].settings.clients = []' "$CONFIG_JSON" > "$tmp" && mv "$tmp" "$CONFIG_JSON"
docker compose up -d --build >/dev/null
echo "ожидание 30 сек (vite + xray дольше всех стартуют)..."
sleep 30

# ───────────────────────────────────────────────
step "2. Health-чек инфраструктуры"
out=$(req GET /health); extract "$out"; assert_status "$STATUS" 200 "backend /health"
HTTP=$(curl -sS -o /dev/null -w '%{http_code}' "$WEB/")
[[ "$HTTP" == "200" ]] || fail "frontend / не 200, получен $HTTP"
ok "frontend / (status=$HTTP)"

ps=$(docker compose ps --format json)
for svc in csns_postgres csns_backend csns_frontend xray; do
    state=$(echo "$ps" | jq -r --arg n "$svc" 'select(.Name == $n) | .State' 2>/dev/null || echo "")
    if [[ "$state" != "running" ]]; then
        fail "$svc не running (state=$state)"
    fi
done
ok "все 4 контейнера running"

# ───────────────────────────────────────────────
step "3. Auth + Users (admin/admin → manager1, user1)"
out=$(req POST /auth/login "" '{"username":"admin","password":"admin"}'); extract "$out"
assert_status "$STATUS" 200 "admin login"
ADMIN_TOKEN=$(echo "$BODY" | jq -r .token)

out=$(req POST /users "$ADMIN_TOKEN" '{"username":"manager1","email":"mgr@local","password":"manager","role":"manager","department":"Ops"}')
extract "$out"; assert_status "$STATUS" 201 "create manager1"

out=$(req POST /users "$ADMIN_TOKEN" '{"username":"user1","email":"u1@local","password":"user","role":"user","department":"Sales"}')
extract "$out"; assert_status "$STATUS" 201 "create user1"
USER1_ID=$(echo "$BODY" | jq -r .user.id)

out=$(req POST /auth/login "" '{"username":"user1","password":"user"}'); extract "$out"
assert_status "$STATUS" 200 "user1 login"
USER_TOKEN=$(echo "$BODY" | jq -r .token)

out=$(req POST /auth/login "" '{"username":"user1","password":"WRONG"}'); extract "$out"
assert_status "$STATUS" 401 "wrong password → 401"

out=$(req POST /users "$USER_TOKEN" '{"username":"x","password":"y","role":"user"}'); extract "$out"
assert_status "$STATUS" 403 "user1 → POST /users → 403"

# ───────────────────────────────────────────────
step "4. Access-request flow"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
TOMORROW=$(date -u -d "+1 day" +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || date -u -v+1d +"%Y-%m-%dT%H:%M:%SZ")
out=$(req POST /access-requests "$USER_TOKEN" "{\"purpose\":\"доступ к 1С\",\"requested_resources\":[\"10.0.0.0/24\"],\"valid_from\":\"$NOW\",\"valid_until\":\"$TOMORROW\"}")
extract "$out"; assert_status "$STATUS" 201 "create access-request"
REQ_ID=$(echo "$BODY" | jq -r .request.id)

out=$(req POST /auth/login "" '{"username":"manager1","password":"manager"}'); extract "$out"
assert_status "$STATUS" 200 "manager1 login"
MGR_TOKEN=$(echo "$BODY" | jq -r .token)

out=$(req POST "/access-requests/$REQ_ID/approve" "$MGR_TOKEN"); extract "$out"
assert_status "$STATUS" 200 "manager1 approve"

out=$(req GET "/access-requests?status=approved" "$ADMIN_TOKEN"); extract "$out"
n=$(echo "$BODY" | jq '.requests | length')
[[ "$n" -ge 1 ]] || fail "approved requests: ожидалось ≥1, найдено $n"
ok "approved requests=$n"

# ───────────────────────────────────────────────
step "5. XRay issue + sub + revoke"
out=$(req POST "/xray/clients/issue/$USER1_ID" "$ADMIN_TOKEN"); extract "$out"
assert_status "$STATUS" 201 "issue VLESS-клиента"
CLIENT_ID=$(echo "$BODY" | jq -r .client.id)
CLIENT_UUID=$(echo "$BODY" | jq -r .client.client_uuid)
CLIENT_TOKEN=$(echo "$BODY" | jq -r .client.subscription_token)

sleep 2
N=$(jq '.inbounds[0].settings.clients | length' "$CONFIG_JSON")
[[ "$N" == "1" ]] || fail "config.json clients=$N (ожидалось 1)"
CFG=$(jq -r '.inbounds[0].settings.clients[0].id' "$CONFIG_JSON")
[[ "$CFG" == "$CLIENT_UUID" ]] || fail "config.json uuid mismatch"
ok "config.json содержит выпущенного клиента"

URL=$(curl -sS -H "Authorization: Bearer $ADMIN_TOKEN" "$API/xray/clients/$CLIENT_ID/url")
[[ "$URL" == vless://* ]] || fail "URL не начинается с vless://"
ok "GET /xray/clients/:id/url"

QR_FILE=$(mktemp --suffix=.png)
HTTP=$(curl -sS -o "$QR_FILE" -w '%{http_code}' -H "Authorization: Bearer $ADMIN_TOKEN" "$API/xray/clients/$CLIENT_ID/qr")
[[ "$HTTP" == "200" ]] || fail "qr: $HTTP"
MIME=$(file --mime-type -b "$QR_FILE")
[[ "$MIME" == "image/png" ]] || fail "qr mime: $MIME"
SIZE=$(stat -c '%s' "$QR_FILE"); rm -f "$QR_FILE"
[[ "$SIZE" -ge 500 ]] || fail "qr size: $SIZE"
ok "QR: image/png, $SIZE байт"

SUB=$(curl -sS "$API/sub/$CLIENT_TOKEN")
[[ "$SUB" == "$URL" ]] || fail "public sub != admin url"
ok "GET /sub/:token БЕЗ JWT"

out=$(req POST "/xray/clients/$CLIENT_ID/revoke" "$ADMIN_TOKEN"); extract "$out"
assert_status "$STATUS" 200 "revoke"

sleep 2
N=$(jq '.inbounds[0].settings.clients | length' "$CONFIG_JSON")
[[ "$N" == "0" ]] || fail "config.json после revoke clients=$N (ожидалось 0)"
ok "config.json пустой после revoke"

HTTP=$(curl -sS -o /dev/null -w '%{http_code}' "$API/sub/$CLIENT_TOKEN")
[[ "$HTTP" == "404" ]] || fail "revoked sub: $HTTP"
ok "revoked sub → 404"

# ───────────────────────────────────────────────
step "6. Audit с фильтром"
out=$(req GET "/audit?event_type=client_created&limit=50" "$ADMIN_TOKEN"); extract "$out"
assert_status "$STATUS" 200 "audit filter=client_created"
n=$(echo "$BODY" | jq '.events | length')
[[ "$n" -ge 1 ]] || fail "client_created: $n"
ok "audit filter client_created → $n"

# ───────────────────────────────────────────────
step "7. Sanity-чек данных в БД"
n_users=$(psql_q "SELECT count(*) FROM users;")
n_admin=$(psql_q "SELECT count(*) FROM users u JOIN roles r ON r.id=u.role_id WHERE r.name='admin';")
n_user=$(psql_q  "SELECT count(*) FROM users u JOIN roles r ON r.id=u.role_id WHERE r.name='user';")
n_mgr=$(psql_q   "SELECT count(*) FROM users u JOIN roles r ON r.id=u.role_id WHERE r.name='manager';")
echo "users=$n_users (admin=$n_admin, user=$n_user, manager=$n_mgr)"
[[ "$n_admin" -ge 1 ]] || fail "admin не найден"
[[ "$n_user"  -ge 1 ]] || fail "user не найден"
[[ "$n_mgr"   -ge 1 ]] || fail "manager не найден"
ok "БД содержит admin/manager/user"

n_audit=$(psql_q "SELECT count(*) FROM audit_log;")
n_types=$(psql_q "SELECT count(DISTINCT event_type) FROM audit_log;")
echo "audit_log: events=$n_audit, distinct types=$n_types"
[[ "$n_audit" -ge 10 ]] || fail "audit_log: ожидалось ≥10 событий, получено $n_audit"
[[ "$n_types" -ge 6  ]] || fail "audit_log: ожидалось ≥6 типов, получено $n_types"
ok "audit_log: ≥10 событий ≥6 типов"

n_active_db=$(psql_q "SELECT count(*) FROM xray_clients WHERE status='active';")
n_in_cfg=$(jq '.inbounds[0].settings.clients | length' "$CONFIG_JSON")
echo "xray_clients active=$n_active_db, в config.json=$n_in_cfg"
[[ "$n_active_db" == "$n_in_cfg" ]] || fail "рассинхрон БД vs config.json"
ok "xray_clients (active) синхронизированы с config.json"

# ───────────────────────────────────────────────
echo
echo "${g}✅ Стенд готов к защите.${n}"
echo "  - Все 4 контейнера running"
echo "  - Auth, users, access-requests, xray, audit — отрабатывают"
echo "  - БД и xray/config.json синхронизированы"
echo
echo "Дальше:"
echo "  • Сделай скриншоты по docs/screenshots/README.md"
echo "  • Запиши демо-видео по docs/demo-video-script.md"
echo "  • git push в приватный репозиторий"
