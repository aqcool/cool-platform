import { defineStore } from "pinia";
import { ref, computed, shallowRef } from "vue";
import type {
  WorkflowCanvasNode,
  WorkflowCanvasEdge,
  WorkflowDefinition,
  WorkflowNodeFeedback,
} from "../types";
import { definitionToFlow, flowToDefinition } from "../definition";
import { pruneWorkflowNodeReferences, unbindWorkflowConnection } from "../connections";

export const useWorkflowStore = defineStore("workflow", () => {
  // 状态
  const nodes = shallowRef<WorkflowCanvasNode[]>([]);
  const edges = shallowRef<WorkflowCanvasEdge[]>([]);
  const selectedNodeId = ref<string | null>(null);
  const workflowName = ref("未命名工作流");
  const isDirty = ref(false);
  const isRunning = ref(false);
  const currentRunId = ref<string | null>(null);
  const nodeFeedback = shallowRef<Record<string, WorkflowNodeFeedback>>({});

  // 历史记录（撤销/重做）
  // 历史快照必须保持为普通对象；深层 reactive proxy 无法被 structuredClone。
  const history = shallowRef<WorkflowDefinition[]>([]);
  const historyIndex = ref(-1);
  const maxHistorySize = 50;
  const savedSnapshot = ref("");
  let historyScheduled = false;

  // 计算属性
  const selectedNode = computed(() => {
    if (!selectedNodeId.value) return null;
    return nodes.value.find((n) => n.id === selectedNodeId.value) || null;
  });

  const nodeCount = computed(() => nodes.value.length);
  const historyLength = computed(() => history.value.length);
  const canUndo = computed(() => historyIndex.value > 0);
  const canRedo = computed(() => historyIndex.value < history.value.length - 1);

  function cloneDefinition(definition: WorkflowDefinition): WorkflowDefinition {
    // Vue Flow 会把 node.data 的嵌套值转成 reactive proxy，structuredClone
    // 无法复制代理对象；工作流定义本身是 JSON 契约，按 JSON 克隆更准确。
    return JSON.parse(JSON.stringify(definition)) as WorkflowDefinition;
  }

  function serializeDefinition(definition: WorkflowDefinition) {
    return JSON.stringify(definition);
  }

  function syncDirtyState(definition = exportDefinition()) {
    isDirty.value = serializeDefinition(definition) !== savedSnapshot.value;
  }

  // 方法
  function addNode(node: WorkflowCanvasNode) {
    nodes.value = [...nodes.value, node];
    scheduleHistory();
  }

  function removeNode(nodeId: string) {
    nodes.value = nodes.value
      .filter((n) => n.id !== nodeId)
      .map((node) => pruneWorkflowNodeReferences(node, nodeId));
    edges.value = edges.value.filter((e) => e.source !== nodeId && e.target !== nodeId);
    if (selectedNodeId.value === nodeId) {
      selectedNodeId.value = null;
    }
    scheduleHistory();
  }

  function updateNode(nodeId: string, data: Partial<WorkflowCanvasNode>) {
    const index = nodes.value.findIndex((n) => n.id === nodeId);
    if (index !== -1) {
      nodes.value = nodes.value.map((node, nodeIndex) =>
        nodeIndex === index ? { ...node, ...data } : node
      );
      scheduleHistory();
    }
  }

  function addEdge(edge: WorkflowCanvasEdge) {
    edges.value = [...edges.value, edge];
    scheduleHistory();
  }

  function removeEdge(edgeId: string) {
    const edge = edges.value.find((e) => e.id === edgeId);
    if (edge) {
      const bindingUpdate = unbindWorkflowConnection(nodes.value, edge);
      if (bindingUpdate) {
        nodes.value = nodes.value.map((node) =>
          node.id === bindingUpdate.nodeId ? { ...node, data: bindingUpdate.data } : node
        );
      }
    }
    edges.value = edges.value.filter((e) => e.id !== edgeId);
    scheduleHistory();
  }

  function replaceNodes(nextNodes: WorkflowCanvasNode[]) {
    nodes.value = nextNodes;
    scheduleHistory();
  }

  function selectNode(nodeId: string | null) {
    selectedNodeId.value = nodeId;
  }

  function setWorkflowName(name: string) {
    workflowName.value = name;
  }

  function loadDefinition(definition: WorkflowDefinition) {
    const snapshot = cloneDefinition(definition);
    const flow = definitionToFlow(snapshot);
    nodes.value = flow.nodes as WorkflowCanvasNode[];
    edges.value = flow.edges as WorkflowCanvasEdge[];
    selectedNodeId.value = null;
    nodeFeedback.value = {};
    savedSnapshot.value = serializeDefinition(exportDefinition());
    isDirty.value = false;
    history.value = [cloneDefinition(exportDefinition())];
    historyIndex.value = 0;
  }

  function exportDefinition(): WorkflowDefinition {
    return flowToDefinition(nodes.value, edges.value);
  }

  // 历史记录管理
  function saveHistory() {
    const definition = exportDefinition();
    const serialized = serializeDefinition(definition);
    const current = history.value[historyIndex.value];
    if (current && serializeDefinition(current) === serialized) {
      syncDirtyState(definition);
      return;
    }
    history.value = history.value.slice(0, historyIndex.value + 1);
    history.value.push(cloneDefinition(definition));
    if (history.value.length > maxHistorySize) {
      history.value.shift();
    }
    historyIndex.value = history.value.length - 1;
    syncDirtyState(definition);
  }

  function scheduleHistory() {
    isDirty.value = true;
    if (historyScheduled) return;
    historyScheduled = true;
    queueMicrotask(() => {
      historyScheduled = false;
      saveHistory();
    });
  }

  function commitHistory() {
    historyScheduled = false;
    saveHistory();
  }

  function applyHistorySnapshot(definition: WorkflowDefinition) {
    const selectedId = selectedNodeId.value;
    const flow = definitionToFlow(cloneDefinition(definition));
    nodes.value = flow.nodes as WorkflowCanvasNode[];
    edges.value = flow.edges as WorkflowCanvasEdge[];
    selectedNodeId.value =
      selectedId && nodes.value.some((node) => node.id === selectedId) ? selectedId : null;
    syncDirtyState(definition);
  }

  function undo() {
    if (historyScheduled) commitHistory();
    if (canUndo.value) {
      historyIndex.value--;
      applyHistorySnapshot(history.value[historyIndex.value]);
    }
  }

  function redo() {
    if (historyScheduled) commitHistory();
    if (canRedo.value) {
      historyIndex.value++;
      applyHistorySnapshot(history.value[historyIndex.value]);
    }
  }

  function markSaved() {
    if (historyScheduled) commitHistory();
    savedSnapshot.value = serializeDefinition(exportDefinition());
    isDirty.value = false;
  }

  function replaceValidationFeedback(messages: Record<string, string>) {
    const next: Record<string, WorkflowNodeFeedback> = {};
    const nodeIDs = new Set(nodes.value.map((node) => node.id));
    for (const nodeID of nodeIDs) {
      const previous = nodeFeedback.value[nodeID] || {};
      const validationMessage = messages[nodeID];
      const feedback = { ...previous, validationMessage };
      if (
        feedback.validationMessage ||
        feedback.runState ||
        feedback.durationMs ||
        feedback.error
      ) {
        next[nodeID] = feedback;
      }
    }
    nodeFeedback.value = next;
  }

  function setNodeRunFeedback(nodeId: string, feedback: WorkflowNodeFeedback) {
    nodeFeedback.value = {
      ...nodeFeedback.value,
      [nodeId]: {
        ...nodeFeedback.value[nodeId],
        ...feedback,
      },
    };
  }

  function clearRunFeedback() {
    const next: Record<string, WorkflowNodeFeedback> = {};
    for (const [nodeId, feedback] of Object.entries(nodeFeedback.value)) {
      if (feedback.validationMessage) {
        next[nodeId] = { validationMessage: feedback.validationMessage };
      }
    }
    nodeFeedback.value = next;
  }

  return {
    nodes,
    edges,
    selectedNodeId,
    selectedNode,
    workflowName,
    isDirty,
    isRunning,
    currentRunId,
    nodeFeedback,
    historyIndex,
    historyLength,
    nodeCount,
    addNode,
    removeNode,
    updateNode,
    replaceNodes,
    addEdge,
    removeEdge,
    selectNode,
    setWorkflowName,
    loadDefinition,
    exportDefinition,
    undo,
    redo,
    canUndo,
    canRedo,
    commitHistory,
    markSaved,
    replaceValidationFeedback,
    setNodeRunFeedback,
    clearRunFeedback,
  };
});
