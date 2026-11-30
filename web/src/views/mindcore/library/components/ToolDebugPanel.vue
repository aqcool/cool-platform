<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { Send, AlertCircle, CheckCircle2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import { Spinner } from '@/components/ui/spinner';
import type { Tool } from '@/api/mindcore/v1/plugin';
import { DebugAPI, DebugOperation } from '@/api/mindcore/v1/plugin';

const props = defineProps<{
  tool: Tool;
  pluginId: string | number;
  apiSchema: string;
}>();

const emit = defineEmits<{ parsed: [] }>();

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

interface DebugResponse {
  status: number;
  statusText: string;
  headers: Record<string, string>;
  body: string;
  duration: number;
}

/* ── Parse OpenAPI schema ── */
const parseError = ref('');
const parameters = ref<ApiParameter[]>([]);

function parseSchema(jsonStr: string) {
  parseError.value = '';
  parameters.value = [];
  if (!jsonStr || !jsonStr.trim()) {
    parseError.value = '该工具暂无 API Schema，请在"编辑"标签页中配置';
    return;
  }
  try {
    const parsed = JSON.parse(jsonStr);
    const params =
      parsed?.paths?.['/default']?.post?.parameters ||
      parsed?.parameters ||
      [];
    parameters.value = params.map((p: any) => ({
      name: p.name || '',
      in: p.in || 'query',
      required: !!p.required,
      description: p.description || '',
      schema: p.schema || { type: 'string' },
    }));
  } catch (e: any) {
    parseError.value = 'API Schema JSON 解析失败：' + e.message;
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
const loading = ref(false);
const parseMode = ref(false);
const response = ref<DebugResponse | null>(null);
const requestError = ref('');

function buildParametersPayload(): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const param of parameters.value) {
    const raw = paramValues.value[param.name];
    const type = getParamType(param);
    if (type === 'boolean') {
      out[param.name] = !!raw;
    } else if (type === 'number' || type === 'integer') {
      out[param.name] = raw === '' || raw === undefined ? 0 : Number(raw);
    } else if (type === 'object' || type === 'array') {
      try {
        out[param.name] = raw ? JSON.parse(String(raw)) : type === 'array' ? [] : {};
      } catch {
        out[param.name] = raw;
      }
    } else {
      out[param.name] = raw ?? '';
    }
  }
  return out;
}

async function sendRequest() {
  if (!props.pluginId || !props.tool?.id) {
    requestError.value = '缺少插件或工具信息';
    return;
  }
  loading.value = true;
  requestError.value = '';
  response.value = null;
  const started = Date.now();
  try {
    const res = await DebugAPI({
      plugin_id: props.pluginId,
      api_id: props.tool.id,
      parameters: JSON.stringify(buildParametersPayload()),
      operation: parseMode.value ? DebugOperation.PARSE : DebugOperation.RUN,
    });
    const duration = Date.now() - started;
    if (!res.success) {
      requestError.value = res.reason || '请求失败';
      return;
    }
    let body = res.resp || res.raw_resp || '';
    try {
      body = JSON.stringify(JSON.parse(body), null, 2);
    } catch {
      /* keep raw */
    }
    response.value = {
      status: 200,
      statusText: 'OK',
      headers: { 'content-type': 'application/json' },
      body,
      duration,
    };
    if (parseMode.value) {
      emit('parsed');
    }
  } catch (e: any) {
    requestError.value = e?.message || '调试请求失败';
  } finally {
    loading.value = false;
  }
}

/* ── Pretty print helpers ── */
function formatHeaders(headers: Record<string, string>): string {
  return Object.entries(headers)
    .map(([k, v]) => `${k}: ${v}`)
    .join('\n');
}

function getStatusColor(status: number): string {
  if (status >= 200 && status < 300) return 'bg-green-100 text-green-700 border-green-200';
  if (status >= 300 && status < 400) return 'bg-blue-100 text-blue-700 border-blue-200';
  if (status >= 400 && status < 500) return 'bg-orange-100 text-orange-700 border-orange-200';
  return 'bg-red-100 text-red-700 border-red-200';
}
</script>

<template>
  <div class="flex flex-col gap-5 p-1">
    <!-- Parse error -->
    <div
      v-if="parseError"
      class="flex items-start gap-2 rounded-lg border border-orange-200 bg-orange-50 px-4 py-3 text-sm text-orange-700"
    >
      <AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
      <span>{{ parseError }}</span>
    </div>

    <template v-else>
      <!-- Request params -->
      <div class="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
        <div class="border-b border-border bg-muted/30 px-4 py-3">
          <div class="text-sm font-semibold tracking-tight text-foreground">请求参数</div>
          <div class="text-xs leading-4 text-muted-foreground">
            根据 API Schema 自动生成（{{ parameters.length }} 个参数）
          </div>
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
                class="h-9"
              />

              <!-- Textarea (object/array) -->
              <Textarea
                v-else-if="getParamInputComponent(param) === 'textarea'"
                v-model="paramValues[param.name]"
                :placeholder="`请输入 ${param.name}（JSON 格式）`"
                class="min-h-[80px] font-mono text-xs"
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

          <!-- Send button -->
          <div class="mt-5 flex flex-wrap items-center gap-3">
            <div class="flex items-center gap-2 text-sm text-muted-foreground">
              <Switch :checked="parseMode" @update:checked="(v: boolean) => (parseMode = v)" />
              <span>解析响应并写入 Schema</span>
            </div>
            <Button
              :disabled="loading"
              class="gap-1.5"
              @click="sendRequest"
            >
              <Spinner v-if="loading" class="h-3.5 w-3.5" />
              <Send v-else class="h-3.5 w-3.5" />
              {{ loading ? '发送中...' : parseMode ? '调试并解析' : '发送请求' }}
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
        class="overflow-hidden rounded-lg border border-border bg-card shadow-sm"
      >
        <div class="border-b border-border bg-muted/30 px-4 py-3">
          <div class="flex items-center gap-2">
            <div class="text-sm font-semibold tracking-tight text-foreground">响应结果</div>
            <Badge :class="getStatusColor(response.status)" class="text-xs">
              {{ response.status }} {{ response.statusText }}
            </Badge>
            <span class="text-xs text-muted-foreground">{{ response.duration }}ms</span>
          </div>
        </div>

        <div class="px-4 py-4 space-y-4">
          <!-- Response Headers -->
          <div>
            <div class="mb-1.5 text-xs font-medium text-muted-foreground">响应头</div>
            <pre class="rounded-md border border-border bg-muted/40 px-3 py-2 text-xs font-mono text-foreground overflow-x-auto">{{ formatHeaders(response.headers) }}</pre>
          </div>

          <!-- Response Body -->
          <div>
            <div class="mb-1.5 text-xs font-medium text-muted-foreground">响应体</div>
            <pre class="rounded-md border border-border bg-muted/40 px-3 py-2 text-xs font-mono text-foreground overflow-x-auto">{{ response.body }}</pre>
          </div>
        </div>
      </div>

      <!-- Success hint when no response yet -->
      <div
        v-else-if="!loading && !requestError"
        class="flex flex-col items-center justify-center rounded-lg border border-dashed border-border py-10 text-muted-foreground"
      >
        <CheckCircle2 class="mb-2 h-8 w-8 text-muted-foreground/40" />
        <p class="text-sm">点击"发送请求"查看响应结果</p>
        <p class="mt-1 text-xs text-muted-foreground/60">将调用 MindCore DebugAPI 执行真实请求</p>
      </div>
    </template>
  </div>
</template>
