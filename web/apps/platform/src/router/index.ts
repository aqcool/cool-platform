import type { App } from 'vue';
import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router';
import {
  createErrorPageRoute,
  createRedirectRoute,
  ForbiddenPageRoute,
} from '@cool/shared/router/base';
import { createAppRouterGuards } from '@cool/shared/router/guards';
import { platformOidcClient } from '@/auth/oidc';
import { PlatformLayout, platformRoutes } from './routes';

export const RootRoute: RouteRecordRaw = {
  path: '/',
  name: 'Root',
  redirect: '/overview/index',
  meta: {
    title: 'Root',
  },
};

export const LoginRoute: RouteRecordRaw = {
  path: '/login',
  name: 'Login',
  component: () => import('@/views/auth/index.vue'),
  meta: {
    title: '登录',
  },
};

export const AuthCallbackRoute: RouteRecordRaw = {
  path: '/auth/callback',
  name: 'AuthCallback',
  component: () => import('@/views/auth/callback.vue'),
  meta: {
    title: 'OAuth 回调',
    ignoreAuth: true,
  },
};

export const AuthActivateRoute: RouteRecordRaw = {
  path: '/auth/activate',
  name: 'AuthActivate',
  component: () => import('@/views/auth/activate.vue'),
  meta: {
    title: '激活账号',
    ignoreAuth: true,
  },
};

export const AuthInviteRoute: RouteRecordRaw = {
  path: '/auth/invite',
  name: 'AuthInvite',
  component: () => import('@/views/auth/invite.vue'),
  meta: {
    title: '接受邀请',
    ignoreAuth: true,
  },
};

export const AuthMagicLinkRoute: RouteRecordRaw = {
  path: '/auth/magic-link',
  name: 'AuthMagicLink',
  component: () => import('@/views/auth/magic-link.vue'),
  meta: {
    title: '免密登录',
    ignoreAuth: true,
  },
};

export const AuthDeviceRoute: RouteRecordRaw = {
  path: '/auth/device',
  name: 'AuthDevice',
  component: () => import('@/views/auth/device.vue'),
  meta: {
    title: '设备授权确认',
    ignoreAuth: true,
  },
};

export const OAuthAuthorizeRoute: RouteRecordRaw = {
  path: '/oauth/authorize',
  name: 'OAuthAuthorize',
  component: () => import('@/views/auth/authorize.vue'),
  meta: {
    title: '应用授权确认',
    requiresAuth: true,
  },
};

export const AccountSettingsRoute: RouteRecordRaw[] = [
  {
    path: '/account',
    redirect: '/account/profile',
    meta: {
      hidden: true,
      requiresAuth: true,
    },
  },
  {
    path: '/account/:tab(profile|security|apps)',
    name: 'account_center',
    component: () => import('@/views/core/account/index.vue'),
    meta: {
      title: '账户中心',
      hidden: true,
      requiresAuth: true,
    },
  },
];

export const UserDetailRoute: RouteRecordRaw = {
  path: '/core/user/detail',
  name: 'UserDetailLayout',
  component: PlatformLayout,
  meta: {
    permissions: ['core.account.get_account'],
    title: '用户详情',
    hidden: true,
    requiresAuth: true,
  },
  children: [
    {
      path: '',
      name: 'core_user_detail',
      component: () => import('@/views/core/user/detail.vue'),
      meta: {
        title: '用户详情',
        hidden: true,
        requiresAuth: true,
        canvasLayout: true,
      },
    },
  ],
};

const routes: RouteRecordRaw[] = [
  LoginRoute,
  AuthCallbackRoute,
  AuthActivateRoute,
  AuthInviteRoute,
  AuthMagicLinkRoute,
  AuthDeviceRoute,
  { ...AuthCallbackRoute, name: 'ConsoleCallback', path: platformOidcClient.callbackPath },
  OAuthAuthorizeRoute,
  RootRoute,
  ...platformRoutes,
  createRedirectRoute(PlatformLayout),
  ...AccountSettingsRoute,
  UserDetailRoute,
  ForbiddenPageRoute,
  createErrorPageRoute(PlatformLayout),
];

const router = createRouter({
  history: createWebHistory(),
  routes,
  strict: true,
  scrollBehavior: () => ({ left: 0, top: 0 }),
});

export function setupRouter(app: App) {
  createAppRouterGuards(router, {
    mode: 'idp',
    oidcClient: platformOidcClient,
    menuRoutes: platformRoutes,
  });
  app.use(router);
}

export default router;
