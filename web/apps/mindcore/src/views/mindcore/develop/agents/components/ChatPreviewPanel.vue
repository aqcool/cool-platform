<script setup lang="ts">
import { computed, inject, onBeforeUnmount, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { Activity, ArrowUp, Clock3, Copy, MessageSquare, Plus, RotateCcw, Trash2 } from 'lucide-vue-next';
import type { AgentChatEvent, AgentFormModel } from '@cool/api/mindcore/v1/agent';
import { RunAgentChat } from '@cool/api/mindcore/v1/agent';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import {
  PromptInput,
  PromptInputBody,
  PromptInputFooter,
  PromptInputSubmit,
  PromptInputTextarea,
  PromptInputTools,
  type PromptInputMessage,
} from '@/components/ai-elements/prompt-input';
import MessageResponse from '@/components/ai-elements/message/MessageResponse.vue';
import { Reasoning, ReasoningContent, ReasoningTrigger } from '@/components/ai-elements/reasoning';
import { Shimmer } from '@/components/ai-elements/shimmer';
import RuntimeInspector from '@/views/mindcore/runtime/index.vue';
import { buildRuntimeNavigationQuery } from '@/views/mindcore/runtime/runtime-navigation';
import ModelSelector from './ModelSelector.vue';

const props = defineProps<{
  agentId: string;
  runtimeMode?: 'single_planning' | 'workflow_agent' | 'multi_agent';
  beforeRun?: () => Promise<boolean | void> | boolean | void;
  saving?: boolean;
}>();

type LaneStatus = 'idle' | 'running' | 'done' | 'error';

interface CompareTurn {
  id: string;
  prompt: string;
  answer: string;
  reasoning: string;
  startedAt: number;
  error?: string;
  errorDetail?: string;
  runId?: string | number;
  workflowExecutionId?: string | number;
  elapsedMs?: number;
}

interface CompareLane {
  id: string;
  model: string;
  modelSource: 'agent' | 'custom';
  sessionId: string;
  lastRunId: string | number;
  lastWorkflowExecutionId: string | number;
  status: LaneStatus;
  activeRunKey?: string;
  turns: CompareTurn[];
}

const form = inject<AgentFormModel>('agentForm');
const lanes = ref<CompareLane[]>([]);
const runtimeDialogOpen = ref(false);
const runtimeDialogContext = ref<Record<string, string>>({});
const runCancels = new Map<string, () => Promise<void> | void>();
const PREVIEW_RUNTIME_TIMEOUT_MS = 120_000;
const elapsedNow = ref(Date.now());
let elapsedTimer: number | undefined;

const isRunning = computed(() => lanes.value.some((lane) => lane.status === 'running'));
const hasAnyTurn = computed(() => lanes.value.some((lane) => lane.turns.length > 0));
const openingMessage = computed(() => form?.opening_message?.trim() || '');
const previewSuggestedQuestions = computed<string[]>(() => {
  try {
    const ideCfg = JSON.parse(form?.ide_config || '{}');
    if (ideCfg?.suggest_questions_enabled === false) return [];
  } catch {
    // ignore invalid ide_config
  }
  try {
    const parsed = JSON.parse(form?.suggested_questions_json || '[]');
    if (!Array.isArray(parsed)) return [];
    return parsed
      .map((item) => (typeof item === 'string' ? item : String(item?.question || item?.text || '')))
      .map((q) => q.trim())
      .filter(Boolean);
  } catch {
    return [];
  }
});
const missingModelCount = computed(() => lanes.value.filter((lane) => !lane.model.trim()).length);
const laneGridClass = computed(() =>
  lanes.value.length === 1 ? 'grid-cols-1' : 'auto-cols-[minmax(360px,440px)] grid-flow-col'
);
const canRun = computed(() => !!props.agentId && missingModelCount.value === 0 && !isRunning.value);
function nextId(prefix: string) {
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
}

function defaultModel() {
  return form?.model?.trim() || '';
}

function createLane(
  model = defaultModel(),
  modelSource: CompareLane['modelSource'] = 'agent'
): CompareLane {
  return {
    id: nextId('lane'),
    model,
    modelSource,
    sessionId: '',
    lastRunId: '',
    lastWorkflowExecutionId: '',
    status: 'idle',
    turns: [],
  };
}

function ensureLanes() {
  if (lanes.value.length > 0) return;
  lanes.value = [createLane()];
}

function laneIndex(lane: CompareLane) {
  return lanes.value.findIndex((item) => item.id === lane.id) + 1;
}

function latestTurn(lane: CompareLane) {
  return lane.turns[lane.turns.length - 1];
}

function isActiveTurn(lane: CompareLane, turn: CompareTurn) {
  return lane.status === 'running' && latestTurn(lane)?.id === turn.id;
}

function statusLabel(status: LaneStatus) {
  if (status === 'running') return '运行中';
  if (status === 'done') return '已完成';
  if (status === 'error') return '失败';
  return '待运行';
}

function formatElapsed(ms = 0) {
  return `${(Math.max(0, ms) / 1000).toFixed(1)} s`;
}

function elapsedFrom(startedAt: number) {
  return Math.max(0, Date.now() - startedAt);
}

function turnElapsedMs(turn?: CompareTurn) {
  if (!turn) return 0;
  return turn.elapsedMs ?? Math.max(0, elapsedNow.value - turn.startedAt);
}

function stopElapsedTimer() {
  if (elapsedTimer === undefined) return;
  window.clearInterval(elapsedTimer);
  elapsedTimer = undefined;
}

function prettyJson(value: unknown) {
  if (typeof value === 'string') {
    try {
      return JSON.stringify(JSON.parse(value), null, 2);
    } catch {
      return value;
    }
  }
  return JSON.stringify(value ?? {}, null, 2);
}

function failureDetailsPayload(turn: CompareTurn, lane: CompareLane) {
  return {
    runtime_context: {
      entry:
        props.runtimeMode === 'workflow_agent'
          ? 'workflow_agent'
          : props.runtimeMode === 'multi_agent'
            ? 'multi_agent'
            : 'autonomous_agent',
      agent_id: props.agentId,
      session_id: turnSessionId(lane),
      run_id: turnRunId(turn),
      agent_run_id: turnRunId(turn),
      workflow_execution_id: turnWorkflowExecutionId(turn),
      model: lane.model,
    },
    failure: {
      prompt: turn.prompt,
      summary: turn.error || '',
      detail: turn.errorDetail || turn.error || '',
      elapsed_ms: turn.elapsedMs || 0,
    },
    record_sources: {
      session_events: 'cool-agent-go/session',
      workflow_executions: 'workflow_execution / workflow_node_execution',
      plugin_calls: 'tool_execution',
      database_queries: 'database_query_log',
      runtime_inspector: 'project_debug_dialog',
    },
  };
}

function ensureSession(lane: CompareLane) {
  if (lane.sessionId) return lane.sessionId;
  lane.sessionId = `agent-compare-${props.agentId}-${lane.id}-${Date.now()}`;
  return lane.sessionId;
}

function addLane() {
  lanes.value.push(createLane(defaultModel()));
}

function updateLaneModel(lane: CompareLane, model: string) {
  lane.model = model;
  lane.modelSource = 'custom';
}

function removeLane(laneId: string) {
  if (lanes.value.length <= 1) {
    toast.info('至少保留一个对照模型');
    return;
  }
  lanes.value = lanes.value.filter((lane) => lane.id !== laneId);
}

function resetCompare() {
  for (const cancel of runCancels.values()) {
    void cancel();
  }
  runCancels.clear();
  lanes.value = lanes.value.map((lane) => ({
    ...lane,
    sessionId: '',
    lastRunId: '',
    lastWorkflowExecutionId: '',
    status: 'idle',
    activeRunKey: '',
    turns: [],
  }));
}

function stopLane(lane: CompareLane) {
  if (lane.status !== 'running' || !lane.activeRunKey) return;
  const cancel = runCancels.get(lane.activeRunKey);
  void cancel?.();
}

function openRuntime(lane: CompareLane) {
  if (!lane.sessionId) return;
  runtimeDialogContext.value = buildRuntimeNavigationQuery(
    {},
    {
      sessionId: lane.sessionId,
      agentRunId: lane.lastRunId,
      workflowExecutionId: lane.lastWorkflowExecutionId,
    }
  ) as Record<string, string>;
  runtimeDialogOpen.value = true;
}

function turnSessionId(lane: CompareLane) {
  return lane.sessionId;
}

function turnRunId(turn: CompareTurn) {
  return turn.runId || '';
}

function turnWorkflowExecutionId(turn: CompareTurn) {
  return turn.workflowExecutionId || '';
}

function openRuntimeForTurn(turn: CompareTurn, lane: CompareLane) {
  const sessionId = turnSessionId(lane);
  if (!sessionId) return;
  runtimeDialogContext.value = buildRuntimeNavigationQuery(
    {},
    {
      sessionId,
      agentRunId: turnRunId(turn),
      workflowExecutionId: turnWorkflowExecutionId(turn),
    }
  ) as Record<string, string>;
  runtimeDialogOpen.value = true;
}

function normalizeRunError(error: unknown): { summary: string; detail: string } {
  const raw =
    error instanceof Error ? error.message : String((error as any)?.message || error || '');
  const message = raw || '智能体运行失败';
  const lower = message.toLowerCase();
  if (
    lower.includes('lookup') ||
    lower.includes('dns') ||
    lower.includes('dial tcp') ||
    lower.includes('connection refused') ||
    lower.includes('i/o timeout')
  ) {
    return {
      summary: '模型服务不可达，请检查 Integration 网络、Base URL 或运行环境 DNS',
      detail: message,
    };
  }
  if (lower.includes('timeout') || lower.includes('deadline exceeded')) {
    return {
      summary: '运行超时，请检查模型响应时间或工作流节点耗时',
      detail: message,
    };
  }
  if (lower.includes('用户已停止') || lower.includes('abort') || lower.includes('aborted')) {
    return {
      summary: '已停止本次运行',
      detail: '用户已停止本次运行',
    };
  }
  if (
    lower.includes('model') ||
    lower.includes('api key') ||
    lower.includes('unauthorized') ||
    lower.includes('forbidden')
  ) {
    return {
      summary: '模型调用配置异常，请检查模型名称、密钥和权限',
      detail: message,
    };
  }
  return {
    summary: message,
    detail: message,
  };
}

async function runLane(lane: CompareLane, prompt: string) {
  const startedAt = Date.now();
  const runKey = nextId('run');
  lane.status = 'running';
  lane.activeRunKey = runKey;
  const sid = ensureSession(lane);
  const turn: CompareTurn = {
    id: nextId('turn'),
    prompt,
    answer: '',
    reasoning: '',
    startedAt,
  };
  lane.turns.push(turn);
  let timeoutId: number | undefined;
  try {
    const model = lane.model.trim();
    const inputJSON = JSON.stringify({
      content: prompt,
      input: prompt,
      query: prompt,
      content_type: 'text',
      ...(model ? { model_override: model, agent_model: model } : {}),
    });
    {
      const controller = new AbortController();
      let streamError: Error | undefined;
      let streamedAnswer = false;
      const controlPromise = new Promise<never>((_, reject) => {
        timeoutId = window.setTimeout(() => {
          controller.abort();
          reject(new Error(`Agent 预览运行超过 ${PREVIEW_RUNTIME_TIMEOUT_MS / 1000}s 未返回`));
        }, PREVIEW_RUNTIME_TIMEOUT_MS);
        runCancels.set(runKey, () => {
          controller.abort();
          reject(new Error('用户已停止本次运行'));
        });
      });
      const handleChatEvent = (event: AgentChatEvent) => {
        if (lane.activeRunKey !== runKey) return;
        if (event.session_id) lane.sessionId = event.session_id;
        if (event.agent_run_id) {
          lane.lastRunId = event.agent_run_id;
          turn.runId = event.agent_run_id;
        }
        if (event.workflow_execution_id) {
          lane.lastWorkflowExecutionId = event.workflow_execution_id;
          turn.workflowExecutionId = event.workflow_execution_id;
        }
        if (event.event === 'message.delta' && event.content) {
          if (!streamedAnswer) turn.answer = '';
          streamedAnswer = true;
          turn.answer += event.content;
        }
        if (event.event === 'reasoning.delta' && event.content) {
          turn.reasoning += event.content;
        }
        if (event.event === 'chat.error') {
          const message =
            event.content || String(event.data?.error_message || 'Agent 聊天运行失败');
          streamError = new Error(message);
        }
        if (event.event === 'chat.completed') {
          const answer = event.data?.answer;
          if (!streamedAnswer && typeof answer === 'string') turn.answer = answer;
        }
      };
      await Promise.race([
        RunAgentChat(
          {
            agent_id: props.agentId,
            session_id: sid,
            content: prompt,
            content_type: 'text',
            input_json: inputJSON,
          },
          handleChatEvent,
          controller.signal
        ),
        controlPromise,
      ]);
      if (streamError) throw streamError;
      if (lane.activeRunKey !== runKey) return;
      turn.answer = turn.answer || '无输出';
      turn.elapsedMs = elapsedFrom(startedAt);
      lane.status = 'done';
    }
  } catch (e: any) {
    if (lane.activeRunKey !== runKey) return;
    const { summary, detail } = normalizeRunError(e);
    turn.answer = '';
    turn.error = summary;
    turn.errorDetail = detail;
    turn.elapsedMs = elapsedFrom(startedAt);
    lane.status = 'error';
  } finally {
    if (timeoutId) window.clearTimeout(timeoutId);
    runCancels.delete(runKey);
    if (lane.activeRunKey === runKey) {
      lane.activeRunKey = '';
    }
  }
}

async function runCompare(content: string) {
  const text = content.trim();
  if (!text || isRunning.value) return;
  if (!props.agentId) {
    toast.error('请先保存智能体');
    return;
  }
  if (missingModelCount.value > 0) {
    toast.error('请先为所有对照栏选择模型');
    return;
  }
  if (props.beforeRun) {
    const ok = await props.beforeRun();
    if (ok === false) {
      return;
    }
  }
  ensureLanes();
  await Promise.all(lanes.value.map((lane) => runLane(lane, text)));
}

async function handleSubmit(message: PromptInputMessage) {
  await runCompare(message.text);
}

function handleCopy(text: string) {
  navigator.clipboard.writeText(text);
  toast.success('已复制');
}

function handlePromptError(error: { message: string }) {
  toast.error(error.message || '输入失败');
}

watch(
  () => form?.model,
  (model) => {
    ensureLanes();
    for (const lane of lanes.value) {
      if (lane.modelSource === 'agent') {
        lane.model = model || '';
      }
    }
  },
  { immediate: true }
);

watch(
  () => props.agentId,
  () => {
    lanes.value = [createLane()];
  }
);

watch(
  isRunning,
  (running) => {
    stopElapsedTimer();
    if (!running) return;
    elapsedNow.value = Date.now();
    elapsedTimer = window.setInterval(() => {
      elapsedNow.value = Date.now();
    }, 100);
  },
  { immediate: true }
);

onBeforeUnmount(stopElapsedTimer);
</script>

<template>
  <div class="flex h-full min-h-0 flex-col bg-surface">
    <div class="flex h-12 shrink-0 items-center justify-between gap-3 border-b border-[var(--hairline)] bg-surface px-4">
      <div
        v-if="lanes.length === 1 && lanes[0]"
        class="flex min-w-0 flex-1 items-center gap-2"
      >
        <span
          class="flex size-6 shrink-0 items-center justify-center rounded-full bg-brand text-[11px] font-semibold text-brand-foreground"
        >
          M1
        </span>
        <div class="min-w-0">
          <ModelSelector
            variant="header"
            :model-value="lanes[0].model"
            @update:model-value="updateLaneModel(lanes[0], $event)"
          />
        </div>
        <span
          v-if="lanes[0].status !== 'idle'"
          class="inline-flex shrink-0 items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium"
          :class="{
            'bg-accent-soft text-pill-active-icon': lanes[0].status === 'running',
            'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400': lanes[0].status === 'done',
            'bg-destructive/10 text-destructive': lanes[0].status === 'error',
          }"
        >
          <span
            class="size-1.5 rounded-full"
            :class="{
              'bg-pill-active-icon': lanes[0].status === 'running',
              'bg-emerald-500': lanes[0].status === 'done',
              'bg-destructive': lanes[0].status === 'error',
            }"
          />
          {{ statusLabel(lanes[0].status) }}
        </span>
      </div>
      <h2 v-else class="text-sm font-semibold text-foreground">模型对比</h2>

      <div class="flex shrink-0 items-center gap-1.5">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="h-8 rounded-xl border-[var(--hairline)] bg-surface px-2.5 text-xs shadow-none hover:bg-surface-hover"
          @click="addLane"
        >
          <Plus data-icon="inline-start" class="size-3.5" />
          对比模型
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          class="size-8 rounded-xl text-muted-foreground hover:bg-surface-hover hover:text-foreground"
          :disabled="!hasAnyTurn && lanes.every((lane) => !lane.sessionId)"
          title="清空对比记录"
          aria-label="清空对比记录"
          @click="resetCompare"
        >
          <RotateCcw />
        </Button>
      </div>
    </div>

    <div
      v-if="
        lanes.length === 1 &&
        lanes[0] &&
        (latestTurn(lanes[0]) || lanes[0].sessionId || lanes[0].status === 'running')
      "
      class="flex shrink-0 items-center justify-between gap-2 border-b border-[var(--hairline)] bg-surface/75 px-4 py-1.5 text-xs text-muted-foreground"
    >
      <span v-if="latestTurn(lanes[0])" class="inline-flex min-w-0 items-center gap-1 truncate">
        <Clock3 class="size-3 shrink-0" />
        {{ formatElapsed(turnElapsedMs(latestTurn(lanes[0]))) }}
      </span>
      <div class="ml-auto flex shrink-0 items-center gap-1">
        <Button
          v-if="lanes[0].sessionId"
          variant="ghost"
          size="sm"
          class="h-auto gap-1 px-1.5 py-1 text-xs text-muted-foreground hover:text-foreground"
          @click="openRuntime(lanes[0])"
        >
          运行详情
          <Activity data-icon="inline-end" />
        </Button>
        <Button
          v-if="lanes[0].status === 'running'"
          variant="ghost"
          size="sm"
          class="h-auto gap-1 px-1.5 py-1 text-xs text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
          @click="stopLane(lanes[0])"
        >
          停止
        </Button>
      </div>
    </div>

    <div
      class="min-h-0 flex-1 overflow-x-auto overflow-y-hidden"
      :class="lanes.length === 1 ? 'bg-surface' : 'bg-canvas/35 px-3 py-2.5'"
    >
      <div class="grid h-full min-w-full gap-3" :class="laneGridClass">
        <article
          v-for="lane in lanes"
          :key="lane.id"
          class="flex h-full min-w-0 flex-col overflow-hidden bg-transparent"
          :class="{
            'rounded-2xl border bg-surface shadow-xs': lanes.length > 1,
            'border-[var(--hairline)]': lanes.length > 1 && lane.status === 'idle',
            'border-pill-active-icon/40 ring-1 ring-ring/15':
              lanes.length > 1 && lane.status === 'running',
            'border-emerald-500/35': lanes.length > 1 && lane.status === 'done',
            'border-destructive/40': lanes.length > 1 && lane.status === 'error',
          }"
        >
          <header
            v-if="lanes.length > 1"
            class="shrink-0 border-b border-[var(--hairline)] bg-surface/80 px-5 py-2.5"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="flex min-w-0 flex-1 items-center gap-2">
                <span
                  class="flex size-7 shrink-0 items-center justify-center rounded-lg bg-brand text-xs font-semibold text-brand-foreground"
                >
                  M{{ laneIndex(lane) }}
                </span>
                <div class="min-w-0 flex-1">
                  <ModelSelector
                    variant="input"
                    :model-value="lane.model"
                    @update:model-value="updateLaneModel(lane, $event)"
                  />
                </div>
              </div>
              <span
                class="inline-flex shrink-0 items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium"
                :class="{
                  'bg-canvas text-muted-foreground': lane.status === 'idle',
                  'bg-accent-soft text-pill-active-icon': lane.status === 'running',
                  'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400': lane.status === 'done',
                  'bg-destructive/10 text-destructive': lane.status === 'error',
                }"
              >
                <span
                  class="size-1.5 rounded-full"
                  :class="{
                    'bg-muted-foreground': lane.status === 'idle',
                    'bg-pill-active-icon': lane.status === 'running',
                    'bg-emerald-500': lane.status === 'done',
                    'bg-destructive': lane.status === 'error',
                  }"
                />
                {{ statusLabel(lane.status) }}
              </span>
            </div>
            <div
              v-if="
                latestTurn(lane) || lane.sessionId || lane.status === 'running' || lanes.length > 1
              "
              class="mt-2 flex items-center justify-between gap-2 border-t border-[var(--hairline)] pt-1.5 text-xs text-muted-foreground"
            >
              <span v-if="latestTurn(lane)" class="inline-flex min-w-0 items-center gap-1 truncate">
                <Clock3 class="size-3 shrink-0" />
                {{ formatElapsed(turnElapsedMs(latestTurn(lane))) }}
              </span>
              <div class="ml-auto flex shrink-0 items-center gap-1">
                <Button
                  v-if="lane.sessionId"
                  variant="ghost"
                  size="sm"
                  class="h-auto gap-1 px-1.5 py-1 text-xs text-muted-foreground"
                  @click="openRuntime(lane)"
                >
                  运行详情
                  <Activity data-icon="inline-end" />
                </Button>
                <Button
                  v-if="lane.status === 'running'"
                  variant="ghost"
                  size="sm"
                  class="h-auto gap-1 px-1.5 py-1 text-xs text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                  @click="stopLane(lane)"
                >
                  停止
                </Button>
                <Button
                  v-if="lanes.length > 1"
                  type="button"
                  variant="ghost"
                  size="icon"
                  class="size-7 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                  title="移除模型"
                  @click="removeLane(lane.id)"
                >
                  <Trash2 />
                </Button>
              </div>
            </div>
          </header>

          <div class="min-h-0 flex-1 overflow-y-auto" :class="lanes.length === 1 ? 'bg-surface' : 'bg-canvas/25'">
            <div
              v-if="lanes.length === 1 && lane.turns.length === 0"
              class="flex h-full flex-col items-center justify-center px-6 text-center"
            >
              <div class="mx-auto flex w-full max-w-md flex-col items-center gap-3.5">
                <div
                  class="flex size-11 items-center justify-center overflow-hidden rounded-2xl bg-accent-soft text-pill-active-icon shadow-[var(--mc-elev-pill)]"
                >
                  <img
                    v-if="form?.avatar_uri"
                    :src="form.avatar_uri"
                    alt=""
                    class="size-full object-cover"
                  />
                  <MessageSquare v-else class="size-5" />
                </div>
                <div class="space-y-1.5">
                  <div v-if="form?.name" class="text-sm font-semibold text-foreground">
                    {{ form.name }}
                  </div>
                  <p class="text-xs leading-6 text-muted-foreground">
                    {{ openingMessage || '输入消息开始调试' }}
                  </p>
                </div>
                <div
                  v-if="previewSuggestedQuestions.length"
                  class="flex flex-wrap justify-center gap-2 pt-1"
                >
                  <button
                    v-for="(question, idx) in previewSuggestedQuestions"
                    :key="idx"
                    type="button"
                    class="rounded-full border border-[var(--hairline)] bg-surface px-3.5 py-1.5 text-xs text-foreground transition-colors hover:border-pill-active-icon/40 hover:bg-accent-soft/60 hover:text-pill-active-icon disabled:opacity-50"
                    :disabled="!canRun || props.saving"
                    @click="handleSubmit({ text: question, files: [] })"
                  >
                    {{ question }}
                  </button>
                </div>
              </div>
            </div>
            <div
              v-else-if="lane.turns.length > 0"
              class="mx-auto flex w-full max-w-3xl flex-col gap-5 px-5 py-5"
            >
              <section
                v-for="turn in lane.turns"
                :key="turn.id"
                class="flex flex-col gap-3 border-b border-[var(--hairline)] pb-5 last:border-b-0 last:pb-0"
              >
                <div class="flex justify-end">
                  <div
                    class="max-w-[82%] rounded-[18px_18px_6px_18px] bg-[var(--mc-user-bubble)] px-3.5 py-2 text-sm leading-6 text-foreground"
                  >
                    {{ turn.prompt }}
                  </div>
                </div>
                <div
                  v-if="turn.error"
                  class="rounded-xl border border-destructive/20 bg-destructive/10 px-3.5 py-2.5 text-xs leading-5 text-destructive"
                >
                  <div class="font-medium">{{ turn.error }}</div>
                  <div
                    v-if="turn.errorDetail && turn.errorDetail !== turn.error"
                    class="mt-1 break-words font-mono text-[11px] leading-5 text-destructive/80"
                  >
                    {{ turn.errorDetail }}
                  </div>
                  <Button
                    v-if="turnSessionId(lane)"
                    variant="outline"
                    size="sm"
                    class="mt-2 h-auto gap-1 rounded-lg border-destructive/25 bg-surface/60 px-2 py-1 text-[11px] text-destructive hover:bg-destructive/10 hover:text-destructive"
                    @click="openRuntimeForTurn(turn, lane)"
                  >
                    查看失败详情
                    <Activity class="size-3" />
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    class="ml-2 mt-2 h-auto gap-1 rounded-lg border-destructive/25 bg-surface/60 px-2 py-1 text-[11px] text-destructive hover:bg-destructive/10 hover:text-destructive"
                    @click="handleCopy(prettyJson(failureDetailsPayload(turn, lane)))"
                  >
                    <Copy class="size-3" />
                    复制失败详情
                  </Button>
                </div>
                <Reasoning
                  v-if="turn.reasoning"
                  :is-streaming="isActiveTurn(lane, turn) && !turn.answer"
                  :default-open="isActiveTurn(lane, turn) && !turn.answer"
                  class="rounded-xl border bg-muted/40 px-3 py-2"
                >
                  <ReasoningTrigger />
                  <ReasoningContent :content="turn.reasoning" />
                </Reasoning>
                <div
                  v-if="!turn.reasoning && !turn.answer && isActiveTurn(lane, turn)"
                  class="px-1 py-2 text-sm"
                >
                  <Shimmer>正在生成…</Shimmer>
                </div>
                <div
                  v-if="turn.answer"
                  class="rounded-[6px_18px_18px_18px] bg-surface px-4 py-3 text-sm leading-6 text-foreground shadow-[var(--card-shadow)]"
                >
                  <MessageResponse
                    :content="turn.answer"
                    class="prose prose-sm max-w-none text-foreground"
                  />
                </div>

                <div
                  v-if="turn.answer && !isActiveTurn(lane, turn)"
                  class="flex justify-end text-xs text-muted-foreground"
                >
                  <Button
                    variant="ghost"
                    size="sm"
                    class="h-auto gap-1 px-1.5 py-1 text-xs"
                    @click="handleCopy(turn.answer)"
                  >
                    <Copy class="size-3" />
                    复制回答
                  </Button>
                </div>
              </section>
            </div>
          </div>
        </article>

        <Button
          v-if="lanes.length > 1"
          variant="outline"
          class="h-full min-h-80 min-w-55 flex-col whitespace-normal rounded-2xl border-dashed border-[var(--hairline)] bg-surface/50 px-6 text-center text-muted-foreground shadow-none hover:bg-surface"
          @click="addLane"
        >
          <span class="mb-3 flex size-10 items-center justify-center rounded-xl bg-canvas">
            <Plus />
          </span>
          <span class="text-sm font-medium">添加模型</span>
        </Button>
      </div>
    </div>

    <div class="shrink-0 bg-surface px-4 pb-4 pt-2">
      <PromptInput
        class="mx-auto max-w-3xl [&_[data-slot=input-group]]:rounded-2xl [&_[data-slot=input-group]]:border-[var(--hairline)] [&_[data-slot=input-group]]:bg-canvas/55 [&_[data-slot=input-group]]:shadow-none [&_[data-slot=input-group]]:transition-colors [&_[data-slot=input-group]]:focus-within:!border-pill-active-icon/40 [&_[data-slot=input-group]]:focus-within:bg-surface [&_[data-slot=input-group]]:focus-within:!ring-0"
        @submit="handleSubmit"
        @error="handlePromptError"
      >
        <PromptInputBody>
          <PromptInputTextarea
            placeholder="输入消息"
            class="min-h-11 max-h-32 resize-none border-0 px-4 pb-1 pt-3 text-sm shadow-none focus-visible:ring-0"
          />
        </PromptInputBody>
        <PromptInputFooter class="px-3.5 pb-2.5 pt-1">
          <PromptInputTools>
            <span class="hidden text-[11px] text-muted-foreground/75 sm:inline">
              Enter 发送 · Shift + Enter 换行
            </span>
          </PromptInputTools>
          <PromptInputSubmit
            variant="default"
            class="size-8 rounded-full"
            aria-label="发送消息"
            :disabled="!canRun || props.saving"
          >
            <ArrowUp class="size-3.5" />
          </PromptInputSubmit>
        </PromptInputFooter>
      </PromptInput>
    </div>

    <Dialog v-model:open="runtimeDialogOpen">
      <DialogContent
        class="h-[92dvh] w-[calc(100vw-2rem)] !max-w-[calc(100vw-2rem)] grid-rows-[minmax(0,1fr)] gap-0 overflow-hidden rounded-2xl p-0 sm:!max-w-[calc(100vw-3rem)] xl:!max-w-[1440px]"
      >
        <DialogHeader class="sr-only">
          <DialogTitle>运行详情</DialogTitle>
          <DialogDescription>查看当前项目调试会话的运行事件和执行详情。</DialogDescription>
        </DialogHeader>
        <RuntimeInspector v-if="runtimeDialogOpen" :context="runtimeDialogContext" embedded />
      </DialogContent>
    </Dialog>
  </div>
</template>
