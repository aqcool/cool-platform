import type { Component } from 'vue';
import type { RouteRecordRaw } from 'vue-router';
import { ErrorPage, ForbiddenPage, RedirectName, Layout } from './constant';
import { PageEnum } from '../enums/pageEnum';

export const ForbiddenPageRoute: RouteRecordRaw = {
  path: PageEnum.ERROR_PAGE_403,
  name: PageEnum.ERROR_PAGE_403_NAME,
  component: ForbiddenPage,
  meta: {
    title: '无权访问',
    hidden: true,
    hideBreadcrumb: true,
  },
};

export function createErrorPageRoute(layoutComponent: Component | (() => Promise<any>) = Layout): RouteRecordRaw {
  return {
    path: '/:path(.*)*',
    name: 'ErrorPage',
    component: layoutComponent,
    meta: {
      title: 'ErrorPage',
      hideBreadcrumb: true,
    },
    children: [
      {
        path: '/:path(.*)*',
        name: 'ErrorPageSon',
        component: ErrorPage,
        meta: {
          title: 'ErrorPage',
          hideBreadcrumb: true,
        },
      },
    ],
  };
}

export function createRedirectRoute(layoutComponent: Component | (() => Promise<any>) = Layout): RouteRecordRaw {
  return {
    path: '/redirect',
    name: RedirectName,
    component: layoutComponent,
    meta: {
      title: RedirectName,
      hideBreadcrumb: true,
    },
    children: [
      {
        path: '/redirect/:path(.*)',
        name: `${RedirectName}Son`,
        component: () => import('../views/redirect/index.vue'),
        meta: {
          title: RedirectName,
          hideBreadcrumb: true,
        },
      },
    ],
  };
}

export const ErrorPageRoute: RouteRecordRaw = createErrorPageRoute();
export const RedirectRoute: RouteRecordRaw = createRedirectRoute();
