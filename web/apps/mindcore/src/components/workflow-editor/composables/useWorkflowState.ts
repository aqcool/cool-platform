import { computed } from "vue";
import { useWorkflowStore } from "../stores/workflow";
import type { WorkflowCanvasData, WorkflowCanvasNode, RuntimeNodeType } from "../types";
import { useWorkflowRuntimeContract } from "../runtime-contract";

/**
 * 工作流状态管理 composable
 */
export function useWorkflowState() {
  const store = useWorkflowStore();
  const runtimeContract = useWorkflowRuntimeContract();

  /**
   * 创建新节点
   */
  function createNode(
    type: RuntimeNodeType,
    position: { x: number; y: number }
  ): WorkflowCanvasNode {
    const component = runtimeContract.componentFor(type);
    if (!component) {
      throw new Error(`Unknown workflow component: ${type}`);
    }

    const nodeId = `node-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`;

    return {
      id: nodeId,
      type: "workflowNode",
      position,
      data: {
        ...component.defaultData,
        output_ports: component.outputs.map((output) => ({
          id: `output:${output.name}`,
          display_name: output.display_name,
          data_type: output.data_type,
        })),
        runtime_type: type,
        title: component.title,
        description: component.description,
      } as WorkflowCanvasData,
    };
  }

  /**
   * 添加节点到画布
   */
  function addNodeToCanvas(type: RuntimeNodeType, position: { x: number; y: number }) {
    const node = createNode(type, position);
    store.addNode(node);
    store.selectNode(node.id);
    return node;
  }

  /**
   * 删除节点
   */
  function deleteNode(nodeId: string) {
    store.removeNode(nodeId);
  }

  /**
   * 更新节点数据
   */
  function updateNodeData(nodeId: string, data: Record<string, unknown>) {
    const node = store.nodes.find((n) => n.id === nodeId);
    if (!node) return;

    const currentData = node.data;
    if (!currentData) return;

    const patch: Partial<WorkflowCanvasNode> = {
      data: { ...currentData, ...data } as WorkflowCanvasData,
    };

    store.updateNode(nodeId, patch);
  }

  /**
   * 选中节点
   */
  function selectNode(nodeId: string | null) {
    store.selectNode(nodeId);
  }

  return {
    nodes: store.nodes,
    edges: store.edges,
    selectedNode: store.selectedNode,
    workflowName: store.workflowName,
    isDirty: store.isDirty,
    createNode,
    addNodeToCanvas,
    addEdge: store.addEdge,
    deleteNode,
    updateNodeData,
    selectNode,
    setWorkflowName: store.setWorkflowName,
    loadDefinition: store.loadDefinition,
    exportDefinition: store.exportDefinition,
    undo: store.undo,
    redo: store.redo,
    canUndo: computed(() => store.canUndo),
    canRedo: computed(() => store.canRedo),
  };
}
