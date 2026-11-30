#!/usr/bin/env bash
# Coze → MindCore migration phase acceptance (coze-migration-plan-v2.md §5).
# Offline: Phase 0–2 + Phase 1 unit tests.
# Live Phase 3–5 when MINDCORE_BASE_URL is set (mindcore + LLM + storage for Phase 3).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

fail() { echo "FAIL: $*" >&2; exit 1; }
ok() { echo "OK: $*"; }

echo "========== Phase 0 — 治理与契约 =========="

[[ -f docs/module/mindcore/coze-migration-plan-v2.md ]] || fail "missing coze-migration-plan-v2.md"
grep -q '## 2. 明确不迁移' docs/module/mindcore/coze-migration-plan-v2.md || fail "OUT list section missing"
grep -q 'ADR-001' docs/module/mindcore/workflow-contract.md || fail "workflow-contract ADR-001 missing (0.3)"
[[ -f app/mindcore/internal/infra/workflow/external/providers.go ]] || fail "external/providers.go missing (0.4)"
for f in llm.go knowledge.go plugin.go memory.go database.go storage.go definition_loader.go; do
  [[ -f "app/mindcore/internal/infra/workflow/external/$f" ]] || fail "missing external/$f (0.4)"
done
[[ ! -d app/mindcore/internal/infra/runtime ]] || fail "infra/runtime must be deleted (0.5)"
if grep -r 'infra/runtime' app/mindcore/internal/biz 2>/dev/null | grep -q '\.go:'; then
  fail "biz still imports infra/runtime (0.5)"
fi
ok "Phase 0 artifacts"

echo "========== Phase 1 — infra/workflow =========="

go test ./app/mindcore/internal/infra/workflow/... -count=1
grep -q 'data.NewEngine' app/mindcore/cmd/mindcore/wire_gen.go || fail "wire must inject data.NewEngine"
grep -q 'newWorkflowLLM' app/mindcore/internal/data/engine.go || fail "LLM provider must wire integration (non-noop)"
grep -q 'newWorkflowKnowledge' app/mindcore/internal/data/engine.go || fail "Knowledge provider must be wired"
grep -q 'newWorkflowPluginProvider' app/mindcore/internal/data/engine.go || fail "Plugin provider must be wired"
grep -q 'workflowDatabaseProvider' app/mindcore/internal/data/engine.go || fail "Database provider must be wired"
grep -q 'newWorkflowMemory' app/mindcore/internal/data/engine.go || fail "Memory provider must be wired"
ok "Phase 1 engine + wire + tests"

echo "========== Phase 2 — Biz 接线 =========="

grep -q 'workflow.Engine' app/mindcore/internal/data/engine.go || fail "data.NewEngine must return workflow.Engine"
go test ./app/mindcore/internal/infra/workflow/ -run TestEngine_RecordsNodeExecutions -count=1
ok "Phase 2 (recorder path; SSE/node_execution live in Phase 3)"

echo "========== Phase 3 — 主链路（离线编译）=========="

go build -o /dev/null ./app/mindcore/cmd/mindcore/
ok "mindcore compiles"

BASE_URL="${MINDCORE_BASE_URL:-}"
if [[ -z "$BASE_URL" ]]; then
  echo "SKIP Phase 3 live: set MINDCORE_BASE_URL=http://127.0.0.1:8400 (and LLM integration) to complete product acceptance"
  echo ""
  echo "ALL OFFLINE PHASE CHECKS PASSED (Phase 3 live pending MINDCORE_BASE_URL)"
  exit 0
fi

USER_ID="${MINDCORE_USER_ID:-1}"
TENANT_ID="${MINDCORE_TENANT_ID:-1}"
CORE_URL="${MINDCORE_CORE_URL:-http://127.0.0.1:8300}"
TOKEN="${MINDCORE_TOKEN:-}"
CURL_AUTH=(-H "Content-Type: application/json" -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID")
if [[ -n "$TOKEN" ]]; then
  CURL_AUTH+=(-H "Authorization: Bearer $TOKEN")
elif curl -sf -m 2 -X POST "$CORE_URL/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"identity":"admin","password":"123456"}' >/dev/null 2>&1; then
  RESP="$(curl -sf -X POST "$CORE_URL/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"identity":"admin","password":"123456"}')"
  TOKEN="$(echo "$RESP" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('access_token') or d.get('token') or '')")"
  [[ -n "$TOKEN" ]] && CURL_AUTH+=(-H "Authorization: Bearer $TOKEN")
