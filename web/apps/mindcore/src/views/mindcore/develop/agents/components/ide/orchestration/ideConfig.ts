import type { AgentIDEMode } from '../agentMode';

/** Agent IDE layout preferences serialized in agent.bot_ext_info.ide JSON. */
export interface OrchestrationIDEConfig {
  /** MindCore IDE 模式：自主规划 / 工作流 / 多 Agent */
  agent_mode?: AgentIDEMode;
  suggest_questions_enabled?: boolean;
}

const defaults: OrchestrationIDEConfig = {
  suggest_questions_enabled: true,
};

function normalizeIDEAgentMode(value: string): AgentIDEMode | undefined {
  if (value === 'single_planning' || value === 'workflow_agent' || value === 'multi_agent') {
    return value;
  }
  return undefined;
}

function sanitizeIDEConfig(input: Record<string, unknown>): OrchestrationIDEConfig {
  const next: OrchestrationIDEConfig = {};
  if (typeof input.agent_mode === 'string') {
    next.agent_mode = normalizeIDEAgentMode(input.agent_mode);
  }
  if (typeof input.suggest_questions_enabled === 'boolean') {
    next.suggest_questions_enabled = input.suggest_questions_enabled;
  }
  return next;
}

export function parseIDEConfig(raw: string): OrchestrationIDEConfig {
  if (!raw?.trim()) return { ...defaults };
  try {
    const parsed = JSON.parse(raw);
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return { ...defaults, ...sanitizeIDEConfig(parsed as Record<string, unknown>) };
    }
  } catch {
    // Invalid JSON falls back to defaults.
  }
  return { ...defaults };
}

export function mergeIDEConfig(
  raw: string,
  patch: Partial<OrchestrationIDEConfig>,
): string {
  const next = sanitizeIDEConfig({ ...parseIDEConfig(raw), ...patch });
  return JSON.stringify(next);
}
