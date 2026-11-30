/**
 * @file useMenuState.ts
 * @description 该文件用于集中管理编辑器中各类浮动菜单（如斜杠菜单、AI 对话框、表格菜单等）的显示状态和位置信息。
 * 它通过 `useMenuState` 组合式函数提供了一系列响应式变量（如 visible、position）以及统一隐藏所有菜单的方法，
 * 确保菜单交互逻辑的统一和状态同步。
 */
import { ref } from 'vue';

export function useMenuState() {
  const forceHideBubbleMenu = ref(false);
  const dragMenuVisible = ref(false);
  const isDragging = ref(false);
  const slashMenuVisible = ref(false);
  const tableMenuVisible = ref(false);
  const aiBoxVisible = ref(false);

  const aiBoxPosition = ref({ top: 0, left: 0 });
  const slashMenuPosition = ref({ top: 0, left: 0 });
  const tableMenuPosition = ref({ top: 0, left: 0 });
  const aiBoxSelectionRect = ref({
    top: 0,
    bottom: 0,
    left: 0,
    right: 0,
    height: 0,
    width: 0,
  });

  function hideAllMenus() {
    slashMenuVisible.value = false;
    tableMenuVisible.value = false;
    aiBoxVisible.value = false;
    dragMenuVisible.value = false;
  }

  return {
    forceHideBubbleMenu,
    dragMenuVisible,
    isDragging,
    slashMenuVisible,
    tableMenuVisible,
    aiBoxVisible,
    aiBoxPosition,
    slashMenuPosition,
    tableMenuPosition,
    aiBoxSelectionRect,
    hideAllMenus,
  };
}
