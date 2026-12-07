<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue';
import { Loader2, Pause, Play, RotateCcw, X } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import {
  GetRunTrace,
  PauseWorkflowRun,
  ResumeWorkflowRun,
  RunWorkflowStream,
  type GetRunTraceResponse,
  type WorkflowRunEvent,
} from '@cool/api/mindcore/v1/workflow';
import { CodeBlock } from '@/components/ai-elements/code-block';
import { Task, TaskContent, TaskTrigger } from '@/components/ai-elements/task';
import { Tool, ToolContent, ToolHeader, ToolOutput } from '@/components/ai-elements/tool';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { ScrollArea } from '@cool/ui/components/ui/scroll-area';
import { Textarea } from '@cool/ui/components/ui/textarea';

const props = defineProps<{
  open: boolean;
  workflowId: string;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
  'focus-node': [nodeId: string];
}>();

const inputJson = ref('{\n  "query": "你好"\n}');
const running = ref(false);
const runId = ref('');
const runStatus = ref(0);
const trace = ref<GetRunTraceResponse | null>(null);
const liveOutput = ref('');
const activeController = ref<AbortController | null>(null);
let tracePollTimer: number | undefined;

const statusMeta = computed(() => {
  if (runStatus.value === 1) return { label: '运行中', variant: 'default' as const };
  if (runStatus.value === 2) return { label: '成功', variant: 'secondary' as const };
  if (runStatus.value === 3) return { label: '失败', variant: 'destructive' as const };
  if (runStatus.value === 5) return { label: '已暂停', variant: 'outline' as const };
  return { label: '待运行', variant: 'outline' as const };
});

const nodeResults = computed(() => trace.value?.node_results || []);
const toolResults = computed(() => trace.value?.tool_results || []);
const databaseResults = computed(() => trace.value?.database_results || []);
const output = computed(() => liveOutput.value || trace.value?.output_json || '');

function prettyJson(value: string) {
  if (!value) return '';
  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value;
  }
}

async function refreshTrace() {
  if (!runId.value) return;
  try {
    trace.value = await GetRunTrace(runId.value);
  } catch {
    // 运行记录可能仍在写入，等待下一次轮询。
  }
}

function stopTracePolling() {
  if (tracePollTimer) window.clearInterval(tracePollTimer);
  tracePollTimer = undefined;
}

async function run() {
  if (running.value || !props.workflowId) return;
  try {
    JSON.parse(inputJson.value || '{}');
  } catch {
    toast.error('运行输入必须是合法 JSON');
    return;
  }

  running.value = true;
  runStatus.value = 1;
  trace.value = null;
  liveOutput.value = '';
  activeController.value?.abort();
  const controller = new AbortController();
  activeController.value = controller;
  let terminalEventReceived = false;
  let streamErrorMessage = '';
  const sessionId = `workflow-run-${props.workflowId}-${Date.now()}`;

  stopTracePolling();
  tracePollTimer = window.setInterval(() => void refreshTrace(), 700);

  try {
    await RunWorkflowStream(
      props.workflowId,
      { input_json: inputJson.value, session_id: sessionId },
      (event: WorkflowRunEvent) => {
        if (event.run_id) runId.value = String(event.run_id);
        if (event.event === 'node.started' && event.node_id) {
          emit('focus-node', event.node_id);
        }
        if (event.event === 'message.delta') liveOutput.value += event.content || '';
        if (event.event === 'workflow.paused') {
          terminalEventReceived = true;
          runStatus.value = 5;
        }
        if (event.event === 'workflow.error') {
          terminalEventReceived = true;
          runStatus.value = 3;
          const message = event.data?.message;
          streamErrorMessage =
            typeof message === 'string' ? message : event.content || 'Workflow 运行失败';
        }
        if (event.event === 'workflow.completed') {
          terminalEventReceived = true;
          runStatus.value = 2;
          const nextOutput = event.data?.output_json;
          if (typeof nextOutput === 'string') liveOutput.value = nextOutput;
        }
      },
      controller.signal
    );

    if (streamErrorMessage) throw new Error(streamErrorMessage);
    if (!terminalEventReceived) throw new Error('Workflow 运行流意外结束');
    await refreshTrace();
  } catch (error) {
    if (!controller.signal.aborted) {
      runStatus.value = 3;
      toast.error(error instanceof Error ? error.message : 'Workflow 运行失败');
    }
  } finally {
    stopTracePolling();
    if (activeController.value === controller) activeController.value = null;
    running.value = false;
  }
}

async function pause() {
  if (!runId.value) return;
  try {
    await PauseWorkflowRun(runId.value);
    runStatus.value = 5;
  } catch (error) {
    toast.error(error instanceof Error ? error.message : '暂停失败');
  }
}

async function resume() {
  if (!runId.value || running.value) return;
  running.value = true;
  try {
    const response = await ResumeWorkflowRun(runId.value);
    runStatus.value = Number(response?.status || 2);
    await refreshTrace();
  } catch (error) {
    toast.error(error instanceof Error ? error.message : '恢复失败');
  } finally {
    running.value = false;
  }
}

function resetRun() {
  activeController.value?.abort();
  stopTracePolling();
  runId.value = '';
  runStatus.value = 0;
  trace.value = null;
  liveOutput.value = '';
}

