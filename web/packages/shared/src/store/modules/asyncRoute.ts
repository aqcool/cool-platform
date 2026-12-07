import { defineStore } from 'pinia';
import type { RouteRecordRaw } from 'vue-router';
import { usePermission } from '../../composables/usePermission';

export interface IAsyncRouteState {
  menuRoutes: RouteRecordRaw[];
  keepAliveComponents: string[];
}

export const useAsyncRouteStore = defineStore('app-routes', {
  state: (): IAsyncRouteState => ({
    menuRoutes: [],
    keepAliveComponents: [],
  }),
  getters: {
    getMenus(): RouteRecordRaw[] {
      const { canAccessRoute } = usePermission();
      return this.menuRoutes.flatMap((group) => {
        if (group.meta?.hidden || !canAccessRoute(group.meta)) return [];
        const children = group.children?.filter(
          (child) => !child.meta?.hidden && canAccessRoute(child.meta)
        );
        return children?.length ? [{ ...group, children }] : [];
      });
    },
  },
  actions: {
    setMenuRoutes(routes: RouteRecordRaw[]) {
      this.menuRoutes = routes;
    },
    setKeepAliveComponents(names: string[]) {
      this.keepAliveComponents = names;
    },
  },
});

export const useAsyncRouteStoreWidthOut = useAsyncRouteStore;
