<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRoute, useRouter, type LocationQueryValue } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  Activity,
  AlertTriangle,
  ArrowLeft,
  BookOpen,
  Bot,
  Braces,
  Clock3,
  Copy,
  Database,
  FileOutput,
  GitBranch,
  History,
  MessageSquare,
  RefreshCw,
  Search,
  Trash2,
  Wrench,
} from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Badge } from '@cool/ui/components/ui/badge';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@cool/ui/components/ui/tabs';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { EmptyState } from '@/views/mindcore/shared/components';
import { GetAgentRun, ListAgentRuns, type AgentRun } from '@cool/api/mindcore/v1/agent';
import {
  DeleteSession,
  GetSession,
  ListSessions,
  type Session,
  type SessionEvent,
} from '@cool/api/mindcore/v1/session';
import {
  GetRunTrace,
  type DatabaseQueryResult,
  type GetRunTraceResponse,
  type NodeExecutionResult,
  type ToolExecutionResult,
} from '@cool/api/mindcore/v1/workflow';
import { buildRuntimeNavigationQuery, resolveRuntimeNavigation } from './runtime-navigation';

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();

type RuntimeQuery = Record<string, LocationQueryValue | LocationQueryValue[] | undefined>;

const props = defineProps<{
  context?: RuntimeQuery;
  embedded?: boolean;
}>();

const runtimeQuery = computed<RuntimeQuery>(() => props.context ?? route.query);
const initialNavigation = resolveRuntimeNavigation(runtimeQuery.value);

function syncQuery(query: RuntimeQuery) {
  if (!props.context) void router.replace({ query });
}

const sessions = ref<Session[]>([]);
const agentRuns = ref<AgentRun[]>([]);
const agentRunsLoading = ref(false);
const agentRunLoading = ref(false);
const selectedAgentRun = ref<AgentRun | null>(null);
const agentRunId = ref(initialNavigation.agentRunId);
const sidebarMode = ref<'runs' | 'sessions'>('runs');
const sessionsLoading = ref(false);
const sessionLoading = ref(false);
const selectedSession = ref<Session | null>(null);
const traceRunId = ref(initialNavigation.workflowExecutionId);
const trace = ref<GetRunTraceResponse | null>(null);
const traceLoading = ref(false);
const agentKnowledgeResults = computed(() =>
  (selectedAgentRun.value?.tool_results || []).filter(isKnowledgeTool)
);
const agentToolResults = computed(() =>
  (selectedAgentRun.value?.tool_results || []).filter((item) => !isKnowledgeTool(item))
);

function firstQueryValue(value: LocationQueryValue | LocationQueryValue[] | undefined) {
  return Array.isArray(value) ? String(value[0] || '') : String(value || '');
}

function normalizeAuditSource(value: string) {
  const raw = value.trim();
  if (!raw) return '';
  if (raw.includes('session') || raw.includes('cool-agent-go') || raw.includes('trpc-agent-go')) {
    return 'cool-agent-go/session';
  }
  if (raw.includes('database')) return 'database_query_log';
  if (raw.includes('knowledge')) return 'tool_execution';
  if (raw.includes('tool') || raw.includes('plugin')) return 'tool_execution';
  if (raw.includes('node')) return 'workflow_node_execution';
  if (raw.includes('workflow')) return 'workflow_execution';
  return raw;
}

function auditSourceLabel(source: string) {
  if (source === 'cool-agent-go/session') return 'Agent Session';
  if (source === 'tool_execution') return '工具/知识调用';
  if (source === 'database_query_log') return '数据库调用';
  if (source === 'workflow_execution') return '工作流运行';
  if (source === 'workflow_node_execution') return '节点执行';
  return source || '运行记录';
}

function runResultLocation(source: string) {
  if (source === 'tool_execution') return '工作流结果 / 工具调用';
  if (source === 'database_query_log') return '工作流结果 / 数据库调用';
  if (source === 'workflow_node_execution') return '工作流结果 / 节点运行';
  if (source === 'workflow_execution') return '工作流运行结果';
  return '';
}

const auditQueryId = computed(() =>
  firstQueryValue(
    runtimeQuery.value.audit_id || runtimeQuery.value.execution_id || runtimeQuery.value.run_id
  )
);
const auditQuerySource = computed(() =>
  normalizeAuditSource(
    firstQueryValue(
      runtimeQuery.value.audit_source || runtimeQuery.value.audit_table || runtimeQuery.value.source
    )
  )
);
const auditQueryContext = computed(() => {
  const fields = [
    { label: 'Agent', key: 'agent_id', value: firstQueryValue(runtimeQuery.value.agent_id) },
    {
      label: 'Workflow',
      key: 'workflow_id',
      value: firstQueryValue(runtimeQuery.value.workflow_id),
    },
    { label: 'Node', key: 'node_id', value: firstQueryValue(runtimeQuery.value.node_id) },
    { label: '节点类型', key: 'node_type', value: firstQueryValue(runtimeQuery.value.node_type) },
    { label: 'Plugin', key: 'plugin_id', value: firstQueryValue(runtimeQuery.value.plugin_id) },
    { label: 'Tool', key: 'tool_id', value: firstQueryValue(runtimeQuery.value.tool_id) },
    {
      label: 'Knowledge',
      key: 'knowledge_id',
      value: firstQueryValue(runtimeQuery.value.knowledge_id),
    },
    {
      label: 'Database',
      key: 'database_id',
      value: firstQueryValue(runtimeQuery.value.database_id),
    },
    { label: 'Session', key: 'session_id', value: firstQueryValue(runtimeQuery.value.session_id) },
  ];
  return fields.filter((item) => Boolean(item.value));
});
const auditLookupContextObject = computed(() =>
  Object.fromEntries(auditQueryContext.value.map((item) => [item.key, item.value]))
);
const auditLookupActive = computed(() =>
  Boolean(auditQueryId.value || auditQuerySource.value)
);
const auditLookupPayload = computed(() => ({
  record_lookup: auditLookupActive.value
    ? {
        record_id: auditQueryId.value || '',
        record_source: auditQuerySource.value || 'unknown',
        record_label: auditSourceLabel(auditQuerySource.value),
        workflow_result_location: runResultLocation(auditQuerySource.value),
        selected_session_id:
          selectedSession.value?.id || firstQueryValue(runtimeQuery.value.session_id),
        selected_agent_run_id: selectedAgentRun.value?.id || agentRunId.value || '',
        selected_workflow_execution_id: trace.value?.run_id || traceRunId.value || '',
        resource_context: auditLookupContextObject.value,
      }
    : null,
  lookup_strategy: {
    with_run_id: '优先通过 run_id 加载工作流链路，并在对应节点、工具或数据库结果中匹配记录 ID。',
    without_run_id: '没有 run_id 时使用记录来源定位对应的工具、数据库或工作流调用。',
    session:
      '如果携带 session_id，可从会话事件中继续定位 Agent/Workflow 运行上下文。',
  },
  record_sources: {
    session_events: 'cool-agent-go/session',
    workflow_executions: 'workflow_execution / workflow_node_execution',
    knowledge_retrievals: 'tool_execution.tool_name=knowledge_retrieval_*',
    plugin_calls: 'tool_execution',
    database_queries: 'database_query_log',
  },
}));

const selectedSessionId = computed(
  () => selectedSession.value?.id || String(runtimeQuery.value.session_id || '')
);
const selectedEvents = computed(() => selectedSession.value?.events || []);
const selectedEventViews = computed(() =>
  selectedEvents.value.map((event) => {
    const errorText = eventErrorText(event);
    const runtimeMeta = eventRuntimeMeta(event);
    return {
      event,
      authorMeta: eventAuthorMeta(event.author, errorText),
      runtimeMeta,
      runId: eventRunId(event),
      workflowExecutionId: eventWorkflowExecutionId(event),
      traceId: eventTraceId(event),
      summary: eventSummary(event),
      errorText,
    };
  })
);
const sessionAgentRunIds = computed(() => {
  return collectRunIds(selectedEvents.value);
});
const sessionWorkflowExecutionIds = computed(() =>
  collectWorkflowExecutionIds(selectedEvents.value)
);
const sessionTraceIds = computed(() => collectTraceIds(selectedEvents.value));
const agentTraceEvents = computed(() =>
  selectedEventViews.value.filter((item) => item.traceId || item.runId || item.runtimeMeta?.runtime)
);
const agentRuntimeEventCount = computed(() => agentTraceEvents.value.length);

const knowledgeTraceResults = computed(() =>
  (trace.value?.tool_results || []).filter(isKnowledgeTool)
);
const runtimeToolTraceResults = computed(() =>
  (trace.value?.tool_results || []).filter((tool) => !isKnowledgeTool(tool))
);

const traceStats = computed(() => {
  const current = trace.value;
  return [
    {
      label: '节点',
      value: current?.node_results?.length || 0,
      icon: GitBranch,
    },
    {
      label: '知识',
      value: knowledgeTraceResults.value.length,
      icon: BookOpen,
    },
    {
      label: '工具',
      value: runtimeToolTraceResults.value.length,
      icon: Wrench,
    },
    {
      label: '数据库',
      value: current?.database_results?.length || 0,
      icon: Database,
    },
    {
      label: '耗时',
      value: formatDuration(current?.duration_ms),
      icon: Clock3,
    },
  ];
});

