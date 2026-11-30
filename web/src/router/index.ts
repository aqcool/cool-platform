import { App } from 'vue';
import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router';
import { ErrorPageRoute, ForbiddenPageRoute, RedirectRoute } from '@/router/base';
import { PageEnum } from '@/enums/pageEnum';
import { createRouterGuards } from './router-guards';
import { consoleRoutes } from './console';
import { consoleCallbackPath } from './console-login';
import { Layout } from '@/router/constant';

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

export const OAuthAuthorizeRoute: RouteRecordRaw = {
  path: '/oauth/authorize',
  name: 'OAuthAuthorize',
  component: () => import('@/views/auth/authorize.vue'),
  meta: {
    title: '应用授权确认',
    requiresAuth: true,
  },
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
    requiresAuth: true,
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
        requiresAuth: true,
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
    requiresAuth: true,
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
        requiresAuth: true,
      },
    },
  ],
};

export const LibraryKnowledgeIndexRoute: RouteRecordRaw = {
  path: '/mindcore/library/knowledge',
  name: 'LibraryKnowledgeLayout',
  component: Layout,
  meta: {
    permissions: ['mindcore.knowledge.get_knowledge'],
    title: '资源管理',
    icon: 'BookOpen',
    requiresAuth: true,
  },
  children: [
    {
      path: '',
      name: 'LibraryKnowledgeIndex',
      component: () => import('@/views/mindcore/library/knowledge/index.vue'),
      meta: {
        title: '知识库',
        icon: 'BookOpen',
        requiresAuth: true,
      },
    },
    {
      path: 'detail',
      name: 'LibraryKnowledgeDetail',
      component: () => import('@/views/mindcore/library/knowledge/detail.vue'),
      meta: {
        title: '知识内容',
        icon: 'BookOpen',
        requiresAuth: true,
      },
    },
  ],
};

export const AgentEditRoute: RouteRecordRaw = {
  path: '/mindcore/agents/edit',
  name: 'AgentEdit',
  component: () => import('@/views/mindcore/develop/agents/edit.vue'),
  meta: {
    permissions: ['mindcore.agent.get_agent'],
    title: '编辑智能体',
    icon: 'Bot',
    requiresAuth: true,
  },
};

export const WorkflowEditRoute: RouteRecordRaw = {
  path: '/mindcore/library/workflow',
  name: 'WorkflowEdit',
  component: () => import('@/views/mindcore/library/workflow/index.vue'),
  meta: {
    permissions: ['mindcore.workflow.get_workflow_detail_info', 'mindcore.workflow.get_workflow'],
    title: '编辑工作流',
    icon: 'GitBranch',
    requiresAuth: true,
  },
};

