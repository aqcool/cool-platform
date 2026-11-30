import { useWorkflowStore } from '../stores/workflow';
import type { WorkflowCanvasNode, RuntimeNodeType } from '../types';
import { NODE_REGISTRY } from '../registry';

/**
 * 工作流状态管理 composable
 */
export function useWorkflowState() {
  const store = useWorkflowStore();

  /**
   * 创建新节点
   */
  function createNode(
    type: RuntimeNodeType,
    position: { x: number; y: number }
  ): WorkflowCanvasNode {
    const registryItem = NODE_REGISTRY.find(r => r.type === type);
    if (!registryItem) {
      throw new Error(`Unknown node type: ${type}`);
    }

    const nodeId = `node-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`;
    
    return {
      id: nodeId,
      type: 'workflowNode',
      position,
      data: {
        runtime_type: type,
        title: registryItem.title,
        description: registryItem.description,
        ...registryItem.defaultData
      }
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
    const node = store.nodes.find(n => n.id === nodeId);
    if (!node) return;

    const patch: Partial<WorkflowCanvasNode> = {
      data: { ...node.data, ...data },
    };

    if ('parent_id' in data) {
      const parentId = typeof data.parent_id === 'string' ? data.parent_id : '';
      if (parentId) {
        patch.parentNode = parentId;
        patch.extent = 'parent';
      } else {
        patch.parentNode = undefined;
        patch.extent = undefined;
      }
    }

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
    canUndo: store.canUndo,
    canRedo: store.canRedo
  };
}
