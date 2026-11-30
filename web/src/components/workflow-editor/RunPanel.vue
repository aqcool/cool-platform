<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { Play, X, Loader2, CheckCircle2, XCircle, Ban, RotateCcw } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { GetWorkFlowProcess } from '@/api/mindcore/v1/run';
import type { WorkflowCanvasNode } from './types';

const inputJson = defineModel<string>('inputJson', { required: true });

const props = defineProps<{
  mode?: 'workflow' | 'node';
  targetNode?: WorkflowCanvasNode | null;
  running: boolean;
  runId: string;
  /** 运行状态: 1运行中 2已完成 3失败 4取消 */
  runStatus: number;
  outputJson: string;
  error: string;
  canRun: boolean;
  dirty: boolean;
  inputVariables: string[];
  workflowId?: number;
}>();

const emit = defineEmits<{
  run: [];
  close: [];
  cancel: [];
}>();

const STATUS_MAP: Record<number, { label: string; color: string }> = {
  1: { label: '运行中', color: 'text-blue-600' },
  2: { label: '已完成', color: 'text-emerald-600' },
  3: { label: '失败', color: 'text-red-600' },
  4: { label: '已取消', color: 'text-slate-500' },
};

const statusInfo = computed(() => STATUS_MAP[props.runStatus] || { label: '', color: '' });
const isNodeMode = computed(() => props.mode === 'node' && Boolean(props.targetNode));
const panelTitle = computed(() => isNodeMode.value ? '测试该节点' : '试运行');
const runButtonText = computed(() => {
  if (isNodeMode.value) return props.dirty ? '保存并测试该节点' : '测试该节点';
  return props.dirty ? '保存并试运行' : '试运行';
});

const jsonMode = ref(false);
const formValues = ref<Record<string, string>>({});
const traceLoading = ref(false);
const traceData = ref<Array<{
  node_id: string;
  node_type: string;
  node_name: string;
  status: number;
  input_json: string;
  output_json: string;
  error_info: string;
  duration_ms: number;
  started_at?: string;
  ended_at?: string;
}>>([]);

const parsedInput = computed<Record<string, unknown>>(() => {
  try {
    const parsed = JSON.parse(inputJson.value || '{}');
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? parsed as Record<string, unknown> : {};
  } catch {
    return {};
  }
});

const showResult = computed(() => Boolean(props.runId || props.outputJson || props.error));
const focusedTraceData = computed(() => {
  if (!isNodeMode.value || !props.targetNode?.id) return traceData.value;
  const matches = traceData.value.filter((node) => node.node_id === props.targetNode?.id);
  return matches.length > 0 ? matches : traceData.value;
});

watch(() => props.runId, async (newRunId) => {
  if (newRunId && props.runStatus === 2) {
    await loadTrace(newRunId);
  }
});

watch(
  () => [inputJson.value, props.inputVariables.join('|')],
  () => {
    const nextValues: Record<string, string> = {};
    for (const name of props.inputVariables) {
      const value = parsedInput.value[name];
      nextValues[name] = value == null ? '' : String(value);
    }
    formValues.value = nextValues;
  },
  { immediate: true }
);

async function loadTrace(runId: string) {
  traceLoading.value = true;
  try {
    const res = await GetWorkFlowProcess(runId);
    traceData.value = res?.node_results || [];
  } catch (e) {
    console.error('Failed to load trace:', e);
  } finally {
    traceLoading.value = false;
  }
}

function resetInput() {
  inputJson.value = JSON.stringify(
    Object.fromEntries(props.inputVariables.map((name) => [name, name === 'query' ? '你好' : ''])),
    null,
    2
  );
}

function updateFormValue(name: string, value: string) {
  formValues.value = {
    ...formValues.value,
    [name]: value,
  };
  inputJson.value = JSON.stringify(formValues.value, null, 2);
}
</script>