else
  echo "NOTE: core login unavailable; using X-User-ID / X-Tenant-ID (mindcore HeaderAuthMiddleware)"
fi

DEF='{"nodes":[{"id":"s1","type":"start","data":{}},{"id":"l1","type":"llm","data":{"user_prompt_template":"Reply with exactly: ok","output_variable":"answer"}},{"id":"e1","type":"end","data":{"output_variable":"answer"}}],"edges":[{"source":"s1","target":"l1"},{"source":"l1","target":"e1"}]}'

echo "==> 3.1 workflow create → save → publish → test-run"
CREATE="$(curl -sf -X POST "$BASE_URL/v1/workflow/create" "${CURL_AUTH[@]}" \
  -d '{"name":"coze-migration-phase3","description":"phase3 acceptance"}')"
WF_ID="$(echo "$CREATE" | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))")"
[[ -n "$WF_ID" && "$WF_ID" != "0" ]] || fail "workflow create: $CREATE"

SAVE_BODY="$(jq -n --arg id "$WF_ID" --arg def "$DEF" '{id: ($id|tonumber), draft_definition: $def}')"
curl -sf -X POST "$BASE_URL/v1/workflow/save" "${CURL_AUTH[@]}" -d "$SAVE_BODY" >/dev/null || fail "workflow save"

PUBLISH="$(curl -sf -X POST "$BASE_URL/v1/workflow/publish" "${CURL_AUTH[@]}" \
  -d "{\"id\":$WF_ID}")" || fail "workflow publish"
VER="$(echo "$PUBLISH" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('version', d.get('version_number','')) or '')" 2>/dev/null || true)"

TEST_RUN="$(curl -sf -X POST "$BASE_URL/v1/workflow/test-run" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson wid "$WF_ID" --arg def "$DEF" '{workflow_id: $wid, definition: $def, input_json: "{\"query\":\"test\"}"}')")" || fail "test-run"
RUN_ID="$(echo "$TEST_RUN" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('run_id') or d.get('execute_id') or '')")"
[[ -n "$RUN_ID" ]] || fail "test-run missing run_id: $TEST_RUN"

TRACE="$(curl -sf "$BASE_URL/v1/workflow/run-trace?run_id=$RUN_ID" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" ${TOKEN:+-H "Authorization: Bearer $TOKEN"})" || fail "run-trace"
NODE_COUNT="$(echo "$TRACE" | python3 -c "import sys,json; d=json.load(sys.stdin); n=d.get('node_results') or d.get('nodes') or d.get('node_executions') or []; print(len(n))")"
[[ "${NODE_COUNT:-0}" -ge 2 ]] || fail "node_execution trace too short: $TRACE"
ok "workflow publish + test-run + node_execution ($NODE_COUNT nodes)"

echo "==> 3.2 published workflow run (integration LLM)"
RUN_BODY="$(jq -n --argjson id "$WF_ID" '{id: $id, input_json: "{\"query\":\"test\"}"}')"
INLINE="$(curl -sf -X POST "$BASE_URL/v1/workflow/run" "${CURL_AUTH[@]}" -d "$RUN_BODY")" || fail "workflow run"
echo "$INLINE" | python3 -c "import sys,json; d=json.load(sys.stdin); o=d.get('output_json') or d.get('output') or ''; assert o, 'empty output'; print('inline output ok')"
ok "workflow run output"

echo "==> 3.3 conversation SSE (workflow-bound conversation)"
CONV="$(curl -sf -X POST "$BASE_URL/v1/conversation/create" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson wid "$WF_ID" '{workflow_id: $wid, title: "phase3-sse"}')")" || fail "conversation create"
CONV_ID="$(echo "$CONV" | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))")"
[[ -n "$CONV_ID" ]] || fail "conversation id missing: $CONV"

