import { Bot, GitBranch, Workflow } from 'lucide-vue-next';
import type { MultiAgentNodeType } from './types';

export interface MultiAgentPaletteItem {
  type: Exclude<MultiAgentNodeType, 'start'>;
  title: string;
  subtitle: string;
  action: 'add' | 'select';
  icon: typeof Bot;
  iconClass: string;
}

export const MULTI_AGENT_PALETTE: MultiAgentPaletteItem[] = [
  {
    type: 'agent',
    title: 'Agent 节点',
    subtitle: '沉淀职责、模型、技能和路由边界',
    action: 'add',
    icon: Bot,
    iconClass: 'text-blue-700 bg-blue-50',
  },
  {
    type: 'agent_ref',
    title: '复用 Agent',
    subtitle: '引用已有单 Agent 资产作为编排节点',
    action: 'select',
    icon: Workflow,
    iconClass: 'text-slate-700 bg-slate-100',
  },
  {
    type: 'global_jump',
    title: '全局路由条件',
    subtitle: '规划满足条件时的分支走向',
    action: 'add',
    icon: GitBranch,
    iconClass: 'text-amber-700 bg-amber-50',
  },
];
