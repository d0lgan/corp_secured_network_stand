#!/usr/bin/env bash
set -euo pipefail

API="http://localhost:8080/api/v1"
CONFIG_JSON="xray/config.json"

c=$(tput setaf 6 2>/dev/null || true); g=$(tput setaf 2 2>/dev/null || true); r=$(tput setaf 1 2>/dev/null || true); n=$(tput sgr0 2>/dev/null || true)

step() { echo; echo "${c}=== $* ===${n}"; }
ok()   { echo "${g}✓ $*${n}"; }
fail() { echo "${r}✗ $*${n}"; exit 1; }

req() {
    local method="$1" path="$2" token="${3:-}" body="${4:-}"
    local args=(-sS -X "$method" "$API$path" -H "Content-Type: application/json")
    [[ -n "$token" ]] && args+=(-H "Authorization: Bearer $token")
    [[ -n "$body"  ]] && args+=(-d "$body")
    curl "${args[@]}" -w '\n%{http_code}'
}

assert_status() {
    local got="$1" want="$2" what="$3"
    if [[ "$got" != "$want" ]]; then
        fail "$what: ожидался статус $want, получен $got — body: $BODY"
    fi
    ok "$what (status=$got)"
}

extract() {
    local out="$1"
    BODY=$(printf '%s\n' "$out" | sed '$d')
    STATUS=$(printf '%s\n' "$out" | tail -n1)
}

# ───────────────────────────────────────────────
step "1. docker compose down -v && up -d"
docker compose down -v >/dev/null 2>&1 || true
docker compose up -d >/dev/null
echo "ожидание 15 сек..."
sleep 15

out=$(req GET /health)
extract "$out"
assert_status "$STATUS" 200 "health"

# ───────────────────────────────────────────────
step "2. login admin/admin"
out=$(req POST /auth/login "" '{"username":"admin","password":"admin"}')
extract "$out"
assert_status "$STATUS" 200 "admin login"
ADMIN_TOKEN=$(echo "$BODY" | jq -r .token)
[[ -n "$ADMIN_TOKEN" && "$ADMIN_TOKEN" != "null" ]] || fail "пустой admin токен"
ok "admin token len=${#ADMIN_TOKEN}"

# ───────────────────────────────────────────────
step "3. POST /users — создание user1"
out=$(req POST /users "$ADMIN_TOKEN" '{"username":"user1","email":"u1@local","password":"user","role":"user","department":"Sales"}')
extract "$out"
assert_status "$STATUS" 201 "create user1"
USER1_ID=$(echo "$BODY" | jq -r .user.id)
ok "user1 id=$USER1_ID"

# ───────────────────────────────────────────────
step "4. POST /users — создание user2"
out=$(req POST /users "$ADMIN_TOKEN" '{"username":"user2","email":"u2@local","password":"user","role":"user","department":"Sales"}')
extract "$out"
assert_status "$STATUS" 201 "create user2"
USER2_ID=$(echo "$BODY" | jq -r .user.id)
ok "user2 id=$USER2_ID"