SSE_OUT="$(mktemp)"
trap 'rm -f "$SSE_OUT"' EXIT
curl -sf -N --max-time 120 -X POST "$BASE_URL/v1/conversation/messages/stream?id=$CONV_ID" "${CURL_AUTH[@]}" \
  -d '{"content":"Reply with one word: ok","content_type":"text"}' >"$SSE_OUT" || fail "conversation SSE"
if ! grep -qE 'event: (token|message|delta|complete)|"message"' "$SSE_OUT"; then
  fail "SSE stream had no assistant events; tail: $(tail -3 "$SSE_OUT")"
fi
ok "conversation SSE stream"

echo "==> 3.4 knowledge upload → chunk (storage must be configured)"
KNOW="$(curl -sf -X POST "$BASE_URL/v1/knowledge/create" "${CURL_AUTH[@]}" \
  -d '{"name":"phase3-kb","description":"coze migration acceptance"}')" || fail "knowledge create"
KNOW_ID="$(echo "$KNOW" | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))")"
[[ -n "$KNOW_ID" ]] || fail "knowledge id missing"

DOC_FILE="$(mktemp)"
echo "Coze migration phase3 retrieval marker UNIQUE_PHRASE_XYZZY_42" >"$DOC_FILE"
UP="$(curl -sf -X POST "$BASE_URL/v1/knowledge/document/upload" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" ${TOKEN:+-H "Authorization: Bearer $TOKEN"} \
  -F "knowledge_id=$KNOW_ID" \
  -F "file=@$DOC_FILE;filename=phase3.txt;type=text/plain")" || fail "knowledge upload (check storage.s3 or storage.service_url in config)"
DOC_ID="$(echo "$UP" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('id') or d.get('document_id') or '')")"
rm -f "$DOC_FILE"

for i in $(seq 1 30); do
  sleep 2
  PROG="$(curl -sf "$BASE_URL/v1/knowledge/document/progress?document_id=$DOC_ID" \
    -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" 2>/dev/null || true)"
  STATUS="$(echo "$PROG" | python3 -c "import sys,json; d=json.load(sys.stdin); p=d.get('progress') or d; print(p.get('parse_status', p.get('status', '')))" 2>/dev/null || echo "")"
  if [[ "$STATUS" == "2" || "$STATUS" == "completed" || "$STATUS" == "done" ]]; then
    break
  fi
done

CHUNKS="$(curl -sf "$BASE_URL/v1/knowledge/chunk/list?knowledge_id=$KNOW_ID&document_id=$DOC_ID&page=1&page_size=5" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID")" || fail "chunk list"
CHUNK_TOTAL="$(echo "$CHUNKS" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('total', len(d.get('items',[]))))")"
[[ "${CHUNK_TOTAL:-0}" -ge 1 ]] || fail "expected chunks after upload, got: $CHUNKS"
ok "knowledge upload + chunks ($CHUNK_TOTAL)"

echo "==> 3.5 workflow knowledge_retrieval node"
KR_DEF="$(jq -n --argjson kid "$KNOW_ID" '{
  nodes: [
    {id:"s1",type:"start",data:{}},
    {id:"k1",type:"knowledge_retrieval",data:{knowledge_id: $kid, query_variable:"query", top_k:3, output_variable:"knowledge_context"}},
    {id:"e1",type:"end",data:{output_variable:"knowledge_context"}}
  ],
  edges: [{source:"s1",target:"k1"},{source:"k1",target:"e1"}]
}')"
KR_RUN="$(curl -sf -X POST "$BASE_URL/v1/workflow/test-run" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson wid "$WF_ID" --arg def "$KR_DEF" '{workflow_id: $wid, definition: $def, input_json: "{\"query\":\"UNIQUE_PHRASE_XYZZY\"}"}')")" || fail "knowledge_retrieval workflow run"
echo "$KR_RUN" | python3 -c "import sys,json; o=json.load(sys.stdin).get('output_json') or ''; assert 'XYZZY' in o or 'UNIQUE' in o, o; print('knowledge retrieval ok')"

echo "========== Phase 4 — 资源域 =========="

echo "==> 4.1 resource APIs list"
for path in \
  "/v1/plugin/list?page=1&page_size=5" \
  "/v1/prompt/list?page=1&page_size=5" \
  "/v1/database/list?page=1&page_size=5" \
  "/v1/knowledge/list?page=1&page_size=5" \
  "/v1/variables-meta/list?page=1&page_size=5"; do
  curl -sf "$BASE_URL$path" -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" >/dev/null \
    || fail "GET $path"
