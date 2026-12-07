<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { Send, AlertCircle, CheckCircle2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Label } from '@cool/ui/components/ui/label';
import { Badge } from '@cool/ui/components/ui/badge';
import { Switch } from '@cool/ui/components/ui/switch';
import { Spinner } from '@cool/ui/components/ui/spinner';
import type { Tool } from '@cool/api/mindcore/v1/plugin';
import { RunValidateTool, ToolValidationOperation } from '@cool/api/mindcore/v1/plugin';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = defineProps<{
  tool: Tool;
  pluginId: string | number;
  apiSchema: string;
  runtimeAvailable?: boolean;
  runtimeUnavailableReason?: string;
}>();

const emit = defineEmits<{
  parsed: [];
  runtimeRecord: [payload: Record<string, unknown>];
}>();

/* ── Types ── */
interface ApiParameter {
  name: string;
  in: string;
  required?: boolean;
  description?: string;
  schema?: {
    type?: string;
    [key: string]: any;
  };
}

interface ToolValidationResponse {
  status: number;
  statusText: string;
  headers: Record<string, string>;
  request: string;
  body: string;
  duration: number;
  success: boolean;
  executionId?: string | number;
  runtimePayload: Record<string, unknown>;
}

const parameterCount = computed(() => parameters.value.length);
const runtimeUnavailableReason = computed(() => props.runtimeUnavailableReason || '插件未启用，不能执行运行验证');
const contractSource = computed(() => {
  if (props.tool.api_schema_json?.trim()) return 'api_schema_json';
  if (props.tool.request_params?.length) return 'request_params';
  return '未配置';
});
const runtimeName = computed(() => props.tool.function_name || props.tool.name || props.tool.path || String(props.tool.id));

/* ── Parse OpenAPI schema ── */
const parseError = ref('');
const parameters = ref<ApiParameter[]>([]);

function parseSchema(jsonStr: string) {
  parseError.value = '';
  parameters.value = [];
  if (!jsonStr || !jsonStr.trim()) {
    parseError.value = '该工具尚未配置参数和响应结构。';
    return;
  }
  try {
    const parsed = JSON.parse(jsonStr);
    const params = extractSchemaParams(parsed);
    parameters.value = params.map(normalizeParam);
  } catch (e: any) {
    parseError.value = '调用契约 JSON 解析失败：' + e.message;
  }
}

function extractSchemaParams(parsed: any): any[] {
  if (Array.isArray(parsed)) return parsed;
  if (Array.isArray(parsed?.request_params)) return parsed.request_params;
  if (Array.isArray(parsed?.parameters)) return parsed.parameters;
  if (parsed?.requestBody) return paramsFromRequestBody(parsed.requestBody);
  const paths = parsed?.paths;
  if (paths && typeof paths === 'object') {
    for (const pathSpec of Object.values(paths)) {
      if (!pathSpec || typeof pathSpec !== 'object') continue;
      const methods = pathSpec as Record<string, any>;
      for (const method of ['post', 'get', 'put', 'patch', 'delete']) {
        const op = methods[method];
        if (!op || typeof op !== 'object') continue;
        const params = Array.isArray(op.parameters) ? [...op.parameters] : [];
        params.push(...paramsFromRequestBody(op.requestBody));
        if (params.length > 0) return params;
      }
    }
  }
  return [];
}

function paramsFromRequestBody(requestBody: any): ApiParameter[] {
  const schema = requestBody?.content?.['application/json']?.schema || requestBody?.schema;
  if (!schema || typeof schema !== 'object') return [];
  if (schema.type === 'object' && schema.properties && typeof schema.properties === 'object') {
    const required = new Set(Array.isArray(schema.required) ? schema.required : []);
    return Object.entries(schema.properties).map(([name, prop]: [string, any]) => ({
      name,
      in: 'body',
      required: required.has(name),
      description: prop?.description || '',
      schema: prop && typeof prop === 'object' ? prop : { type: 'string' },
    }));
  }
  return [{
    name: 'body',
    in: 'body',
    required: Boolean(requestBody?.required),
    description: requestBody?.description || 'JSON 请求体',
    schema,
  }];
}

