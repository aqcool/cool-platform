import type { Component } from 'vue';
import { Bot, Layers, Workflow } from 'lucide-vue-next';
import { parseToolsConfig, mergeToolsConfig } from './orchestration/toolsConfig';

/** Coze 智能体 IDE 三种模式 */
export type AgentIDEMode = 'single_planning' | 'single_chatflow' | 'multi_agent';

export interface AgentModeOption {
  value: AgentIDEMode;
  label: string;
  description: string;
  icon: Component;
  /** 对应 proto bot_mode */
  botMode: 'single_agent' | 'multi_agent';
}

/** Coze 文案与说明（对齐 mode-change-popover） */
export const AGENT_MODE_OPTIONS: AgentModeOption[] = [
  {
    value: 'single_planning',
    label: '单 Agent （自主规划模式）',
    description:
      '用户与大模型进行对话，由一个大模型自主思考决策，适用于较为简单的业务逻辑。',
    icon: Bot,
    botMode: 'single_agent',
  },
  {
    value: 'single_chatflow',
    label: '单 Agent （对话流模式）',
    description:
      '该智能体会严格按照对话流编排的流程进行执行，支持保留多轮历史对话记录，适用于结构化或有明确流程的任务。',
    icon: Workflow,
    botMode: 'single_agent',
  },
  {
    value: 'multi_agent',
    label: '多 Agents',
    description: '在一个智能体中设置多个 Agent，以处理复杂的逻辑。',
    icon: Layers,
    botMode: 'multi_agent',
  },
];

export function getModeOption(mode: AgentIDEMode): AgentModeOption {
  return AGENT_MODE_OPTIONS.find((o) => o.value === mode) ?? AGENT_MODE_OPTIONS[0];
}

export function getAgentModeFromForm(form: {
  tools_config?: string;
  bot_mode?: string;
  workflow_id?: string;
}): AgentIDEMode {
  const fromConfig = parseToolsConfig(form.tools_config || '').agent_mode;
  if (fromConfig) return fromConfig;
  if (form.bot_mode === 'multi_agent') return 'multi_agent';
  return 'single_planning';
}

export function setAgentModeInForm(toolsConfig: string, mode: AgentIDEMode): string {
  return mergeToolsConfig(toolsConfig, { agent_mode: mode });
}

export function agentModeToBotMode(mode: AgentIDEMode): 'single_agent' | 'multi_agent' {
  return getModeOption(mode).botMode;
}