done
ok "resource list APIs"

echo "==> 4.2 create prompt + table database + variables-meta"
curl -sf -X POST "$BASE_URL/v1/prompt/create" "${CURL_AUTH[@]}" \
  -d '{"name":"phase4-prompt","prompt_text":"hello","description":"phase4"}' >/dev/null || fail "prompt create"
PROMPT_LIST="$(curl -sf "$BASE_URL/v1/prompt/list?page=1&page_size=20" -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID")"
PROMPT_ID="$(echo "$PROMPT_LIST" | python3 -c "import sys,json; items=json.load(sys.stdin).get('items',[]); print(next((i['id'] for i in items if i.get('name')=='phase4-prompt'), items[0]['id'] if items else ''))")"
[[ -n "$PROMPT_ID" ]] || fail "prompt list empty after create"

DB="$(curl -sf -X POST "$BASE_URL/v1/database/create" "${CURL_AUTH[@]}" \
  -d '{"name":"phase4-table","type":"table","table_desc":"phase4 acceptance"}')" || fail "database create"
DB_ID="$(echo "$DB" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")"
curl -sf -X POST "$BASE_URL/v1/database/update-records" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson id "$DB_ID" '{database_id: $id, record_data_add: [{id:"r1", values: {note: "phase4-marker"}}]}')" >/dev/null \
  || fail "database update-records"
curl -sf "$BASE_URL/v1/database/records?database_id=$DB_ID&table_type=0" -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('total',0)>=1, d" \
  || fail "database draft records list"
curl -sf -X POST "$BASE_URL/v1/database/reset" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson id "$DB_ID" '{database_id: $id, table_type: 0}')" >/dev/null \
  || fail "database reset draft"
curl -sf "$BASE_URL/v1/database/records?database_id=$DB_ID&table_type=0" -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('total',0)==0, d" \
  || fail "database draft empty after reset"
curl -sf -X POST "$BASE_URL/v1/database/update-records" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson id "$DB_ID" '{database_id: $id, record_data_add: [{id:"r1", values: {note: "phase4-marker"}}]}')" >/dev/null \
  || fail "database update-records re-seed"

VM="$(curl -sf -X POST "$BASE_URL/v1/variables-meta/create" "${CURL_AUTH[@]}" \
  -d '{"biz_type":1,"biz_id":"1","version":"v1","variable_list":"[]"}')" || fail "variables-meta create"
VM_ID="$(echo "$VM" | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))")"
[[ -n "$VM_ID" ]] || fail "variables-meta id missing"
ok "prompt($PROMPT_ID) database($DB_ID) variables-meta($VM_ID)"

echo "==> 4.3 plugin curl convert + register + publish"
CURL_SAMPLE='curl -s "https://httpbin.org/get?phase4=1"'
CONV="$(curl -sf -X POST "$BASE_URL/v1/plugin/convert" "${CURL_AUTH[@]}" \
  -d "$(jq -n --arg data "$CURL_SAMPLE" '{data: $data, plugin_name: "phase4-httpbin"}')")" \
  || fail "plugin convert"
OPENAPI_YAML="$(echo "$CONV" | python3 -c "import sys,json; print(json.load(sys.stdin).get('openapi',''))")"
AI_PLUGIN="$(echo "$CONV" | python3 -c "import sys,json; print(json.load(sys.stdin).get('ai_plugin',''))")"
[[ -n "$OPENAPI_YAML" ]] || fail "plugin convert empty openapi"
REG_PLUGIN="$(curl -sf -X POST "$BASE_URL/v1/plugin/register" "${CURL_AUTH[@]}" \
  -d "$(jq -n --arg o "$OPENAPI_YAML" --arg a "$AI_PLUGIN" '{openapi: $o, ai_plugin: $a}')")" \
  || fail "plugin register"