function normalizeParam(p: any): ApiParameter {
  return {
    name: p.name || '',
    in: p.in || locationName(p.location) || 'query',
    required: !!(p.required ?? p.is_required),
    description: p.description || p.desc || '',
    schema: p.schema || { type: typeName(p.type) },
  };
}

function locationName(location: unknown): string {
  if (typeof location === 'string') {
    return location;
  }
  switch (Number(location)) {
    case 1:
      return 'path';
    case 2:
      return 'query';
    case 3:
      return 'body';
    case 4:
      return 'header';
    default:
      return 'query';
  }
}

function typeName(type: unknown): string {
  if (typeof type === 'string') {
    return type;
  }
  switch (Number(type)) {
    case 2:
      return 'integer';
    case 3:
      return 'number';
    case 4:
      return 'object';
    case 5:
      return 'array';
    case 6:
      return 'boolean';
    default:
      return 'string';
  }
}

watch(
  () => props.apiSchema,
  (val) => parseSchema(val),
  { immediate: true }
);

/* ── Parameter values ── */
const paramValues = ref<Record<string, any>>({});

watch(
  parameters,
  (params) => {
    const next: Record<string, any> = {};
    params.forEach((p) => {
      if (paramValues.value[p.name] !== undefined) {
        next[p.name] = paramValues.value[p.name];
      } else {
        const type = p.schema?.type || 'string';
        if (type === 'boolean') {
          next[p.name] = false;
        } else if (type === 'number' || type === 'integer') {
          next[p.name] = '';
        } else {
          next[p.name] = '';
        }
      }
    });
    paramValues.value = next;
  },
  { immediate: true }
);

function getParamType(param: ApiParameter): string {
  return param.schema?.type || 'string';
}

function getParamInputComponent(param: ApiParameter): 'input' | 'textarea' | 'switch' {
  const type = getParamType(param);
  if (type === 'boolean') return 'switch';
  if (type === 'object' || type === 'array') return 'textarea';
  return 'input';
}

/* ── Request execution ── */
const parseMode = ref(false);
const response = ref<ToolValidationResponse | null>(null);
const requestError = ref('');

const {
  loading,
  send: runValidation,
} = useMindcoreRequest(
  () =>
    RunValidateTool({
      plugin_id: props.pluginId,
      api_id: props.tool.id,
      parameters: JSON.stringify(buildParametersPayload()),
      operation: parseMode.value ? ToolValidationOperation.PARSE : ToolValidationOperation.RUN,
    }),
  { immediate: false }
);

function buildParametersPayload(): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  const path: Record<string, unknown> = {};
  const query: Record<string, unknown> = {};
  const header: Record<string, unknown> = {};
  const body: Record<string, unknown> = {};
  let directBody: unknown;
  let hasDirectBody = false;
  for (const param of parameters.value) {
    const raw = paramValues.value[param.name];
    const type = getParamType(param);
    let value: unknown;
    if (type === 'boolean') {
      value = !!raw;
    } else if (type === 'number' || type === 'integer') {
      value = raw === '' || raw === undefined ? 0 : Number(raw);
    } else if (type === 'object' || type === 'array') {
      try {
        value = raw ? JSON.parse(String(raw)) : type === 'array' ? [] : {};
      } catch {
        value = raw;
      }
    } else {
      value = raw ?? '';
    }

    switch (param.in) {
      case 'path':
        path[param.name] = value;
        break;
      case 'header':
        header[param.name] = value;
        break;
      case 'body':
        if (param.name === 'body' && parameters.value.filter((item) => item.in === 'body').length === 1) {
          directBody = value;
          hasDirectBody = true;
        } else {
          body[param.name] = value;
        }
        break;
      default:
        query[param.name] = value;
    }
  }
  if (Object.keys(path).length > 0) out.path = path;
  if (Object.keys(query).length > 0) out.query = query;
  if (Object.keys(header).length > 0) out.header = header;
  if (hasDirectBody) out.body = directBody;
  else if (Object.keys(body).length > 0) out.body = body;
  return out;
}

