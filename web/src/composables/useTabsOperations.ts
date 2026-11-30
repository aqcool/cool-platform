import { toast } from 'vue-sonner';
import { computed, unref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { RotateCw, X, ArrowLeftRight, Minus } from 'lucide-vue-next';
import { useTabsViewStore } from '@/store/modules/tabsView';
import { useAsyncRouteStore } from '@/store/modules/asyncRoute';
import { PageEnum } from '@/enums/pageEnum';
import type { RouteItem } from '@/store/modules/tabsView';

function getSimpleRoute(routeValue: any): RouteItem {
  const { fullPath, hash, meta, name, params, path, query } = routeValue;
  return { fullPath, hash, meta, name, params, path, query };
}

export function useTabsOperations() {
  const route = useRoute();
  const router = useRouter();
  const tabsViewStore = useTabsViewStore();
  const asyncRouteStore = useAsyncRouteStore();

  const tabsList = computed(() => tabsViewStore.tabsList);

  /**
   * 移除 keep-alive 组件名称
   */
  function getKeepAliveCompName(targetRoute: RouteItem): string | undefined {
    if (!(targetRoute.meta as { keepAlive?: boolean })?.keepAlive) return;
    const matched = router.resolve(targetRoute.fullPath).matched;
    let record = matched.at(-1);
    for (let index = matched.length - 1; index >= 0; index -= 1) {
      if (matched[index].name === targetRoute.name) {
        record = matched[index];
        break;
      }
    }
    const component = record?.components?.default as { name?: string; __name?: string } | undefined;
    return component?.name || component?.__name;
  }

  function delKeepAliveCompName(targetRoute: RouteItem = getSimpleRoute(route)): void {
    const name = getKeepAliveCompName(targetRoute);
    if (!name) return;
    asyncRouteStore.setKeepAliveComponents(
      asyncRouteStore.keepAliveComponents.filter((item) => item !== name)
    );
  }

  function delKeepAliveCompNames(targetRoutes: RouteItem[]): void {
    const names = new Set(targetRoutes.map(getKeepAliveCompName).filter(Boolean));
    if (!names.size) return;
    asyncRouteStore.setKeepAliveComponents(
      asyncRouteStore.keepAliveComponents.filter((item) => !names.has(item))
    );
  }

  /**
   * 关闭当前标签页
   */
  function removeTab(
    targetRoute: RouteItem,
    activeKey: string,
    updateActiveKey: (key: string) => void
  ): boolean {
    if (tabsList.value.length === 1) {
      toast.warning('这已经是最后一页，不能再关闭了！');
      return false;
    }

    delKeepAliveCompName(targetRoute);
    tabsViewStore.closeCurrentTab(targetRoute);

    // 如果关闭的是当前页
    if (activeKey === targetRoute.fullPath) {
      const currentRoute = tabsList.value[Math.max(0, tabsList.value.length - 1)];
      updateActiveKey(currentRoute.fullPath);
      router.push(currentRoute);
    }
    return true;
  }

  /**
   * 刷新页面
   */
  function reloadPage(): void {
    delKeepAliveCompName();
    const full = unref(route);
    router.push({
      path: '/redirect' + full.path,
      query: full.query,
    });
  }

  /**
   * 关闭左侧标签页
   */
  function closeLeft(targetRoute: RouteItem, updateActiveKey: (key: string) => void): void {
    const index = tabsList.value.findIndex((item) => item.fullPath === targetRoute.fullPath);
    delKeepAliveCompNames(
      tabsList.value.filter((item, itemIndex) => itemIndex < index && !item.meta?.affix)
    );
    tabsViewStore.closeLeftTabs(targetRoute);
    updateActiveKey(targetRoute.fullPath);
    router.replace(targetRoute.fullPath);
  }

  /**
   * 关闭右侧标签页
   */
  function closeRight(targetRoute: RouteItem, updateActiveKey: (key: string) => void): void {
    const index = tabsList.value.findIndex((item) => item.fullPath === targetRoute.fullPath);
    delKeepAliveCompNames(
      tabsList.value.filter((item, itemIndex) => itemIndex > index && !item.meta?.affix)
    );
    tabsViewStore.closeRightTabs(targetRoute);
    updateActiveKey(targetRoute.fullPath);
    router.replace(targetRoute.fullPath);
  }

  /**
   * 关闭其他标签页
   */
  function closeOther(targetRoute: RouteItem, updateActiveKey: (key: string) => void): void {
    delKeepAliveCompNames(
      tabsList.value.filter((item) => item.fullPath !== targetRoute.fullPath && !item.meta?.affix)
    );
    tabsViewStore.closeOtherTabs(targetRoute);
    updateActiveKey(targetRoute.fullPath);
    router.replace(targetRoute.fullPath);
  }

  /**
   * 关闭全部标签页
   */
  function closeAll(): void {
    delKeepAliveCompNames(tabsList.value.filter((item) => !item.meta?.affix));
    tabsViewStore.closeAllTabs();
    router.replace(PageEnum.BASE_HOME);
  }

  /**
   * 处理标签操作
   */
  function handleTabOperation(
    key: string,
    targetRoute: RouteItem,
    activeKey: string,
    updateActiveKey: (key: string) => void
  ): void {
    switch (key) {
      case '1': // 刷新
        reloadPage();
        break;
      case '2': // 关闭当前
        removeTab(targetRoute, activeKey, updateActiveKey);
        break;
      case '3': // 关闭其他
        closeOther(targetRoute, updateActiveKey);
        break;
      case '4': // 关闭全部
        closeAll();
        break;
    }
  }

  /**
   * 获取下拉菜单选项
   */
  const dropdownMenuOptions = computed(() => {
    const isDisabled = unref(tabsList).length <= 1;
    const isHome = PageEnum.BASE_HOME_REDIRECT === route.path;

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
  });

  return {
    tabsList,
    getSimpleRoute,
    delKeepAliveCompName,
    removeTab,
    reloadPage,
    closeLeft,
    closeRight,
    closeOther,
    closeAll,
    handleTabOperation,
    dropdownMenuOptions,
  };
}