PHASE4_PLUGIN_ID="$(echo "$REG_PLUGIN" | python3 -c "import sys,json; print(json.load(sys.stdin).get('plugin_id',''))")"
[[ -n "$PHASE4_PLUGIN_ID" && "$PHASE4_PLUGIN_ID" != "0" ]] || fail "plugin_id missing: $REG_PLUGIN"
APIS="$(curl -sf -X POST "$BASE_URL/v1/tool/list" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson pid "$PHASE4_PLUGIN_ID" '{plugin_id: $pid}')")"
API_COUNT="$(echo "$APIS" | python3 -c "import sys,json; d=json.load(sys.stdin); print(len(d.get('tools',d.get('items',[]))))")"
[[ "${API_COUNT:-0}" -ge 1 ]] || fail "plugin has no APIs after register: $APIS"
FIRST_API="$(echo "$APIS" | python3 -c "import sys,json; d=json.load(sys.stdin); items=d.get('tools') or d.get('items') or []; print(items[0]['id'] if items else '')")"
curl -sf -X POST "$BASE_URL/v1/plugin/publish" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson pid "$PHASE4_PLUGIN_ID" '{plugin_id: $pid, version_name: "phase4.0.0"}')" >/dev/null \
  || fail "plugin publish"
ok "plugin convert/register/publish id=$PHASE4_PLUGIN_ID api=$FIRST_API"
export MINDCORE_TEST_PLUGIN_ID="$PHASE4_PLUGIN_ID"
export MINDCORE_TEST_TOOL_ID="$FIRST_API"

echo "==> 4.4 workflow database node uses real database_id"
DB_DEF="$(jq -n --argjson dbid "$DB_ID" '{
  nodes: [
    {id:"s1",type:"start",data:{}},
    {id:"d1",type:"database",data:{database_id: $dbid, operation:"query", filter:"phase4", output_variable:"database_result"}},
    {id:"e1",type:"end",data:{output_variable:"database_result"}}
  ],
  edges: [{source:"s1",target:"d1"},{source:"d1",target:"e1"}]
}')"
DB_RUN="$(curl -sf -X POST "$BASE_URL/v1/workflow/test-run" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson wid "$WF_ID" --arg def "$DB_DEF" '{workflow_id: $wid, definition: $def, input_json: "{}"}')")" || fail "database workflow test-run"
echo "$DB_RUN" | python3 -c "import sys,json; o=json.load(sys.stdin).get('output_json') or ''; assert 'phase4' in o.lower(), o; print('database node ok')"

if [[ -n "${MINDCORE_TEST_PLUGIN_ID:-}" && -n "${MINDCORE_TEST_TOOL_ID:-}" ]]; then
  echo "==> 4.5 plugin workflow node"
  PL_DEF="$(jq -n --argjson pid "$MINDCORE_TEST_PLUGIN_ID" --argjson tid "$MINDCORE_TEST_TOOL_ID" '{
    nodes: [
      {id:"s1",type:"start",data:{}},
      {id:"p1",type:"plugin",data:{plugin_id: $pid, tool_id: $tid, parameters:{}, output_variable:"plugin_result"}},
      {id:"e1",type:"end",data:{output_variable:"plugin_result"}}
    ],
    edges: [{source:"s1",target:"p1"},{source:"p1",target:"e1"}]
  }')"
  curl -sf -X POST "$BASE_URL/v1/workflow/test-run" "${CURL_AUTH[@]}" \
    -d "$(jq -n --argjson wid "$WF_ID" --arg def "$PL_DEF" '{workflow_id: $wid, definition: $def, input_json: "{}"}')" >/dev/null \
    || fail "plugin workflow test-run"
  ok "plugin workflow (optional)"
fi

echo "========== Phase 5 — Agent / App 全量发布 =========="

grep -q 'NewAgentPublishOrchestrator' app/mindcore/cmd/mindcore/wire_gen.go || fail "AgentPublishOrchestrator not wired"
go test ./app/mindcore/internal/biz/ -run 'AgentPublish' -count=1 >/dev/null || fail "AgentPublish biz tests"

echo "==> 5.1 agent create → version → publish (workflow + database + variables_meta)"
AGENT_DB_LIST="$(jq -nc --argjson id "$DB_ID" '[{database_id: $id}]')"
AGENT_WF_LIST="$(jq -nc --argjson id "$WF_ID" '[{workflow_id: $id}]')"
AGENT_TASK="$(jq -nc --argjson id "$VM_ID" '{variables_meta_id: $id}')"
AGENT_CREATE="$(curl -sf -X POST "$BASE_URL/v1/agent/create" "${CURL_AUTH[@]}" \
  -d "$(jq -n \
    --arg db "$AGENT_DB_LIST" \
    --arg wf "$AGENT_WF_LIST" \
    --arg task "$AGENT_TASK" \
    '{name:"phase5-agent", description:"phase5 acceptance", database_list:$db, workflow_info_list:$wf, task_info:$task}')")" \
  || fail "agent create"
