import type { Connection } from "@vue-flow/core";
import { resolveWorkflowNodePresentation, type WorkflowPortPresentation } from "./presentation";
import {
  cloneInputBindings,
  cloneInputSegments,
  renderTemplateSegments,
  templateSegmentReferences,
} from "./template-segments";
import type {
  WorkflowCanvasData,
  WorkflowCanvasEdge,
  WorkflowCanvasNode,
  WorkflowInputBindings,
  WorkflowInputSegments,
  WorkflowTemplateSegment,
  WorkflowVariableReference,
} from "./types";

export function resolveWorkflowPort(
  node: WorkflowCanvasNode,
  direction: "source" | "target",
  handleId?: string | null
): WorkflowPortPresentation | undefined {
  if (!node.data) return undefined;
  const presentation = resolveWorkflowNodePresentation(node.data);
  const ports = direction === "source" ? presentation.outputs : presentation.inputs;
  if (handleId) return ports.find((port) => port.id === handleId);
  return ports.length === 1 ? ports[0] : undefined;
}

function compatible(source?: WorkflowPortPresentation, target?: WorkflowPortPresentation) {
  if (!source || !target) return true;
  if (source.dataType === "control" || target.dataType === "control") return true;
  if (source.dataType === "any" || target.dataType === "any") return true;
  return source.dataType === target.dataType;
}

export function validateWorkflowConnection(
  nodes: WorkflowCanvasNode[],
  edges: WorkflowCanvasEdge[],
  connection: Connection,
  options: { allowExisting?: boolean } = {}
) {
  if (!connection.source || !connection.target) {
    return { valid: false, message: "连接缺少起点或终点" };
  }
  if (connection.source === connection.target) {
    return { valid: false, message: "节点不能连接到自身" };
  }

  const sourceNode = nodes.find((node) => node.id === connection.source);
  const targetNode = nodes.find((node) => node.id === connection.target);
  if (!sourceNode || !targetNode) return { valid: false, message: "连接节点不存在" };
  if (sourceNode.data?.runtime_type === "end") {
    return { valid: false, message: "结束节点不能继续向外连接" };
  }
  if (targetNode.data?.runtime_type === "start") {
    return { valid: false, message: "开始节点不能接收入边" };
  }

  if (!options.allowExisting) {
    const duplicated = edges.some(
      (edge) =>
        edge.source === connection.source &&
        edge.target === connection.target &&
        (edge.sourceHandle || null) === (connection.sourceHandle || null) &&
        (edge.targetHandle || null) === (connection.targetHandle || null)
    );
    if (duplicated) return { valid: false, message: "该连接已存在" };
  }

  const sourcePort = resolveWorkflowPort(sourceNode, "source", connection.sourceHandle);
  const targetPort = resolveWorkflowPort(targetNode, "target", connection.targetHandle);
  if (!compatible(sourcePort, targetPort)) {
    return {
      valid: false,
      message: `${sourcePort?.dataType || "未知"} 不能连接到 ${targetPort?.dataType || "未知"}`,
    };
  }
  return { valid: true, message: "" };
}

export interface WorkflowConnectionBindingUpdate {
  nodeId: string;
  data: WorkflowCanvasData;
}

