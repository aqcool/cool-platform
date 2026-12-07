import { AGENT_RUNTIME_STATUS, mapAgentToForm, normalizeAgentStatus, type Agent } from '@cool/api/mindcore/v1/agent';

export interface AgentState {
  id: string;
  name: string;
  description: string;
  system_prompt: string;
  model: string;
  ide_config: string;
  plugin_config: string;
  database_config: string;
  knowledge_config: import('@cool/api/mindcore/v1/agent').AgentKnowledgeConfig;
  workflow_bindings: string;
  avatar_uri: string;
  opening_message: string;
  suggested_questions_json: string;
  bot_ext_info?: string;
  /** 状态: 1启用 2禁用 3已删除 */
  status: number;
  created_at: string;
  updated_at: string;
}

export function agentToState(agent: Agent): AgentState {
  const form = mapAgentToForm(agent);
  return {
    id: String(agent.id || ''),
    created_at: agent.created_at || '',
    updated_at: agent.updated_at || '',
    ...form,
    status: normalizeAgentStatus(form.status),
  };
}

export const statusMap: Record<number, { label: string; color: string }> = {
  1: { label: '启用', color: 'bg-green-100 text-green-600' },
  2: { label: '禁用', color: 'bg-gray-100 text-gray-600' },
  [AGENT_RUNTIME_STATUS.DELETED]: { label: '已删除', color: 'bg-red-100 text-red-600' },
};
