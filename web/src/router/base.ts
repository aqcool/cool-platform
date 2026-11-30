import type { RouteRecordRaw } from 'vue-router';
import { ErrorPage, ForbiddenPage, RedirectName, Layout } from '@/router/constant';
import { PageEnum } from '@/enums/pageEnum';

// 403 无权限页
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

// 404 on a page
export const ErrorPageRoute: RouteRecordRaw = {
  path: '/:path(.*)*',
  name: 'ErrorPage',
  component: Layout,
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

export const RedirectRoute: RouteRecordRaw = {
  path: '/redirect',
  name: RedirectName,
  component: Layout,
  meta: {
    title: RedirectName,
    hideBreadcrumb: true,
  },
  children: [
    {
      path: '/redirect/:path(.*)',
      name: `${RedirectName}Son`,
      component: () => import('@/views/redirect/index.vue'),
      meta: {
        title: RedirectName,
        hideBreadcrumb: true,
      },
    },
  ],
};