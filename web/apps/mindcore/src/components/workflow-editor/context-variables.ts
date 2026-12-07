import type { WorkflowCanvasEdge, WorkflowCanvasNode, WorkflowVariableReference } from './types';
import { resolveWorkflowNodePresentation, type WorkflowPortDataType } from './presentation';

export interface WorkflowContextVariable {
  variable: string;
  portId: string;
  dataType: WorkflowPortDataType;
  nodeId: string;
  nodeTitle: string;
  outputLabel: string;
  depth: number;
  reference: WorkflowVariableReference;
}

export function collectUpstreamContextVariables(
  currentNodeId: string,
  nodes: WorkflowCanvasNode[],
  edges: WorkflowCanvasEdge[]
): WorkflowContextVariable[] {
  const nodesById = new Map(nodes.map((node) => [node.id, node]));
  const incomingByTarget = new Map<string, WorkflowCanvasEdge[]>();
  for (const edge of edges) {
    const incoming = incomingByTarget.get(String(edge.target)) || [];
    incoming.push(edge);
    incomingByTarget.set(String(edge.target), incoming);
  }

  const queue: Array<{ nodeId: string; depth: number }> = [{ nodeId: currentNodeId, depth: 0 }];
  const visited = new Set([currentNodeId]);
  const candidates: WorkflowContextVariable[] = [];

  const collectNodeOutputs = (sourceId: string, depth: number) => {
    if (visited.has(sourceId)) return false;
    visited.add(sourceId);
    const sourceNode = nodesById.get(sourceId);
    if (!sourceNode?.data) return false;
    for (const output of resolveWorkflowNodePresentation(sourceNode.data).outputs) {
      const variable = String(output.variable || '').trim();
      if (!variable || output.dataType === 'control') continue;
      const portId = String(output.id || `output:${variable}`);
      candidates.push({
        variable,
        portId,
        dataType: output.dataType,
        nodeId: sourceId,
        nodeTitle: sourceNode.data.title || sourceId,
        outputLabel: output.label,
        depth,
        reference: {
          source_node_id: sourceId,
          source_port_id: portId,
          display_name: variable,
          data_type: output.dataType,
        },
      });
    }
    queue.push({ nodeId: sourceId, depth });
    return true;
  };

  for (let index = 0; index < queue.length; index++) {
    const current = queue[index];
    const currentNode = nodesById.get(current.nodeId);
    const parentId = String(
      (currentNode as { parentNode?: string } | undefined)?.parentNode ||
        currentNode?.data?.parent_id ||
        ''
    ).trim();
    if (parentId) collectNodeOutputs(parentId, current.depth + 1);

    for (const edge of incomingByTarget.get(current.nodeId) || []) {
      const sourceId = String(edge.source);
      const depth = current.depth + 1;
      collectNodeOutputs(sourceId, depth);
    }
  }

  candidates.sort((a, b) => a.depth - b.depth || a.nodeTitle.localeCompare(b.nodeTitle));
  const seenReferences = new Set<string>();
  return candidates.filter((item) => {
    const key = `${item.nodeId}:${item.portId}`;
    if (seenReferences.has(key)) return false;
    seenReferences.add(key);
    return true;
  });
}

/**
 * Returns data outputs emitted by the terminal nodes in a loop body. These
 * are intentionally separate from ordinary upstream variables: a While
 * controller consumes this value only after its first body pass, so exposing
 * it as a normal upstream option would create an invalid authoring binding.
 */
export function collectLoopBodyContextVariables(
  loopNodeId: string,
  nodes: WorkflowCanvasNode[],
  edges: WorkflowCanvasEdge[],
): WorkflowContextVariable[] {
  const bodyNodes = nodes.filter(
    (node) => String(node.data?.parent_id || '').trim() === String(loopNodeId),
  );
  if (!bodyNodes.length) return [];
  const bodyIds = new Set(bodyNodes.map((node) => node.id));
  const tails = bodyNodes.filter(
    (node) => !edges.some((edge) => edge.source === node.id && bodyIds.has(String(edge.target))),
  );
  const candidates: WorkflowContextVariable[] = [];
  for (const sourceNode of tails) {
    const sourceData = sourceNode.data;
    if (!sourceData) continue;
    for (const output of resolveWorkflowNodePresentation(sourceData).outputs) {
      const variable = String(output.variable || '').trim();
      if (!variable || output.dataType === 'control') continue;
      const portId = String(output.id || `output:${variable}`);
      candidates.push({
        variable,
        portId,
        dataType: output.dataType,
        nodeId: sourceNode.id,
        nodeTitle: sourceData.title || sourceNode.id,
        outputLabel: output.label,
        depth: 1,
        reference: {
          source_node_id: sourceNode.id,
          source_port_id: portId,
          display_name: variable,
          data_type: output.dataType,
        },
      });
    }
  }
  candidates.sort((a, b) => a.nodeTitle.localeCompare(b.nodeTitle) || a.portId.localeCompare(b.portId));
  const seen = new Set<string>();
  return candidates.filter((item) => {
    const key = `${item.nodeId}:${item.portId}`;
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}
