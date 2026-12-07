import type { App } from "vue";
import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";
import {
  createErrorPageRoute,
  createRedirectRoute,
  ForbiddenPageRoute,
} from "@cool/shared/router/base";
import { createAppRouterGuards } from "@cool/shared/router/guards";
import { mindcoreOidcClient } from "@/auth/oidc";
import { MindcoreLayout, mindcoreRoutes } from "./routes";

export const RootRoute: RouteRecordRaw = {
  path: "/",
  name: "Root",
  redirect: "/workspace",
  meta: {
    title: "MindCore",
  },
};

export const OidcCallbackRoute: RouteRecordRaw = {
  path: "/auth/callback",
  name: "OidcCallback",
  component: () => import("@/views/auth/callback.vue"),
  meta: {
    title: "登录回调",
    ignoreAuth: true,
  },
};

export const MindcoreGroupRedirectRoute: RouteRecordRaw = {
  path: "/mindcore",
  name: "mindcore",
  redirect: "/mindcore/develop",
  meta: {
    title: "智能中枢",
    hidden: true,
    requiresAuth: true,
  },
};

export const PluginOauthConfirmRoute: RouteRecordRaw = {
  path: "/mindcore/library/plugin/oauth/confirm",
  name: "PluginOauthConfirm",
  component: () => import("@/views/mindcore/library/plugin/oauth/confirm.vue"),
  meta: {
    title: "OAuth 授权确认",
    icon: "Puzzle",
    ignoreAuth: true,
  },
};

const routes: RouteRecordRaw[] = [
  OidcCallbackRoute,
  RootRoute,
  MindcoreGroupRedirectRoute,
  ...mindcoreRoutes,
  createRedirectRoute(MindcoreLayout),
  PluginOauthConfirmRoute,
  ForbiddenPageRoute,
  createErrorPageRoute(MindcoreLayout),
];

const router = createRouter({
  history: createWebHistory(),
  routes,
  strict: true,
  scrollBehavior: () => ({ left: 0, top: 0 }),
});

export function setupRouter(app: App) {
  createAppRouterGuards(router, {
    mode: "oidc-client",
    oidcClient: mindcoreOidcClient,
    menuRoutes: mindcoreRoutes,
  });
  app.use(router);
}

export default router;
