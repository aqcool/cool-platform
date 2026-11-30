import { mindcoreAlova } from '@/api/shared/alova';

/** Coze 对齐：API 1024 / Web SDK 999 */
export const AGENT_CONNECTOR_API = 1024;
export const AGENT_CONNECTOR_SDK = 999;
export const DEFAULT_PUBLISH_CONNECTOR_IDS = [AGENT_CONNECTOR_API, AGENT_CONNECTOR_SDK];

/** 前端编辑表单（IDE 内部使用） */
export interface AgentFormModel {
  name: string;
  description: string;
  system_prompt: string;
  model: string;
  tools_config: string;
  plugin_config: string;
  database_config: string;
  knowledge_config: string;
  workflow_id: string;
  avatar_uri: string;
  opening_message: string;
  suggested_questions_json: string;
  status: number;
  /** proto bot_mode，与 agent_mode 同步 */
  bot_mode?: string;
  multi_agent_info?: string;
}

/** API 返回（proto JSON snake_case） */
export interface Agent {
  id: string;
  tenant_id: string;
  folder_id: string;
  app_id: string;
  name: string;
  description: string;
  prompt_info: string;
  model_info: string;
  plugin_info_list: string;
  database_list: string;
  knowledge: string;
  workflow_info_list: string;
  variable_list: string;
  task_info: string;
  icon_uri: string;
  onboarding_info: string;
  suggest_reply_info: string;
  status: number;
  bot_mode?: string;
  multi_agent_info?: string;
  version?: string;
  created_at: string;
  updated_at: string;
}

export interface AgentSet {
  items: Agent[];
  total: number;
}

export interface AgentVersion {
  id: string;
  tenant_id: string;
  agent_id: string;
  version_number: number;
  version_name?: string;
  config?: string;
  config_json?: string;
  change_log: string;
  published_by: string;
  published_at: string;
  status: number;
  created_at: string;
  updated_at: string;
}

export interface AgentVersionSet {
  items: AgentVersion[];
  total: number;
}

export interface PublishConnector {
  connector_type: string;
  connector_name: string;
  connector_icon: string;
  is_published: boolean;
  published_at: number;
  published_version: string;
  config: string;
}

export interface PublishRecord {
  id: string;
  agent_id: string;
  version_id: string;
  version_number: number;
  version_name: string;
  published_by: string;
  published_at: string;
  change_log: string;
  status: number;
}

function parseWorkflowIdFromInfoList(raw?: string): string {
  if (!raw?.trim()) return '';
  try {
    const data = JSON.parse(raw);
    const list = Array.isArray(data) ? data : [data];
    for (const item of list) {
      const id = item?.workflow_id ?? item?.id;
      if (id != null && String(id) !== '0') return String(id);
    }
  } catch {
    // ignore
  }
  return '';
}

function buildWorkflowInfoList(workflowId?: string | number): string | undefined {
  if (!workflowId || Number(workflowId) <= 0) return undefined;
  return JSON.stringify([{ workflow_id: Number(workflowId) }]);
}

function resolveBotModeFromForm(form: Partial<AgentFormModel>): string {
  if (form.bot_mode) return form.bot_mode;
  try {
    const parsed = JSON.parse(form.tools_config || '{}');
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      if (parsed.agent_mode === 'multi_agent') return 'multi_agent';
    }
  } catch {
    // ignore
  }
  return 'single_agent';
}

/** proto Agent → IDE 表单 */
export function mapAgentToForm(agent: Agent): AgentFormModel {
  let toolsConfig = agent.variable_list || agent.task_info || '[]';
  if (agent.bot_mode === 'multi_agent') {
    try {
      const parsed = JSON.parse(toolsConfig);
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed) && !parsed.agent_mode) {
        toolsConfig = JSON.stringify({ ...parsed, agent_mode: 'multi_agent' });
      }
    } catch {
      toolsConfig = JSON.stringify({ agent_mode: 'multi_agent' });
    }
  }
  return {
    name: agent.name || '',
    description: agent.description || '',
    system_prompt: agent.prompt_info || '',
    model: agent.model_info || '',
    tools_config: toolsConfig,
    plugin_config: agent.plugin_info_list || '[]',
    database_config: agent.database_list || '[]',
    knowledge_config: agent.knowledge || '{}',
    workflow_id: parseWorkflowIdFromInfoList(agent.workflow_info_list),
    avatar_uri: agent.icon_uri || '',
    opening_message: agent.onboarding_info || '',
    suggested_questions_json: agent.suggest_reply_info || '[]',
    status: agent.status || 1,
    bot_mode: agent.bot_mode || 'single_agent',
    multi_agent_info: agent.multi_agent_info || '',
  };
}

