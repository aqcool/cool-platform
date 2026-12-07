import { mindcoreAlova, getAccessToken, refreshAccessToken } from "../../shared/alova";
import type { DatabaseQueryResult, ToolExecutionResult } from "./workflow";

/** 前端编辑表单（IDE 内部使用） */
export interface AgentFormModel {
  name: string;
  description: string;
  system_prompt: string;
  model: string;
  ide_config: string;
  plugin_config: string;
  database_config: string;
  knowledge_config: AgentKnowledgeConfig;
  /** JSON array: [{ workflow_id, role: "entry" | "tool" }] */
  workflow_bindings: string;
  avatar_uri: string;
  opening_message: string;
  suggested_questions_json: string;
  status: AgentStatus;
  /** trpc-agent-go Skill binding and planner/runtime extension JSON */
  bot_ext_info?: string;
  /** proto bot_mode: single_agent / multi_agent */
  bot_mode?: string;
  multi_agent_info?: string;
}

export type AgentKnowledgeQueryMode = "vector" | "graph" | "hybrid";

export interface AgentKnowledgeBinding {
  knowledge_id: string;
  query_mode: AgentKnowledgeQueryMode;
  vector_top_k: number;
  entity_top_k: number;
  relation_top_k: number;
  chunk_top_k: number;
  score_threshold: number;
  rerank_enabled: boolean;
  rerank_model_ref: string;
  visual_verification_enabled: boolean;
  visual_verification_top_k: number;
  graph_hops: number;
  metadata_filter: Record<string, unknown>;
  max_entity_tokens: number;
  max_relation_tokens: number;
  max_chunk_tokens: number;
  max_total_tokens: number;
}

export interface AgentKnowledgeConfig {
  bindings: AgentKnowledgeBinding[];
}

/** API 返回（proto JSON snake_case） */
export interface Agent {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  prompt_info: string;
  model_info: string;
  plugin_info_list: string;
  database_list: string;
  knowledge_config?: AgentKnowledgeConfig;
  workflow_info_list: string;
  icon_uri: string;
  onboarding_info: string;
  suggest_reply_info: string;
  status: AgentStatus;
  published: boolean;
  published_at?: string;
  is_default: boolean;
  bot_ext_info?: string;
  bot_mode?: string;
  multi_agent_info?: string;
  created_at: string;
  updated_at: string;
}

export interface AgentSet {
  items: Agent[];
  total: number;
}

export type AgentStatus = number | string;

export const AGENT_RUNTIME_STATUS = {
  ACTIVE: 1,
  DISABLED: 2,
  DELETED: 3,
} as const;

export function normalizeAgentStatus(status?: AgentStatus | null) {
  if (typeof status === "string") {
    const numeric = Number(status);
    if (Number.isFinite(numeric)) return numeric;
    const normalized = status.toUpperCase();
    if (normalized.endsWith("ACTIVE") || normalized.endsWith("ENABLED"))
      return AGENT_RUNTIME_STATUS.ACTIVE;
    if (normalized.endsWith("DISABLED")) return AGENT_RUNTIME_STATUS.DISABLED;
    if (normalized.endsWith("DELETED")) return AGENT_RUNTIME_STATUS.DELETED;
    return AGENT_RUNTIME_STATUS.ACTIVE;
  }
  return Number(status ?? AGENT_RUNTIME_STATUS.ACTIVE);
}

export function isAgentRuntimeEnabled(agent?: Pick<Agent, "status"> | null) {
  return normalizeAgentStatus(agent?.status) === AGENT_RUNTIME_STATUS.ACTIVE;
}

function safeParseObject(raw?: string): Record<string, unknown> {
  if (!raw?.trim()) return {};
  try {
    const parsed = JSON.parse(raw);
    if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) {
      return parsed as Record<string, unknown>;
    }
  } catch {
    // ignore
  }
  return {};
}

function readIDEConfigFromExtInfo(raw?: string): string {
  const ext = safeParseObject(raw);
  const ide = ext.ide;
  if (ide && typeof ide === "object" && !Array.isArray(ide)) {
    return JSON.stringify(ide);
  }
  return "{}";
}

function mergeIDEConfigIntoExtInfo(raw: string | undefined, ideConfig: string | undefined): string {
  const ext = safeParseObject(raw);
  const ide = safeParseObject(ideConfig);
  if (Object.keys(ide).length > 0) {
    ext.ide = ide;
  } else {
    delete ext.ide;
  }
  return Object.keys(ext).length > 0 ? JSON.stringify(ext) : "";
}

function resolveBotModeFromForm(form: Partial<AgentFormModel>): string {
  if (form.bot_mode) return form.bot_mode;
  const parsed = safeParseObject(form.ide_config);
  return parsed.agent_mode === "multi_agent" ? "multi_agent" : "single_agent";
}