AGENT_ID="$(echo "$AGENT_CREATE" | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))")"
[[ -n "$AGENT_ID" && "$AGENT_ID" != "0" ]] || fail "agent id missing: $AGENT_CREATE"

VER_CREATE="$(curl -sf -X POST "$BASE_URL/v1/agent-version/create" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson aid "$AGENT_ID" '{agent_id: $aid, change_log: "phase5 draft"}')")" \
  || fail "agent-version create"
VER_ID="$(echo "$VER_CREATE" | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))")"
[[ -n "$VER_ID" ]] || fail "version id missing: $VER_CREATE"

PUB_VER="$(curl -sf -X POST "$BASE_URL/v1/agent-version/publish" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson aid "$AGENT_ID" --argjson vid "$VER_ID" '{agent_id: $aid, version_id: $vid, connector_ids: [1024, 999]}')")" \
  || fail "agent-version publish"
echo "$PUB_VER" | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('status') in (2, '2', None) or d.get('id'), d; print('published version ok')"

curl -sf "$BASE_URL/v1/database/list-by-agent?agent_id=$AGENT_ID" -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" \
  | python3 -c "import sys,json; items=json.load(sys.stdin).get('items',[]); assert len(items)>=1, items" \
  || fail "database list-by-agent"
curl -sf "$BASE_URL/v1/database/records?database_id=$DB_ID&table_type=1" -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('total',0)>=1, d; assert any('phase4' in str(v).lower() for i in d.get('items',[]) for v in (i.get('values') or {}).values()), d" \
  || fail "database online records after publish"

echo "==> 5.2 publish records + connector list"
RECORDS="$(curl -sf "$BASE_URL/v1/agent/publish-records?agent_id=$AGENT_ID&page=1&page_size=5" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" ${TOKEN:+-H "Authorization: Bearer $TOKEN"})" \
  || fail "publish-records"
REC_TOTAL="$(echo "$RECORDS" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('total', len(d.get('items',[]))))")"
[[ "${REC_TOTAL:-0}" -ge 1 ]] || fail "expected publish record: $RECORDS"

CONN_LIST="$(curl -sf "$BASE_URL/v1/agent/publish-connectors?agent_id=$AGENT_ID" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID")" || fail "publish-connectors"
echo "$CONN_LIST" | python3 -c "
import sys,json
items=json.load(sys.stdin).get('items',[])
api=next((c for c in items if c.get('connector_type')=='api'), None)
sdk=next((c for c in items if c.get('connector_type')=='sdk'), None)
assert api and api.get('is_published'), items
assert sdk and sdk.get('is_published'), items
print('connectors api+sdk published')
"

echo "==> 5.3 GetOnlineAgent + get_online_info"
ONLINE="$(curl -sf "$BASE_URL/v1/agents/$AGENT_ID?connector_type=api" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" ${TOKEN:+-H "Authorization: Bearer $TOKEN"})" \
  || fail "GetOnlineAgent"
echo "$ONLINE" | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('id'), d; print('online agent ok')"

ONLINE_INFO="$(curl -sf "$BASE_URL/v1/agent/get_online_info?agent_id=$AGENT_ID&connector_id=api" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID")" || fail "get_online_info"
echo "$ONLINE_INFO" | python3 -c "import sys,json; r=json.load(sys.stdin); d=r.get('data',r); assert d.get('id'), d; print('online info ok')"

PUB_CONN="$(curl -s -X POST "$BASE_URL/v1/agent/publish-connector" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson aid "$AGENT_ID" '{agent_id: $aid, connector_type: "api", version: "phase5"}')")"
echo "$PUB_CONN" | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('is_published') or d.get('code')==0, d; print('publish-connector ok')" \
  || fail "publish-connector: $PUB_CONN"

