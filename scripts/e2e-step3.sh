#!/usr/bin/env bash
set -euo pipefail

API="http://localhost:8080/api/v1"

c=$(tput setaf 6 2>/dev/null || true); g=$(tput setaf 2 2>/dev/null || true); r=$(tput setaf 1 2>/dev/null || true); n=$(tput sgr0 2>/dev/null || true)

step() { echo; echo "${c}=== $* ===${n}"; }
ok()   { echo "${g}✓ $*${n}"; }
fail() { echo "${r}✗ $*${n}"; exit 1; }

req() {
    # req METHOD PATH [TOKEN] [BODY] -> writes "STATUS\nBODY" to stdout
    local method="$1" path="$2" token="${3:-}" body="${4:-}"
    local args=(-sS -X "$method" "$API$path" -H "Content-Type: application/json")
    [[ -n "$token" ]] && args+=(-H "Authorization: Bearer $token")
    [[ -n "$body"  ]] && args+=(-d "$body")
    curl "${args[@]}" -w '\n%{http_code}'
}

assert_status() {
    local got="$1" want="$2" what="$3"
    if [[ "$got" != "$want" ]]; then
        fail "$what: ожидался статус $want, получен $got"
    fi
    ok "$what (status=$got)"
}

extract() {
    # extract STATUS_VAR BODY_VAR < raw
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

# health-чек, чтобы убедиться что бэк жив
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
ok "admin token получен (len=${#ADMIN_TOKEN})"

# ───────────────────────────────────────────────
step "3. /auth/me с admin токеном"
out=$(req GET /auth/me "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 200 "/auth/me"
name=$(echo "$BODY" | jq -r .user.username)
role=$(echo "$BODY" | jq -r .user.role)
[[ "$name" == "admin" ]] || fail "ожидался username=admin, получен $name"
[[ "$role" == "admin" ]] || fail "ожидался role=admin, получен $role"
ok "username=$name, role=$role"

# ───────────────────────────────────────────────
step "4. /auth/me без токена → 401"
out=$(req GET /auth/me)
extract "$out"
assert_status "$STATUS" 401 "/auth/me без токена"

# ───────────────────────────────────────────────
step "5. POST /users — создание manager1"
out=$(req POST /users "$ADMIN_TOKEN" '{"username":"manager1","email":"mgr@local","password":"manager","role":"manager","department":"Ops"}')
extract "$out"
assert_status "$STATUS" 201 "create manager1"
MGR_ID=$(echo "$BODY" | jq -r .user.id)
ok "manager1 id=$MGR_ID"

# ───────────────────────────────────────────────
step "6. POST /users — создание user1"
out=$(req POST /users "$ADMIN_TOKEN" '{"username":"user1","email":"u1@local","password":"user","role":"user","department":"Sales"}')
extract "$out"
assert_status "$STATUS" 201 "create user1"
USER_ID=$(echo "$BODY" | jq -r .user.id)
ok "user1 id=$USER_ID"

# ───────────────────────────────────────────────
step "7. login user1/user"
out=$(req POST /auth/login "" '{"username":"user1","password":"user"}')
extract "$out"
assert_status "$STATUS" 200 "user1 login"
USER_TOKEN=$(echo "$BODY" | jq -r .token)
[[ -n "$USER_TOKEN" && "$USER_TOKEN" != "null" ]] || fail "пустой user1 токен"
ok "user1 token получен"

# ───────────────────────────────────────────────
step "8. login user1/wrong-password → 401"
out=$(req POST /auth/login "" '{"username":"user1","password":"WRONG"}')
extract "$out"
assert_status "$STATUS" 401 "wrong password"

# ───────────────────────────────────────────────
step "9. POST /users из-под user1 → 403"
out=$(req POST /users "$USER_TOKEN" '{"username":"x","password":"y","role":"user"}')
extract "$out"
assert_status "$STATUS" 403 "user1 пытается создать юзера"

# ───────────────────────────────────────────────
step "10. GET /users из-под user1 → 403"
out=$(req GET /users "$USER_TOKEN")
extract "$out"
assert_status "$STATUS" 403 "user1 пытается читать /users"

# ───────────────────────────────────────────────
step "11. POST /access-requests из-под user1"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
TOMORROW=$(date -u -d "+1 day" +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || date -u -v+1d +"%Y-%m-%dT%H:%M:%SZ")
out=$(req POST /access-requests "$USER_TOKEN" "{\"purpose\":\"доступ к 1С\",\"requested_resources\":[\"10.0.0.0/24\"],\"valid_from\":\"$NOW\",\"valid_until\":\"$TOMORROW\"}")
extract "$out"
assert_status "$STATUS" 201 "create access request"
REQ_ID=$(echo "$BODY" | jq -r .request.id)
ok "request id=$REQ_ID"

# ───────────────────────────────────────────────
step "12. login manager1/manager"
out=$(req POST /auth/login "" '{"username":"manager1","password":"manager"}')
extract "$out"
assert_status "$STATUS" 200 "manager1 login"
MGR_TOKEN=$(echo "$BODY" | jq -r .token)
[[ -n "$MGR_TOKEN" && "$MGR_TOKEN" != "null" ]] || fail "пустой manager1 токен"
ok "manager1 token получен"

# ───────────────────────────────────────────────
step "13. POST /access-requests/\$REQ_ID/approve"
out=$(req POST "/access-requests/$REQ_ID/approve" "$MGR_TOKEN")
extract "$out"
assert_status "$STATUS" 200 "approve"
status=$(echo "$BODY" | jq -r .request.status)
[[ "$status" == "approved" ]] || fail "ожидался status=approved, получен $status"
ok "request.status=$status"

# ───────────────────────────────────────────────
step "14. GET /access-requests?status=approved"
out=$(req GET "/access-requests?status=approved" "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 200 "list approved"
n_req=$(echo "$BODY" | jq '.requests | length')
[[ "$n_req" == "1" ]] || fail "ожидалось 1 одобренная заявка, найдено $n_req"
ok "approved requests count=$n_req"

# ───────────────────────────────────────────────
step "15. GET /audit — проверяем события"
out=$(req GET "/audit?limit=200" "$ADMIN_TOKEN")
extract "$out"
assert_status "$STATUS" 200 "list audit"
total=$(echo "$BODY" | jq '.total')
echo "audit total=$total"

count_for() {
    echo "$BODY" | jq --arg t "$1" '[.events[] | select(.event_type == $t)] | length'
}

n_login_ok=$(count_for login_success)
n_login_fail=$(count_for login_failed)
n_user_created=$(count_for user_created)
n_access_req=$(count_for access_requested)
n_access_appr=$(count_for access_approved)

echo "login_success=$n_login_ok"
echo "login_failed=$n_login_fail"
echo "user_created=$n_user_created"
echo "access_requested=$n_access_req"
echo "access_approved=$n_access_appr"

[[ "$n_login_ok"     -ge 3 ]] || fail "login_success: ожидалось ≥3, получено $n_login_ok"
[[ "$n_login_fail"   -ge 1 ]] || fail "login_failed: ожидалось ≥1, получено $n_login_fail"
[[ "$n_user_created" -ge 2 ]] || fail "user_created: ожидалось ≥2, получено $n_user_created"
[[ "$n_access_req"   -ge 1 ]] || fail "access_requested: ожидалось ≥1, получено $n_access_req"
[[ "$n_access_appr"  -ge 1 ]] || fail "access_approved: ожидалось ≥1, получено $n_access_appr"

echo
echo "${g}✅ E2E step 3 passed${n}"
