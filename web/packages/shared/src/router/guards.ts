import { watch } from 'vue';
import type { RouteRecordRaw, Router } from 'vue-router';
import { refreshAccessToken } from '@cool/api/shared/alova';
import type { OidcClient } from '../auth/oidc';
import { usePermission } from '../composables/usePermission';
import { PageEnum } from '../enums/pageEnum';
import { getCurrentLocale, translateRouteTitle } from '../locale/index';
import { useUserStoreWidthOut } from '../store/modules/user';
import { ACCESS_TOKEN, REFRESH_TOKEN } from '../store/mutation-types';
import { storage } from '../utils/storage';

export interface AppRouterGuardsOptions {
  mode: 'idp' | 'oidc-client';
  oidcClient: OidcClient;
  menuRoutes: RouteRecordRaw[];
  loginPath?: string;
}

function clearLocalSession(user: ReturnType<typeof useUserStoreWidthOut>) {
  storage.remove(ACCESS_TOKEN);
  storage.remove(REFRESH_TOKEN);
  user.setUserInfo(null);
  user.setPermissions([]);
}

/**
 * 创建统一路由守卫：
 * - mode='idp'：Platform IdP 应用（带本地 /login 页）
 * - mode='oidc-client'：独立业务应用（未登录直接跳转 Platform OIDC 授权中心）
 */
export function createAppRouterGuards(router: Router, options: AppRouterGuardsOptions) {
  const { mode, oidcClient, menuRoutes, loginPath = PageEnum.BASE_LOGIN } = options;
  const user = useUserStoreWidthOut();
  const { canAccessRoute } = usePermission();

  router.beforeEach(async (to) => {
    (window as any)['$loading']?.start();

    if (mode === 'idp' && to.path === loginPath) {
      oidcClient.rememberReturnPath(to.query.redirect);
      await user.LoadLoginConfig().catch(() => undefined);
      return true;
    }

    if (to.path === oidcClient.callbackPath) {
      try {
        const { tokens, returnPath } = await oidcClient.completeCallback(
          String(to.query.code || ''),
          String(to.query.state || '')
        );
        user.setToken(tokens.access_token, Number(tokens.expires_in));
        user.setRefreshToken(tokens.refresh_token);
        if (returnPath.startsWith('/oauth/authorize')) {
          window.location.replace(returnPath);
          return false;
        }
        const { path, query, hash } = router.resolve(returnPath);
        return { path, query, hash, replace: true };
      } catch (error) {
        to.meta.consoleLoginError = error instanceof Error ? error.message : '登录失败';
        return true;
      }
    }

    if (to.meta.ignoreAuth && !to.meta.requiresAuth) return true;

    const failToAuth = async () => {
      if (mode === 'idp') {
        return { path: loginPath, query: { redirect: to.fullPath }, replace: true };
      }
      await oidcClient.redirectToAuthorize(to.fullPath);
      return false;
    };

    let token: string = storage.get(ACCESS_TOKEN, '');
    if (!token && storage.get(REFRESH_TOKEN)) {
      try {
        token = await refreshAccessToken('');
      } catch {
        return failToAuth();
      }
    }
    if (!token) return failToAuth();

    if (!user.info) {
      try {
        if (!oidcClient.isClientSession(token)) {
          if (mode === 'idp') {
            oidcClient.rememberReturnPath(to.fullPath);
            await oidcClient.authorizeWithLoginToken(token);
          } else {
            clearLocalSession(user);
            await oidcClient.redirectToAuthorize(to.fullPath);
          }
          return false;
        }
        await user.GetInfo();
      } catch {
        clearLocalSession(user);
        return failToAuth();
      }
      await user.LoadLoginConfig().catch(() => undefined);
    }

    const forbidden = { name: PageEnum.ERROR_PAGE_403_NAME, replace: true };
    if (!to.matched.every((record) => canAccessRoute(record.meta))) return forbidden;
    const group = menuRoutes.find((record) => record.name === to.name);
    if (group) {
      const first = group.children?.find(
        (child) => !child.meta?.hidden && canAccessRoute(child.meta)
      );
      return first
        ? { path: first.path, query: to.query, hash: to.hash, replace: true }
        : forbidden;
    }
    return true;
  });

  router.afterEach((to) => {
    const title = translateRouteTitle(to.meta.title as string | undefined, to.name);
    if (title) {
      document.title = title;
    }
    (window as any)['$loading']?.finish();
  });

  watch(getCurrentLocale, () => {
    const cur = router.currentRoute.value;
    const title = translateRouteTitle(cur.meta?.title as string | undefined, cur.name);
    if (title) {
      document.title = title;
    }
  });
}
