import type { RuntimeNodeType, WorkflowCanvasNode } from './types';

const NODE_WIDTH = 320;
const COMMENT_NODE_WIDTH = 480;
const NODE_GAP = 40;

function estimatedHeight(type?: RuntimeNodeType) {
  if (type === 'llm') return 600;
  if (type === 'agent') return 700;
  if (type === 'start' || type === 'end') return 220;
  if (type === 'comment') return 304;
  if (
    type === 'condition' ||
    type === 'question_classifier' ||
    type === 'loop'
  ) {
    return 400;
  }
  return 380;
}

export function estimatedNodeSize(type?: RuntimeNodeType) {
  return {
    width: type === 'comment' ? COMMENT_NODE_WIDTH : NODE_WIDTH,
    height: estimatedHeight(type),
  };
}

function nodeRect(node: WorkflowCanvasNode) {
  const measured = (
    node as WorkflowCanvasNode & {
      dimensions?: { width?: number; height?: number };
    }
  ).dimensions;
  return {
    x: node.position.x,
    y: node.position.y,
    width:
      Number(measured?.width) ||
      (node.data?.ui_collapsed ? 192 : estimatedNodeSize(node.data?.runtime_type).width),
    height: Number(measured?.height) || estimatedHeight(node.data?.runtime_type),
  };
}

function overlaps(
  left: { x: number; y: number; width: number; height: number },
  right: { x: number; y: number; width: number; height: number }
) {
  return !(
    left.x + left.width + NODE_GAP <= right.x ||
    right.x + right.width + NODE_GAP <= left.x ||
    left.y + left.height + NODE_GAP <= right.y ||
    right.y + right.height + NODE_GAP <= left.y
  );
}

/** Find an empty position near the viewport center and keep new cards from stacking. */
export function findOpenNodePosition(
  nodes: WorkflowCanvasNode[],
  origin: { x: number; y: number },
  type?: RuntimeNodeType
) {
  const { width, height } = estimatedNodeSize(type);
  const stepX = width + NODE_GAP;
  const stepY = height + NODE_GAP;
  const offsets = [{ x: 0, y: 0 }];

  for (let radius = 1; radius <= 4; radius += 1) {
    offsets.push(
      { x: radius * stepX, y: 0 },
      { x: -radius * stepX, y: 0 },
      { x: 0, y: -radius * stepY },
      { x: 0, y: radius * stepY },
      { x: radius * stepX, y: -radius * stepY },
      { x: radius * stepX, y: radius * stepY },
      { x: -radius * stepX, y: -radius * stepY },
      { x: -radius * stepX, y: radius * stepY }
    );
  }

  const occupied = nodes.map(nodeRect);
  for (const offset of offsets) {
    const candidate = {
      x: origin.x + offset.x,
      y: origin.y + offset.y,
      width,
      height,
    };
    if (!occupied.some((rect) => overlaps(candidate, rect))) {
      return { x: candidate.x, y: candidate.y };
    }
  }

  return { x: origin.x, y: origin.y + (nodes.length + 1) * stepY };
}
