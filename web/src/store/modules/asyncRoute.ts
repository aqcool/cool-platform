import { toRaw } from 'vue';
import { defineStore } from 'pinia';
import { RouteRecordRaw } from 'vue-router';
import { constantRouter } from '@/router';
import { generatorDynamicRouter } from '@/router/generator-routers';
import { useConfirm } from '@/composables/useConfirm';

export interface IAsyncRouteState {
  menus: RouteRecordRaw[];
  routers: any[];
  addRouters: any[];
  keepAliveComponents: string[];
  isDynamicAddedRoute: boolean;
}

export const useAsyncRouteStore = defineStore('app-async-route', {
  state: (): IAsyncRouteState => ({
    menus: [],
    routers: constantRouter,
    addRouters: [],
    keepAliveComponents: [],
    // Whether the route has been dynamically added
    isDynamicAddedRoute: false,
  }),
  getters: {
    getMenus(): RouteRecordRaw[] {
      return this.menus;
    },
    getIsDynamicAddedRoute(): boolean {
      return this.isDynamicAddedRoute;
    },
  },
  actions: {
    getRouters() {
      return toRaw(this.addRouters);
    },
    setDynamicAddedRoute(added: boolean) {
      this.isDynamicAddedRoute = added;
    },
    // 设置动态路由
    setRouters(routers) {
      this.addRouters = routers;
      this.routers = constantRouter.concat(routers);
    },
    setMenus(menus) {
      // 设置动态路由
      this.menus = menus;
    },
    setKeepAliveComponents(compNames) {
      // 设置需要缓存的组件
      this.keepAliveComponents = compNames;
    },
    async generateRoutes(data) {
      let accessedRouters;
      const permissionsList = data.permissions || [];
      const routeFilter = (route) => {
        const { meta } = route;
        const { permissions, ignoreAuth } = meta || {};
        // ignoreAuth 的路由（如登录页）直接放行
        if (ignoreAuth) return true;
        // 无 permissions 字段的路由默认放行（后端已根据权限过滤菜单）
        if (!permissions) return true;
        // 检查用户是否有所需权限
        return permissionsList.some((item) => permissions.includes(item));
      };
      const confirm = useConfirm();
      // 动态获取菜单
      try {
        accessedRouters = await generatorDynamicRouter();
      } catch (error) {
        console.log(error);
        await confirm.info({
          title: '提示',
          content: '获取动态路由失败，管理员请确认是否为角色分配菜单权限？',
          confirmText: '确定',
        });
      }

      accessedRouters = accessedRouters.filter(routeFilter);

      this.setRouters(accessedRouters);
      this.setMenus(accessedRouters);
      return toRaw(accessedRouters);
    },
  },
});

// Need to be used outside the setup
export function useAsyncRouteStoreWidthOut() {
  return useAsyncRouteStore();
}
