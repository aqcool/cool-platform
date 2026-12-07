import type { RouteRecordRaw } from 'vue-router';
import { createKubaiMenuIcon } from '@cool/shared/components/kubai-icons';

export const PlatformLayout = () => import('@/layout/PlatformLayout.vue');

export const platformRoutes: RouteRecordRaw[] = [
  {
    path: '/overview',
    name: 'Overview',
    component: PlatformLayout,
    meta: { title: '概览', icon: createKubaiMenuIcon('gauge') },
    children: [
      {
        path: '/overview/index',
        name: 'platform_overview',
        component: () => import('@/views/overview/index.vue'),
        meta: {
          title: '仪表盘',
          icon: createKubaiMenuIcon('gauge'),
          canvasLayout: true,
        },
      },
    ],
  },
  {
    path: '/identity',
    name: 'identity',
    component: PlatformLayout,
    meta: { title: '身份认证', icon: createKubaiMenuIcon('blocks') },
    children: [
      {
        path: '/core/applications',
        name: 'applications',
        component: () => import('@/views/core/applications/index.vue'),
        meta: {
          title: '应用集成',
          icon: createKubaiMenuIcon('blocks'),
          permissions: ['core.oauth_client.list_o_auth_clients', 'core.apikey.list_api_keys'],
          canvasLayout: true,
        },
      },
      {
        path: '/core/oauth-provider',
        name: 'oauth-provider',
        component: () => import('@/views/core/oauth-provider/index.vue'),
        meta: {
          title: '身份集成',
          icon: createKubaiMenuIcon('fingerprint'),
          permissions: ['core.oauth.list_o_auth_provider_configs'],
          canvasLayout: true,
        },
      },
    ],
  },
  {
    path: '/org-access',
    name: 'org_access',
    component: PlatformLayout,
    meta: { title: '组织授权', icon: createKubaiMenuIcon('building-office') },
    children: [
      {
        path: '/core/organization',
        name: 'organization',
        component: () => import('@/views/core/organization/index.vue'),
        meta: {
          title: '组织架构',
          icon: createKubaiMenuIcon('building-office'),
          permissions: [
            'core.account.list_accounts',
            'core.group.list_groups',
          ],
          canvasLayout: true,
        },
      },
      {
        path: '/core/access',
        name: 'access',
        component: () => import('@/views/core/access/index.vue'),
        meta: {
          title: '角色权限',
          icon: createKubaiMenuIcon('shield-keyhole'),
          permissions: [
            'core.role.list',
            'core.permission.list',
            'core.permission.group.list',
          ],
          canvasLayout: true,
        },
      },
    ],
  },
  {
    path: '/system',
    name: 'system',
    component: PlatformLayout,
    meta: { title: '系统管理', icon: createKubaiMenuIcon('settings') },
    children: [
      {
        path: '/audit/index',
        name: 'audit_logs',
        component: () => import('@/views/core/audit/index.vue'),
        meta: {
          title: '审计日志',
          icon: createKubaiMenuIcon('file-search'),
          permissions: ['core.audit.list_audit_logs'],
          canvasLayout: true,
        },
      },
      {
        path: '/core/config',
        name: 'config',
        component: () => import('@/views/core/config/index.vue'),
        meta: {
          title: '租户设置',
          icon: createKubaiMenuIcon('settings'),
          permissions: ['core.configuration.get_configuration_by_group'],
          canvasLayout: true,
        },
      },
    ],
  },
  // 隐藏路由与历史路径兼容重定向（不在左侧主菜单展示）
  {
    path: '/core',
    name: 'core',
    component: PlatformLayout,
    meta: { title: '系统入口', icon: createKubaiMenuIcon('settings'), hidden: true },
    children: [
      {
        path: '/core/tenant',
        name: 'tenant',
        component: () => import('@/views/core/tenant/index.vue'),
        meta: {
          title: '租户管理',
          icon: createKubaiMenuIcon('building'),
          permissions: ['core.tenant.list_tenants'],
          requiresSuperAdmin: true,
          hidden: true,
        },
      },
      {
        path: '/audit/view/:id?',
        name: 'log_view',
        component: () => import('@/views/core/audit/log/view.vue'),
        meta: {
          title: '全局日志详情',
          icon: createKubaiMenuIcon('file-text'),
          permissions: ['core.audit.get_audit_log'],
          hidden: true,
        },
      },
      {
        path: '/core/access/roles/:id',
        name: 'role_detail',
        component: () => import('@/views/core/role/detail.vue'),
        props: true,
        meta: {
          title: '角色详情',
          permissions: ['core.role.get_role'],
          hidden: true,
          canvasLayout: true,
        },
      },
      {
        path: '/core/applications/:id',
        name: 'application_detail',
        component: () => import('@/views/core/oauth-client/detail.vue'),
        meta: {
          title: '应用详情',
          permissions: ['core.oauth_client.get_o_auth_client'],
          hidden: true,
          canvasLayout: true,
        },
      },
      {
        path: '/core/oauth-provider/create',
        name: 'oauth-provider-create',
        component: () => import('@/views/core/oauth-provider/create.vue'),
        meta: {
          title: '选择身份源',
          permissions: ['core.oauth.list_o_auth_provider_configs'],
          hidden: true,
          canvasLayout: true,
        },
      },
      {
        path: '/core/oauth-provider/create/:providerType',
        name: 'oauth-provider-configure',
        component: () => import('@/views/core/oauth-provider/configure.vue'),
        meta: {
          title: '配置身份源',
          permissions: ['core.oauth.list_o_auth_provider_configs'],
          hidden: true,
          canvasLayout: true,
        },
      },
      {
        path: '/core/oauth-client',
        name: 'oauth-client',
        redirect: '/core/applications?tab=mine',
        meta: { title: 'OIDC 应用', hidden: true },
      },
      {
        path: '/core/login-experience',
        name: 'login_experience',
        redirect: '/core/config?type=6',
        meta: { title: '登录体验', hidden: true },
      },
      {
        path: '/core/security',
        name: 'security_policy',
        redirect: (to) => (to.query.tab === 'mfa' ? '/core/config?type=12' : '/core/config?type=9'),
        meta: { title: '安全策略', hidden: true },
      },
      {
        path: '/core/connect',
        name: 'connect',
        redirect: '/core/applications?tab=apikey',
        meta: { title: '访问密钥', hidden: true },
      },
      {
        path: '/core/user',
        name: 'user',
        redirect: '/core/organization?tab=member',
        meta: { title: '成员列表', hidden: true },
      },
      {
        path: '/core/dept',
        name: 'dept',
        redirect: '/core/organization?tab=group',
        meta: { title: '部门架构', hidden: true },
      },
      {
        path: '/core/group',
        name: 'group',
        redirect: '/core/organization?tab=group',
        meta: { title: '用户组管理', hidden: true },
      },
      {
        path: '/core/role',
        name: 'role',
        redirect: '/core/access',
        meta: { title: '角色管理', hidden: true },
      },
      {
        path: '/core/permission',
        name: 'permission',
        component: () => import('@/views/core/permission/index.vue'),
        meta: { title: '权限策略', hidden: true, canvasLayout: true },
      },
      {
        path: '/audit/log',
        name: 'log',
        redirect: '/audit/index?tab=operation',
        meta: { title: '操作日志', hidden: true },
      },
      {
        path: '/audit/login-log',
        name: 'login_log',
        redirect: '/audit/index?tab=login',
        meta: { title: '登录日志', hidden: true },
      },
    ],
  },
];
