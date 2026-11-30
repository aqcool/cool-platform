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
    title: 'Agent',
    subtitle: '创建一个新的 Agent',
    action: 'add',
    icon: Bot,
    iconClass: 'text-[#6b5cff] bg-[rgba(107,92,255,0.12)]',
  },
  {
    type: 'bot_ref',
    title: '工作空间智能体',
    subtitle: '选择单 Agent 模式的智能体。',
    action: 'select',
    icon: Workflow,
    iconClass: 'text-[#3370ff] bg-[rgba(51,112,255,0.12)]',
  },
  {
    type: 'global_jump',
    title: '全局跳转条件',
    subtitle: '全局跳转条件对所有 Agent 生效',
    action: 'add',
    icon: GitBranch,
    iconClass: 'text-[#ff7d00] bg-[rgba(255,125,0,0.12)]',
  },
];
