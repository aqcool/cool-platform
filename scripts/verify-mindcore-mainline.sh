#!/usr/bin/env bash
# MindCore quick smoke: compile + workflow unit test + optional inline run.
# Full Coze migration Phase 0–5 gate: scripts/verify-coze-migration-phases.sh
# See docs/module/mindcore/debug-guide.md for manual steps.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "==> [1/3] workflow engine unit tests"
go test ./app/mindcore/internal/infra/workflow/... -count=1

echo "==> [2/3] mindcore compile"
go build -o /dev/null ./app/mindcore/cmd/mindcore/

BASE_URL="${MINDCORE_BASE_URL:-}"
if [[ -z "$BASE_URL" ]]; then
  echo "==> [3/3] skipped (set MINDCORE_BASE_URL=http://127.0.0.1:8400 for live smoke)"
  echo "OK: offline checks passed"
  exit 0
fi

TOKEN="${MINDCORE_TOKEN:-}"
if [[ -z "$TOKEN" ]]; then
  echo "==> [3/3] login at $BASE_URL/v1/auth/login"
  RESP="$(curl -sf -X POST "$BASE_URL/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"identity":"admin","password":"123456"}')"
  TOKEN="$(echo "$RESP" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('access_token') or d.get('token') or '')" 2>/dev/null || true)"
  if [[ -z "$TOKEN" ]]; then
    echo "WARN: could not parse token from login; set MINDCORE_TOKEN manually"
    exit 0
  fi
fi

DEF='{"nodes":[{"id":"s1","type":"start","data":{}},{"id":"l1","type":"llm","data":{"user_prompt_template":"Reply with exactly: ok","output_variable":"answer"}},{"id":"e1","type":"end","data":{"output_variable":"answer"}}],"edges":[{"source":"s1","target":"l1"},{"source":"l1","target":"e1"}]}'
INPUT='{"query":"test"}'

echo "==> [3/3] inline workflow run (requires LLM integration configured)"
RUN_BODY="$(jq -n --arg def "$DEF" --arg inp "$(echo "$INPUT" | jq -c .)" \
  '{definition: $def, input_json: $inp, version: 0}')"
curl -sf -X POST "$BASE_URL/v1/workflow/run" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "$RUN_BODY" | jq .

echo "OK: live smoke finished (verify output JSON contains answer)"
