/** 知识库召回/回复/来源设置，对齐 Coze RagModeConfiguration */

export type KnowledgeSearchStrategy = 'hybrid' | 'semantic' | 'full_text';
export type KnowledgeNoRecallReplyMode = 'default' | 'custom';

export interface KnowledgeSettings {
  search_strategy: KnowledgeSearchStrategy;
  top_k: number;
  min_score: number;
  use_rewrite: boolean;
  use_rerank: boolean;
  no_recall_reply_mode: KnowledgeNoRecallReplyMode;
  no_recall_custom_prompt: string;
  show_source: boolean;
}

export const KNOWLEDGE_SETTINGS_DEFAULTS: KnowledgeSettings = {
  search_strategy: 'hybrid',
  top_k: 5,
  min_score: 0.5,
  use_rewrite: true,
  use_rerank: true,
  no_recall_reply_mode: 'default',
  no_recall_custom_prompt: '',
  show_source: false,
};

export const KNOWLEDGE_TOP_K_MIN = 1;
export const KNOWLEDGE_TOP_K_MAX = 10;
export const KNOWLEDGE_MIN_SCORE_MIN = 0.01;
export const KNOWLEDGE_MIN_SCORE_MAX = 0.99;

export function resolveKnowledgeSettings(
  raw: Partial<KnowledgeSettings> | undefined,
): KnowledgeSettings {
  return { ...KNOWLEDGE_SETTINGS_DEFAULTS, ...raw };
}

export function clampTopK(n: number) {
  return Math.min(KNOWLEDGE_TOP_K_MAX, Math.max(KNOWLEDGE_TOP_K_MIN, Math.round(n)));
}

export function clampMinScore(n: number) {
  const v = Math.round(n * 100) / 100;
  return Math.min(KNOWLEDGE_MIN_SCORE_MAX, Math.max(KNOWLEDGE_MIN_SCORE_MIN, v));
}
