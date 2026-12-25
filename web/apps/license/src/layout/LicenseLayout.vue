<script setup lang="ts">
import { provide } from 'vue';
import { useRouter } from 'vue-router';
import { createKubaiMenuIcon } from '@cool/shared/components/kubai-icons';
import BaseLayout from '@cool/shared/layout/BaseLayout.vue';
import { APP_LAYOUT_CONFIG_KEY, type AppLayoutConfig } from '@cool/shared/settings/appConfig';
import { getMindcoreUrl, getPlatformUrl } from '@/auth/oidc';

const router = useRouter();
const accountIcon = createKubaiMenuIcon('user-round');

function openPlatform(path = '/') {
  window.open(getPlatformUrl(path), '_blank', 'noopener');
}

function openMindcore(path = '/') {
  window.open(getMindcoreUrl(path), '_blank', 'noopener');
}

const layoutConfig: AppLayoutConfig = {
  homeUrl: '/overview',
  appName: 'Cool License',
  appHomeAction: () => {
    void router.push('/overview');
  },
  appSwitcherTitle: '切换生态应用',
  appSwitcherSubtitle: 'Cool Platform 应用生态',
  appSwitcherItems: [
    {
      id: 'platform',
      name: 'Cool Platform',
      description: '身份认证、多租户与权限管理底座',
      external: true,
      action: () => openPlatform('/overview/index'),
    },
    {
      id: 'mindcore',
      name: 'MindCore',
      description: 'AI 智能体与工作流编排中枢',
      external: true,
      action: () => openMindcore('/'),
    },
    {
      id: 'license',
      name: 'Cool License',
      description: '应用授权与离线证书签发管理',
      current: true,
      action: () => void router.push('/overview'),
    },
  ],
  manageTenantsAction: () => openPlatform('/core/tenant'),
  accountSettingsAction: () => openPlatform('/account/profile'),
  accountMenuItems: [
    {
      label: '账号中心',
      icon: accountIcon,
      external: true,
      action: () => openPlatform('/account/profile'),
    },
  ],
  userDropdownItems: [
    {
      label: '账号中心',
      icon: accountIcon,
      external: true,
      action: () => openPlatform('/account/profile'),
    },
  ],
};

provide(APP_LAYOUT_CONFIG_KEY, layoutConfig);
</script>

<template>
  <BaseLayout />
</template>
