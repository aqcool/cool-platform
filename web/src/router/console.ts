import type { RouteRecordRaw } from 'vue-router';
import { Layout } from './constant';
import { getIconRender } from '@/utils/icons';

export const consoleRoutes: RouteRecordRaw[] = [
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: Layout,
    meta: { title: '概览', icon: getIconRender('home') },
    children: [
      {
        path: '/dashboard/workplace',
        name: 'dashboard_workplace',
        component: () => import('@/views/core/dashboard/workplace/index.vue'),
        meta: { title: '工作台', icon: getIconRender('briefcase') },
      },
      {
        path: '/dashboard/console',
        name: 'dashboard_console',
        component: () => import('@/views/core/dashboard/console/index.vue'),
        meta: { title: '主控台', icon: getIconRender('ChartNoAxesCombined') },
      },
    ],
  },
  {
    path: '/mindcore',
    name: 'mindcore',
    component: Layout,
    meta: { title: '智能中枢', icon: getIconRender('BrainIcon'), isRoot: true },
    children: [
      {
        path: '/mindcore/integrations',
        name: 'mindcore_integrations',
        component: () => import('@/views/mindcore/integrations/index.vue'),
        meta: {
          title: '集成管理',
          icon: getIconRender('BrainIcon'),
          permissions: ['mindcore.integration.list_integrations'],
          keepAlive: true,
        },
      },
      {
        path: '/mindcore/library',
        name: 'mindcore_library',
        component: () => import('@/views/mindcore/library/index.vue'),
        meta: {
          title: '资源管理',
          icon: getIconRender('book-open'),
          permissions: [
            'mindcore.knowledge.list_knowledges',
            'mindcore.workflow.list_workflows',
            'mindcore.database.list_databases',
            'mindcore.plugin.list_plugins',
            'mindcore.prompt_template.list_prompt_templates',
            'mindcore.skill.list_skills',
          ],
          keepAlive: true,
        },
      },
      {
        path: '/mindcore/develop',
        name: 'develop',
        component: () => import('@/views/mindcore/develop/index.vue'),
        meta: {
          title: '项目管理',
          icon: getIconRender('code'),
          permissions: ['mindcore.agent.list_agents'],
          keepAlive: true,
        },
      },
    ],
  },
  {
    path: '/core',
    name: 'core',
    component: Layout,
    meta: { title: '系统中心', icon: getIconRender('settings') },
    children: [
      {
        path: '/core/config',
        name: 'config',
        component: () => import('@/views/core/config/index.vue'),
        meta: {
          title: '配置管理',
          icon: getIconRender('settings'),
          permissions: ['core.configuration.get_configuration_by_group'],
        },
      },
      {
        path: '/core/connect',
        name: 'connect',
        component: () => import('@/views/core/apikey/index.vue'),
        meta: {
          title: '连接管理',
          icon: getIconRender('link'),
          permissions: ['core.apikey.list_api_keys'],
        },
      },
      {
        path: '/core/oauth-client',
        name: 'oauth-client',
        component: () => import('@/views/core/oauth-client/index.vue'),
        meta: {
          title: '接入管理',
          icon: getIconRender('AppWindow'),
          permissions: ['core.oauth_client.list_o_auth_clients'],
        },
      },
      {
        path: '/core/oauth-provider',
        name: 'oauth-provider',
        component: () => import('@/views/core/oauth-provider/index.vue'),
        meta: {
          title: '登录集成',
          icon: getIconRender('LogIn'),
          permissions: ['core.oauth.list_o_auth_provider_configs'],
        },
      },
      {
        path: '/core/user',
        name: 'user',
        component: () => import('@/views/core/user/index.vue'),
        meta: {
          title: '账号管理',
          icon: getIconRender('users'),
          permissions: ['core.account.list_accounts'],
        },
      },
      {
        path: '/core/role',
        name: 'role',
        component: () => import('@/views/core/role/index.vue'),
        meta: { title: '角色管理', icon: getIconRender('shield'), permissions: ['core.role.list'] },
      },
      {
        path: '/core/permission',
        name: 'permission',
        component: () => import('@/views/core/permission/index.vue'),
        meta: {
          title: '权限管理',
          icon: getIconRender('IconLock'),
          permissions: ['core.permission.list', 'core.permission.group.list'],
        },
      },
      {
        path: '/core/tenant',
        name: 'tenant',
        component: () => import('@/views/core/tenant/index.vue'),
        meta: {
          title: '租户管理',
          icon: getIconRender('IconBuilding'),
          permissions: ['core.tenant.list_tenants'],
          requiresSuperAdmin: true,
        },
      },
      {
        path: '/core/dept',
        name: 'dept',
        component: () => import('@/views/core/dept/index.vue'),
        meta: {
          title: '部门管理',
          icon: getIconRender('building-2'),
          permissions: ['core.dept.list_depts'],
          keepAlive: true,
        },
      },
      {
        path: '/core/post',
        name: 'post',
        component: () => import('@/views/core/post/index.vue'),
        meta: {
          title: '岗位管理',
          icon: getIconRender('briefcase'),
          permissions: ['core.post.list_posts'],
          keepAlive: true,
        },
      },
    ],
  },
  {
    path: '/storage',
    name: 'storage',
    component: Layout,
    meta: { title: '资源中心', icon: getIconRender('FolderIcon') },
    children: [
      {
        path: '/storage/files',
        name: 'file_list',
        component: () => import('@/views/storage/files/index.vue'),
        meta: {
          title: '文件管理',
          icon: getIconRender('file-text'),
          permissions: ['storage.storage.list_files'],
        },
      },
    ],
  },
  {
    path: '/audit',
    name: 'audit',
    component: Layout,
    meta: { title: '审计中心', icon: getIconRender('filter') },
    children: [
      {
        path: '/audit/log',
        name: 'log',
        component: () => import('@/views/core/audit/log/index.vue'),
        meta: {
          title: '全局日志',
          icon: getIconRender('scroll-text'),
          permissions: ['core.audit.list_audit_logs'],
          keepAlive: true,
        },
      },
      {
        path: '/audit/view/:id?',
        name: 'log_view',
        component: () => import('@/views/core/audit/log/view.vue'),
        meta: {
          title: '全局日志详情',
          icon: getIconRender('file-text'),
          permissions: ['core.audit.get_audit_log'],
          hidden: true,
        },
      },
      {
        path: '/audit/login-log',
        name: 'login_log',
        component: () => import('@/views/core/audit/login-log/index.vue'),
        meta: {
          title: '登录日志',
          icon: getIconRender('log-in'),
          permissions: ['core.audit.list_audit_logs'],
          keepAlive: true,
        },
      },
      {
        path: '/audit/serve_log',
        name: 'monitor_serve_log',
        component: () => import('@/views/core/audit/serve-log/index.vue'),
        meta: {
          title: '服务日志',
          icon: getIconRender('activity'),
          permissions: ['core.audit.list_audit_logs'],
        },
      },
    ],
  },
  {
    path: '/message-admin',
    name: 'message_center',
    component: Layout,
    meta: { title: '消息中心', icon: getIconRender('mail') },
    children: [
      {
        path: '/message-admin/template',
        name: 'message_template',
        component: () => import('@/views/message/template/index.vue'),
        meta: {
          title: '消息模板',
          icon: getIconRender('file-text'),
          permissions: ['message.template.list_templates'],
          keepAlive: true,
        },
      },
      {
        path: '/message-admin/notification',
        name: 'message_notification',
        component: () => import('@/views/message/notification/index.vue'),
        meta: {
          title: '通知发布',
          icon: getIconRender('bell'),
          permissions: [
            'message.notification.create_notification',
            'message.notification.create_broadcast_notification',
          ],
          keepAlive: true,
        },
      },
      {
        path: '/message-admin/send-log',
        name: 'message_send_log',
        component: () => import('@/views/message/send-log/index.vue'),
        meta: {
          title: '发送记录',
          icon: getIconRender('scroll-text'),
          permissions: ['message.email.list_send_logs'],
          keepAlive: true,
        },
      },
    ],
  },
  {
    path: '/home',
    name: 'home',
    component: Layout,
    meta: { title: '个人中心', icon: getIconRender('users'), hidden: true },
    children: [
      {
        path: '/home/account',
        name: 'home_account',
        component: () => import('@/views/core/account/index.vue'),
        meta: { title: '个人设置', icon: getIconRender('user-cog') },
      },
      {
        path: '/home/message',
        name: 'home_message',
        component: () => import('@/views/message/index.vue'),
        meta: { title: '我的消息', icon: getIconRender('mail') },
      },
    ],
  },
];
