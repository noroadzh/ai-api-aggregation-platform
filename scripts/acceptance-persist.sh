#!/usr/bin/env bash
# Register → (optional restart hint) → login still works.
# Usage: BASE=http://127.0.0.1:8080 ./scripts/acceptance-persist.sh
set -euo pipefail
BASE="${BASE:-http://127.0.0.1:8080}"
USER="persist_$(date +%s)"
PASS="pass12345"

echo "== health =="
curl -fsS "$BASE/healthz" >/dev/null
curl -fsS "$BASE/readyz" >/dev/null

echo "== register $USER =="
curl -fsS -X POST "$BASE/api/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"$USER\",\"password\":\"$PASS\",\"display_name\":\"Persist\"}" >/tmp/aigw-reg.json

echo "== login =="
TOKEN=$(curl -fsS -X POST "$BASE/api/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"$USER\",\"password\":\"$PASS\"}" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
test -n "$TOKEN"

echo "== me =="
curl -fsS "$BASE/api/auth/me" -H "Authorization: Bearer $TOKEN" >/dev/null

echo "OK: register+login against $BASE (user=$USER)"
echo "Manual: restart gateway / recreate container, then:"
echo "  curl -fsS -X POST $BASE/api/auth/login -H 'Content-Type: application/json' -d '{\"username\":\"$USER\",\"password\":\"$PASS\"}'"