const traceCapabilityCount = computed(() => {
  const current = trace.value;
  if (!current) return 0;
  return (
    (current.node_results?.length || 0) +
    (current.tool_results?.length || 0) +
    (current.database_results?.length || 0)
  );
});
const sessionContextPayload = computed(() => ({
  session_context: selectedSession.value
    ? {
        session_id: selectedSession.value.id,
        session_owner: selectedSession.value.user_id || '',
        runtime_namespace: selectedSession.value.app_name || 'mindcore',
        event_count: selectedEvents.value.length,
        agent_run_ids: sessionAgentRunIds.value,
        workflow_execution_ids: sessionWorkflowExecutionIds.value,
        trace_ids: sessionTraceIds.value,
      }
    : null,
  runtime_context: {
    entry: selectedSession.value ? 'cool-agent-go session' : 'workflow execution lookup',
    selected_agent_run_id: selectedAgentRun.value?.id || agentRunId.value || '',
    selected_workflow_execution_id: trace.value?.run_id || traceRunId.value || '',
    workflow_execution_count: sessionWorkflowExecutionIds.value.length,
    trace_count: sessionTraceIds.value.length,
    agent_runtime_event_count: agentRuntimeEventCount.value,
  },
  record_sources: {
    session_events: 'cool-agent-go session event',
    workflow_executions: 'workflow_execution / workflow_node_execution',
    knowledge_retrievals: 'tool_execution.tool_name=knowledge_retrieval_*',
    plugin_calls: 'tool_execution',
    database_queries: 'database_query_log',
  },
}));

const agentTracePayload = computed(() => ({
  session_id: selectedSession.value?.id || '',
  trace_ids: sessionTraceIds.value,
  events: agentTraceEvents.value.map((item) => ({
    event_id: item.event.id,
    author: item.event.author,
    invocation_id: item.event.invocation_id,
    runtime: item.runtimeMeta?.runtime || '',
    agent_id: item.runtimeMeta?.agent_id || '',
    trace_id: item.traceId,
    span_id: item.runtimeMeta?.span_id || '',
    artifact_refs: item.runtimeMeta?.artifact_refs || [],
    created_at: item.event.created_at,
  })),
}));

const workflowExecutionPayload = computed(() => ({
  execution_context: trace.value
    ? {
        run_id: trace.value.run_id,
        workflow_id: trace.value.workflow_id,
        status: statusLabel(trace.value.status),
        duration_ms: trace.value.duration_ms || 0,
      }
    : null,
  input_output: trace.value
    ? {
        has_input: !!traceInputPayload(),
        has_output: !!traceOutputPayload(),
        fail_reason: trace.value.fail_reason || '',
      }
    : null,
  call_details: trace.value
    ? {
        nodes:
          trace.value.node_results?.map((node) => ({
            node_id: node.node_id,
            node_type: node.node_type,
            status: nodeStatusLabel(node.status),
            duration_ms: node.duration_ms || 0,
          })) || [],
        knowledge_retrievals: knowledgeTraceResults.value.map((tool) => ({
          tool_id: tool.tool_id,
          tool_name: tool.tool_name,
          status: resourceStatusLabel(tool.status),
          duration_ms: tool.duration_ms || 0,
        })),
        tool_calls: runtimeToolTraceResults.value.map((tool) => ({
          tool_id: tool.tool_id,
          tool_name: tool.tool_name,
          plugin_id: tool.plugin_id || '',
          status: resourceStatusLabel(tool.status),
          duration_ms: tool.duration_ms || 0,
        })),
        database_queries:
          trace.value.database_results?.map((db) => ({
            source_id: db.source_id,
            table_id: db.table_id,
            operation: db.operation,
            status: resourceStatusLabel(db.status),
            duration_ms: db.duration_ms || 0,
          })) || [],
      }
    : null,
  capability_totals: trace.value
    ? {
        nodes: trace.value.node_results?.length || 0,
        knowledge_retrievals: knowledgeTraceResults.value.length,
        tool_calls: runtimeToolTraceResults.value.length,
        database_queries: trace.value.database_results?.length || 0,
      }
    : null,
  record_sources: {
    workflow_execution: 'workflow_execution / workflow_node_execution',
    knowledge_retrievals: 'tool_execution.tool_name=knowledge_retrieval_*',
    plugin_calls: 'tool_execution',
    database_queries: 'database_query_log',
  },
}));

const runtimeOverviewPayload = computed(() => ({
  runtime_overview: {
    selected_session_id: selectedSession.value?.id || '',
    selected_agent_run_id: selectedAgentRun.value?.id || agentRunId.value || '',
    selected_workflow_execution_id: trace.value?.run_id || traceRunId.value || '',
    selected_record_id: auditQueryId.value || '',
    selected_record_source: auditQuerySource.value || '',
    session_count: sessions.value.length,
    session_event_count: selectedEvents.value.length,
    workflow_run_count: sessionWorkflowExecutionIds.value.length,
    agent_runtime_event_count: agentRuntimeEventCount.value,
    trace_capability_count: traceCapabilityCount.value,
  },
  record_sources: {
    session: 'cool-agent-go/session',
    workflow: 'workflow_execution / workflow_node_execution',
    tool: 'tool_execution',
    database: 'database_query_log',
    telemetry: 'OpenTelemetry trace/span metadata',
  },
  selected_session: selectedSession.value
    ? {
        session_id: selectedSession.value.id,
        app_name: selectedSession.value.app_name || 'mindcore',
        user_id: selectedSession.value.user_id || '',
        agent_run_ids: sessionAgentRunIds.value,
        workflow_execution_ids: sessionWorkflowExecutionIds.value,
        trace_ids: sessionTraceIds.value,
      }
    : null,
  selected_trace: trace.value
    ? {
        run_id: trace.value.run_id,
        workflow_id: trace.value.workflow_id,
        status: statusLabel(trace.value.status),
        duration_ms: trace.value.duration_ms || 0,
      }
    : null,
  selected_agent_run: selectedAgentRun.value,
  record_lookup: auditLookupPayload.value.record_lookup,
}));

function formatDate(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date
    .toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    })
    .replace(/\//g, '-');
}

function formatDuration(value?: string | number) {
  const ms = Number(value || 0);
  if (ms <= 0) return '-';
  if (ms < 1000) return `${ms}ms`;
  return `${(ms / 1000).toFixed(1)}s`;
}

