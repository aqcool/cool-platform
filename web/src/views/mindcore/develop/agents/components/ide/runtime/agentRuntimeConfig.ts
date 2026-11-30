export type AgentPlannerType = 'builtin' | 'react';
export type AgentReasoningEffort = 'low' | 'medium' | 'high';

export interface AgentPlannerConfig {
  enabled: boolean;
  type: AgentPlannerType;
  reasoning_effort?: AgentReasoningEffort;
  thinking_enabled?: boolean;
  thinking_tokens?: number;
}

export interface AgentGenerationConfig {
  temperature?: number;
  max_tokens?: number;
  max_iterations?: number;
}

export interface AgentRuntimeConfig {
  planner: AgentPlannerConfig;
  generation: AgentGenerationConfig;
}

function asRecord(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {};
}

function asFiniteNumber(value: unknown): number | undefined {
  const number = typeof value === 'number' ? value : Number(value);
  return Number.isFinite(number) ? number : undefined;
}

function asPositiveInt(value: unknown): number | undefined {
  const number = asFiniteNumber(value);
  if (number == null || number <= 0) return undefined;
  return Math.round(number);
}

function asPlannerType(value: unknown): AgentPlannerType {
  return value === 'react' ? 'react' : 'builtin';
}

function asReasoningEffort(value: unknown): AgentReasoningEffort | undefined {
  return value === 'low' || value === 'medium' || value === 'high' ? value : undefined;
}

export const DEFAULT_AGENT_RUNTIME_CONFIG: AgentRuntimeConfig = {
  planner: {
    enabled: false,
    type: 'builtin',
    reasoning_effort: 'medium',
    thinking_enabled: false,
    thinking_tokens: 0,
  },
  generation: {
    temperature: 0.7,
    max_tokens: 0,
    max_iterations: 0,
  },
};

export function parseAgentRuntimeConfig(raw?: string): AgentRuntimeConfig {
  let root: Record<string, unknown> = {};
  try {
    root = asRecord(raw?.trim() ? JSON.parse(raw) : {});
  } catch {
    root = {};
  }

  const plannerValue = root.planner;
  const planner = asRecord(plannerValue);
  const generation = asRecord(root.generation);
  const temperature = asFiniteNumber(generation.temperature);
  const maxTokens = asPositiveInt(generation.max_tokens ?? generation.maxTokens);
  const maxIterations = asPositiveInt(generation.max_iterations ?? generation.maxIterations);
  const thinkingTokens = asPositiveInt(planner.thinking_tokens ?? planner.thinkingTokens);

  return {
    planner: {
      ...DEFAULT_AGENT_RUNTIME_CONFIG.planner,
      enabled: plannerValue === true || planner.enabled === true || planner.enabled === 'true',
      type: asPlannerType(planner.type ?? planner.mode ?? planner.planner_type),
      reasoning_effort: asReasoningEffort(planner.reasoning_effort ?? planner.reasoningEffort) ?? 'medium',
      thinking_enabled:
        planner.thinking_enabled === true ||
        planner.thinking_enabled === 'true' ||
        planner.thinking === true,
      thinking_tokens: thinkingTokens ?? 0,
    },
    generation: {
      ...DEFAULT_AGENT_RUNTIME_CONFIG.generation,
      temperature: temperature == null ? 0.7 : Math.min(2, Math.max(0, temperature)),
      max_tokens: maxTokens ?? 0,
      max_iterations: maxIterations ?? 0,
    },
  };
}

export function updateAgentRuntimeConfig(
  raw: string | undefined,
  config: AgentRuntimeConfig,
): string {
  let root: Record<string, unknown> = {};
  try {
    root = asRecord(raw?.trim() ? JSON.parse(raw) : {});
  } catch {
    root = {};
  }

  root.planner = {
    enabled: config.planner.enabled,
    type: config.planner.type,
    reasoning_effort: config.planner.reasoning_effort,
    thinking_enabled: config.planner.thinking_enabled,
    ...(config.planner.thinking_tokens && { thinking_tokens: config.planner.thinking_tokens }),
  };
  root.generation = {
    temperature: Number(config.generation.temperature ?? 0.7),
    ...(config.generation.max_tokens && { max_tokens: Math.round(config.generation.max_tokens) }),
    ...(config.generation.max_iterations && { max_iterations: Math.round(config.generation.max_iterations) }),
  };
  return JSON.stringify(root);
}
