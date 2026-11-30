import type { OrchestrationToolsConfig } from './toolsConfig';

/** 对齐 Coze ToolKey（tool-config/types.ts） */
export type OrchestrationToolKey =
  | 'plugin'
  | 'workflow'
  | 'document'
  | 'table'
  | 'photo'
  | 'variable'
  | 'database'
  | 'longTermMemory'
  | 'fileBox'
  | 'onboarding'
  | 'suggest'
  | 'shortcut'
  | 'background'
  | 'voice'
  | 'userInput';

export type OrchestrationToolGroupKey = 'skill' | 'knowledge' | 'memory' | 'dialog';

export type ToolTabStatus = 'default' | 'hide';

export interface OrchestrationToolMenuItem {
  key: OrchestrationToolKey;
  label: string;
}

export interface OrchestrationToolMenuGroup {
  group: OrchestrationToolGroupKey;
  label: string;
  items: OrchestrationToolMenuItem[];
}

/** Coze tool-menu-dropdown-menu 分组与文案 */
export const ORCHESTRATION_TOOL_MENU: OrchestrationToolMenuGroup[] = [
  {
    group: 'skill',
    label: '技能',
    items: [
      { key: 'plugin', label: '插件' },
      { key: 'workflow', label: '工作流' },
    ],
  },
  {
    group: 'knowledge',
    label: '知识',
    items: [
      { key: 'document', label: '文本' },
      { key: 'table', label: '表格' },
      { key: 'photo', label: '照片' },
    ],
  },
  {
    group: 'memory',
    label: '记忆',
    items: [
      { key: 'variable', label: '变量' },
      { key: 'database', label: '数据库' },
      { key: 'longTermMemory', label: '长期记忆' },
      { key: 'fileBox', label: '文件盒子' },
    ],
  },
  {
    group: 'dialog',
    label: '对话体验',
    items: [
      { key: 'onboarding', label: '开场白' },
      { key: 'suggest', label: '用户问题建议' },
      { key: 'shortcut', label: '快捷指令' },
      { key: 'background', label: '背景图片' },
      { key: 'voice', label: '音视频' },
      { key: 'userInput', label: '用户输入方式' },
    ],
  },
];

export function getToolTabStatus(
  config: OrchestrationToolsConfig,
  key: OrchestrationToolKey,
): ToolTabStatus {
  return config.tool_tab_status?.[key] === 'hide' ? 'hide' : 'default';
}

export function isToolVisible(
  config: OrchestrationToolsConfig,
  key: OrchestrationToolKey,
): boolean {
  return getToolTabStatus(config, key) !== 'hide';
}

export function groupHasVisibleTool(
  config: OrchestrationToolsConfig,
  group: OrchestrationToolGroupKey,
): boolean {
  const section = ORCHESTRATION_TOOL_MENU.find((g) => g.group === group);
  if (!section) return false;
  return section.items.some((item) => isToolVisible(config, item.key));
}

export interface ToolVisibilityFormSlice {
  plugin_config?: string;
  database_config?: string;
  knowledge_config?: string;
  workflow_id?: string;
  opening_message?: string;
  suggested_questions_json?: string;
}

/** Coze：已配置数据的模块不可隐藏 */
export function toolHasValidData(
  key: OrchestrationToolKey,
  form: ToolVisibilityFormSlice,
): boolean {
  switch (key) {
    case 'plugin': {
      try {
        const arr = JSON.parse(form.plugin_config || '[]');
        return Array.isArray(arr) && arr.length > 0;
      } catch {
        return false;
      }
    }
    case 'workflow':
      return !!form.workflow_id && String(form.workflow_id) !== '0';
    case 'document': {
      try {
        const k = JSON.parse(form.knowledge_config || '{}');
        const ids = k?.knowledge_ids ?? k?.ids;
        return Array.isArray(ids) && ids.length > 0;
      } catch {
        return false;
      }
    }
    case 'database': {
      try {
        const arr = JSON.parse(form.database_config || '[]');
        return Array.isArray(arr) && arr.length > 0;
      } catch {
        return false;
      }
    }
    case 'onboarding':
      return !!form.opening_message?.trim();
    case 'suggest': {
      try {
        const arr = JSON.parse(form.suggested_questions_json || '[]');
        return Array.isArray(arr) && arr.length > 0;
      } catch {
        return false;
      }
    }
    default:
      return false;
  }
}

export function toggleToolTabStatus(
  config: OrchestrationToolsConfig,
  key: OrchestrationToolKey,
): OrchestrationToolsConfig['tool_tab_status'] {
  const current = config.tool_tab_status || {};
  const visible = isToolVisible(config, key);
  return {
    ...current,
    [key]: visible ? 'hide' : 'default',
  };
}