echo "==> 5.4 illegal resource ref rejected on publish"
BAD_AGENT="$(curl -sf -X POST "$BASE_URL/v1/agent/create" "${CURL_AUTH[@]}" \
  -d '{"name":"phase5-bad-ref","database_list":"[{\"database_id\":999999999999}]"}')" || fail "bad agent create"
BAD_AID="$(echo "$BAD_AGENT" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")"
BAD_VER="$(curl -sf -X POST "$BASE_URL/v1/agent-version/create" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson aid "$BAD_AID" '{agent_id: $aid}')")" || fail "bad version create"
BAD_VID="$(echo "$BAD_VER" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")"
if curl -sf -X POST "$BASE_URL/v1/agent-version/publish" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson aid "$BAD_AID" --argjson vid "$BAD_VID" '{agent_id: $aid, version_id: $vid}')"; then
  fail "publish should reject missing database ref"
fi
ok "invalid database ref rejected"

echo "==> 5.5 App publish binds default_workflow_id"
APP_CREATE="$(curl -sf -X POST "$BASE_URL/v1/app/create" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson wid "$WF_ID" '{name:"phase5-app", description:"phase5", default_workflow_id: $wid}')")" \
  || fail "app create"
APP_ID="$(echo "$APP_CREATE" | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))")"
[[ -n "$APP_ID" ]] || fail "app id missing"

APP_PUB="$(curl -sf -X POST "$BASE_URL/v1/app/publish" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson id "$APP_ID" '{id: $id, version_number: "v0.0.1", description: "phase5"}')")" \
  || fail "app publish"
echo "$APP_PUB" | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('publish_record_id'), d; print('app publish ok')"

RELEASES="$(curl -sf "$BASE_URL/v1/app/releases?app_id=$APP_ID&page=1&page_size=5" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID")" || fail "app releases"
echo "$RELEASES" | python3 -c "
import sys,json
items=json.load(sys.stdin).get('items',[])
assert items, items
r=items[0]
assert int(r.get('workflow_id',0))==int('$WF_ID'), r
assert int(r.get('workflow_version',0))>0, r
print('app release workflow binding ok')
"

echo "==> 5.6 agent/app capability APIs (must not 404)"
curl -sf "$BASE_URL/v1/app/releases?app_id=$APP_ID&page=1&page_size=5" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('items'), d; print('app releases list ok')" \
  || fail "GET /v1/app/releases"

curl -sf "$BASE_URL/v1/app/online?app_id=$APP_ID" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" \
  | python3 -c "import sys,json; d=json.load(sys.stdin).get('data',{}); assert d.get('app_id'), d; print('app online ok')" \
  || fail "GET /v1/app/online"

curl -sf -X POST "$BASE_URL/v1/agent-version/rollback" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson aid "$AGENT_ID" --argjson vid "$VER_ID" '{agent_id: $aid, version_id: $vid}')" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('id'), d; print('rollback ok')" \
  || fail "agent-version rollback"

curl -sf "$BASE_URL/v1/agent/templates?page=1&page_size=10" \
  -H "X-User-ID: $USER_ID" -H "X-Tenant-ID: $TENANT_ID" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); assert len(d.get('items',[]))>=1, d; print('agent templates ok')" \
  || fail "agent templates"

echo "==> 5.7 playground draftbot (Coze AGW paths)"
PG_GET="$(curl -sf -X POST "$BASE_URL/v1/playground_api/draftbot/get_draft_bot_info" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson bid "$AGENT_ID" '{bot_id: $bid}')")" \
  || fail "playground get_draft_bot_info"
echo "$PG_GET" | python3 -c "import sys,json; d=json.load(sys.stdin).get('data',{}); assert int(d.get('bot_id',0))==int('$AGENT_ID'), d; print('playground get ok')"

curl -sf -X POST "$BASE_URL/v1/playground/get_onboarding" "${CURL_AUTH[@]}" \
  -d "$(jq -n --argjson bid "$AGENT_ID" '{bot_id: $bid}')")" \
  | python3 -c "import sys,json; json.load(sys.stdin); print('playground onboarding ok')" \
  || fail "playground get_onboarding"

ok "agent/app capability APIs"

echo ""
echo "PHASE 0–5 ACCEPTANCE PASSED"
