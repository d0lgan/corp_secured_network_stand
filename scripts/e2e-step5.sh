#!/usr/bin/env bash
set -euo pipefail

c=$(tput setaf 6 2>/dev/null || true); g=$(tput setaf 2 2>/dev/null || true); r=$(tput setaf 1 2>/dev/null || true); n=$(tput sgr0 2>/dev/null || true)
step() { echo; echo "${c}=== $* ===${n}"; }
ok()   { echo "${g}✓ $*${n}"; }
fail() { echo "${r}✗ $*${n}"; exit 1; }

step "1. docker compose down && up -d --build"
docker compose down >/dev/null 2>&1 || true
docker compose up -d --build >/dev/null
echo "ожидание 30 сек, vite собирается дольше..."
sleep 30

step "2. GET http://localhost:5173/ → 200 + SPA-разметка"
out=$(curl -sS -i http://localhost:5173/)
echo "$out" | head -1
echo "$out" | grep -q 'HTTP/1.1 200' || fail "ожидался 200"
echo "$out" | grep -q '<div id="app"' || fail "не нашли <div id=\"app\""
echo "$out" | grep -q 'main.ts'        || fail "не нашли main.ts"
ok "корень отдаёт SPA-индекс"

step "3. GET http://localhost:5173/login → тот же index.html"
out=$(curl -sS -i http://localhost:5173/login)
echo "$out" | head -1
echo "$out" | grep -q 'HTTP/1.1 200' || fail "ожидался 200"
echo "$out" | grep -q '<div id="app"' || fail "не нашли <div id=\"app\""
ok "/login отдаёт SPA"

step "4. GET http://localhost:5173/api/v1/health → проксируется на backend"
out=$(curl -sS http://localhost:5173/api/v1/health)
echo "$out" | jq -e '.status == "ok"' >/dev/null || fail "health не ok"
ok "vite-proxy /api → backend работает"

step "5. vite-логи показывают 'ready in'"
docker compose logs frontend 2>&1 | grep -i 'ready in' | head -3
docker compose logs frontend 2>&1 | grep -qi 'ready in' || fail "vite не стартовал"
ok "vite ready"

echo
echo "${g}✅ E2E step 5 passed (manual UI verification required)${n}"
echo
echo "Дальше — открой http://localhost:5173 в браузере и пройди UX-сценарий:"
echo "  - login admin/admin → /users"
echo "  - создать user1 (user), manager1 (manager)"
echo "  - logout, login user1 → /my-client"
echo "  - создать access-request"
echo "  - logout, login manager1 → approve заявку"
echo "  - logout, login admin → /clients, issue для user1, QR/URL модалка"
echo "  - revoke, /audit с фильтрами"
