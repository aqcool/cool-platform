import type { AgentIDEMode } from '../agentMode';
import type { OrchestrationToolKey, ToolTabStatus } from './orchestrationToolMenu';
import {
  DEFAULT_KNOWLEDGE_SOURCE,
  type KnowledgeSourceType,
} from './knowledgeSource';
import type {
  KnowledgeNoRecallReplyMode,
  KnowledgeSearchStrategy,
} from './knowledgeSettings';

/** 编排区模型/对话参数，序列化在 agent.tools_config JSON 中 */
export interface OrchestrationToolsConfig {
  /** Coze IDE 模式：自主规划 / 对话流 / 多 Agent */
  agent_mode?: AgentIDEMode;
  protocol?: 'chat' | 'responses';
  context_rounds?: number;
  max_reply_length?: number;
  /** Responses Api：上下文存储 */
  storage_enabled?: boolean;
  cache_enabled?: boolean;
  cache_ttl_sec?: number;
  /** 模型默认指令注入 */
  inject_current_time?: boolean;
  inject_sp_safety?: boolean;
  deep_thinking?: boolean;
  suggest_questions_enabled?: boolean;
  knowledge_auto_invoke?: boolean;
  /** 知识库来源：火山 / 扣子 / 三方 */
  knowledge_source?: KnowledgeSourceType;
  /** 知识库召回设置 */
  knowledge_search_strategy?: KnowledgeSearchStrategy;
  knowledge_top_k?: number;
  knowledge_min_score?: number;
  knowledge_use_rewrite?: boolean;
  knowledge_use_rerank?: boolean;
  knowledge_no_recall_reply_mode?: KnowledgeNoRecallReplyMode;
  knowledge_no_recall_custom_prompt?: string;
  knowledge_show_source?: boolean;
  /** 默认用户输入方式（对话流模式） */
  user_input_mode?: 'text' | 'voice';
  long_term_memory_enabled?: boolean;
  file_box_enabled?: boolean;
  /** Coze botSkillBlockCollapsibleState：模块显示/隐藏 */
  tool_tab_status?: Partial<Record<OrchestrationToolKey, ToolTabStatus>>;
}

const defaults: OrchestrationToolsConfig = {
  protocol: 'chat',
  context_rounds: 10,
  max_reply_length: 4096,
  storage_enabled: false,
  cache_enabled: false,
  cache_ttl_sec: 3600,
  inject_current_time: false,
  inject_sp_safety: false,
  deep_thinking: false,
  suggest_questions_enabled: true,
  knowledge_auto_invoke: true,
  knowledge_source: DEFAULT_KNOWLEDGE_SOURCE,
  knowledge_search_strategy: 'hybrid',
  knowledge_top_k: 5,
  knowledge_min_score: 0.5,
  knowledge_use_rewrite: true,
  knowledge_use_rerank: true,
  knowledge_no_recall_reply_mode: 'default',
  knowledge_no_recall_custom_prompt: '',
  knowledge_show_source: false,
  user_input_mode: 'text',
  long_term_memory_enabled: false,
  file_box_enabled: false,
};

export function parseToolsConfig(raw: string): OrchestrationToolsConfig {
  if (!raw?.trim()) return { ...defaults };
  try {
    const parsed = JSON.parse(raw);
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return { ...defaults, ...parsed };
    }
  } catch {
    /* legacy: tools list */
  }
  return { ...defaults };
}

export function mergeToolsConfig(
  raw: string,
  patch: Partial<OrchestrationToolsConfig>,
): string {
  const next = { ...parseToolsConfig(raw), ...patch };
  return JSON.stringify(next);
}
