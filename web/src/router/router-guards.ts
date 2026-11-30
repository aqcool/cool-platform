import type { Router } from "vue-router";
import { useUserStoreWidthOut } from "@/store/modules/user";
import { usePermission } from "@/composables/usePermission";
import { ACCESS_TOKEN, REFRESH_TOKEN } from "@/store/mutation-types";
import { storage } from "@/utils/storage";
import { refreshAccessToken } from "@/api/shared/alova";
import { PageEnum } from "@/enums/pageEnum";
import { consoleRoutes } from "./console";
import {
  authorizeConsole,
  completeConsoleLogin,
  consoleCallbackPath,
  isConsoleSession,
  rememberConsoleReturnPath,
} from "./console-login";

export function createRouterGuards(router: Router) {
  const user = useUserStoreWidthOut();
  const { canAccessRoute } = usePermission();
  router.beforeEach(async (to) => {
    window["$loading"]?.start();
    if (to.path === PageEnum.BASE_LOGIN) {
      rememberConsoleReturnPath(to.query.redirect);
      await user.LoadLoginConfig().catch(() => undefined);
      return true;
    }
    if (to.path === consoleCallbackPath) {
      try {
        const { tokens, returnPath } = await completeConsoleLogin(
          String(to.query.code || ""),
          String(to.query.state || ""),
        );
        user.setToken(tokens.access_token, Number(tokens.expires_in));
        user.setRefreshToken(tokens.refresh_token);
        const { path, query, hash } = router.resolve(returnPath);
        return { path, query, hash, replace: true };
      } catch (error) {
        to.meta.consoleLoginError = error instanceof Error ? error.message : "登录失败";
        return true;
      }
    }
    if (to.meta.ignoreAuth && !to.meta.requiresAuth) return true;

    const login = { path: PageEnum.BASE_LOGIN, query: { redirect: to.fullPath }, replace: true };
    let token: string = storage.get(ACCESS_TOKEN, "");
    if (!token && storage.get(REFRESH_TOKEN)) {
      try {
        token = await refreshAccessToken("");
      } catch {
        return login;
      }
    }
    if (!token) return login;
    if (!user.info) {
      try {
        if (!isConsoleSession(token)) {
          rememberConsoleReturnPath(to.fullPath);
          await authorizeConsole(token);
          return false;
        }
        await user.GetInfo();
      } catch {
        storage.remove(ACCESS_TOKEN);
        storage.remove(REFRESH_TOKEN);
        user.setUserInfo(null);
        user.setPermissions([]);
        return login;
      }
      await user.LoadLoginConfig().catch(() => undefined);
    }

    const forbidden = { name: PageEnum.ERROR_PAGE_403_NAME, replace: true };
    if (!to.matched.every((record) => canAccessRoute(record.meta))) return forbidden;
    const group = consoleRoutes.find((record) => record.name === to.name);
    if (group) {
      const first = group.children?.find(
        (child) => !child.meta?.hidden && canAccessRoute(child.meta),
      );
      return first
        ? { path: first.path, query: to.query, hash: to.hash, replace: true }
        : forbidden;
    }
    return true;
  });
  router.afterEach((to) => {
    document.title = (to.meta.title as string) || document.title;
    window["$loading"]?.finish();
  });
}