/** IDE 表单 → Create/Update API body（proto 字段名） */
export function mapFormToAgentPayload(form: Partial<AgentFormModel> & { folder_id?: number; app_id?: number }) {
  const payload: Record<string, unknown> = {};
  if (form.name != null) payload.name = form.name;
  if (form.description != null) payload.description = form.description;
  if (form.system_prompt != null) payload.prompt_info = form.system_prompt;
  if (form.model != null) payload.model_info = form.model;
  if (form.plugin_config != null) payload.plugin_info_list = form.plugin_config;
  if (form.database_config != null) payload.database_list = form.database_config;
  if (form.knowledge_config != null) payload.knowledge = form.knowledge_config;
  if (form.tools_config != null) {
    payload.variable_list = form.tools_config;
    payload.task_info = form.tools_config;
  }
  const wfList = buildWorkflowInfoList(form.workflow_id);
  if (wfList) payload.workflow_info_list = wfList;
  if (form.avatar_uri != null) payload.icon_uri = form.avatar_uri;
  if (form.opening_message != null) payload.onboarding_info = form.opening_message;
  if (form.suggested_questions_json != null) payload.suggest_reply_info = form.suggested_questions_json;
  if (form.folder_id != null) payload.folder_id = form.folder_id;
  if (form.app_id != null) payload.app_id = form.app_id;
  payload.bot_mode = resolveBotModeFromForm(form);
  if (form.multi_agent_info != null) payload.multi_agent_info = form.multi_agent_info;
  return payload;
}

export function CreateAgent(params: Partial<AgentFormModel> & { folder_id?: number; app_id?: number; name: string }) {
  return mindcoreAlova.Post<Agent>('/v1/agent/create', mapFormToAgentPayload(params));
}

export function GetAgent(id: string | number) {
  return mindcoreAlova.Get<Agent>('/v1/agent/detail', { params: { id } });
}

export function UpdateAgent(id: string | number, form: Partial<AgentFormModel>) {
  return mindcoreAlova.Post<Agent>('/v1/agent/update', { id, ...mapFormToAgentPayload(form) });
}

export function ListAgents(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<AgentSet>('/v1/agent/list', { params });
}

export function DeleteAgent(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/agent/delete', { id });
}

export function CreateAgentVersion(
  agentId: string | number,
  params: { change_log?: string; version_name?: string } = {},
) {
  return mindcoreAlova.Post<AgentVersion>('/v1/agent-version/create', {
    agent_id: Number(agentId),
    ...params,
  });
}

export function PublishAgent(
  agentId: string | number,
  params: { version_id: number; connector_ids?: number[] },
) {
  return mindcoreAlova.Post<AgentVersion>('/v1/agent-version/publish', {
    agent_id: Number(agentId),
    version_id: params.version_id,
    connector_ids: params.connector_ids?.length
      ? params.connector_ids
      : DEFAULT_PUBLISH_CONNECTOR_IDS,
  });
}

export function GetAgentVersion(id: string | number) {
  return mindcoreAlova.Get<AgentVersion>('/v1/agent-version/detail', { params: { id } });
}

export function ListAgentVersions(
  agentId: string | number,
  params?: { page?: number; page_size?: number },
) {
  return mindcoreAlova.Get<AgentVersionSet>('/v1/agent-version/list', {
    params: { agent_id: agentId, ...params },
  });
}

export function GetPublishConnectorList(agentId: string | number) {
  return mindcoreAlova.Get<{ items: PublishConnector[] }>('/v1/agent/publish-connectors', {
    params: { agent_id: agentId },
  });
}

export function GetPublishRecordList(agentId: string | number, params?: { page?: number; page_size?: number }) {
  return mindcoreAlova.Get<{ items: PublishRecord[]; total: number }>('/v1/agent/publish-records', {
    params: { agent_id: agentId, ...params },
  });
}

export function GetOnlineAgent(agentId: string | number, params?: { connector_type?: string; version?: string }) {
  return mindcoreAlova.Get<Agent>(`/v1/agents/${agentId}`, { params });
}

export function PublishAgentToConnector(
  agentId: string | number,
  params: { connector_type: string; version?: string; config?: string },
) {
  return mindcoreAlova.Post<PublishConnector>('/v1/agent/publish-connector', {
    agent_id: Number(agentId),
    ...params,
  });
}

export function RollbackAgentVersion(agentId: string | number, versionId: string | number) {
  return mindcoreAlova.Post<AgentVersion>('/v1/agent-version/rollback', {
    agent_id: Number(agentId),
    version_id: Number(versionId),
  });
}

export function MoveAgentToFolder(agentId: string | number, targetFolderId: string | number) {
  return mindcoreAlova.Post<Agent>('/v1/agent/move', {
    agent_id: Number(agentId),
    target_folder_id: Number(targetFolderId),
  });
}

export function CopyAgent(params: {
  agent_id: string | number;
  name: string;
  target_folder_id?: string | number;
  icon_uri?: string;
}) {
  return mindcoreAlova.Post<Agent>('/v1/agent/copy', params);
}

export function GetOnlineAgentByApp(
  appId: string | number,
  params?: { version?: string; connector_type?: string },
) {
  return mindcoreAlova.Get<Agent>(`/v1/app/${appId}/online-agent`, { params });
}

export interface AgentTask {
  id: string | number;
  name: string;
  description: string;
  status: number;
}

export function GetAgentInnerTaskList(agentId: string | number) {
  return mindcoreAlova.Post<{ items: AgentTask[] }>('/v1/agent/inner-task-list', {
    agent_id: Number(agentId),
  });
}
