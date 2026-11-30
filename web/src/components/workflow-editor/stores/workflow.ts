import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { WorkflowCanvasNode, WorkflowCanvasEdge, WorkflowDefinition } from '../types';
import { definitionToFlow } from '../definition';

export const useWorkflowStore = defineStore('workflow', () => {
  // 状态
  const nodes = ref<WorkflowCanvasNode[]>([]);
  const edges = ref<WorkflowCanvasEdge[]>([]);
  const selectedNodeId = ref<string | null>(null);
  const workflowName = ref('未命名工作流');
  const isDirty = ref(false);
  const isRunning = ref(false);
  const currentRunId = ref<string | null>(null);

  // 历史记录（撤销/重做）
  const history = ref<WorkflowDefinition[]>([]);
  const historyIndex = ref(-1);
  const maxHistorySize = 50;

  // 计算属性
  const selectedNode = computed(() => {
    if (!selectedNodeId.value) return null;
    return nodes.value.find(n => n.id === selectedNodeId.value) || null;
  });

  const nodeCount = computed(() => nodes.value.length);

  // 方法
  function addNode(node: WorkflowCanvasNode) {
    nodes.value.push(node);
    saveHistory();
    isDirty.value = true;
  }

  function removeNode(nodeId: string) {
    nodes.value = nodes.value.filter(n => n.id !== nodeId);
    edges.value = edges.value.filter(e => e.source !== nodeId && e.target !== nodeId);
    if (selectedNodeId.value === nodeId) {
      selectedNodeId.value = null;
    }
    saveHistory();
    isDirty.value = true;
  }

  function updateNode(nodeId: string, data: Partial<WorkflowCanvasNode>) {
    const index = nodes.value.findIndex(n => n.id === nodeId);
    if (index !== -1) {
      nodes.value[index] = { ...nodes.value[index], ...data };
      saveHistory();
      isDirty.value = true;
    }
  }

  function addEdge(edge: WorkflowCanvasEdge) {
    edges.value.push(edge);
    saveHistory();
    isDirty.value = true;
  }

  function removeEdge(edgeId: string) {
    edges.value = edges.value.filter(e => e.id !== edgeId);
    saveHistory();
    isDirty.value = true;
  }

  function selectNode(nodeId: string | null) {
    selectedNodeId.value = nodeId;
  }

  function setWorkflowName(name: string) {
    workflowName.value = name;
  }

  function loadDefinition(definition: WorkflowDefinition) {
    const flow = definitionToFlow(definition);
    nodes.value = flow.nodes as typeof nodes.value;
    edges.value = flow.edges as typeof edges.value;
    isDirty.value = false;
    clearHistory();
  }

  function exportDefinition(): WorkflowDefinition {
    return {
      nodes: nodes.value.map(node => ({
        id: node.id,
        type: node.data.runtime_type,
        title: node.data.title,
        data: node.data
      })),
      edges: edges.value.map(edge => {
        const label = edge.sourceHandle || edge.label;
        const result: { source: string; target: string; label?: string } = {
          source: String(edge.source),
          target: String(edge.target),
        };
        if (label) result.label = String(label);
        return result;
      })
    };
  }

  // 历史记录管理
  function saveHistory() {
    const definition = exportDefinition();
    history.value = history.value.slice(0, historyIndex.value + 1);
    history.value.push(definition);
    if (history.value.length > maxHistorySize) {
      history.value.shift();
    }
    historyIndex.value = history.value.length - 1;
  }

  function undo() {
    if (historyIndex.value > 0) {
      historyIndex.value--;
      loadDefinition(history.value[historyIndex.value]);
    }
  }

  function redo() {
    if (historyIndex.value < history.value.length - 1) {
      historyIndex.value++;
      loadDefinition(history.value[historyIndex.value]);
    }
  }

  function clearHistory() {
    history.value = [];
    historyIndex.value = -1;
  }

  function canUndo() {
    return historyIndex.value > 0;
  }

  function canRedo() {
    return historyIndex.value < history.value.length - 1;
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
    nodeCount,
    addNode,
    removeNode,
    updateNode,
    addEdge,
    removeEdge,
    selectNode,
    setWorkflowName,
    loadDefinition,
    exportDefinition,
    undo,
    redo,
    canUndo,
    canRedo
  };
});
