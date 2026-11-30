import { ref } from 'vue';
import type { RuntimeNodeType } from '../types';

/**
 * 节点拖拽 composable
 */
export function useNodeDrag() {
  const draggingNodeType = ref<RuntimeNodeType | null>(null);
  const isDragging = ref(false);

  /**
   * 开始拖拽
   */
  function onDragStart(event: DragEvent, type: RuntimeNodeType) {
    if (!event.dataTransfer) return;
    
    draggingNodeType.value = type;
    isDragging.value = true;
    
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('application/node-type', type);
  }

  /**
   * 拖拽结束
   */
  function onDragEnd() {
    draggingNodeType.value = null;
    isDragging.value = false;
  }

  /**
   * 处理画布 drop
   */
  function onDrop(event: DragEvent): RuntimeNodeType | null {
    isDragging.value = false;
    
    if (!event.dataTransfer) return null;
    
    const type = event.dataTransfer.getData('application/node-type') as RuntimeNodeType;
    draggingNodeType.value = null;
    
    return type || null;
  }

  /**
   * 处理 dragover
   */
  function onDragOver(event: DragEvent) {
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = 'move';
    }
  }

  return {
    draggingNodeType,
    isDragging,
    onDragStart,
    onDragEnd,
    onDrop,
    onDragOver
  };
}
