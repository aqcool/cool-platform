import type { App } from 'vue';
import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router';
import {
  createErrorPageRoute,
  createRedirectRoute,
  ForbiddenPageRoute,
} from '@cool/shared/router/base';
import { createAppRouterGuards } from '@cool/shared/router/guards';
import { licenseOidcClient } from '@/auth/oidc';
import { LicenseLayout, licenseRoutes } from './routes';

const routes: RouteRecordRaw[] = [
  {
    path: '/auth/callback',
    name: 'OidcCallback',
    component: () => import('@/views/auth/callback.vue'),
    meta: {
      title: '登录回调',
      ignoreAuth: true,
    },
  },
  {
    path: '/',
    name: 'Root',
    redirect: '/overview/index',
    meta: {
      title: 'Cool License',
    },
  },
  ...licenseRoutes,
  createRedirectRoute(LicenseLayout),
  ForbiddenPageRoute,
  createErrorPageRoute(LicenseLayout),
];

const router = createRouter({
  history: createWebHistory(),
  routes,
  strict: true,
  scrollBehavior: () => ({ left: 0, top: 0 }),
});

export function setupRouter(app: App) {
  createAppRouterGuards(router, {
    mode: 'oidc-client',
    oidcClient: licenseOidcClient,
    menuRoutes: licenseRoutes,
  });
  app.use(router);
}

export default router;
