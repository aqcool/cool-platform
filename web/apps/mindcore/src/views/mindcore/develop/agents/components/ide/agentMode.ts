import type { Component } from 'vue';
import { BrainCircuit, Network, Workflow } from 'lucide-vue-next';
import { parseIDEConfig, mergeIDEConfig } from './orchestration/ideConfig';

/** MindCore 智能体 IDE 三种模式 */
export type AgentIDEMode = 'single_planning' | 'workflow_agent' | 'multi_agent';

export interface AgentModeOption {
  value: AgentIDEMode;
  label: string;
  description: string;
  icon: Component;
  /** 对应 proto bot_mode */
  botMode: 'single_agent' | 'multi_agent';
}

export const AGENT_MODE_OPTIONS: AgentModeOption[] = [
  {
    value: 'single_planning',
    label: '自主 Agent',
    description: '适合开放式问答与任务处理。',
    icon: BrainCircuit,
    botMode: 'single_agent',
  },
  {
    value: 'workflow_agent',
    label: '工作流 Agent',
    description: '适合按固定流程处理任务。',
    icon: Workflow,
    botMode: 'single_agent',
  },
  {
    value: 'multi_agent',
    label: '多 Agent 编排',
    description: '适合多个 Agent 分工协作。',
    icon: Network,
    botMode: 'multi_agent',
  },
];

export function getModeOption(mode: AgentIDEMode): AgentModeOption {
  return AGENT_MODE_OPTIONS.find((o) => o.value === mode) ?? AGENT_MODE_OPTIONS[0];
}

export function normalizeAgentMode(value?: string): AgentIDEMode | undefined {
  if (!value) return undefined;
  if (value === 'single_planning' || value === 'workflow_agent' || value === 'multi_agent') {
    return value;
  }
  return undefined;
}

export function getAgentModeFromForm(form: {
  ide_config?: string;
  bot_mode?: string;
}): AgentIDEMode {
  const fromConfig = normalizeAgentMode(parseIDEConfig(form.ide_config || '').agent_mode);
  if (fromConfig) return fromConfig;
  if (form.bot_mode === 'multi_agent') return 'multi_agent';
  return 'single_planning';
}

export function setAgentModeInForm(ideConfig: string, mode: AgentIDEMode): string {
  return mergeIDEConfig(ideConfig, { agent_mode: normalizeAgentMode(mode) });
}

export function agentModeToBotMode(mode: AgentIDEMode): 'single_agent' | 'multi_agent' {
  return getModeOption(mode).botMode;
}
