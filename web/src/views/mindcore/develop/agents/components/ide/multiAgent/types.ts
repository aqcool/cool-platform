/** 多 Agent 编排图，序列化在 agent.multi_agent_info JSON 中 */

export type MultiAgentNodeType = 'start' | 'agent' | 'global_jump' | 'bot_ref';

export interface MultiAgentPosition {
  x: number;
  y: number;
}

export interface MultiAgentAgentSkill {
  id: string;
  name: string;
}

export interface MultiAgentAgentNode {
  id: string;
  type: 'agent';
  name: string;
  position: MultiAgentPosition;
  model?: string;
  /** 适用场景 */
  description?: string;
  /** Agent 提示词 */
  prompt?: string;
  suggest_enabled?: boolean;
  suggest_custom_prompt?: boolean;
  suggest_prompt?: string;
  skills?: MultiAgentAgentSkill[];
}

export interface MultiAgentBotRefNode {
  id: string;
  type: 'bot_ref';
  name: string;
  position: MultiAgentPosition;
  ref_bot_id: string;
  ref_bot_name?: string;
  ref_bot_avatar?: string;
}

export interface MultiAgentGlobalJumpNode {
  id: string;
  type: 'global_jump';
  name: string;
  position: MultiAgentPosition;
  /** 跳转条件描述 / Prompt */
  prompt?: string;
  target_agent_id?: string;
}

export type MultiAgentGraphNode =
  | MultiAgentAgentNode
  | MultiAgentBotRefNode
  | MultiAgentGlobalJumpNode;

export interface MultiAgentEdge {
  id: string;
  source: string;
  target: string;
}

export interface MultiAgentGraph {
  version: 1;
  /** 兼容旧字段 */
  agents?: MultiAgentAgentNode[];
  nodes: MultiAgentGraphNode[];
  edges: MultiAgentEdge[];
  zoom?: number;
}

export const MULTI_AGENT_GLOBAL_JUMP_LIMIT = 5;

export const START_NODE_ID = 'start';

export function createDefaultMultiAgentGraph(botName: string, model?: string): MultiAgentGraph {
  const agentId = `agent_${Date.now()}`;
  const agent = createAgentNode(botName || 'Agent', model);
  agent.id = agentId;
  return {
    version: 1,
    nodes: [agent],
    edges: [{ id: 'edge_start', source: START_NODE_ID, target: agentId }],
    zoom: 1,
  };
}

export function parseMultiAgentInfo(raw: string, botName = '', model = ''): MultiAgentGraph {
  if (!raw?.trim()) return createDefaultMultiAgentGraph(botName, model);
  try {
    const parsed = JSON.parse(raw);
    if (parsed?.version === 1) {
      const nodes: MultiAgentGraphNode[] = Array.isArray(parsed.nodes)
        ? parsed.nodes
        : Array.isArray(parsed.agents)
          ? parsed.agents
          : [];
      return {
        version: 1,
        nodes,
        edges: Array.isArray(parsed.edges) ? parsed.edges : [],
        zoom: parsed.zoom ?? 1,
      };
    }
  } catch {
    /* legacy */
  }
  return createDefaultMultiAgentGraph(botName, model);
}

export function serializeMultiAgentInfo(graph: MultiAgentGraph): string {
  return JSON.stringify({
    version: graph.version,
    nodes: graph.nodes,
    edges: graph.edges,
    zoom: graph.zoom,
  });
}

export const DEFAULT_SUGGEST_PROMPT = `- 问题应该与你最后一轮的回复紧密相关，可以引发进一步的讨论。
- 问题不要与上下文已经提问或者回答过的内容重复。`;

export function createAgentNode(name: string, model?: string): MultiAgentAgentNode {
  return {
    id: `agent_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    type: 'agent',
    name,
    position: { x: 280, y: 120 + Math.random() * 80 },
    model: model || '',
    description: '',
    prompt: '',
    suggest_enabled: true,
    suggest_custom_prompt: true,
    suggest_prompt: DEFAULT_SUGGEST_PROMPT,
    skills: [],
  };
}

export function createBotRefNode(
  refBotId: string,
  refBotName: string,
  refBotAvatar?: string,
): MultiAgentBotRefNode {
  return {
    id: `bot_ref_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    type: 'bot_ref',
    name: refBotName,
    position: { x: 280, y: 120 + Math.random() * 80 },
    ref_bot_id: refBotId,
    ref_bot_name: refBotName,
    ref_bot_avatar: refBotAvatar,
  };
}

export function createGlobalJumpNode(index: number): MultiAgentGlobalJumpNode {
  return {
    id: `global_jump_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    type: 'global_jump',
    name: `全局跳转条件 ${index}`,
    position: { x: 280, y: 120 + Math.random() * 80 },
    prompt: '',
  };
}

export function countGlobalJumpNodes(graph: MultiAgentGraph): number {
  return graph.nodes.filter((n) => n.type === 'global_jump').length;
}
