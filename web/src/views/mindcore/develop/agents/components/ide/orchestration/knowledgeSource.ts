import { BookOpen, Mountain, Library } from 'lucide-vue-next';
import type { Component } from 'vue';

/** 知识库来源，对齐 Coze vol_knowledge_* */
export type KnowledgeSourceType = 'volcano' | 'coze' | 'third_party';

export interface KnowledgeSourceOption {
  value: KnowledgeSourceType;
  label: string;
  description: string;
  icon: Component;
  iconBg: string;
  iconColor: string;
}

export const KNOWLEDGE_SOURCE_OPTIONS: KnowledgeSourceOption[] = [
  {
    value: 'volcano',
    label: '火山知识库',
    description:
      '支持文本、表格知识库，精细化切片管理，适合企业客户场景，费用由火山方舟收取，暂不在积分抵扣范围',
    icon: Mountain,
    iconBg: '#eef3ff',
    iconColor: '#3370ff',
  },
  {
    value: 'coze',
    label: '扣子知识库',
    description: '支持图片、文本、表格知识库，智能切换管理，适合轻量检索场景',
    icon: BookOpen,
    iconBg: '#f0edff',
    iconColor: '#6b5cff',
  },
  {
    value: 'third_party',
    label: '三方知识库',
    description: '支持企业本地知识库，费用由火山方舟收取，暂不在积分抵扣范围',
    icon: Library,
    iconBg: '#eef3ff',
    iconColor: '#3370ff',
  },
];

export const DEFAULT_KNOWLEDGE_SOURCE: KnowledgeSourceType = 'coze';

export function resolveKnowledgeSource(
  raw?: KnowledgeSourceType | string,
): KnowledgeSourceType {
  if (raw === 'volcano' || raw === 'coze' || raw === 'third_party') return raw;
  return DEFAULT_KNOWLEDGE_SOURCE;
}

export function getKnowledgeSourceOption(value: KnowledgeSourceType) {
  return (
    KNOWLEDGE_SOURCE_OPTIONS.find((o) => o.value === value) ??
    KNOWLEDGE_SOURCE_OPTIONS.find((o) => o.value === DEFAULT_KNOWLEDGE_SOURCE)!
  );
}