function prettyJson(raw?: string) {
  if (!raw) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

async function copyText(value: unknown, label: string) {
  const text = typeof value === 'string' ? value : JSON.stringify(value, null, 2);
  if (!text || text === '-') {
    toast.warning(`${label} 为空`);
    return;
  }
  await navigator.clipboard.writeText(text);
  toast.success(`已复制${label}`);
}

function parseJson(raw?: string): any {
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

function firstText(value: any): string {
  if (value == null) return '';
  if (typeof value === 'string') return value;
  if (Array.isArray(value)) {
    return value.map(firstText).filter(Boolean).join('\n');
  }
  if (typeof value !== 'object') return String(value);

  const direct = value.text || value.content || value.answer || value.output || value.message;
  if (direct) return firstText(direct);

  if (value.choices?.length)
    return firstText(value.choices[0]?.message || value.choices[0]?.delta || value.choices[0]);
  if (value.parts?.length) return firstText(value.parts);
  if (value.response) return firstText(value.response);
  return '';
}

function eventPayload(event: SessionEvent): any {
  return (
    parseJson(event.content_json) ||
    parseJson(event.raw_json) ||
    event.content_json ||
    event.raw_json
  );
}

function eventRawPayload(event: SessionEvent): any {
  return parseJson(event.raw_json) || null;
}

function eventRuntimeMeta(event: SessionEvent): Record<string, any> | null {
  const raw = eventRawPayload(event);
  const extensions = raw?.extensions || raw?.Extensions || raw?.metadata || raw?.Metadata;
  const direct =
    extensions?.['mindcore.runtime'] || extensions?.mindcore_runtime || raw?.['mindcore.runtime'];
  if (direct && typeof direct === 'object') return direct as Record<string, any>;
  if (typeof direct === 'string') {
    const parsed = parseJson(direct);
    if (parsed && typeof parsed === 'object') return parsed;
  }
  const fallback = parseJson(findValueDeep(raw, 'mindcore.runtime'));
  if (fallback && typeof fallback === 'object') return fallback;
  return null;
}

function eventSummary(event: SessionEvent): string {
  const payload = eventPayload(event);
  const text = firstText(payload).trim();
  if (text) return text;
  if (typeof payload === 'string') return payload;
  return '';
}

function findValueDeep(value: any, key: string): string {
  if (!value || typeof value !== 'object') return '';
  if (typeof value[key] === 'string' || typeof value[key] === 'number') return String(value[key]);
  if (Array.isArray(value)) {
    for (const item of value) {
      const found = findValueDeep(item, key);
      if (found) return found;
    }
    return '';
  }
  for (const item of Object.values(value)) {
    const found = findValueDeep(item, key);
    if (found) return found;
  }
  return '';
}

function findAnyValueDeep(value: any, keys: string[]): string {
  for (const key of keys) {
    const found = findValueDeep(value, key);
    if (found) return found;
  }
  return '';
}

function eventErrorText(event: SessionEvent): string {
  const keys = ['error_message', 'errorMessage', 'fail_reason', 'failReason', 'error'];
  const runtime = eventRuntimeMeta(event);
  const runtimeError = findAnyValueDeep(runtime, keys);
  if (runtimeError) return runtimeError.trim();

  const rawError = findAnyValueDeep(eventRawPayload(event), keys);
  if (rawError) return rawError.trim();

  const payloadError = findAnyValueDeep(eventPayload(event), keys);
  return payloadError.trim();
}

function eventRunId(event: SessionEvent): string {
  const runtime = eventRuntimeMeta(event);
  return (
    String(runtime?.agent_run_id || runtime?.agentRunId || '') ||
    findValueDeep(eventRawPayload(event), 'agent_run_id') ||
    findValueDeep(eventPayload(event), 'agent_run_id')
  );
}

function eventWorkflowExecutionId(event: SessionEvent): string {
  const runtime = eventRuntimeMeta(event);
  const explicitId =
    String(runtime?.workflow_execution_id || runtime?.workflowExecutionId || '') ||
    findValueDeep(eventRawPayload(event), 'workflow_execution_id') ||
    findValueDeep(eventPayload(event), 'workflow_execution_id');
  if (explicitId) return explicitId;
  if (runtime?.runtime !== 'workflow') return '';
  return String(runtime?.run_id || runtime?.runId || '');
}

function collectRunIds(events: SessionEvent[] = []): string[] {
  const ids = new Set<string>();
  for (const event of events) {
    const runId = eventRunId(event);
    if (runId) ids.add(runId);
  }
  return Array.from(ids);
}

function collectWorkflowExecutionIds(events: SessionEvent[] = []): string[] {
  const ids = new Set<string>();
  for (const event of events) {
    const workflowExecutionId = eventWorkflowExecutionId(event);
    if (workflowExecutionId) ids.add(workflowExecutionId);
  }
  return Array.from(ids);
}

function collectTraceIds(events: SessionEvent[] = []): string[] {
  const ids = new Set<string>();
  for (const event of events) {
    const traceId = eventTraceId(event);
    if (traceId) ids.add(traceId);
  }
  return Array.from(ids);
}

function eventTraceId(event: SessionEvent): string {
  const runtime = eventRuntimeMeta(event);
  return (
    String(
      runtime?.trace_id || runtime?.traceId || runtime?.root_trace_id || runtime?.rootTraceId || ''
    ) ||
    findValueDeep(eventRawPayload(event), 'trace_id') ||
    findValueDeep(eventPayload(event), 'trace_id')
  );
}

function statusLabel(status?: number) {
  if (status === 1) return '运行中';
  if (status === 2) return '成功';
  if (status === 3) return '失败';
  if (status === 4) return '已取消';
  return status == null ? '-' : String(status);
}

function statusClass(status?: number) {
  if (status === 1) return 'border-blue-200 bg-blue-50 text-blue-700';
  if (status === 2) return 'border-emerald-200 bg-emerald-50 text-emerald-700';
  if (status === 3) return 'border-red-200 bg-red-50 text-red-700';
  return 'border-[var(--hairline)] bg-surface-hover text-muted-foreground';
}

function nodeStatusLabel(status?: number) {
  if (status === 1) return '等待';
  if (status === 2) return '运行中';
  if (status === 3) return '成功';
  if (status === 4) return '失败';
  return status == null ? '-' : String(status);
}

function nodeStatusClass(status?: number) {
  if (status === 1) return 'border-[var(--hairline)] bg-surface-hover text-muted-foreground';
  if (status === 2) return 'border-blue-200 bg-blue-50 text-blue-700';
  if (status === 3) return 'border-emerald-200 bg-emerald-50 text-emerald-700';
  if (status === 4) return 'border-red-200 bg-red-50 text-red-700';
  return 'border-[var(--hairline)] bg-surface-hover text-muted-foreground';
}

function resourceStatusLabel(status?: number) {
  if (status === 1) return '成功';
  if (status === 2) return '失败';
  return status == null ? '-' : String(status);
}

function resourceStatusClass(status?: number) {
  if (status === 1) return 'border-emerald-200 bg-emerald-50 text-emerald-700';
  if (status === 2) return 'border-red-200 bg-red-50 text-red-700';
  return 'border-[var(--hairline)] bg-surface-hover text-muted-foreground';
}

function shortId(value?: string | number) {
  const text = String(value || '');
  if (!text) return '-';
  return text.length > 18 ? `${text.slice(0, 8)}...${text.slice(-6)}` : text;
}

function nodeDisplayName(node: NodeExecutionResult) {
  return node.node_name || node.node_id || '未命名节点';
}

function toolDisplayName(tool: ToolExecutionResult) {
  if (isKnowledgeTool(tool)) return `知识库 #${knowledgeToolId(tool) || '-'}`;
  return tool.tool_name || tool.tool_id || '未命名工具';
}

function isKnowledgeTool(tool: ToolExecutionResult) {
  return String(tool.tool_name || '').startsWith('knowledge_retrieval_');
}

function knowledgeToolId(tool: ToolExecutionResult) {
  return String(tool.tool_name || '').replace(/^knowledge_retrieval_/, '');
}

function toolTraceKind(tool: ToolExecutionResult) {
  if (tool.plugin_id) return `插件 ${shortId(tool.plugin_id)}`;
  return '运行工具';
}

function databaseDisplayName(db: DatabaseQueryResult) {
  if (db.operation && db.table_id) return `${db.operation} · ${shortId(db.table_id)}`;
  return db.operation || db.table_id || db.source_id || '数据库访问';
}

function eventAuthorMeta(author?: string, errorText?: string) {
  if (errorText) return { label: '运行失败', icon: AlertTriangle, class: 'bg-red-50 text-red-700' };
  if (author === 'user')
    return { label: '用户输入', icon: MessageSquare, class: 'bg-surface-hover text-foreground' };
  if (author === 'assistant')
    return { label: 'Agent 输出', icon: Bot, class: 'bg-emerald-50 text-emerald-700' };
  return { label: author || '事件', icon: Activity, class: 'bg-blue-50 text-blue-700' };
}

function sessionEventCount(item: Session) {
  if (selectedSession.value?.id === item.id) return selectedEvents.value.length;
  return item.event_count || 0;
}

function tracePayload(item: NodeExecutionResult | ToolExecutionResult | DatabaseQueryResult) {
  if ('output_json' in item && item.output_json) return item.output_json;
  if ('response_json' in item && item.response_json) return item.response_json;
  if ('error_info' in item && item.error_info) return item.error_info;
  if ('error_message' in item && item.error_message) return item.error_message;
  if ('input_json' in item && item.input_json) return item.input_json;
  if ('request_json' in item && item.request_json) return item.request_json;
  return '';
}

function traceInputPayload() {
  return trace.value?.input_json || '';
}

function traceOutputPayload() {
  return trace.value?.output_json || trace.value?.fail_reason || '';
}

function runtimeNavigationQuery(ids: {
  sessionId?: string | number;
  agentRunId?: string | number;
  workflowExecutionId?: string | number;
}) {
  return buildRuntimeNavigationQuery(runtimeQuery.value, ids) as RuntimeQuery;
}

async function loadAgentRuns() {
  agentRunsLoading.value = true;
  try {
    const res = await ListAgentRuns({ page: 1, page_size: 50 });
    agentRuns.value = res.items || [];
  } catch (e: any) {
    toast.error(e?.message || '加载 Agent 运行记录失败');
  } finally {
    agentRunsLoading.value = false;
  }
}

async function refreshRuntimeIndex() {
  await Promise.all([loadAgentRuns(), loadSessions()]);
}

function runtimeKindLabel(kind?: string) {
  if (kind === 'autonomous_agent') return '自主 Agent';
  if (kind === 'multi_agent') return 'Multi-Agent';
  if (kind === 'workflow') return '入口 Workflow';
  return kind || 'Agent';
}

async function loadSessions() {
  sessionsLoading.value = true;
  try {
    const res = await ListSessions({ page: 1, page_size: 50, only_meta: true });
    sessions.value = res.items || [];
  } catch (e: any) {
    toast.error(e?.message || '加载运行 Session 失败');
  } finally {
    sessionsLoading.value = false;
  }
}

async function deleteSession(sessionId: string) {
  if (!sessionId) return;
  const ok = await confirm.show({
    title: '删除运行 Session',
    content: `确定删除会话「${sessionId}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
    confirmVariant: 'destructive',
  });
  if (!ok) return;
  try {
    await DeleteSession(sessionId);
    sessions.value = sessions.value.filter((item) => item.id !== sessionId);
    if (selectedSession.value?.id === sessionId) {
      selectedSession.value = null;
      syncQuery(
        runtimeNavigationQuery({
          agentRunId: selectedAgentRun.value?.id,
          workflowExecutionId: traceRunId.value,
        })
      );
    }
    toast.success('运行 Session 已删除');
  } catch (e: any) {
    toast.error(e?.message || '删除运行 Session 失败');
  }
}

async function selectSession(sessionId: string, selectLatestRun = true) {
  if (!sessionId) return;
  sessionLoading.value = true;
  try {
    const res = await GetSession({ session_id: sessionId, event_limit: 100 });
    selectedSession.value = res;
    const sessionSummary = sessions.value.find((item) => item.id === sessionId);
    if (sessionSummary) {
      sessionSummary.event_count = res.events?.length || res.event_count || 0;
      sessionSummary.updated_at = res.updated_at || sessionSummary.updated_at;
    }
    syncQuery(
      runtimeNavigationQuery({
        sessionId,
        agentRunId: selectedAgentRun.value?.id,
        workflowExecutionId: traceRunId.value,
      })
    );
    if (selectLatestRun) {
      const discoveredAgentRunIds = collectRunIds(res.events || []);
      if (discoveredAgentRunIds.length > 0) {
        const currentRunBelongsToSession =
          agentRunId.value && discoveredAgentRunIds.includes(agentRunId.value);
        await selectAgentRun(
          currentRunBelongsToSession
            ? agentRunId.value
            : discoveredAgentRunIds[discoveredAgentRunIds.length - 1],
          false
        );
      } else {
        const workflowExecutionIds = collectWorkflowExecutionIds(res.events || []);
        if (workflowExecutionIds.length > 0) {
          await loadTraceById(workflowExecutionIds[workflowExecutionIds.length - 1]);
        } else {
          clearWorkflowTrace();
        }
      }
    }
  } catch (e: any) {
    toast.error(e?.message || '加载运行 Session 详情失败');
  } finally {
    sessionLoading.value = false;
  }
}

function clearWorkflowTrace() {
  traceRunId.value = '';
  trace.value = null;
  syncQuery(
    runtimeNavigationQuery({
      sessionId: selectedSession.value?.id,
      agentRunId: selectedAgentRun.value?.id,
    })
  );
}

async function selectAgentRun(id: string | number, loadSession = true) {
  const normalizedId = String(id || '');
  if (!normalizedId) return;
  agentRunLoading.value = true;
  try {
    const run = await GetAgentRun(normalizedId);
    selectedAgentRun.value = run;
    agentRunId.value = String(run.id);
    sidebarMode.value = 'runs';
    agentRuns.value = agentRuns.value.map((item) =>
      String(item.id) === String(run.id) ? run : item
    );
    if (loadSession && run.session_id && selectedSession.value?.id !== run.session_id) {
      await selectSession(run.session_id, false);
    }
    const workflowExecutionId = String(run.workflow_execution_id || '');
    syncQuery(
      runtimeNavigationQuery({
        sessionId: run.session_id || selectedSession.value?.id,
        agentRunId: run.id,
        workflowExecutionId,
      })
    );
    if (workflowExecutionId) await loadTraceById(workflowExecutionId);
    else clearWorkflowTrace();
  } catch (e: any) {
    toast.error(e?.message || '加载 Agent 运行详情失败');
  } finally {
    agentRunLoading.value = false;
  }
}

async function loadTraceById(runId: string) {
  traceRunId.value = runId;
  await loadTrace();
}

async function loadTrace() {
  const runId = traceRunId.value.trim();
  if (!runId) return;
  traceLoading.value = true;
  try {
    trace.value = await GetRunTrace(runId);
    syncQuery(
      runtimeNavigationQuery({
        sessionId: selectedSession.value?.id,
        agentRunId: selectedAgentRun.value?.id,
        workflowExecutionId: runId,
      })
    );
  } catch (e: any) {
    toast.error(e?.message || '加载工作流执行详情失败');
  } finally {
    traceLoading.value = false;
  }
}

onMounted(async () => {
  await Promise.all([loadSessions(), loadAgentRuns()]);
  const sessionId = String(runtimeQuery.value.session_id || '');
  if (agentRunId.value) {
    await selectAgentRun(agentRunId.value);
  } else if (sessionId) {
    await selectSession(sessionId);
  } else if (traceRunId.value) {
    await loadTrace();
  }
});
</script>

<template>
  <div
    :class="[
      'flex h-full min-h-0 overflow-hidden bg-surface',
      !embedded && 'rounded-2xl shadow-[var(--card-shadow)]',
    ]"
  >
    <aside
      v-if="!embedded"
      class="flex w-[340px] shrink-0 flex-col border-r border-[var(--hairline)] bg-surface"
    >
      <div class="shrink-0 border-b border-[var(--hairline)] px-5 py-4">
        <div class="flex items-start justify-between gap-3">
          <div class="flex min-w-0 items-center gap-2.5">
            <Button
              variant="ghost"
              size="icon-sm"
              class="size-8 shrink-0 rounded-xl text-muted-foreground hover:bg-surface-hover hover:text-foreground"
              aria-label="返回"
              title="返回"
              @click="router.back()"
            >
              <ArrowLeft class="size-4" />
            </Button>
            <div class="min-w-0">
              <p class="text-[11px] font-medium text-eyebrow">运行中心</p>
              <h1 class="mt-0.5 text-lg font-semibold tracking-normal text-foreground">运行详情</h1>
            </div>
          </div>
          <Button
            variant="outline"
            size="icon"
            class="size-8 shrink-0 rounded-xl border-border/50 bg-surface"
            title="刷新运行索引"
            @click="refreshRuntimeIndex"
          >
            <RefreshCw />
          </Button>
        </div>
      </div>

      <Tabs v-model="sidebarMode" class="flex min-h-0 flex-1 flex-col gap-3">
        <div class="border-b border-[var(--hairline)] px-5">
          <TabsList class="-mb-px h-10 w-full justify-start gap-6 rounded-none bg-transparent p-0">
            <TabsTrigger
              value="runs"
              class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
            >
              运行记录
            </TabsTrigger>
            <TabsTrigger
              value="sessions"
              class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
            >
              Sessions
            </TabsTrigger>
          </TabsList>
        </div>

        <TabsContent value="runs" class="mt-0 min-h-0 flex-1 overflow-y-auto">
          <div v-if="agentRunsLoading" class="flex h-40 items-center justify-center">
            <Spinner class="size-6" />
          </div>
          <EmptyState
            v-else-if="agentRuns.length === 0"
            :icon="Bot"
            message="暂无 Agent 运行记录"
          />
          <div
            v-for="run in agentRuns"
            v-else
            :key="String(run.id)"
            class="flex w-full cursor-pointer flex-col gap-3 border-b border-[var(--hairline)] px-5 py-4 text-left transition hover:bg-surface-hover/70"
            :class="String(selectedAgentRun?.id || '') === String(run.id) ? 'bg-pill-active' : ''"
            role="button"
            tabindex="0"
            @click="selectAgentRun(run.id)"
            @keydown.enter="selectAgentRun(run.id)"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <div class="flex min-w-0 items-center gap-2">
                  <span
                    class="flex size-8 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon"
                  >
                    <Bot class="size-4" />
                  </span>
                  <div class="min-w-0">
                    <p
                      class="truncate font-mono text-xs font-semibold text-foreground"
                      :title="String(run.id)"
                    >
                      {{ run.id }}
                    </p>
                    <p class="mt-0.5 truncate text-xs text-muted-foreground">
                      Agent {{ run.agent_id }} · {{ runtimeKindLabel(run.runtime_kind) }}
                    </p>
                  </div>
                </div>
              </div>
              <Badge :variant="run.status === 3 ? 'destructive' : 'secondary'">
                {{ statusLabel(run.status) }}
              </Badge>
            </div>
            <div class="flex items-center justify-between text-xs text-muted-foreground">
              <span class="truncate" :title="run.session_id">{{
                run.session_id || '无 Session'
              }}</span>
              <span>{{ formatDate(run.updated_at || run.created_at) }}</span>
            </div>
          </div>
        </TabsContent>

        <TabsContent value="sessions" class="mt-0 min-h-0 flex-1 overflow-y-auto">
          <div v-if="sessionsLoading" class="flex h-40 items-center justify-center">
            <Spinner class="size-6" />
          </div>
          <EmptyState
            v-else-if="sessions.length === 0"
            :icon="History"
            message="暂无运行 Session"
          />
          <div
            v-for="item in sessions"
            v-else
            :key="item.id"
            class="group flex w-full cursor-pointer flex-col gap-3 border-b border-[var(--hairline)] px-5 py-4 text-left transition hover:bg-surface-hover/70"
            :class="selectedSessionId === item.id ? 'bg-pill-active' : ''"
            role="button"
            tabindex="0"
            @click="selectSession(item.id)"
            @keydown.enter="selectSession(item.id)"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="flex min-w-0 items-center gap-2">
                <span
                  class="flex size-8 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon"
                >
                  <History class="size-4" />
                </span>
                <div class="min-w-0">
                  <p class="truncate text-sm font-semibold text-foreground" :title="item.id">
                    {{ item.id }}
                  </p>
                  <p class="mt-0.5 truncate text-xs text-muted-foreground">
                    {{ item.app_name || 'mindcore' }}
                  </p>
                </div>
              </div>
              <Button
                variant="ghost"
                size="icon"
                class="size-7 shrink-0 rounded-lg opacity-0 transition group-hover:opacity-100"
                title="删除 Session"
                @click.stop="deleteSession(item.id)"
              >
                <Trash2 />
              </Button>
            </div>
            <div class="flex items-center justify-between text-xs text-muted-foreground">
              <Badge variant="secondary">{{ sessionEventCount(item) }} 个事件</Badge>
              <span>{{ formatDate(item.updated_at || item.created_at) }}</span>
            </div>
          </div>
        </TabsContent>
      </Tabs>
    </aside>

    <main class="flex min-w-0 flex-1 flex-col">
      <div class="shrink-0 border-b border-[var(--hairline)] bg-surface px-6 py-4">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="min-w-0">
            <h2 class="truncate text-base font-semibold text-foreground">
              {{
                selectedAgentRun
                  ? `Agent Run ${selectedAgentRun.id}`
                  : selectedSession?.id || '选择一条 Agent 运行记录'
              }}
            </h2>
            <p
              v-if="selectedAgentRun?.session_id"
              class="mt-1 truncate text-xs text-muted-foreground"
            >
              Session {{ selectedAgentRun.session_id }}
            </p>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <Button
              variant="outline"
              class="h-9 gap-2 rounded-xl border-border/50 bg-surface"
              @click="copyText(runtimeOverviewPayload, '运行总览')"
            >
              <Copy class="size-4" />
              复制总览
            </Button>
            <template v-if="!embedded">
              <Input
                v-model="agentRunId"
                class="h-9 w-60 rounded-xl border-border/50 bg-surface"
                placeholder="输入 Agent Run ID"
                @keyup.enter="selectAgentRun(agentRunId)"
              />
              <Button
                variant="outline"
                class="h-9 gap-2 rounded-xl border-border/50 bg-surface"
                :disabled="!agentRunId.trim()"
                @click="selectAgentRun(agentRunId)"
              >
                <Search data-icon="inline-start" />
                查看运行
              </Button>
            </template>
          </div>
        </div>
        <div
          v-if="auditLookupActive"
          class="mt-3 rounded-xl border border-amber-200/80 bg-amber-50/85 px-4 py-3 dark:border-amber-900/50 dark:bg-amber-950/30"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0">
              <div class="flex min-w-0 items-center gap-2">
                <Activity class="size-4 shrink-0 text-amber-700" />
                <h3 class="truncate text-sm font-semibold text-amber-950 dark:text-amber-200">调用定位</h3>
                <Badge
                  variant="secondary"
                  class="rounded-md bg-surface/80 font-normal text-amber-800 dark:text-amber-300"
                >
                  {{ auditSourceLabel(auditQuerySource) }}
                </Badge>
              </div>
            </div>
            <Button
              variant="outline"
              size="sm"
              class="h-8 shrink-0 gap-1.5 rounded-lg border-amber-200/80 bg-surface text-xs text-amber-800 hover:bg-amber-100 dark:border-amber-900/50 dark:text-amber-300"
              @click="copyText(auditLookupPayload, '调用定位信息')"
            >
              <Copy class="size-3.5" />
              复制定位
            </Button>
          </div>
          <div class="mt-3 grid gap-2 text-xs md:grid-cols-2 xl:grid-cols-5">
            <div class="rounded-lg border border-amber-200/80 bg-surface/85 px-3 py-2 dark:border-amber-900/50">
              <div class="text-amber-700 dark:text-amber-300">调用记录 ID</div>
              <div class="mt-1 truncate font-mono text-amber-950 dark:text-amber-100" :title="auditQueryId || '-'">
                {{ auditQueryId || '-' }}
              </div>
            </div>
            <div class="rounded-lg border border-amber-200/80 bg-surface/85 px-3 py-2 dark:border-amber-900/50">
              <div class="text-amber-700 dark:text-amber-300">记录来源</div>
              <div class="mt-1 truncate font-mono text-amber-950 dark:text-amber-100" :title="auditQuerySource || '-'">
                {{ auditQuerySource || '-' }}
              </div>
            </div>
            <div class="rounded-lg border border-amber-200/80 bg-surface/85 px-3 py-2 dark:border-amber-900/50">
              <div class="text-amber-700 dark:text-amber-300">工作流结果</div>
              <div
                class="mt-1 truncate font-mono text-amber-950 dark:text-amber-100"
                :title="runResultLocation(auditQuerySource) || '-'"
              >
                {{ runResultLocation(auditQuerySource) || '-' }}
              </div>
            </div>
            <div class="rounded-lg border border-amber-200/80 bg-surface/85 px-3 py-2 dark:border-amber-900/50">
              <div class="text-amber-700 dark:text-amber-300">Agent Run ID</div>
              <div
                class="mt-1 truncate font-mono text-amber-950 dark:text-amber-100"
                :title="String(selectedAgentRun?.id || agentRunId || '-')"
              >
                {{ shortId(selectedAgentRun?.id || agentRunId) }}
              </div>
            </div>
            <div class="rounded-lg border border-amber-200/80 bg-surface/85 px-3 py-2 dark:border-amber-900/50">
              <div class="text-amber-700 dark:text-amber-300">Workflow Execution ID</div>
              <div
                class="mt-1 truncate font-mono text-amber-950 dark:text-amber-100"
                :title="trace?.run_id || traceRunId || '-'"
              >
                {{ shortId(trace?.run_id || traceRunId) }}
              </div>
            </div>
          </div>
          <div
            v-if="auditQueryContext.length"
            class="mt-3 grid gap-2 text-xs md:grid-cols-3 xl:grid-cols-6"
          >
            <div
              v-for="item in auditQueryContext"
              :key="item.key"
              class="rounded-lg border border-amber-200/80 bg-surface/85 px-3 py-2 dark:border-amber-900/50"
            >
              <div class="text-amber-700 dark:text-amber-300">{{ item.label }}</div>
              <div class="mt-1 truncate font-mono text-amber-950 dark:text-amber-100" :title="item.value">
                {{ item.value }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="grid min-h-0 flex-1 grid-cols-1 xl:grid-cols-[minmax(0,1fr)_minmax(380px,40%)]">
        <section class="min-h-0 overflow-y-auto px-6 py-5">
          <div
            v-if="sessionLoading || agentRunLoading"
            class="flex h-48 items-center justify-center"
          >
            <Spinner class="size-6" />
          </div>
          <EmptyState
            v-else-if="!selectedSession"
            :icon="History"
            message="从左侧选择一个运行 Session"
          />
          <div v-else class="space-y-5">
            <div
              v-if="selectedAgentRun"
              class="rounded-2xl border-0 bg-surface text-foreground shadow-[var(--card-shadow)]"
            >
              <div
                class="flex flex-wrap items-start justify-between gap-3 border-b border-[var(--hairline)] px-4 py-3"
              >
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <h3 class="text-sm font-semibold">Agent Run</h3>
                    <Badge variant="outline">{{
                      runtimeKindLabel(selectedAgentRun.runtime_kind)
                    }}</Badge>
                  </div>
                  <p
                    class="mt-1 truncate font-mono text-xs text-muted-foreground"
                    :title="String(selectedAgentRun.id)"
                  >
                    {{ selectedAgentRun.id }}
                  </p>
                </div>
                <Badge :variant="selectedAgentRun.status === 3 ? 'destructive' : 'secondary'">
                  {{ statusLabel(selectedAgentRun.status) }}
                </Badge>
              </div>
              <div class="grid gap-3 p-4 sm:grid-cols-2 xl:grid-cols-4">
                <div class="rounded-md border border-border bg-muted/40 px-3 py-2">
                  <p class="text-xs text-muted-foreground">Agent Run ID</p>
                  <p
                    class="mt-1 truncate font-mono text-xs font-semibold"
                    :title="String(selectedAgentRun.id)"
                  >
                    {{ selectedAgentRun.id }}
                  </p>
                </div>
                <div class="rounded-md border border-border bg-muted/40 px-3 py-2">
                  <p class="text-xs text-muted-foreground">Workflow Execution ID</p>
                  <p
                    class="mt-1 truncate font-mono text-xs font-semibold"
                    :title="String(selectedAgentRun.workflow_execution_id || '')"
                  >
                    {{ selectedAgentRun.workflow_execution_id || '不适用' }}
                  </p>
                </div>
                <div class="rounded-md border border-border bg-muted/40 px-3 py-2">
                  <p class="text-xs text-muted-foreground">Trace / Span</p>
                  <p
                    class="mt-1 truncate font-mono text-xs font-semibold"
                    :title="selectedAgentRun.trace_id || ''"
                  >
                    {{ shortId(selectedAgentRun.trace_id) }}
                  </p>
                  <p
                    class="mt-0.5 truncate font-mono text-[11px] text-muted-foreground"
                    :title="selectedAgentRun.span_id || ''"
                  >
                    {{ shortId(selectedAgentRun.span_id) }}
                  </p>
                </div>
                <div class="rounded-md border border-border bg-muted/40 px-3 py-2">
                  <p class="text-xs text-muted-foreground">耗时 / 更新时间</p>
                  <p class="mt-1 text-xs font-semibold">
                    {{ formatDuration(selectedAgentRun.duration_ms) }}
                  </p>
                  <p class="mt-0.5 text-[11px] text-muted-foreground">
                    {{ formatDate(selectedAgentRun.updated_at) }}
                  </p>
                </div>
              </div>
              <div
                v-if="selectedAgentRun.error_message"
                class="mx-4 mb-4 rounded-md border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive"
              >
                <p class="font-medium">{{ selectedAgentRun.error_code || '运行失败' }}</p>
                <p class="mt-1 whitespace-pre-wrap">{{ selectedAgentRun.error_message }}</p>
              </div>
              <div class="grid gap-3 border-t border-border p-4 lg:grid-cols-2">
                <details class="rounded-md border border-border bg-background">
                  <summary class="cursor-pointer px-3 py-2 text-xs font-medium">运行输入</summary>
                  <pre
                    class="max-h-56 overflow-auto border-t border-border p-3 text-xs leading-5"
                    >{{ prettyJson(selectedAgentRun.input_json) }}</pre
                  >
                </details>
                <details class="rounded-md border border-border bg-background">
                  <summary class="cursor-pointer px-3 py-2 text-xs font-medium">运行输出</summary>
                  <pre
                    class="max-h-56 overflow-auto border-t border-border p-3 text-xs leading-5"
                    >{{
                      prettyJson(selectedAgentRun.output_json || selectedAgentRun.token_usage_json)
                    }}</pre
                  >
                </details>
              </div>
              <div class="border-t border-border p-4">
                <div class="mb-3 flex items-center justify-between gap-3">
                  <div>
                    <h4 class="text-xs font-semibold">调用与产物</h4>
                    <p class="mt-1 text-xs text-muted-foreground">
                      本次 Agent Run 直接关联的运行结果
                    </p>
                  </div>
                  <div class="flex flex-wrap gap-1.5">
                    <Badge variant="secondary">知识 {{ agentKnowledgeResults.length }}</Badge>
                    <Badge variant="secondary">工具 {{ agentToolResults.length }}</Badge>
                    <Badge variant="secondary"
                      >数据库 {{ selectedAgentRun.database_results?.length || 0 }}</Badge
                    >
                    <Badge variant="secondary"
                      >产物 {{ selectedAgentRun.artifact_refs?.length || 0 }}</Badge
                    >
                  </div>
                </div>

                <div
                  v-if="
                    !selectedAgentRun.tool_results?.length &&
                    !selectedAgentRun.database_results?.length &&
                    !selectedAgentRun.artifact_refs?.length
                  "
                  class="rounded-md border border-dashed border-border px-4 py-5 text-center text-xs text-muted-foreground"
                >
                  本次运行没有工具、数据库调用或产物。
                </div>

                <div v-else class="grid gap-3 lg:grid-cols-2">
                  <details
                    v-for="tool in selectedAgentRun.tool_results || []"
                    :key="`agent-tool-${tool.id}`"
                    class="rounded-md border border-border bg-background"
                  >
                    <summary
                      class="flex cursor-pointer items-center justify-between gap-3 px-3 py-2 text-xs"
                    >
                      <span class="flex min-w-0 items-center gap-2">
                        <BookOpen v-if="isKnowledgeTool(tool)" class="size-3.5 shrink-0" />
                        <Wrench v-else class="size-3.5 shrink-0" />
                        <span class="truncate font-medium">{{ toolDisplayName(tool) }}</span>
                      </span>
                      <Badge :variant="tool.status === 2 ? 'destructive' : 'secondary'">
                        {{ resourceStatusLabel(tool.status) }}
                      </Badge>
                    </summary>
                    <pre
                      class="max-h-52 overflow-auto border-t border-border p-3 text-xs leading-5"
                      >{{ prettyJson(tracePayload(tool)) }}</pre
                    >
                  </details>

                  <details
                    v-for="item in selectedAgentRun.database_results || []"
                    :key="`agent-database-${item.id}`"
                    class="rounded-md border border-border bg-background"
                  >
                    <summary
                      class="flex cursor-pointer items-center justify-between gap-3 px-3 py-2 text-xs"
                    >
                      <span class="flex min-w-0 items-center gap-2">
                        <Database class="size-3.5 shrink-0" />
                        <span class="truncate font-medium">{{ databaseDisplayName(item) }}</span>
                      </span>
                      <Badge :variant="item.status === 2 ? 'destructive' : 'secondary'">
                        {{ resourceStatusLabel(item.status) }}
                      </Badge>
                    </summary>
                    <pre
                      class="max-h-52 overflow-auto border-t border-border p-3 text-xs leading-5"
                      >{{ prettyJson(tracePayload(item)) }}</pre
                    >
                  </details>

                  <div
                    v-for="artifact in selectedAgentRun.artifact_refs || []"
                    :key="`${artifact.tool_call_id}-${artifact.ref}`"
                    class="flex min-w-0 items-center gap-3 rounded-md border border-border bg-background px-3 py-2"
                  >
                    <FileOutput class="size-4 shrink-0 text-muted-foreground" />
                    <div class="min-w-0 flex-1">
                      <p class="truncate text-xs font-medium" :title="artifact.name">
                        {{ artifact.name || '运行产物' }}
                      </p>
                      <p
                        class="mt-0.5 truncate font-mono text-[11px] text-muted-foreground"
                        :title="artifact.ref"
                      >
                        {{ artifact.ref }}
                      </p>
                    </div>
                    <Badge v-if="artifact.version" variant="outline">v{{ artifact.version }}</Badge>
                  </div>
                </div>
              </div>
            </div>

            <div class="rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
              <div
                class="flex flex-wrap items-start justify-between gap-3 border-b border-[var(--hairline)] px-4 py-3"
              >
                <div>
                  <h3 class="text-sm font-semibold text-foreground">运行链路</h3>
                </div>
              </div>
              <div class="grid gap-3 p-4 md:grid-cols-4">
                <div class="rounded-xl border border-[var(--hairline)] bg-canvas/55 px-3 py-3">
                  <div class="flex items-center gap-2 text-xs text-muted-foreground">
                    <MessageSquare class="size-3.5" />
                    Session 事件
                  </div>
                  <p class="mt-2 text-xl font-semibold text-foreground">
                    {{ selectedEvents.length }}
                  </p>
                </div>
                <div class="rounded-xl border border-[var(--hairline)] bg-canvas/55 px-3 py-3">
                  <div class="flex items-center gap-2 text-xs text-muted-foreground">
                    <GitBranch class="size-3.5" />
                    工作流运行
                  </div>
                  <p class="mt-2 text-xl font-semibold text-foreground">
                    {{ sessionWorkflowExecutionIds.length }}
                  </p>
                </div>
                <div class="rounded-xl border border-[var(--hairline)] bg-canvas/55 px-3 py-3">
                  <div class="flex items-center gap-2 text-xs text-muted-foreground">
                    <Bot class="size-3.5" />
                    运行事件
                  </div>
                  <p
                    class="mt-2 truncate text-sm font-semibold text-foreground"
                    :title="sessionTraceIds.join('\n')"
                  >
                    {{ agentRuntimeEventCount ? `${agentRuntimeEventCount} 条` : '-' }}
                  </p>
                </div>
                <div class="rounded-xl border border-[var(--hairline)] bg-canvas/55 px-3 py-3">
                  <div class="flex items-center gap-2 text-xs text-muted-foreground">
                    <Activity class="size-3.5" />
                    当前工作流
                  </div>
                  <p
                    class="mt-2 truncate text-sm font-semibold text-foreground"
                    :title="trace?.run_id || traceRunId || ''"
                  >
                    {{ shortId(trace?.run_id || traceRunId) }}
                  </p>
                </div>
              </div>
              <div
                v-if="sessionAgentRunIds.length || sessionWorkflowExecutionIds.length"
                class="flex flex-wrap gap-2 border-t border-[var(--hairline)] px-4 py-3"
              >
                <Button
                  v-for="runId in sessionAgentRunIds"
                  :key="`agent-${runId}`"
                  variant="outline"
                  size="sm"
                  class="h-7 gap-1.5 rounded-lg"
                  @click="selectAgentRun(runId, false)"
                >
                  <Bot class="size-3.5" />
                  Agent Run {{ shortId(runId) }}
                </Button>
                <Button
                  v-for="workflowExecutionId in sessionWorkflowExecutionIds"
                  :key="`workflow-${workflowExecutionId}`"
                  variant="outline"
                  size="sm"
                  class="h-7 gap-1.5 rounded-lg"
                  @click="loadTraceById(workflowExecutionId)"
                >
                  <GitBranch class="size-3.5" />
                  Workflow {{ shortId(workflowExecutionId) }}
                </Button>
              </div>
            </div>

            <div class="grid gap-3 md:grid-cols-3">
              <div class="rounded-2xl border-0 bg-surface px-4 py-3 shadow-[var(--card-shadow)]">
                <p class="text-xs text-muted-foreground">运行命名空间</p>
                <p class="mt-1 truncate text-sm font-semibold text-foreground">
                  {{ selectedSession.app_name || '-' }}
                </p>
              </div>
              <div class="rounded-2xl border-0 bg-surface px-4 py-3 shadow-[var(--card-shadow)]">
                <p class="text-xs text-muted-foreground">运行主体</p>
                <p class="mt-1 truncate text-sm font-semibold text-foreground">
                  {{ selectedSession.user_id || '-' }}
                </p>
              </div>
              <div class="rounded-2xl border-0 bg-surface px-4 py-3 shadow-[var(--card-shadow)]">
                <p class="text-xs text-muted-foreground">更新时间</p>
                <p class="mt-1 truncate text-sm font-semibold text-foreground">
                  {{ formatDate(selectedSession.updated_at) }}
                </p>
              </div>
            </div>

            <details open class="overflow-hidden rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
              <summary
                class="flex cursor-pointer items-center justify-between gap-3 px-4 py-3 text-sm font-semibold text-foreground hover:bg-surface-hover/60"
              >
                <span>Session 上下文</span>
                <span class="flex items-center gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    class="h-7 gap-1 rounded-lg px-2 text-[11px] font-normal text-muted-foreground hover:text-foreground"
                    @click.prevent="copyText(sessionContextPayload, 'Session 上下文')"
                  >
                    <Copy class="size-3" />
                    复制
                  </Button>
                </span>
              </summary>
              <pre
                class="max-h-72 overflow-auto border-t border-[var(--hairline)] bg-canvas/60 p-4 text-xs leading-5 text-foreground"
                >{{ JSON.stringify(sessionContextPayload, null, 2) }}</pre
              >
            </details>

            <details
              v-if="agentTraceEvents.length > 0"
              open
              class="overflow-hidden rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]"
            >
              <summary
                class="flex cursor-pointer items-center justify-between gap-3 px-4 py-3 text-sm font-semibold text-foreground hover:bg-surface-hover/60"
              >
                <span>Agent 链路追踪</span>
                <span class="flex items-center gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    class="h-7 gap-1 rounded-lg px-2 text-[11px] font-normal text-muted-foreground hover:text-foreground"
                    @click.prevent="copyText(agentTracePayload, 'Agent 链路追踪')"
                  >
                    <Copy class="size-3" />
                    复制
                  </Button>
                </span>
              </summary>
              <div class="grid gap-3 border-t border-[var(--hairline)] p-4">
                <div class="flex flex-wrap gap-2">
                  <Badge
                    v-for="traceId in sessionTraceIds"
                    :key="traceId"
                    variant="secondary"
                    class="max-w-full truncate rounded-md bg-surface-hover font-normal text-foreground"
                    :title="traceId"
                  >
                    Trace {{ shortId(traceId) }}
                  </Badge>
                </div>
                <pre
                  class="max-h-72 overflow-auto rounded-xl border border-[var(--hairline)] bg-canvas/60 p-4 text-xs leading-5 text-foreground"
                  >{{ JSON.stringify(agentTracePayload, null, 2) }}</pre
                >
              </div>
            </details>

            <div
              v-if="selectedSession.state_json && selectedSession.state_json !== '{}'"
              class="rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]"
            >
              <div class="flex items-center gap-2 border-b border-[var(--hairline)] px-4 py-3">
                <Braces class="size-4 text-muted-foreground" />
                <h3 class="text-sm font-semibold text-foreground">Session 状态快照</h3>
              </div>
              <pre class="max-h-44 overflow-auto p-4 text-xs leading-5 text-muted-foreground">{{
                prettyJson(selectedSession.state_json)
              }}</pre>
            </div>

            <div class="rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
              <div class="border-b border-[var(--hairline)] px-4 py-3">
                <h3 class="text-sm font-semibold text-foreground">Session 事件流</h3>
              </div>

              <div v-if="selectedEvents.length === 0" class="py-10">
                <EmptyState :icon="MessageSquare" message="该 Session 暂无事件" />
              </div>
              <div v-else class="divide-y divide-[var(--hairline)]">
                <article
                  v-for="item in selectedEventViews"
                  :key="item.event.id"
                  class="px-4 py-4"
                  :class="item.errorText ? 'bg-destructive/5' : ''"
                >
                  <div class="mb-3 flex items-start justify-between gap-3">
                    <div class="flex min-w-0 items-center gap-2">
                      <span
                        class="flex size-7 shrink-0 items-center justify-center rounded-md"
                        :class="item.authorMeta.class"
                      >
                        <component :is="item.authorMeta.icon" class="size-3.5" />
                      </span>
                      <div class="min-w-0">
                        <p class="text-sm font-semibold text-foreground">
                          {{ item.authorMeta.label }}
                        </p>
                        <p class="truncate text-xs text-muted-foreground">
                          {{ item.event.invocation_id || item.event.id }}
                        </p>
                      </div>
                    </div>
                    <div class="flex shrink-0 items-center gap-2">
                      <Badge
                        v-if="item.errorText"
                        variant="secondary"
                        class="rounded-md bg-destructive/10 font-normal text-destructive"
                      >
                        失败
                      </Badge>
                      <span class="text-xs text-muted-foreground">{{
                        formatDate(item.event.created_at)
                      }}</span>
                    </div>
                  </div>

                  <p
                    class="whitespace-pre-wrap rounded-xl border px-3 py-2 text-sm leading-6"
                    :class="
                      item.errorText
                        ? 'border-destructive/20 bg-destructive/5 text-destructive'
                        : 'border-[var(--hairline)] bg-canvas/55 text-foreground'
                    "
                  >
                    {{ item.summary || item.errorText || '无文本内容' }}
                  </p>

                  <div
                    v-if="item.errorText"
                    class="mt-3 rounded-xl border border-destructive/20 bg-destructive/5 px-3 py-2 text-xs leading-5 text-destructive"
                  >
                    <div class="mb-1 flex items-center gap-1.5 font-medium">
                      <AlertTriangle class="size-3.5" />
                      <span>运行错误</span>
                    </div>
                    <p class="whitespace-pre-wrap">{{ item.errorText }}</p>
                  </div>

                  <div
                    v-if="item.runId || item.workflowExecutionId || item.traceId"
                    class="mt-3 flex flex-wrap items-center gap-2 text-xs"
                  >
                    <Button
                      v-if="item.runId"
                      variant="outline"
                      size="sm"
                      class="h-7 gap-1.5 rounded-lg"
                      @click="selectAgentRun(item.runId, false)"
                    >
                      <Bot class="size-3.5" />
                      Agent Run {{ shortId(item.runId) }}
                    </Button>
                    <Button
                      v-if="item.workflowExecutionId"
                      variant="outline"
                      size="sm"
                      class="h-7 gap-1.5 rounded-lg"
                      @click="loadTraceById(item.workflowExecutionId)"
                    >
                      <GitBranch class="size-3.5" />
                      Workflow {{ shortId(item.workflowExecutionId) }}
                    </Button>
                    <Badge
                      v-if="item.traceId"
                      variant="secondary"
                      class="max-w-full truncate rounded-md bg-surface-hover font-normal text-foreground"
                      :title="item.traceId"
                    >
                      Trace {{ shortId(item.traceId) }}
                    </Badge>
                  </div>

                  <div
                    v-if="item.runtimeMeta"
                    class="mt-3 rounded-xl border border-[var(--hairline)] bg-canvas/40 px-3 py-2"
                  >
                    <div class="mb-2 flex items-center justify-between gap-3">
                      <span class="text-xs font-medium text-muted-foreground">运行扩展</span>
                      <span
                        class="rounded-md bg-surface-hover px-2 py-0.5 font-mono text-[11px] text-muted-foreground"
                        >mindcore.runtime</span
                      >
                    </div>
                    <pre
                      class="max-h-44 overflow-auto rounded-lg border border-[var(--hairline)] bg-surface p-3 text-xs leading-5 text-foreground"
                      >{{ JSON.stringify(item.runtimeMeta, null, 2) }}</pre
                    >
                  </div>

                  <details class="mt-3">
                    <summary class="cursor-pointer text-xs text-muted-foreground hover:text-foreground">
                      原始事件 JSON
                    </summary>
                    <pre
                      class="mt-2 max-h-80 overflow-auto rounded-xl border border-[var(--hairline)] bg-canvas/60 p-3 text-xs leading-5 text-foreground"
                      >{{ prettyJson(item.event.content_json || item.event.raw_json) }}</pre
                    >
                  </details>
                </article>
              </div>
            </div>
          </div>
        </section>

        <section class="min-h-0 overflow-y-auto border-l border-[var(--hairline)] bg-surface px-5 py-5">
          <div class="mb-4 flex items-start justify-between gap-3">
            <div class="min-w-0">
              <h3 class="text-sm font-semibold text-foreground">工作流</h3>
            </div>
            <Badge
              v-if="trace"
              variant="secondary"
              class="max-w-44 truncate rounded-md bg-surface-hover font-normal text-foreground"
            >
              workflow {{ trace.run_id }}
            </Badge>
          </div>

          <div v-if="traceLoading" class="flex h-48 items-center justify-center">
            <Spinner class="size-6" />
          </div>
          <div v-else-if="!trace" class="space-y-3">
            <EmptyState
              :icon="GitBranch"
              message="暂无工作流执行"
            />
          </div>
          <div v-else class="space-y-4">
            <div class="rounded-2xl border border-[var(--hairline)] bg-canvas/55 p-4">
              <div class="mb-3 flex items-center justify-between gap-3">
                <div class="min-w-0">
                  <p class="truncate text-sm font-semibold text-foreground">
                    {{ trace.workflow_id || '工作流' }}
                  </p>
                  <p class="mt-0.5 truncate text-xs text-muted-foreground">{{ trace.run_id }}</p>
                </div>
                <span
                  class="rounded-md border px-2 py-1 text-xs font-medium"
                  :class="statusClass(trace.status)"
                >
                  {{ statusLabel(trace.status) }}
                </span>
              </div>
              <div class="grid grid-cols-2 gap-2">
                <div
                  v-for="item in traceStats"
                  :key="item.label"
                  class="rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2"
                >
                  <div class="flex items-center gap-2">
                    <component :is="item.icon" class="size-3.5 text-muted-foreground" />
                    <span class="text-xs text-muted-foreground">{{ item.label }}</span>
                  </div>
                  <p class="mt-1 text-sm font-semibold text-foreground">{{ item.value }}</p>
                </div>
              </div>
              <p
                v-if="trace.fail_reason"
                class="mt-3 rounded-xl border border-destructive/20 bg-destructive/5 px-3 py-2 text-xs leading-5 text-destructive"
              >
                {{ trace.fail_reason }}
              </p>
            </div>

            <div class="rounded-2xl border border-[var(--hairline)] bg-canvas/45 p-4">
              <div>
                <p class="text-sm font-semibold text-foreground">能力调用概览</p>
              </div>
              <div class="mt-3 grid grid-cols-4 gap-2">
                <div class="rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2">
                  <p class="text-xs text-muted-foreground">节点</p>
                  <p class="mt-1 text-sm font-semibold text-foreground">
                    {{ trace.node_results?.length || 0 }}
                  </p>
                </div>
                <div class="rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2">
                  <p class="text-xs text-muted-foreground">知识</p>
                  <p class="mt-1 text-sm font-semibold text-foreground">
                    {{ knowledgeTraceResults.length }}
                  </p>
                </div>
                <div class="rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2">
                  <p class="text-xs text-muted-foreground">工具</p>
                  <p class="mt-1 text-sm font-semibold text-foreground">
                    {{ runtimeToolTraceResults.length }}
                  </p>
                </div>
                <div class="rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2">
                  <p class="text-xs text-muted-foreground">数据库</p>
                  <p class="mt-1 text-sm font-semibold text-foreground">
                    {{ trace.database_results?.length || 0 }}
                  </p>
                </div>
              </div>
            </div>

            <details open class="overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface">
              <summary
                class="flex cursor-pointer items-center justify-between gap-3 px-4 py-3 text-sm font-semibold text-foreground hover:bg-surface-hover/60"
              >
                <span>执行摘要</span>
                <span class="flex items-center gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    class="h-7 gap-1 rounded-lg px-2 text-[11px] font-normal text-muted-foreground hover:text-foreground"
                    @click.prevent="copyText(workflowExecutionPayload, '执行摘要')"
                  >
                    <Copy class="size-3" />
                    复制
                  </Button>
                </span>
              </summary>
              <pre
                class="max-h-72 overflow-auto border-t border-[var(--hairline)] bg-canvas/60 p-4 text-xs leading-5 text-foreground"
                >{{ JSON.stringify(workflowExecutionPayload, null, 2) }}</pre
              >
            </details>

            <details
              v-if="traceInputPayload() || traceOutputPayload()"
              class="overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface"
            >
              <summary
                class="cursor-pointer px-4 py-3 text-sm font-semibold text-foreground hover:bg-surface-hover/60"
              >
                运行输入与输出
              </summary>
              <div class="grid gap-3 border-t border-[var(--hairline)] p-3">
                <div v-if="traceInputPayload()">
                  <p class="mb-2 text-xs font-medium text-muted-foreground">输入</p>
                  <pre
                    class="max-h-44 overflow-auto rounded-xl border border-[var(--hairline)] bg-canvas/60 p-3 text-xs leading-5 text-foreground"
                    >{{ prettyJson(traceInputPayload()) }}</pre
                  >
                </div>
                <div v-if="traceOutputPayload()">
                  <p class="mb-2 text-xs font-medium text-muted-foreground">输出</p>
                  <pre
                    class="max-h-44 overflow-auto rounded-xl border border-[var(--hairline)] bg-canvas/60 p-3 text-xs leading-5 text-foreground"
                    >{{ prettyJson(traceOutputPayload()) }}</pre
                  >
                </div>
              </div>
            </details>

            <div class="space-y-3">
              <div class="flex items-center justify-between gap-3">
                <h4 class="text-xs font-semibold text-muted-foreground">节点执行</h4>
                <Badge
                  variant="secondary"
                  class="rounded-md bg-surface-hover font-normal text-foreground"
                >
                  {{ trace.node_results?.length || 0 }}
                </Badge>
              </div>
              <div
                v-if="!trace.node_results?.length"
                class="rounded-xl border border-dashed border-[var(--hairline)] bg-canvas/50 px-4 py-6 text-center text-sm text-muted-foreground"
              >
                本次运行没有节点执行记录。
              </div>
              <article
                v-for="node in trace.node_results || []"
                :key="node.node_id"
                class="rounded-2xl border border-[var(--hairline)] bg-surface p-3"
              >
                <div class="mb-2 flex items-center justify-between gap-3">
                  <div class="min-w-0">
                    <p class="truncate text-sm font-semibold text-foreground">
                      {{ nodeDisplayName(node) }}
                    </p>
                    <p class="mt-0.5 truncate text-xs text-muted-foreground">
                      {{ node.node_type || 'node' }} · {{ shortId(node.node_id) }} ·
                      {{ formatDuration(node.duration_ms) }}
                    </p>
                  </div>
                  <span
                    class="rounded-md border px-2 py-1 text-xs font-medium"
                    :class="nodeStatusClass(node.status)"
                  >
                    {{ nodeStatusLabel(node.status) }}
                  </span>
                </div>
                <pre
                  class="max-h-48 overflow-auto rounded-xl border border-[var(--hairline)] bg-canvas/60 p-3 text-xs leading-5 text-foreground"
                  >{{ prettyJson(tracePayload(node)) }}</pre
                >
              </article>
            </div>

            <div class="space-y-3">
              <div class="flex items-center justify-between gap-3">
                <h4 class="text-xs font-semibold text-muted-foreground">知识召回</h4>
                <Badge
                  variant="secondary"
                  class="rounded-md bg-surface-hover font-normal text-foreground"
                >
                  {{ knowledgeTraceResults.length }}
                </Badge>
              </div>
              <div
                v-if="!knowledgeTraceResults.length"
                class="rounded-xl border border-dashed border-[var(--hairline)] bg-canvas/50 px-4 py-6 text-center text-sm text-muted-foreground"
              >
                本次运行没有知识召回记录。
              </div>
              <article
                v-for="tool in knowledgeTraceResults"
                :key="tool.id"
                class="rounded-2xl border border-[var(--hairline)] bg-surface p-3"
              >
                <div class="mb-2 flex items-center justify-between gap-3">
                  <div class="min-w-0">
                    <p class="truncate text-sm font-semibold text-foreground">
                      {{ toolDisplayName(tool) }}
                    </p>
                    <p class="mt-0.5 truncate text-xs text-muted-foreground">
                      知识召回 · {{ formatDuration(tool.duration_ms) }}
                    </p>
                  </div>
                  <span
                    class="rounded-md border px-2 py-1 text-xs font-medium"
                    :class="resourceStatusClass(tool.status)"
                  >
                    {{ resourceStatusLabel(tool.status) }}
                  </span>
                </div>
                <pre
                  class="max-h-48 overflow-auto rounded-xl border border-[var(--hairline)] bg-canvas/60 p-3 text-xs leading-5 text-foreground"
                  >{{ prettyJson(tracePayload(tool)) }}</pre
                >
              </article>
            </div>

            <div class="space-y-3">
              <div class="flex items-center justify-between gap-3">
                <h4 class="text-xs font-semibold text-muted-foreground">工具调用</h4>
                <Badge
                  variant="secondary"
                  class="rounded-md bg-surface-hover font-normal text-foreground"
                >
                  {{ runtimeToolTraceResults.length }}
                </Badge>
              </div>
              <div
                v-if="!runtimeToolTraceResults.length"
                class="rounded-xl border border-dashed border-[var(--hairline)] bg-canvas/50 px-4 py-6 text-center text-sm text-muted-foreground"
              >
                本次运行没有工具调用记录。
              </div>
              <article
                v-for="tool in runtimeToolTraceResults"
                :key="tool.id"
                class="rounded-2xl border border-[var(--hairline)] bg-surface p-3"
              >
                <div class="mb-2 flex items-center justify-between gap-3">
                  <div class="min-w-0">
                    <p class="truncate text-sm font-semibold text-foreground">
                      {{ toolDisplayName(tool) }}
                    </p>
                    <p class="mt-0.5 truncate text-xs text-muted-foreground">
                      {{ toolTraceKind(tool) }} · {{ formatDuration(tool.duration_ms) }}
                    </p>
                  </div>
                  <span
                    class="rounded-md border px-2 py-1 text-xs font-medium"
                    :class="resourceStatusClass(tool.status)"
                  >
                    {{ resourceStatusLabel(tool.status) }}
                  </span>
                </div>
                <pre
                  class="max-h-48 overflow-auto rounded-xl border border-[var(--hairline)] bg-canvas/60 p-3 text-xs leading-5 text-foreground"
                  >{{ prettyJson(tracePayload(tool)) }}</pre
                >
              </article>
            </div>

            <div class="space-y-3">
              <div class="flex items-center justify-between gap-3">
                <h4 class="text-xs font-semibold text-muted-foreground">数据库访问</h4>
                <Badge
                  variant="secondary"
                  class="rounded-md bg-surface-hover font-normal text-foreground"
                >
                  {{ trace.database_results?.length || 0 }}
                </Badge>
              </div>
              <div
                v-if="!trace.database_results?.length"
                class="rounded-xl border border-dashed border-[var(--hairline)] bg-canvas/50 px-4 py-6 text-center text-sm text-muted-foreground"
              >
                本次运行没有数据库访问记录。
              </div>
              <article
                v-for="db in trace.database_results"
                :key="db.id"
                class="rounded-2xl border border-[var(--hairline)] bg-surface p-3"
              >
                <div class="mb-2 flex items-center justify-between gap-3">
                  <div class="min-w-0">
                    <p class="truncate text-sm font-semibold text-foreground">
                      {{ databaseDisplayName(db) }}
                    </p>
                    <p class="mt-0.5 truncate text-xs text-muted-foreground">
                      数据源 {{ shortId(db.source_id) }} · {{ formatDuration(db.duration_ms) }}
                    </p>
                  </div>
                  <span
                    class="rounded-md border px-2 py-1 text-xs font-medium"
                    :class="resourceStatusClass(db.status)"
                  >
                    {{ resourceStatusLabel(db.status) }}
                  </span>
                </div>
                <pre
                  class="max-h-48 overflow-auto rounded-xl border border-[var(--hairline)] bg-canvas/60 p-3 text-xs leading-5 text-foreground"
                  >{{ prettyJson(tracePayload(db)) }}</pre
                >
              </article>
            </div>
          </div>
        </section>
      </div>
    </main>
  </div>
</template>