export const PluginEditRoute: RouteRecordRaw = {
  path: '/mindcore/library/plugin',
  name: 'PluginEdit',
  component: () => import('@/views/mindcore/library/plugin/index.vue'),
  meta: {
    permissions: ['mindcore.plugin.get_plugin'],
    title: '编辑插件',
    icon: 'Puzzle',
    requiresAuth: true,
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
  path: '/mindcore/library/database',
  name: 'DatabaseModelLayout',
  component: Layout,
  meta: {
    permissions: ['mindcore.database.get_database'],
    title: '资源管理',
    icon: 'Database',
    requiresAuth: true,
  },
  children: [
    {
      path: '',
      name: 'DatabaseModel',
      component: () => import('@/views/mindcore/library/database/detail.vue'),
      meta: {
        title: '数据库建模',
        icon: 'Database',
        requiresAuth: true,
      },
    },
  ],
};

export const LibraryPromptTemplateRoute: RouteRecordRaw = {
  path: '/mindcore/library/prompt-template',
  name: 'LibraryPromptTemplateLayout',
  component: Layout,
  meta: {
    title: '资源管理',
    icon: 'TextCursorInput',
    requiresAuth: true,
    permissions: ['mindcore.prompt_template.get_prompt_template'],
  },
  children: [
    {
      path: '',
      name: 'LibraryPromptTemplate',
      component: () => import('@/views/mindcore/library/prompt-template/index.vue'),
      meta: { title: '提示词', icon: 'TextCursorInput', requiresAuth: true },
    },
  ],
};

export const LibrarySkillRoute: RouteRecordRaw = {
  path: '/mindcore/library/skill',
  name: 'LibrarySkillLayout',
  component: Layout,
  meta: {
    title: '资源管理',
    icon: 'Sparkles',
    requiresAuth: true,
    permissions: ['mindcore.skill.get_skill'],
  },
  children: [
    {
      path: '',
      name: 'LibrarySkill',
      component: () => import('@/views/mindcore/library/skill/index.vue'),
      meta: { title: '技能', icon: 'Sparkles', requiresAuth: true },
    },
  ],
};

export const MindcoreRuntimeRoute: RouteRecordRaw = {
  path: '/mindcore/runtime',
  name: 'MindcoreRuntime',
  component: () => import('@/views/mindcore/runtime/index.vue'),
  meta: {
    title: '运行详情',
    icon: 'Activity',
    requiresAuth: true,
  },
};

export const MindcoreEvaluationRoute: RouteRecordRaw = {
  path: '/mindcore/evaluation',
  name: 'MindcoreEvaluation',
  component: () => import('@/views/mindcore/evaluation/index.vue'),
  meta: {
    permissions: ['mindcore.evaluation.list_evaluation_sets'],
    title: '评测中心',
    icon: 'ClipboardCheck',
    requiresAuth: true,
  },
};

export const WorkspaceRoute: RouteRecordRaw = {
  path: '/workspace',
  name: 'Workspace',
  component: () => import('@/layout/WorkspaceLayout.vue'),
  meta: { title: '工作空间', hidden: true, requiresAuth: true },
  children: [
    {
      path: '',
      name: 'WorkspaceHome',
      component: () => import('@/views/workspace/index.vue'),
      meta: { title: '工作空间', hidden: true, requiresAuth: true },
    },
    {
      path: 'apps',
      name: 'WorkspaceApps',
      component: () => import('@/views/workspace/apps/index.vue'),
      meta: { title: '应用中心', hidden: true, requiresAuth: true },
    },
    {
      path: 'space',
      name: 'WorkspaceMySpace',
      component: () => import('@/views/workspace/space/index.vue'),
      meta: { title: '我的空间', hidden: true, requiresAuth: true },
    },
    {
      path: 'resources/:resourceType/:resourceId',
      name: 'WorkspaceResourceDetail',
      component: () => import('@/views/workspace/resource/index.vue'),
      meta: { title: '资源详情', hidden: true, requiresAuth: true },
    },
    {
      path: 'agents/:agentId/chat',
      name: 'WorkspaceAgentChat',
      component: () => import('@/views/workspace/agent/index.vue'),
      meta: { title: 'Agent 对话', hidden: true, requiresAuth: true },
    },
  ],
};

export const AccountSettingsRoute: RouteRecordRaw = {
  path: '/core/account',
  name: 'AccountSettings',
  component: Layout,
  meta: {
    title: '账户设置',
    hidden: true,
    requiresAuth: true,
  },
  children: [
    {
      path: '',
      name: 'account_settings',
      component: () => import('@/views/core/account/index.vue'),
      meta: {
        title: '账户设置',
        hidden: true,
        requiresAuth: true,
      },
    },
  ],
};

// 用户详情页不进入菜单树，按 /core/user/detail 前缀让侧边栏仍高亮「账号管理」。
export const UserDetailRoute: RouteRecordRaw = {
  path: '/core/user/detail',
  name: 'UserDetailLayout',
  component: Layout,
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
      },
    },
  ],
};

const routes: RouteRecordRaw[] = [
  LoginRoute,
  AuthCallbackRoute,
  { ...AuthCallbackRoute, name: 'ConsoleCallback', path: consoleCallbackPath },
  OAuthAuthorizeRoute,
  RootRoute,
  ...consoleRoutes,
  NotificationCenterRoute,
  MessageCenterRoute,
  RedirectRoute,
  LibraryKnowledgeIndexRoute,
  AgentEditRoute,
  WorkflowEditRoute,
  PluginEditRoute,
  PluginOauthConfirmRoute,
  DatabaseDetailRoute,
  LibraryPromptTemplateRoute,
  LibrarySkillRoute,
  MindcoreEvaluationRoute,
  MindcoreRuntimeRoute,
  WorkspaceRoute,
  AccountSettingsRoute,
  UserDetailRoute,
  ForbiddenPageRoute,
  ErrorPageRoute,
];

const router = createRouter({
  history: createWebHistory(),
  routes,
  strict: true,
  scrollBehavior: () => ({ left: 0, top: 0 }),
});

export function setupRouter(app: App) {
  createRouterGuards(router);
  app.use(router);
}

export default router;