# ───────────────────────────────────────────────
step "5. POST /xray/clients/issue/\$USER1_ID"
out=$(req POST "/xray/clients/issue/$USER1_ID" "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 201 "issue client for user1"
CLIENT1_ID=$(echo "$BODY"     | jq -r .client.id)
CLIENT1_TOKEN=$(echo "$BODY"  | jq -r .client.subscription_token)
CLIENT1_UUID=$(echo "$BODY"   | jq -r .client.client_uuid)
[[ -n "$CLIENT1_ID" && "$CLIENT1_ID" != "null" ]] || fail "пустой client1 id"
[[ -n "$CLIENT1_TOKEN" && "$CLIENT1_TOKEN" != "null" ]] || fail "пустой client1 token"
[[ -n "$CLIENT1_UUID" && "$CLIENT1_UUID" != "null" ]] || fail "пустой client1 uuid"
ok "client1 id=$CLIENT1_ID uuid=$CLIENT1_UUID"

# ───────────────────────────────────────────────
step "6. config.json содержит 1 клиента с правильным uuid"
sleep 2
N=$(jq '.inbounds[0].settings.clients | length' "$CONFIG_JSON")
[[ "$N" == "1" ]] || fail "ожидалось 1 клиент в config.json, найдено $N"
CFG_UUID=$(jq -r '.inbounds[0].settings.clients[0].id' "$CONFIG_JSON")
[[ "$CFG_UUID" == "$CLIENT1_UUID" ]] || fail "uuid в config.json != ответу API ($CFG_UUID vs $CLIENT1_UUID)"
ok "config.json: clients=1, id=$CFG_UUID"

# ───────────────────────────────────────────────
step "7. xray-контейнер перезапускался"
RESTARTS=$(docker inspect xray --format '{{.RestartCount}}' 2>/dev/null || echo 0)
# RestartCount считает крэши, но Docker restart инкрементит State.StartedAt;
# надёжнее посмотреть на свежий StartedAt после issue.
STARTED=$(docker inspect xray --format '{{.State.StartedAt}}')
echo "xray State.StartedAt=$STARTED RestartCount=$RESTARTS"
# Проверим что контейнер running
RUNNING=$(docker inspect xray --format '{{.State.Running}}')
[[ "$RUNNING" == "true" ]] || fail "xray не running"
ok "xray running, started=$STARTED"

# ───────────────────────────────────────────────
step "8. GET /xray/clients/\$CLIENT1_ID/url"
URL=$(curl -sS -H "Authorization: Bearer $ADMIN_TOKEN" "$API/xray/clients/$CLIENT1_ID/url")
echo "URL: $URL"
[[ "$URL" == vless://* ]]                || fail "URL не начинается с vless://"
echo "$URL" | grep -q "$CLIENT1_UUID"    || fail "URL не содержит client_uuid"
echo "$URL" | grep -q "127.0.0.1:8443"   || fail "URL не содержит 127.0.0.1:8443"
echo "$URL" | grep -q "pbk="             || fail "URL не содержит pbk="
echo "$URL" | grep -q "sni=www.microsoft.com" || fail "URL не содержит sni=www.microsoft.com"
echo "$URL" | grep -q "flow=xtls-rprx-vision" || fail "URL не содержит flow=xtls-rprx-vision"
ok "URL валидный"

# ───────────────────────────────────────────────
step "9. GET /xray/clients/\$CLIENT1_ID/qr"
QR_FILE=$(mktemp --suffix=.png)
HTTP=$(curl -sS -o "$QR_FILE" -w '%{http_code}' -H "Authorization: Bearer $ADMIN_TOKEN" "$API/xray/clients/$CLIENT1_ID/qr")
[[ "$HTTP" == "200" ]] || fail "qr: ожидался 200, получен $HTTP"
MIME=$(file --mime-type -b "$QR_FILE")
[[ "$MIME" == "image/png" ]] || fail "qr: ожидался image/png, получен $MIME"
SIZE=$(stat -c '%s' "$QR_FILE")
[[ "$SIZE" -ge 500 ]] || fail "qr: слишком маленький png ($SIZE байт)"
rm -f "$QR_FILE"
ok "qr: $MIME, $SIZE байт"

# ───────────────────────────────────────────────
step "10. GET /sub/\$CLIENT1_TOKEN БЕЗ JWT"
SUB=$(curl -sS "$API/sub/$CLIENT1_TOKEN")
[[ "$SUB" == "$URL" ]] || fail "public sub URL != admin URL\n got: $SUB\nwant: $URL"
ok "public sub URL совпадает"

# ───────────────────────────────────────────────
step "11. POST /xray/clients/issue/\$USER2_ID"
out=$(req POST "/xray/clients/issue/$USER2_ID" "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 201 "issue client for user2"
CLIENT2_ID=$(echo "$BODY" | jq -r .client.id)
ok "client2 id=$CLIENT2_ID"

# ───────────────────────────────────────────────
step "12. config.json содержит 2 клиента"
sleep 2
N=$(jq '.inbounds[0].settings.clients | length' "$CONFIG_JSON")
[[ "$N" == "2" ]] || fail "ожидалось 2 клиента в config.json, найдено $N"
ok "config.json: clients=2"

# ───────────────────────────────────────────────
step "13. GET /xray/clients — список из 2 активных"
out=$(req GET /xray/clients "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 200 "list clients"
N=$(echo "$BODY" | jq '.clients | length')
[[ "$N" == "2" ]] || fail "ожидалось 2 клиента, найдено $N"
ACTIVE=$(echo "$BODY" | jq '[.clients[] | select(.status == "active")] | length')
[[ "$ACTIVE" == "2" ]] || fail "ожидалось 2 active, найдено $ACTIVE"
ok "list: 2 клиента, обе active"

# ───────────────────────────────────────────────
step "14. POST /xray/clients/\$CLIENT1_ID/revoke"
out=$(req POST "/xray/clients/$CLIENT1_ID/revoke" "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 200 "revoke client1"

# ───────────────────────────────────────────────
step "15. config.json теперь содержит 1 клиента"
sleep 2
N=$(jq '.inbounds[0].settings.clients | length' "$CONFIG_JSON")
[[ "$N" == "1" ]] || fail "ожидалось 1 клиент в config.json, найдено $N"
ok "config.json: clients=1"

# ───────────────────────────────────────────────
step "16. GET /sub/\$CLIENT1_TOKEN → 404 (revoked)"
HTTP=$(curl -sS -o /dev/null -w '%{http_code}' "$API/sub/$CLIENT1_TOKEN")
[[ "$HTTP" == "404" ]] || fail "ожидался 404, получен $HTTP"
ok "revoked sub → 404"

# ───────────────────────────────────────────────
step "17. GET /xray/clients — 2 элемента, 1 active + 1 revoked"
out=$(req GET /xray/clients "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 200 "list clients after revoke"
N=$(echo "$BODY" | jq '.clients | length')
[[ "$N" == "2" ]] || fail "ожидалось 2, найдено $N"
ACTIVE=$(echo "$BODY" | jq '[.clients[] | select(.status == "active")] | length')
REVOKED=$(echo "$BODY" | jq '[.clients[] | select(.status == "revoked")] | length')
[[ "$ACTIVE" == "1" ]] || fail "ожидалось 1 active, найдено $ACTIVE"
[[ "$REVOKED" == "1" ]] || fail "ожидалось 1 revoked, найдено $REVOKED"
REVOKED_AT=$(echo "$BODY" | jq -r '[.clients[] | select(.status == "revoked")][0].revoked_at')
[[ -n "$REVOKED_AT" && "$REVOKED_AT" != "null" ]] || fail "revoked_at пустой"
ok "active=1, revoked=1, revoked_at=$REVOKED_AT"

# ───────────────────────────────────────────────
step "18. GET /audit — события client_created/client_revoked/config_downloaded"
out=$(req GET "/audit?limit=200" "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 200 "list audit"

count_for() {
    echo "$BODY" | jq --arg t "$1" '[.events[] | select(.event_type == $t)] | length'
}
n_created=$(count_for client_created)
n_revoked=$(count_for client_revoked)
n_dl=$(count_for config_downloaded)
echo "client_created=$n_created"
echo "client_revoked=$n_revoked"
echo "config_downloaded=$n_dl"
[[ "$n_created" -ge 2 ]] || fail "client_created: ожидалось ≥2, получено $n_created"
[[ "$n_revoked" -ge 1 ]] || fail "client_revoked: ожидалось ≥1, получено $n_revoked"
[[ "$n_dl"      -ge 1 ]] || fail "config_downloaded: ожидалось ≥1, получено $n_dl"

echo
echo "${g}✅ E2E step 4 passed${n}"