<template>
  <aside class="fixed bottom-3 right-3 top-[68px] z-30 flex w-[420px] flex-col overflow-hidden rounded-xl border border-border bg-background shadow-lg">
    <!-- 头部 -->
    <div class="flex h-[58px] shrink-0 items-center justify-between border-b border-border px-5">
      <div class="min-w-0">
        <h3 class="text-base font-semibold tracking-normal text-foreground">{{ panelTitle }}</h3>
        <p v-if="isNodeMode" class="mt-0.5 truncate text-xs text-muted-foreground">
          {{ targetNode?.data.title || targetNode?.id }}
        </p>
      </div>
      <Button variant="ghost" size="icon" class="h-8 w-8 text-muted-foreground hover:text-foreground" @click="emit('close')">
        <X class="h-4 w-4" />
      </Button>
    </div>

    <!-- 内容 -->
    <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4">
      <div class="space-y-5">
        <div v-if="isNodeMode" class="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs leading-5 text-amber-800">
          当前后端还没有单节点执行 API。本面板会按 Coze 的节点试运行入口抽取该节点所需输入，并暂时复用整条工作流运行结果。
        </div>

        <section class="space-y-3">
          <div class="flex items-center justify-between">
            <h4 class="text-sm font-semibold text-foreground">试运行输入</h4>
            <label class="flex items-center gap-2 text-sm text-foreground">
              JSON模式
              <Switch v-model="jsonMode" :disabled="running" />
            </label>
          </div>

          <div v-if="jsonMode" class="space-y-2">
            <Textarea
              v-model="inputJson"
              class="min-h-[132px] resize-none rounded-lg border-border bg-background font-mono text-xs"
              placeholder='{"input": ""}'
              :disabled="running"
            />
            <Button variant="outline" size="sm" class="h-8 gap-1 text-xs" :disabled="running" @click="resetInput">
              <RotateCcw class="h-3.5 w-3.5" />
              重置默认输入
            </Button>
          </div>

          <div v-else class="space-y-3">
            <div
              v-for="item in inputVariables"
              :key="item"
              class="space-y-1.5"
            >
              <div class="flex items-center gap-1.5">
                <span class="text-sm font-medium text-foreground">{{ item }}</span>
                <span class="rounded-md bg-muted px-1.5 py-0.5 text-[11px] font-medium leading-none text-muted-foreground">String</span>
              </div>
              <Input
                :model-value="formValues[item] || ''"
                class="h-9 rounded-md border-border bg-background"
                :disabled="running"
                @update:model-value="updateFormValue(item, String($event))"
              />
            </div>
            <div v-if="inputVariables.length === 0" class="rounded-lg border border-dashed border-border bg-muted/30 px-3 py-6 text-center text-sm text-muted-foreground">
              当前工作流没有输入变量
            </div>
          </div>
        </section>

        <section v-if="showResult" class="space-y-3 border-t border-border pt-4">
          <div class="flex items-center justify-between">
            <h4 class="text-sm font-semibold text-foreground">运行结果</h4>
            <div v-if="runStatus" class="flex items-center gap-1.5 text-xs font-medium" :class="statusInfo.color">
              <Loader2 v-if="runStatus === 1" class="h-3.5 w-3.5 animate-spin" />
              <CheckCircle2 v-else-if="runStatus === 2" class="h-3.5 w-3.5" />
              <XCircle v-else-if="runStatus === 3" class="h-3.5 w-3.5" />
              <Ban v-else-if="runStatus === 4" class="h-3.5 w-3.5" />
              <span>{{ statusInfo.label }}</span>
            </div>
          </div>

          <div v-if="runId" class="rounded-lg border border-border bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
            <span class="font-medium text-foreground">run_id:</span>
            <span class="ml-1 font-mono">{{ runId }}</span>
          </div>

          <pre v-if="outputJson" class="max-h-56 overflow-auto rounded-lg bg-slate-950 p-3 text-xs text-emerald-300">{{ outputJson }}</pre>

          <div v-if="error" class="rounded-lg border border-destructive/25 bg-destructive/10 px-3 py-2 text-xs text-destructive">
            {{ error }}
          </div>

          <details v-if="runId" class="rounded-lg border border-border bg-card">
            <summary class="cursor-pointer px-3 py-2 text-xs font-medium text-muted-foreground hover:text-foreground">
              执行追踪
            </summary>
            <div class="border-t border-border p-3">
              <div v-if="traceLoading" class="flex items-center justify-center py-8 text-muted-foreground">
                <Loader2 class="h-5 w-5 animate-spin" />
              </div>
              <div v-else-if="focusedTraceData.length === 0" class="py-8 text-center text-xs text-muted-foreground">
                暂无执行记录
              </div>
              <div v-else class="space-y-2">
                <div
                  v-for="node in focusedTraceData"
                  :key="node.node_id"
                  class="rounded-md border border-border bg-muted/30 p-2.5"
                >
                  <div class="flex items-center justify-between gap-3">
                    <div class="min-w-0">
                      <div class="truncate font-mono text-xs text-foreground">{{ node.node_id }}</div>
                      <div class="mt-1 text-[11px] text-muted-foreground">{{ node.node_type }}</div>
                    </div>
                    <span class="shrink-0 text-xs text-muted-foreground">{{ node.duration_ms }}ms</span>
                  </div>
                  <div v-if="node.error_info" class="mt-2 rounded bg-destructive/10 px-2 py-1 text-[11px] text-destructive">
                    {{ node.error_info }}
                  </div>
                </div>
              </div>
            </div>
          </details>
        </section>
      </div>
    </div>

    <div class="shrink-0 border-t border-border bg-background p-5">
      <LoadingButton
        v-if="!running"
        :disabled="!canRun"
        class="h-10 w-full rounded-lg bg-emerald-600 text-white shadow-none hover:bg-emerald-700"
        @click="emit('run')"
      >
        <Play class="mr-2 h-4 w-4" />
        {{ runButtonText }}
      </LoadingButton>
      <Button
        v-else
        variant="outline"
        class="h-10 w-full gap-2 rounded-lg border-destructive/30 text-destructive hover:bg-destructive/10"
        @click="emit('cancel')"
      >
        <Ban class="h-4 w-4" />
        取消运行
      </Button>
    </div>
  </aside>
</template>
