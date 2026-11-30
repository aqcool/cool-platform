import { ref, computed } from 'vue';
import { RotateCw, X, ArrowLeftRight, Minus } from 'lucide-vue-next';

export interface MenuOption {
  label: string;
  key: string;
  icon?: any;
  disabled?: boolean;
}

export function useTabsContextMenu() {
  const dropdownX = ref(0);
  const dropdownY = ref(0);
  const showContextMenu = ref(false);
  const contextMenuOptions = ref<MenuOption[]>([]);

  /**
   * 获取右键菜单选项
   */
  function getContextMenuOptions(
    tabsLength: number,
    currentPath: string,
    homeRedirectPath: string
  ): MenuOption[] {
    const isDisabled = tabsLength <= 1;
    const isHome = homeRedirectPath === currentPath;
    
    return [
      {
        label: '刷新当前',
        key: '1',
        icon: RotateCw,
      },
      {
        label: '关闭当前',
        key: '2',
        disabled: isHome || isDisabled,
        icon: X,
      },
      {
        label: '关闭其他',
        key: '3',
        disabled: isDisabled,
        icon: ArrowLeftRight,
      },
      {
        label: '关闭全部',
        key: '4',
        disabled: isDisabled,
        icon: Minus,
      },
    ];
  }

  /**
   * 处理右键菜单显示
   */
  function handleContextMenu(
    e: MouseEvent,
    tabsLength: number,
    currentPath: string,
    homeRedirectPath: string
  ): void {
    e.preventDefault();
    e.stopPropagation();
    dropdownX.value = e.clientX;
    dropdownY.value = e.clientY;
    contextMenuOptions.value = getContextMenuOptions(tabsLength, currentPath, homeRedirectPath);
    showContextMenu.value = true;
  }

  /**
   * 关闭右键菜单
   */
  function closeContextMenu(): void {
    showContextMenu.value = false;
  }

  return {
    dropdownX,
    dropdownY,
    showContextMenu,
    contextMenuOptions,
    handleContextMenu,
    closeContextMenu,
    getContextMenuOptions,
  };
}
