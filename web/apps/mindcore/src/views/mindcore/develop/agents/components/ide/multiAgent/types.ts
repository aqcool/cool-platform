/** 多 Agent 编排图，序列化在 agent.multi_agent_info JSON 中 */

export type MultiAgentNodeType = 'start' | 'agent' | 'global_jump' | 'agent_ref';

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
  /** 运行指令 */
  prompt?: string;
  skills?: MultiAgentAgentSkill[];
}

export interface MultiAgentRefNode {
  id: string;
  type: 'agent_ref';
  name: string;
  position: MultiAgentPosition;
  ref_agent_id: string;
  ref_agent_name?: string;
  ref_agent_avatar?: string;
}

export interface MultiAgentGlobalJumpNode {
  id: string;
  type: 'global_jump';
  name: string;
  position: MultiAgentPosition;
  /** 路由条件描述 */
  prompt?: string;
  target_agent_id?: string;
}

export type MultiAgentGraphNode =
  | MultiAgentAgentNode
  | MultiAgentRefNode
  | MultiAgentGlobalJumpNode;

export interface MultiAgentEdge {
  id: string;
  source: string;
  target: string;
}

export interface MultiAgentGraph {
  version: 1;
  nodes: MultiAgentGraphNode[];
  edges: MultiAgentEdge[];
  zoom?: number;
}

export const MULTI_AGENT_GLOBAL_JUMP_LIMIT = 5;

export const START_NODE_ID = 'start';

export function createDefaultMultiAgentGraph(agentName: string, model?: string): MultiAgentGraph {
  const agentId = `agent_${Date.now()}`;
  const agent = createAgentNode(agentName || 'Agent', model);
  agent.id = agentId;
  return {
    version: 1,
    nodes: [agent],
    edges: [{ id: 'edge_start', source: START_NODE_ID, target: agentId }],
    zoom: 1,
  };
}

export function parseMultiAgentInfo(raw: string, agentName = '', model = ''): MultiAgentGraph {
  if (!raw?.trim()) return createDefaultMultiAgentGraph(agentName, model);
  try {
    const parsed = JSON.parse(raw);
    if (parsed?.version === 1) {
      const nodes: MultiAgentGraphNode[] = Array.isArray(parsed.nodes) ? parsed.nodes : [];
      return {
        version: 1,
        nodes,
        edges: Array.isArray(parsed.edges) ? parsed.edges : [],
        zoom: parsed.zoom ?? 1,
      };
    }
  } catch {
    // Invalid JSON starts a new graph.
  }
  return createDefaultMultiAgentGraph(agentName, model);
}

export function serializeMultiAgentInfo(graph: MultiAgentGraph): string {
  return JSON.stringify({
    version: graph.version,
    nodes: graph.nodes,
    edges: graph.edges,
    zoom: graph.zoom,
  });
}

export function createAgentNode(name: string, model?: string): MultiAgentAgentNode {
  return {
    id: `agent_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    type: 'agent',
    name,
    position: { x: 280, y: 120 + Math.random() * 80 },
    model: model || '',
    description: '',
    prompt: '',
    skills: [],
  };
}

export function createAgentRefNode(
  refAgentId: string,
  refAgentName: string,
  refAgentAvatar?: string,
): MultiAgentRefNode {
  return {
    id: `agent_ref_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    type: 'agent_ref',
    name: refAgentName,
    position: { x: 280, y: 120 + Math.random() * 80 },
    ref_agent_id: refAgentId,
    ref_agent_name: refAgentName,
    ref_agent_avatar: refAgentAvatar,
  };
}

export function createGlobalJumpNode(index: number): MultiAgentGlobalJumpNode {
  return {
    id: `global_jump_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    type: 'global_jump',
    name: `全局路由条件 ${index}`,
    position: { x: 280, y: 120 + Math.random() * 80 },
    prompt: '',
  };
}

export function countGlobalJumpNodes(graph: MultiAgentGraph): number {
  return graph.nodes.filter((n) => n.type === 'global_jump').length;
}
