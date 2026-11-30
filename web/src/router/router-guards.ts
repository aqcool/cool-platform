import type { RouteRecordRaw } from 'vue-router';
import { Router } from 'vue-router';
import { useUserStoreWidthOut } from '@/store/modules/user';
import { useAsyncRouteStoreWidthOut } from '@/store/modules/asyncRoute';
import { ACCESS_TOKEN } from '@/store/mutation-types';
import { storage } from '@/utils/storage';
import { PageEnum } from '@/enums/pageEnum';
import { ErrorPageRoute } from '@/router/base';
import { jump } from '@/utils/urlUtils';
import { getNowUrl } from '@/utils/urlUtils';

const LOGIN_PATH = PageEnum.BASE_LOGIN;
const whitePathList = new Set([LOGIN_PATH]); // no redirect whitelist

export function createRouterGuards(router: Router) {
  const userStore = useUserStoreWidthOut();
  const asyncRouteStore = useAsyncRouteStoreWidthOut();
  router.beforeEach(async (to, from, next) => {
    const Loading = window['$loading'] || null;
    if (Loading) {
      Loading.start();
    }

    if (from.path === LOGIN_PATH && to.name === 'errorPage') {
      next(PageEnum.BASE_HOME);
      return;
    }

    // Whitelist can be directly entered
    if (whitePathList.has(to.path as PageEnum)) {
      await userStore.LoadLoginConfig();
      next();
      return;
    }

    const token = storage.get(ACCESS_TOKEN);

    if (!token) {
      // You can access without permissions. You need to set the routing meta.ignoreAuth to true
      if (to.meta.ignoreAuth) {
        next();
        return;
      }

      // redirect login page
      const redirectData: {
        path: string;
        replace: boolean;
        query?: Recordable<string>;
      } = {
        path: LOGIN_PATH,
        replace: true,
      };
      if (to.path) {
        redirectData.query = {
          ...redirectData.query,
          redirect: to.path,
        };
      }
      next(redirectData);
      return;
    }

    if (asyncRouteStore.getIsDynamicAddedRoute) {
      next();
      return;
    }

    const redirectPath = (from.query.redirect || to.path) as string;
    // 安全验证：防止开放重定向攻击
    const decodedRedirect = decodeURIComponent(redirectPath);
    // 验证路径必须以 / 开头且不包含 //（防止协议跳转）
    const isValidRedirect = decodedRedirect.startsWith('/') && !decodedRedirect.includes('//');
    const redirect = isValidRedirect ? decodedRedirect : to.path;
    const nextData = {
      path: redirect,
      replace: to.path === redirect,
      query: to.path === redirect ? to.query : undefined,
      hash: to.path === redirect ? to.hash : undefined,
    };

    // 获取用户信息，失败时清除存储并跳转登录页
    let userInfo;
    try {
      userInfo = await userStore.GetInfo();
    } catch (error) {
      // token 无效或过期，清除存储并重新登录
      storage.clear();
      next({ path: LOGIN_PATH, replace: true });
      return;
    }

    await userStore.LoadLoginConfig();

    // 是否允许获取微信openid
    if (userStore.allowWxOpenId()) {
      let path = nextData.path;
      if (path === LOGIN_PATH) {
        path = PageEnum.BASE_HOME_REDIRECT;
      }

      const URI = getNowUrl() + '#' + path;
      jump('/wechat/authorize', { type: 'openId', syncRedirect: URI });
      return;
    }

    await userStore.GetConfig();
    const routes = await asyncRouteStore.generateRoutes(userInfo);

    // 动态添加可访问路由表
    routes.forEach((item) => {
      router.addRoute(item as unknown as RouteRecordRaw);
    });

    //添加404
    const isErrorPage = router.getRoutes().findIndex((item) => item.name === ErrorPageRoute.name);
    if (isErrorPage === -1) {
      router.addRoute(ErrorPageRoute as unknown as RouteRecordRaw);
    }

    asyncRouteStore.setDynamicAddedRoute(true);
    next(nextData);
    if (Loading) {
      Loading.finish();
    }
  });

  router.afterEach((to) => {
    document.title = (to?.meta?.title as string) || document.title;
    const Loading = window['$loading'] || null;
    if (Loading) {
      Loading.finish();
    }
  });
}
