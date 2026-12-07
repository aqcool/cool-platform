import type { Edge, Node } from '@vue-flow/core';
import {
  START_NODE_ID,
  type MultiAgentEdge,
  type MultiAgentGraph,
  type MultiAgentGraphNode,
  type MultiAgentPosition,
} from './types';

export interface MultiAgentFlowData extends Record<string, unknown> {
  nodeType: 'start' | MultiAgentGraphNode['type'];
  graphNode?: MultiAgentGraphNode;
}

export type MultiAgentFlowNode = Node<MultiAgentFlowData>;
export type MultiAgentFlowEdge = Edge;

const START_POSITION = { x: 80, y: 160 };

export function graphToFlow(graph: MultiAgentGraph): {
  nodes: MultiAgentFlowNode[];
  edges: MultiAgentFlowEdge[];
} {
  const nodes: MultiAgentFlowNode[] = [
    {
      id: START_NODE_ID,
      type: 'multiAgentNode',
      position: START_POSITION,
      draggable: false,
      selectable: false,
      data: { nodeType: 'start' },
    },
    ...graph.nodes.map((node) => ({
      id: node.id,
      type: 'multiAgentNode',
      position: { ...node.position },
      data: { nodeType: node.type, graphNode: node },
    })),
  ];

  const edges: MultiAgentFlowEdge[] = graph.edges.map((edge) => ({
    id: edge.id,
    source: edge.source,
    target: edge.target,
    type: 'smoothstep',
    animated: true,
  }));

  return { nodes, edges };
}

export function flowToGraph(
  flowNodes: MultiAgentFlowNode[],
  flowEdges: MultiAgentFlowEdge[],
  zoom?: number,
): MultiAgentGraph {
  const nodes: MultiAgentGraphNode[] = flowNodes
    .filter((n) => n.id !== START_NODE_ID && n.data?.graphNode)
    .map((n) => ({
      ...(n.data?.graphNode as MultiAgentGraphNode),
      position: { x: n.position.x, y: n.position.y },
    }));

  const edges: MultiAgentEdge[] = flowEdges.map((e) => ({
    id: e.id,
    source: String(e.source),
    target: String(e.target),
  }));

  return { version: 1, nodes, edges, zoom };
}

export function defaultDropPosition(
  screenToFlow: ((pos: { x: number; y: number }) => MultiAgentPosition) | undefined,
  clientX: number,
  clientY: number,
): MultiAgentPosition {
  return screenToFlow?.({ x: clientX, y: clientY }) ?? { x: 280, y: 160 };
}

export function connectStartToFirstAgent(
  graph: MultiAgentGraph,
  newNodeId: string,
): MultiAgentGraph {
  const edges = [...graph.edges];
  if (graph.nodes.length === 0) {
    edges.push({
      id: `edge_start_${newNodeId}`,
      source: START_NODE_ID,
      target: newNodeId,
    });
  }
  return { ...graph, edges };
}