function validateRequiredParameters() {
  const missing = parameters.value
    .filter((param) => {
      if (!param.required) return false;
      const raw = paramValues.value[param.name];
      if (getParamType(param) === 'boolean') return raw === undefined || raw === null;
      return raw === undefined || raw === null || String(raw).trim() === '';
    })
    .map((param) => param.name);

  if (missing.length > 0) {
    requestError.value = `缺少必填参数：${missing.join('、')}`;
    return false;
  }
  return true;
}

async function sendRequest() {
  if (props.runtimeAvailable === false) {
    requestError.value = runtimeUnavailableReason.value;
    return;
  }
  if (!props.pluginId || !props.tool?.id) {
    requestError.value = '缺少插件或工具信息';
    return;
  }
  if (!validateRequiredParameters()) {
    return;
  }
  requestError.value = '';
  response.value = null;
  const started = Date.now();
  try {
    const res = await runValidation();
    if (!res) {
      requestError.value = '请求失败';
      return;
    }
    const duration = Date.now() - started;
    if (!res.success) {
      requestError.value = res.reason || '请求失败';
      const runtimePayload = buildRuntimeRecord(res, duration, false);
      response.value = {
        status: 0,
        statusText: 'FAILED',
        headers: {},
        request: prettyPayload(res.raw_req || JSON.stringify(buildParametersPayload())),
        body: res.reason || res.raw_resp || '请求失败',
        duration,
        success: false,
        executionId: res.execution_id,
        runtimePayload,
      };
      emit('runtimeRecord', runtimePayload);
      return;
    }
    let body = res.resp || res.raw_resp || '';
    try {
      body = JSON.stringify(JSON.parse(body), null, 2);
    } catch {
      /* keep raw */
    }
    const runtimePayload = buildRuntimeRecord(res, duration, true);
    response.value = {
      status: 200,
      statusText: 'OK',
      headers: { 'content-type': 'application/json' },
      request: prettyPayload(res.raw_req || JSON.stringify(buildParametersPayload())),
      body,
      duration,
      success: true,
      executionId: res.execution_id,
      runtimePayload,
    };
    emit('runtimeRecord', runtimePayload);
    if (parseMode.value) {
      emit('parsed');
    }
  } catch (e: any) {
    requestError.value = e?.message || '验证调用失败';
  }
}

/* ── Pretty print helpers ── */
function buildRuntimeRecord(
  res: {
    raw_req?: string;
    raw_resp?: string;
    resp?: string;
    reason?: string;
    execution_id?: string | number;
  },
  duration: number,
  success: boolean
) {
  const parametersPayload = buildParametersPayload();
  return {
    workflow_node_contract: {
      runtime_type: 'plugin',
      plugin_id: Number(props.pluginId) || props.pluginId,
      tool_id: Number(props.tool.id) || props.tool.id,
      operation_id: runtimeName.value,
      parameters: parametersPayload,
      output_variable: 'plugin_result',
    },
    agent_tool_call: {
      tool_name: runtimeName.value,
      arguments: parametersPayload,
    },
    runtime_context: {
      validation_entry: '/mindcore/v1/tool/debug',
      workflow_node: 'plugin',
      agent_binding: 'Agent 工具绑定',
      audit_table: 'tool_execution',
      audit_id: res.execution_id || '',
      audit_scope: 'plugin_debug',
      workflow_result_location: 'workflow.tool_results',
      callable_by: ['agent', 'workflow'],
      runtime_page_url: res.execution_id
        ? `/mindcore/runtime?audit_source=tool_execution&audit_id=${encodeURIComponent(String(res.execution_id))}`
        : '/mindcore/runtime?audit_source=tool_execution',
      operation: parseMode.value ? 'tool.contract.parse' : 'tool.run',
      duration_ms: duration,
      success,
    },
    audit_sources: {
      plugin_calls: 'tool_execution',
      workflow_results: 'workflow.tool_results',
      runtime_page: '/mindcore/runtime',
    },
    resource_binding: {
      plugin_id: props.pluginId,
      tool_id: props.tool.id,
      tool_name: props.tool.name,
      runtime_name: runtimeName.value,
    },
    contract: {
      parameter_count: parameterCount.value,
      contract_source: contractSource.value,
      method: props.tool.method || '',
      path: props.tool.path || '',
    },
    io: {
      request: parseJSONMaybe(res.raw_req) ?? parametersPayload,
      response: parseJSONMaybe(res.resp || res.raw_resp || res.reason || ''),
      execution_id: res.execution_id || '',
    },
  };
}

