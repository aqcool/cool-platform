import { RotateCw, X, ArrowLeftRight, Minus } from 'lucide-vue-next';

export interface MenuOption {
  label: string;
  key: string;
  icon?: any;
  disabled?: boolean;
}

export function getTabsContextMenuOptions(
  tabsLength: number,
  currentPath: string,
  homeRedirectPath: string,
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
