import { defineStore } from 'pinia';
import type { RouteRecordRaw } from 'vue-router';
import { consoleRoutes } from '@/router/console';
import { usePermission } from '@/composables/usePermission';

export interface IAsyncRouteState {
  keepAliveComponents: string[];
}

export const useAsyncRouteStore = defineStore('app-routes', {
  state: (): IAsyncRouteState => ({ keepAliveComponents: [] }),
  getters: {
    getMenus(): RouteRecordRaw[] {
      const { canAccessRoute } = usePermission();
      return consoleRoutes.flatMap((group) => {
        if (group.meta?.hidden || !canAccessRoute(group.meta)) return [];
        const children = group.children?.filter(
          (child) => !child.meta?.hidden && canAccessRoute(child.meta)
        );
        return children?.length ? [{ ...group, children }] : [];
      });
    },
  },
  actions: {
    setKeepAliveComponents(names: string[]) {
      this.keepAliveComponents = names;
    },
  },
});

export const useAsyncRouteStoreWidthOut = useAsyncRouteStore;