function parseJSONMaybe(raw?: string): unknown {
  if (!raw) return undefined;
  try {
    return JSON.parse(raw);
  } catch {
    return raw;
  }
}

function formatHeaders(headers: Record<string, string>): string {
  return Object.entries(headers)
    .map(([k, v]) => `${k}: ${v}`)
    .join('\n');
}

function prettyPayload(raw?: string) {
  if (!raw) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

function getStatusColor(status: number): string {
  if (status <= 0) return 'bg-red-100 text-red-700 border-red-200';
  if (status >= 200 && status < 300) return 'bg-green-100 text-green-700 border-green-200';
  if (status >= 300 && status < 400) return 'bg-blue-100 text-blue-700 border-blue-200';
  if (status >= 400 && status < 500) return 'bg-orange-100 text-orange-700 border-orange-200';
  return 'bg-red-100 text-red-700 border-red-200';
}

</script>

<template>
  <div class="flex flex-col gap-5">
    <!-- Parse error -->
    <div
      v-if="parseError"
      class="flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-700"
    >
      <AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
      <span>{{ parseError }}</span>
    </div>

    <template v-else>
      <!-- Request params -->
      <div class="overflow-hidden rounded-2xl border border-[var(--hairline)] bg-canvas/50 shadow-[var(--card-shadow)]">
        <div class="border-b border-[var(--hairline)] bg-surface-hover/40 px-4 py-3">
          <div class="text-sm font-semibold tracking-tight text-foreground">调用参数</div>
          <div class="text-xs leading-4 text-muted-foreground">{{ parameterCount }} 个参数</div>
        </div>
        <div class="px-4 py-4">
          <div v-if="parameters.length === 0" class="py-4 text-center text-sm text-muted-foreground">
            该工具未定义参数
          </div>
          <div v-else class="space-y-4">
            <div
              v-for="param in parameters"
              :key="param.name"
              class="space-y-2"
            >
              <div class="flex items-center gap-2">
                <Label class="text-sm font-medium">
                  {{ param.name }}
                  <span v-if="param.required" class="text-destructive">*</span>
                </Label>
                <Badge variant="outline" class="text-[10px] font-normal">
                  {{ param.in }}
                </Badge>
                <Badge variant="secondary" class="text-[10px] font-normal">
                  {{ getParamType(param) }}
                </Badge>
              </div>
              <p v-if="param.description" class="text-xs text-muted-foreground">
                {{ param.description }}
              </p>

              <!-- Input -->
              <Input
                v-if="getParamInputComponent(param) === 'input'"
                v-model="paramValues[param.name]"
                :placeholder="`请输入 ${param.name}`"
                :type="getParamType(param) === 'number' || getParamType(param) === 'integer' ? 'number' : 'text'"
                class="h-9 rounded-xl bg-surface"
              />

              <!-- Textarea (object/array) -->
              <Textarea
                v-else-if="getParamInputComponent(param) === 'textarea'"
                v-model="paramValues[param.name]"
                :placeholder="`请输入 ${param.name}（JSON 格式）`"
                class="min-h-[80px] rounded-xl bg-surface font-mono text-xs"
              />

              <!-- Switch (boolean) -->
              <div v-else-if="getParamInputComponent(param) === 'switch'" class="flex items-center gap-2">
                <Switch
                  :checked="paramValues[param.name]"
                  @update:checked="(v: boolean) => paramValues[param.name] = v"
                />
                <span class="text-sm text-muted-foreground">
                  {{ paramValues[param.name] ? 'true' : 'false' }}
                </span>
              </div>
            </div>
          </div>

          <div
            v-if="props.runtimeAvailable === false"
            class="mt-5 rounded-xl border border-amber-200/80 bg-amber-50/80 px-3 py-2 text-sm leading-5 text-amber-800"
          >
            {{ runtimeUnavailableReason }}
          </div>

          <!-- Send button -->
          <div class="mt-5 flex flex-wrap items-center gap-3">
            <div class="flex items-center gap-2 text-sm text-muted-foreground">
              <Switch :checked="parseMode" @update:checked="(v: boolean) => (parseMode = v)" />
              <span>解析响应并更新响应结构</span>
            </div>
            <Button
              :disabled="loading || props.runtimeAvailable === false"
              class="gap-1.5 rounded-xl shadow-sm"
              @click="sendRequest"
            >
              <Spinner v-if="loading" class="h-3.5 w-3.5" />
              <Send v-else class="h-3.5 w-3.5" />
              {{ loading ? '验证中...' : parseMode ? '验证并解析契约' : '验证调用' }}
            </Button>

            <div
              v-if="requestError"
              class="flex items-center gap-1.5 text-sm text-destructive"
            >
              <AlertCircle class="h-4 w-4" />
              {{ requestError }}
            </div>
          </div>
        </div>
      </div>

      <!-- Response -->
      <div
        v-if="response"
        class="overflow-hidden rounded-2xl border border-[var(--hairline)] bg-canvas/50 shadow-[var(--card-shadow)]"
      >
        <div class="border-b border-[var(--hairline)] bg-surface-hover/40 px-4 py-3">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2">
              <div class="text-sm font-semibold tracking-tight text-foreground">调用结果</div>
              <Badge :class="getStatusColor(response.status)" class="text-xs">
                {{ response.status }} {{ response.statusText }}
              </Badge>
              <Badge v-if="!response.success" variant="outline" class="border-red-200 bg-red-50 text-xs text-red-700">
                执行失败
              </Badge>
              <span class="text-xs text-muted-foreground">{{ response.duration }}ms</span>
            </div>
          </div>
        </div>

        <div class="space-y-4 px-4 py-4">
          <div v-if="response.request">
            <div class="mb-1.5 text-xs font-medium text-muted-foreground">实际请求</div>
            <pre class="overflow-x-auto rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2 font-mono text-xs text-foreground">{{ response.request }}</pre>
          </div>

          <!-- Response Headers -->
          <div v-if="response.success || formatHeaders(response.headers)">
            <div class="mb-1.5 text-xs font-medium text-muted-foreground">响应头</div>
            <pre class="overflow-x-auto rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2 font-mono text-xs text-foreground">{{ formatHeaders(response.headers) }}</pre>
          </div>

          <!-- Response Body -->
          <div>
            <div class="mb-1.5 text-xs font-medium text-muted-foreground">
              {{ response.success ? '响应体' : '执行错误' }}
            </div>
            <pre
              class="overflow-x-auto rounded-xl border px-3 py-2 font-mono text-xs"
              :class="response.success
                ? 'border-[var(--hairline)] bg-surface text-foreground'
                : 'border-red-200 bg-red-50 text-red-700'"
            >{{ response.body }}</pre>
          </div>

        </div>
      </div>

      <!-- Success hint when no response yet -->
      <div
        v-else-if="!loading && !requestError"
        class="flex flex-col items-center justify-center rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/55 py-10 text-muted-foreground"
      >
        <CheckCircle2 class="mb-2 h-8 w-8 text-muted-foreground/40" />
        <p class="text-sm">点击“验证调用”查看工具返回</p>
      </div>
    </template>
  </div>
</template>