/** proto Agent → IDE 表单 */
export function mapAgentToForm(agent: Agent): AgentFormModel {
  let ideConfig = readIDEConfigFromExtInfo(agent.bot_ext_info);
  if (agent.bot_mode === "multi_agent") {
    ideConfig = JSON.stringify({ ...safeParseObject(ideConfig), agent_mode: "multi_agent" });
  }
  return {
    name: agent.name || "",
    description: agent.description || "",
    system_prompt: agent.prompt_info || "",
    model: agent.model_info || "",
    ide_config: ideConfig,
    plugin_config: agent.plugin_info_list || "[]",
    database_config: agent.database_list || "[]",
    knowledge_config: agent.knowledge_config || { bindings: [] },
    workflow_bindings: agent.workflow_info_list || "[]",
    avatar_uri: agent.icon_uri || "",
    opening_message: agent.onboarding_info || "",
    suggested_questions_json: agent.suggest_reply_info || "[]",
    status: agent.status ?? AGENT_RUNTIME_STATUS.ACTIVE,
    bot_ext_info: agent.bot_ext_info || "",
    bot_mode: agent.bot_mode || "single_agent",
    multi_agent_info: agent.multi_agent_info || "",
  };
}

/** IDE 表单 → Create/Update API body（proto 字段名） */
export function mapFormToAgentPayload(form: Partial<AgentFormModel>) {
  const payload: Record<string, unknown> = {};
  if (form.name != null) payload.name = form.name;
  if (form.description != null) payload.description = form.description;
  if (form.system_prompt != null) payload.prompt_info = form.system_prompt;
  if (form.model != null) payload.model_info = form.model;
  if (form.plugin_config != null) payload.plugin_info_list = form.plugin_config;
  if (form.database_config != null) payload.database_list = form.database_config;
  if (form.knowledge_config != null) payload.knowledge_config = form.knowledge_config;
  if (form.workflow_bindings != null) payload.workflow_info_list = form.workflow_bindings;
  if (form.avatar_uri != null) payload.icon_uri = form.avatar_uri;
  if (form.opening_message != null) payload.onboarding_info = form.opening_message;
  if (form.suggested_questions_json != null)
    payload.suggest_reply_info = form.suggested_questions_json;
  if (form.bot_ext_info != null || form.ide_config != null) {
    payload.bot_ext_info = mergeIDEConfigIntoExtInfo(form.bot_ext_info, form.ide_config);
  }
  payload.bot_mode = resolveBotModeFromForm(form);
  if (form.multi_agent_info != null) payload.multi_agent_info = form.multi_agent_info;
  return payload;
}

export function CreateAgent(params: Partial<AgentFormModel> & { name: string }) {
  return mindcoreAlova.Post<Agent>("/mindcore/v1/agent/create", mapFormToAgentPayload(params));
}

export function GetAgent(id: string | number) {
  return mindcoreAlova.Get<Agent>("/mindcore/v1/agent/detail", { params: { id } });
}

export function UpdateAgent(id: string | number, form: Partial<AgentFormModel>) {
  return mindcoreAlova.Post<Agent>("/mindcore/v1/agent/update", {
    id,
    ...mapFormToAgentPayload(form),
  });
}

export function ListAgents(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
  status?: number;
  keyword?: string;
  bot_mode?: string;
  published_only?: boolean;
  default_only?: boolean;
}) {
  return mindcoreAlova.Get<AgentSet>("/mindcore/v1/agent/list", { params });
}

export function SetAgentDefault(id: string | number, value: boolean) {
  return mindcoreAlova.Post<Agent>("/mindcore/v1/agent/update", {
    id,
    is_default: value,
  });
}

export function PublishAgent(id: string | number) {
  return mindcoreAlova.Post<Agent>("/mindcore/v1/agent/publish", { id });
}

export function UnpublishAgent(id: string | number) {
  return mindcoreAlova.Post<Agent>("/mindcore/v1/agent/unpublish", { id });
}

export function DeleteAgent(id: string | number) {
  return mindcoreAlova.Post<void>("/mindcore/v1/agent/delete", { id });
}

export interface RunAgentRequest {
  agent_id: string | number;
  session_id?: string;
  content: string;
  content_type?: string;
  input_json?: string;
}

export type AgentChatEventName =
  | "chat.started"
  | "workflow.started"
  | "node.started"
  | "message.delta"
  | "message.completed"
  | "reasoning.delta"
  | "plan.updated"
  | "tool.started"
  | "tool.completed"
  | "knowledge.started"
  | "knowledge.retrieved"
  | "skill.started"
  | "skill.completed"
  | "database.started"
  | "database.completed"
  | "artifact.created"
  | "workflow.event"
  | "workflow.paused"
  | "chat.error"
  | "chat.completed";