export function bindWorkflowConnection(
  nodes: WorkflowCanvasNode[],
  connection: Connection
): WorkflowConnectionBindingUpdate | undefined {
  const sourceNode = nodes.find((node) => node.id === connection.source);
  const targetNode = nodes.find((node) => node.id === connection.target);
  if (!sourceNode?.data || !targetNode?.data) return undefined;
  const sourcePort = resolveWorkflowPort(sourceNode, "source", connection.sourceHandle);
  const targetPort = resolveWorkflowPort(targetNode, "target", connection.targetHandle);
  if (
    !sourcePort?.id ||
    sourcePort.dataType === "control" ||
    !targetPort?.bindingField ||
    targetPort.dataType === "control"
  ) {
    return undefined;
  }

  const reference: WorkflowVariableReference = {
    source_node_id: sourceNode.id,
    source_port_id: sourcePort.id,
    display_name: sourcePort.variable,
    data_type: sourcePort.dataType,
  };
  const field = targetPort.bindingField;
  const data = cloneWorkflowData(targetNode.data);
  const inputBindings = cloneInputBindings(
    data.input_bindings as WorkflowInputBindings | undefined
  );
  const current = inputBindings[field] || [];
  const nextReferences = targetPort.multiple
    ? uniqueReferences([...current, reference])
    : [reference];
  inputBindings[field] = nextReferences;
  data.input_bindings = inputBindings;

  if (targetPort.bindingMode === "template") {
    const inputSegments = cloneInputSegments(
      data.input_segments as WorkflowInputSegments | undefined
    );
    const currentSegments = inputSegments[field] || [];
    const nextSegments = targetPort.multiple
      ? appendReferenceSegment(currentSegments, reference)
      : [{ kind: "reference", reference } satisfies WorkflowTemplateSegment];
    inputSegments[field] = nextSegments;
    data.input_segments = inputSegments;
    setWorkflowDataField(data, field, renderTemplateSegments(nextSegments));
  } else {
    setWorkflowDataField(
      data,
      field,
      targetPort.multiple ? nextReferences.map((item) => item.display_name) : reference.display_name
    );
  }
  return { nodeId: targetNode.id, data };
}

export function unbindWorkflowConnection(
  nodes: WorkflowCanvasNode[],
  edge: WorkflowCanvasEdge
): WorkflowConnectionBindingUpdate | undefined {
  const targetNode = nodes.find((node) => node.id === edge.target);
  if (!targetNode?.data) return undefined;
  const targetPort = resolveWorkflowPort(targetNode, "target", edge.targetHandle);
  const field = targetPort?.bindingField;
  if (!field || !edge.source || !edge.sourceHandle) return undefined;

  const data = cloneWorkflowData(targetNode.data);
  const inputBindings = cloneInputBindings(
    data.input_bindings as WorkflowInputBindings | undefined
  );
  const nextReferences = (inputBindings[field] || []).filter(
    (reference) =>
      reference.source_node_id !== edge.source || reference.source_port_id !== edge.sourceHandle
  );
  if (nextReferences.length) inputBindings[field] = nextReferences;
  else delete inputBindings[field];
  data.input_bindings = inputBindings;

  if (targetPort?.bindingMode === "template") {
    const inputSegments = cloneInputSegments(
      data.input_segments as WorkflowInputSegments | undefined
    );
    const nextSegments = (inputSegments[field] || []).filter(
      (segment) =>
        segment.kind !== "reference" ||
        segment.reference.source_node_id !== edge.source ||
        segment.reference.source_port_id !== edge.sourceHandle
    );
    if (nextSegments.length) inputSegments[field] = nextSegments;
    else delete inputSegments[field];
    data.input_segments = inputSegments;
    setWorkflowDataField(data, field, renderTemplateSegments(nextSegments));
  } else {
    setWorkflowDataField(
      data,
      field,
      targetPort?.multiple
        ? nextReferences.map((reference) => reference.display_name)
        : nextReferences[0]?.display_name || ""
    );
  }
  return { nodeId: targetNode.id, data };
}

export function pruneWorkflowNodeReferences(
  node: WorkflowCanvasNode,
  sourceNodeId: string
): WorkflowCanvasNode {
  if (!node.data || node.id === sourceNodeId) return node;

  const data = cloneWorkflowData(node.data);
  const inputBindings = cloneInputBindings(
    data.input_bindings as WorkflowInputBindings | undefined
  );
  const inputSegments = cloneInputSegments(
    data.input_segments as WorkflowInputSegments | undefined
  );
  const fields = new Set([...Object.keys(inputBindings), ...Object.keys(inputSegments)]);
  const ports = resolveWorkflowNodePresentation(data).inputs;
  let changed = false;

  for (const field of fields) {
    const currentReferences = inputBindings[field] || [];
    const nextReferences = currentReferences.filter(
      (reference) => reference.source_node_id !== sourceNodeId
    );
    const currentSegments = inputSegments[field] || [];
    const nextSegments = currentSegments.filter(
      (segment) => segment.kind !== "reference" || segment.reference.source_node_id !== sourceNodeId
    );
    const referencesChanged = nextReferences.length !== currentReferences.length;
    const segmentsChanged = nextSegments.length !== currentSegments.length;
    if (!referencesChanged && !segmentsChanged) continue;

    changed = true;
    if (nextReferences.length) inputBindings[field] = nextReferences;
    else delete inputBindings[field];
    if (nextSegments.length) inputSegments[field] = nextSegments;
    else delete inputSegments[field];

    const targetPort = ports.find((port) => port.bindingField === field);
    if (currentSegments.length || targetPort?.bindingMode === "template") {
      setWorkflowDataField(data, field, renderTemplateSegments(nextSegments));
    } else {
      setWorkflowDataField(
        data,
        field,
        targetPort?.multiple
          ? nextReferences.map((reference) => reference.display_name)
          : nextReferences[0]?.display_name || ""
      );
    }
  }

  if (!changed) return node;
  data.input_bindings = inputBindings;
  data.input_segments = inputSegments;
  return { ...node, data };
}

