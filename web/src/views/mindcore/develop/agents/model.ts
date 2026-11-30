import { mapAgentToForm, type Agent } from '@/api/mindcore/v1/agent';

export interface AgentState {
  id: string;
  name: string;
  description: string;
  system_prompt: string;
  model: string;
  tools_config: string;
  plugin_config: string;
  database_config: string;
  knowledge_config: string;
  workflow_id: string;
  app_id: string;
  avatar_uri: string;
  opening_message: string;
  suggested_questions_json: string;
  /** 状态: 1草稿 2已发布 3已下线 4已删除 */
  status: number;
  created_at: string;
  updated_at: string;
}

export function agentToState(agent: Agent): AgentState {
  const form = mapAgentToForm(agent);
  return {
    id: String(agent.id || ''),
    app_id: String(agent.app_id || ''),
    created_at: agent.created_at || '',
    updated_at: agent.updated_at || '',
    ...form,
  };
}

export const statusMap: Record<number, { label: string; color: string }> = {
  1: { label: '草稿', color: 'bg-gray-100 text-gray-600' },
  2: { label: '已发布', color: 'bg-green-100 text-green-600' },
  3: { label: '已下线', color: 'bg-yellow-100 text-yellow-600' },
  4: { label: '已删除', color: 'bg-red-100 text-red-600' },
};
