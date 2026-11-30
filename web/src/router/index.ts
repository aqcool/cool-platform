import { App } from 'vue';
import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router';
import { ErrorPageRoute, RedirectRoute } from '@/router/base';
import { PageEnum } from '@/enums/pageEnum';
import { createRouterGuards } from './router-guards';
import { createRouterIcon } from './router-icons';
import { Layout } from '@/router/constant';

// @ts-ignore
const modules = import.meta.glob('./modules/**/*.ts', { eager: true });
const routeModuleList: RouteRecordRaw[] = [];

Object.keys(modules).forEach((key) => {
  const mod = (modules as any)[key].default || {};
  const modList = Array.isArray(mod) ? [...mod] : [mod];
  routeModuleList.push(...modList);
});

function sortRoute(a, b) {
  return (a.meta?.sort || 0) - (b.meta?.sort || 0);
}

routeModuleList.sort(sortRoute);

export const RootRoute: RouteRecordRaw = {
  path: '/',
  name: 'Root',
  redirect: PageEnum.BASE_HOME_REDIRECT,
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

// Dashboard 基础路由（静态路由，确保初始加载时可用）
// 注意：name 必须与数据库菜单的 name 字段一致
export const DashboardRoute: RouteRecordRaw = {
  path: '/dashboard',
  name: 'Dashboard',
  component: Layout,
  redirect: PageEnum.BASE_HOME_REDIRECT,
  meta: {
    title: '仪表盘',
    icon: 'LayoutDashboard',
  },
  children: [
    {
      path: 'console',
      name: 'dashboard_console', // 与数据库菜单 name 一致
      component: () => import('@/views/core/dashboard/console/console.vue'),
      meta: {
        title: '主控台',
        icon: 'Monitor',
      },
    },
  ],
};

export const NotificationCenterRoute: RouteRecordRaw = {
  path: '/notification-center',
  name: 'NotificationCenter',
  component: Layout,
  redirect: '/notification-center/index',
  meta: {
    title: '通知中心',
    icon: 'Bell',
    hidden: true,
  },
  children: [
    {
      path: 'index',
      name: 'notification_center_index',
      component: () => import('@/views/notification/index.vue'),
      meta: {
        title: '通知中心',
        icon: 'Bell',
        hidden: true,
      },
    },
  ],
};

export const MessageCenterRoute: RouteRecordRaw = {
  path: '/message-center',
  name: 'MessageCenter',
  component: Layout,
  redirect: '/message-center/index',
  meta: {
    title: '消息中心',
    icon: 'MessageSquare',
    hidden: true,
  },
  children: [
    {
      path: 'index',
      name: 'message_center_index',
      component: () => import('@/views/message/index.vue'),
      meta: {
        title: '消息中心',
        icon: 'MessageSquare',
        hidden: true,
      },
    },
  ],
};

export const ChatRoute: RouteRecordRaw = {
  path: '/chat',
  name: 'Chat',
  component: () => import('@/layout/ChatLayout.vue'),
  redirect: (to) => ({
    name: 'ChatPage',
    params: { id: 'index' },
    query: to.query,
  }),
  meta: {
    title: 'Chat',
    icon: 'MessageSquare',
    ignoreAuth: true,
    redirect: '/chat/index',
  },
  children: [
    {
      path: ':id?',
      name: 'ChatPage',
      component: () => import('@/views/mindcore/chat/index.vue'),
      meta: {
        title: '聊天',
        icon: 'MessageSquare',
      },
    },
  ],
};
export const MySpaceRoute: RouteRecordRaw = {
  path: '/my-space',
  name: 'MySpace',
  component: () => import('@/views/mindcore/workspace/index.vue'),
  meta: {
    title: '我的空间',
    icon: 'Briefcase',
    ignoreAuth: true,
  },
};
export const MySpaceDetailRoute: RouteRecordRaw = {
  path: '/my-space/DocumentDetail',
  name: 'DocumentDetail',
  component: () => import('@/views/mindcore/workspace/DocumentDetail.vue'),
  meta: {
    title: '内容详情',
    icon: 'FileText',
    ignoreAuth: true,
  },
};

export const KnowledgeDetailRoute: RouteRecordRaw = {
  path: '/my-space/detail/:id',
  name: 'MySpaceDetail',
  component: () => import('@/views/mindcore/library/knowledge/detail.vue'),
  meta: {
    title: '文档详情',
    icon: 'BookOpen',
    ignoreAuth: true,
  },
};

export const LibraryKnowledgeDetailRoute: RouteRecordRaw = {
  path: '/mindcore/library/knowledge/detail',
  name: 'LibraryKnowledgeDetail',
  component: () => import('@/views/mindcore/library/knowledge/detail.vue'),
  meta: {
    title: '知识库文档详情',
    icon: 'BookOpen',
    ignoreAuth: true,
  },
};

export const LibraryKnowledgeIndexRoute: RouteRecordRaw = {
  path: '/mindcore/library/knowledge',
  name: 'LibraryKnowledgeIndex',
  component: () => import('@/views/mindcore/library/knowledge/index.vue'),
  meta: {
    title: '知识库',
    icon: 'BookOpen',
    ignoreAuth: true,
  },
};

export const AgentEditRoute: RouteRecordRaw = {
  path: '/mindcore/agents/edit',
  name: 'AgentEdit',
  component: () => import('@/views/mindcore/develop/agents/edit.vue'),
  meta: {
    title: '编辑智能体',
    icon: 'Bot',
    ignoreAuth: true,
  },
};

export const AppEditRoute: RouteRecordRaw = {
  path: '/mindcore/apps/edit',
  name: 'AppEdit',
  component: () => import('@/views/mindcore/develop/apps/edit.vue'),
  meta: {
    title: '编辑应用',
    icon: 'AppWindow',
    ignoreAuth: true,
  },
};

export const WorkflowEditRoute: RouteRecordRaw = {
  path: '/mindcore/library/workflow',
  name: 'WorkflowEdit',
  component: () => import('@/views/mindcore/library/workflow/index.vue'),
  meta: {
    title: '编辑工作流',
    icon: 'GitBranch',
    ignoreAuth: true,
  },
};

export const PluginEditRoute: RouteRecordRaw = {
  path: '/mindcore/library/plugin',
  name: 'PluginEdit',
  component: () => import('@/views/mindcore/library/plugin/index.vue'),
  meta: {
    title: '编辑插件',
    icon: 'Puzzle',
    ignoreAuth: true,
  },
};

export const PluginOauthConfirmRoute: RouteRecordRaw = {
  path: '/mindcore/library/plugin/oauth/confirm',
  name: 'PluginOauthConfirm',
  component: () => import('@/views/mindcore/library/plugin/oauth/confirm.vue'),
  meta: {
    title: 'OAuth 授权确认',
    icon: 'Puzzle',
    ignoreAuth: true,
  },
};

export const DatabaseDetailRoute: RouteRecordRaw = {
  path: '/mindcore/library/database/detail',
  name: 'DatabaseDetail',
  component: () => import('@/views/mindcore/library/database/detail.vue'),
  meta: {
    title: '数据库详情',
    icon: 'Database',
    ignoreAuth: true,
  },
};

export const AccountSettingsRoute: RouteRecordRaw = {
  path: '/core/account',
  name: 'AccountSettings',
  component: Layout,
  meta: {
    title: '账户设置',
    hidden: true,
  },
  children: [
    {
      path: '',
      name: 'account_settings',
      component: () => import('@/views/core/account/account.vue'),
      meta: {
        title: '账户设置',
        hidden: true,
      },
    },
  ],
};

//需要验证权限
export const asyncRoutes = [...routeModuleList];

//普通路由 无需验证权限
export const constantRouter: any[] = [
  LoginRoute,
  AuthCallbackRoute,
  RootRoute,
  DashboardRoute,
  NotificationCenterRoute,
  MessageCenterRoute,
  RedirectRoute,
  ChatRoute,
  MySpaceRoute,
  KnowledgeDetailRoute,
  MySpaceDetailRoute,
  LibraryKnowledgeIndexRoute,
  LibraryKnowledgeDetailRoute,
  AgentEditRoute,
  AppEditRoute,
  WorkflowEditRoute,
  PluginEditRoute,
  PluginOauthConfirmRoute,
  DatabaseDetailRoute,
  AccountSettingsRoute,
  ErrorPageRoute,
];

const router = createRouter({
  history: createWebHistory(),
  routes: constantRouter,
  strict: true,
  scrollBehavior: () => ({ left: 0, top: 0 }),
});

export function setupRouter(app: App) {
  app.use(router);
  // 创建路由守卫
  createRouterGuards(router);
  createRouterIcon();
}

export default router;