function appendReferenceSegment(
  segments: WorkflowTemplateSegment[],
  reference: WorkflowVariableReference
): WorkflowTemplateSegment[] {
  const key = stableReferenceKey(reference);
  if (templateSegmentReferences(segments).some((item) => stableReferenceKey(item) === key)) {
    return segments;
  }
  return [...segments, { kind: "reference", reference }];
}

function uniqueReferences(references: WorkflowVariableReference[]): WorkflowVariableReference[] {
  const seen = new Set<string>();
  return references.filter((reference) => {
    const key = stableReferenceKey(reference);
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

function stableReferenceKey(reference: WorkflowVariableReference) {
  return `${reference.source_node_id}:${reference.source_port_id}`;
}

function cloneWorkflowData(data: WorkflowCanvasData): WorkflowCanvasData {
  return JSON.parse(JSON.stringify(data)) as WorkflowCanvasData;
}

function setWorkflowDataField(data: WorkflowCanvasData, field: string, value: unknown) {
  const parts = field.split(/[.[\]]/).filter(Boolean);
  if (!parts.length) return;
  let current: Record<string, unknown> | unknown[] = data;
  for (let index = 0; index < parts.length - 1; index++) {
    const part = parts[index]!;
    const nextPart = parts[index + 1]!;
    if (Array.isArray(current)) {
      const numericIndex = /^\d+$/.test(part) ? Number(part) : -1;
      let arrayIndex = numericIndex;
      if (arrayIndex < 0) {
        arrayIndex = current.findIndex(
          (item) =>
            Boolean(item && typeof item === "object") &&
            String((item as Record<string, unknown>).id || "") === part
        );
      }
      if (arrayIndex < 0) {
        current.push(
          nextPart === "source_variable"
            ? {
                id: part,
                target_variable: "result",
                source_variable: "",
                expression: "",
              }
            : { id: part }
        );
        arrayIndex = current.length - 1;
      }
      if (!current[arrayIndex] || typeof current[arrayIndex] !== "object") {
        current[arrayIndex] = /^\d+$/.test(nextPart) ? [] : {};
      }
      current = current[arrayIndex] as Record<string, unknown> | unknown[];
      continue;
    }
    if (!current[part] || typeof current[part] !== "object") {
      current[part] = /^\d+$/.test(nextPart) ? [] : {};
    }
    current = current[part] as Record<string, unknown> | unknown[];
  }
  const last = parts.at(-1)!;
  if (Array.isArray(current)) {
    if (/^\d+$/.test(last)) {
      current[Number(last)] = value;
      return;
    }
    let arrayIndex = current.findIndex(
      (item) =>
        Boolean(item && typeof item === "object") &&
        String((item as Record<string, unknown>).id || "") === last
    );
    if (arrayIndex < 0) {
      current.push({
        id: last,
        ...(last === "aggregate-input-1" ? { key: "item_1" } : {}),
        source: value,
      });
      return;
    }
    const entry = current[arrayIndex];
    current[arrayIndex] =
      entry && typeof entry === "object" ? { ...entry, source: value } : { id: last, source: value };
    return;
  }
  current[last] = value;
}
