import type { RouteRecordRaw } from 'vue-router';
import { createKubaiMenuIcon } from '@cool/shared/components/kubai-icons';
import LicenseLayout from '@/layout/LicenseLayout.vue';

export { LicenseLayout };

export const licenseRoutes: RouteRecordRaw[] = [
  {
    path: '/overview',
    name: 'OverviewGroup',
    component: LicenseLayout,
    redirect: '/overview/index',
    meta: {
      title: '概览',
      icon: createKubaiMenuIcon('gauge'),
      sort: 1,
      alwaysShow: false,
    },
    children: [
      {
        path: 'index',
        name: 'LicenseDashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: {
          title: '仪表盘',
          icon: createKubaiMenuIcon('gauge'),
          canvasLayout: true,
        },
      },
    ],
  },
  {
    path: '/center',
    name: 'AuthCenterGroup',
    component: LicenseLayout,
    redirect: '/center/apps',
    meta: {
      title: '授权中心',
      icon: createKubaiMenuIcon('shield-keyhole'),
      sort: 2,
      alwaysShow: true,
    },
    children: [
      {
        path: 'apps',
        name: 'LicenseApps',
        component: () => import('@/views/apps/index.vue'),
        meta: {
          title: '应用管理',
          icon: createKubaiMenuIcon('blocks'),
          canvasLayout: true,
        },
      },
      {
        path: 'licenses',
        name: 'LicenseLedger',
        component: () => import('@/views/licenses/index.vue'),
        meta: {
          title: '许可管理',
          icon: createKubaiMenuIcon('shield-keyhole'),
          canvasLayout: true,
        },
      },
      {
        path: 'users',
        name: 'LicenseUsers',
        component: () => import('@/views/users/index.vue'),
        meta: {
          title: '客户管理',
          icon: createKubaiMenuIcon('user-round'),
          canvasLayout: true,
        },
      },
    ],
  },
  {
    path: '/system',
    name: 'SystemGroup',
    component: LicenseLayout,
    redirect: '/system/audit',
    meta: {
      title: '系统',
      icon: createKubaiMenuIcon('file-text'),
      sort: 3,
      alwaysShow: false,
    },
    children: [
      {
        path: 'audit',
        name: 'LicenseAudit',
        component: () => import('@/views/audit/index.vue'),
        meta: {
          title: '审计日志',
          icon: createKubaiMenuIcon('file-text'),
          canvasLayout: true,
        },
      },
    ],
  },
];
