<script setup lang="ts">
import { provide } from 'vue';
import { useRouter } from 'vue-router';
import { createKubaiMenuIcon } from '@cool/shared/components/kubai-icons';
import BaseLayout from '@cool/shared/layout/BaseLayout.vue';
import { APP_LAYOUT_CONFIG_KEY } from '@cool/shared/settings/appConfig';
import { getMindcoreUrl } from '@/auth/oidc';

const router = useRouter();

function openMindcore(path = '/') {
  window.open(getMindcoreUrl(path), '_blank', 'noopener');
}

function openAccountCenter() {
  window.open(router.resolve('/account/profile').href, '_blank', 'noopener');
}

provide(APP_LAYOUT_CONFIG_KEY, {
  homeUrl: '/overview/index',
  appName: 'Cool Platform',
  appHomeAction: () => {
    void router.push('/overview/index');
  },
  appSwitcherTitle: 'Cool Platform 生态',
  appSwitcherSubtitle: 'OIDC 单点直达',
  appSwitcherItems: [
    {
      id: 'platform',
      name: 'Cool Platform',
      description: '身份与平台控制台',
      icon: createKubaiMenuIcon('layers'),
      current: true,
      action: () => void router.push('/overview/index'),
    },
    {
      id: 'mindcore',
      name: 'MindCore',
      description: '智能体与工作流中枢',
      icon: createKubaiMenuIcon('brain'),
      external: true,
      action: () => openMindcore('/'),
    },
    {
      id: 'workspace',
      name: 'Workspace',
      description: 'AI 对话与终端工作空间',
      icon: createKubaiMenuIcon('app-window'),
      external: true,
      action: () => openMindcore('/workspace'),
    },
  ],
  manageTenantsAction: () => {
    void router.push('/core/tenant');
  },
  accountSettingsAction: openAccountCenter,
  accountMenuItems: [
    {
      label: '账户中心',
      icon: createKubaiMenuIcon('user-round'),
      external: true,
      action: openAccountCenter,
    },
  ],
  userDropdownItems: [
    {
      label: '账户中心',
      icon: createKubaiMenuIcon('user-round'),
      external: true,
      action: openAccountCenter,
    },
  ],
});
</script>

<template>
  <BaseLayout />
</template>