onUnmounted(() => {
  activeController.value?.abort();
  stopTracePolling();
});
</script>

<template>
  <Transition
    enter-active-class="transition duration-200 ease-out"
    enter-from-class="translate-x-4 opacity-0"
    leave-active-class="transition duration-150 ease-in"
    leave-to-class="translate-x-4 opacity-0"
  >
    <aside
      v-if="open"
      class="pointer-events-auto absolute bottom-20 right-4 top-4 z-30 flex w-[420px] max-w-[calc(100%-32px)] flex-col overflow-hidden rounded-xl border bg-background shadow-xl"
      aria-label="Workflow 运行"
      @click.stop
    >
      <header class="flex h-12 shrink-0 items-center gap-2 px-4">
        <h2 class="min-w-0 flex-1 truncate text-sm font-semibold">运行</h2>
        <Badge :variant="statusMeta.variant">
          <Loader2 v-if="running" class="animate-spin" />
          {{ statusMeta.label }}
        </Badge>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="关闭运行面板"
          @click="emit('update:open', false)"
        >
          <X />
        </Button>
      </header>

      <ScrollArea class="min-h-0 flex-1">
        <div class="flex flex-col gap-5 px-4 pb-4 pt-2">
          <div class="flex flex-col gap-2">
            <label for="workflow-run-input" class="text-xs font-medium">输入</label>
            <Textarea
              id="workflow-run-input"
              v-model="inputJson"
              class="min-h-28 resize-none font-mono text-xs"
              spellcheck="false"
            />
            <div class="flex items-center gap-2">
              <Button class="flex-1" :disabled="running" @click="run">
                <Play data-icon="inline-start" />
                运行
              </Button>
              <Button v-if="runStatus === 1" variant="outline" @click="pause">
                <Pause data-icon="inline-start" />
                暂停
              </Button>
              <Button v-if="runStatus === 5" variant="outline" :disabled="running" @click="resume">
                <Play data-icon="inline-start" />
                继续
              </Button>
              <Button variant="ghost" size="icon" aria-label="重置运行" @click="resetRun">
                <RotateCcw />
              </Button>
            </div>
          </div>

          <div
            v-if="runId"
            class="flex items-center justify-between gap-3 text-xs text-muted-foreground"
          >
            <span class="truncate font-mono">{{ runId }}</span>
            <span v-if="trace?.duration_ms" class="shrink-0">{{ trace.duration_ms }} ms</span>
          </div>

          <section v-if="output" class="flex flex-col gap-2">
            <h3 class="text-xs font-medium">输出</h3>
            <CodeBlock :code="prettyJson(output)" language="json" />
          </section>

          <Task :default-open="true" class="py-1">
            <TaskTrigger :title="`节点 (${nodeResults.length})`" />
            <TaskContent class="[&>div]:border-l-0 [&>div]:pl-0">
              <p v-if="nodeResults.length === 0" class="text-xs text-muted-foreground">尚未运行</p>
              <button
                v-for="item in nodeResults"
                :key="item.node_id"
                type="button"
                class="flex w-full flex-col gap-2 rounded-lg bg-muted/50 p-3 text-left transition-colors hover:bg-muted"
                @click="emit('focus-node', item.node_id)"
              >
                <span class="flex w-full items-center justify-between gap-2">
                  <span class="truncate text-xs font-medium">{{
                    item.node_name || item.node_id
                  }}</span>
                  <Badge :variant="item.status === 4 ? 'destructive' : 'outline'">
                    {{ item.status === 3 ? '成功' : item.status === 4 ? '失败' : '运行中' }}
                  </Badge>
                </span>
                <span class="text-xs text-muted-foreground">{{ item.duration_ms }} ms</span>
                <CodeBlock
                  v-if="item.output_json"
                  :code="prettyJson(item.output_json)"
                  language="json"
                />
              </button>
            </TaskContent>
          </Task>

          <Task :default-open="false" class="py-1">
            <TaskTrigger :title="`工具 (${toolResults.length})`" />
            <TaskContent class="[&>div]:border-l-0 [&>div]:pl-0">
              <Tool v-for="tool in toolResults" :key="tool.id" class="mb-2 border-0 bg-muted/50">
                <ToolHeader
                  type="dynamic-tool"
                  state="output-available"
                  :tool-name="tool.tool_name || '工具'"
                />
                <ToolContent>
                  <ToolOutput :output="tool.response_json" :error-text="tool.error_message" />
                </ToolContent>
              </Tool>
            </TaskContent>
          </Task>

          <Task :default-open="false" class="py-1">
            <TaskTrigger :title="`数据库 (${databaseResults.length})`" />
            <TaskContent class="[&>div]:border-l-0 [&>div]:pl-0">
              <div
                v-for="item in databaseResults"
                :key="item.id"
                class="flex flex-col gap-1 rounded-md bg-muted p-3 text-xs"
              >
                <span class="font-medium">{{ item.operation || '数据库操作' }}</span>
                <span class="break-all font-mono text-muted-foreground">{{
                  item.query || item.input_json
                }}</span>
              </div>
            </TaskContent>
          </Task>
        </div>
      </ScrollArea>
    </aside>
  </Transition>
</template>