export interface AgentChatEvent {
  event: AgentChatEventName;
  agent_run_id?: string | number;
  workflow_execution_id?: string | number;
  session_id?: string;
  node_id?: string;
  content?: string;
  data?: Record<string, unknown>;
}

export interface RunAgentResponse {
  session_id: string;
  run_id: string | number;
  workflow_execution_id?: string | number;
  output_json: string;
  answer: string;
  runtime_payload_json?: string;
}

export interface AgentRun {
  id: string | number;
  tenant_id: string | number;
  agent_id: string | number;
  session_id: string;
  workflow_execution_id?: string | number;
  user_id: string;
  runtime_kind: string;
  status: number;
  input_json: string;
  output_json: string;
  error_code: string;
  error_message: string;
  duration_ms: string | number;
  token_usage_json: string;
  trace_id: string;
  span_id: string;
  created_at?: string;
  updated_at?: string;
  tool_results?: ToolExecutionResult[];
  database_results?: DatabaseQueryResult[];
  artifact_refs?: AgentArtifactRef[];
}

export interface AgentArtifactRef {
  tool_call_id: string;
  name: string;
  version: number;
  ref: string;
}

export interface AgentRunSet {
  items: AgentRun[];
  total: number;
}

export function GetAgentRun(id: string | number) {
  return mindcoreAlova.Get<AgentRun>("/mindcore/v1/agent-run/detail", { params: { id } });
}

export function ListAgentRuns(params?: {
  agent_id?: string | number;
  session_id?: string;
  runtime_kind?: string;
  status?: number;
  page?: number;
  page_size?: number;
}) {
  return mindcoreAlova.Get<AgentRunSet>("/mindcore/v1/agent-run/list", { params });
}

const MINDCORE_RUNTIME_TIMEOUT = 120000;

export function RunAgent(params: RunAgentRequest) {
  return mindcoreAlova.Post<RunAgentResponse>(
    "/mindcore/v1/agent/run",
    {
      agent_id: Number(params.agent_id),
      session_id: params.session_id || "",
      content: params.content,
      content_type: params.content_type || "text",
      input_json: params.input_json || "",
    },
    { timeout: MINDCORE_RUNTIME_TIMEOUT }
  );
}

function parseSSEChunk(buffer: string, onEvent: (event: AgentChatEvent) => void) {
  const records = buffer.split("\n\n");
  const remainder = records.pop() || "";
  for (const record of records) {
    let eventName = "message";
    const dataLines: string[] = [];
    for (const line of record.split("\n")) {
      if (line.startsWith("event:")) eventName = line.slice(6).trim() || "message";
      if (line.startsWith("data:")) dataLines.push(line.slice(5).trim());
    }
    const data = dataLines.join("\n");
    if (!data) continue;
    try {
      const parsed = JSON.parse(data) as Partial<AgentChatEvent> & { message?: string };
      // Kratos v3 原生 SSE 在流启动后发生错误会发送 event: error（Kratos Status JSON）
      if (eventName === "error" && !parsed.event) {
        onEvent({
          event: "chat.error",
          data: { message: parsed.message || "Agent 聊天流执行失败" },
        });
        continue;
      }
      if (!parsed.event) continue;
      onEvent(parsed as AgentChatEvent);
    } catch {
      throw new Error("Agent 聊天流返回了无效事件");
    }
  }
  return remainder;
}

export async function RunAgentChat(
  params: RunAgentRequest,
  onEvent: (event: AgentChatEvent) => void,
  signal?: AbortSignal
) {
  const body = JSON.stringify({
    agent_id: Number(params.agent_id),
    session_id: params.session_id || "",
    content: params.content,
    content_type: params.content_type || "text",
    input_json: params.input_json || "",
  });
  const doRequest = (accessToken: string) =>
    fetch("/mindcore/v1/agent/chat", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "text/event-stream",
        ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
      },
      body,
      signal,
    });

  const accessToken = getAccessToken();
  let response = await doRequest(accessToken);
  if (response.status === 401) {
    const refreshed = await refreshAccessToken(accessToken);
    response = await doRequest(refreshed);
  }
  if (!response.ok) {
    throw new Error(`Agent 聊天请求失败（${response.status}）`);
  }
  if (!response.body) throw new Error("Agent 聊天流不可用");

  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true }).replace(/\r\n/g, "\n");
      buffer = parseSSEChunk(buffer, onEvent);
    }
    buffer += decoder.decode();
    if (buffer.trim()) parseSSEChunk(`${buffer}\n\n`, onEvent);
  } finally {
    reader.releaseLock();
  }
}
