<template>
  <SidebarProvider
    :class="sidebarProviderClass"
    :style="{
      '--sidebar-width': '16rem',
      '--header-height': '3.25rem',
    }"
  >
    <AppSidebar variant="inset" collapsible="icon" :class="sidebarClass" />

    <SidebarInset class="flex min-h-0 flex-col overflow-hidden">
      <!-- 顶部导航栏（已集成 TabsView） -->
      <header
        class="w-full max-w-full peer-data-[state=collapsed]:w-[calc(100%-var(--sidebar-width-icon)-1rem)] peer-data-[state=expanded]:w-[calc(100%-var(--sidebar-width))]"
      >
        <SiteHeader />
      </header>

      <!-- 主内容区域 -->
      <div
        class="flex flex-1 min-h-0 min-w-0 flex-col overflow-hidden p-4"
        :class="{ 'bg-background dark:bg-gray-900': !getDarkTheme }"
      >
        <div class="flex h-full min-h-0 w-full flex-col">
          <div class="flex min-h-0 flex-1 flex-col" :class="{ 'pt-0': !isMultiTabs }">
            <RouterView>
              <template #default="{ Component, route }">
                {{ setKeepAlive(route) }}
                <keep-alive v-if="keepAliveComponents.length" :include="keepAliveComponents">
                  <component :is="Component" :key="route.fullPath" class="h-full min-h-0" />
                </keep-alive>
                <component :is="Component" v-else :key="route.fullPath" class="h-full min-h-0" />
              </template>
            </RouterView>
          </div>
        </div>
      </div>
    </SidebarInset>
  </SidebarProvider>
</template>

<script lang="ts" setup>
import { computed, onMounted, onUnmounted } from 'vue';
import { useRouter } from 'vue-router';
import { useDesignSetting } from '@/composables/useDesignSetting';
import { useLoadingBar } from '@/composables/useLoadingBar';
import { useProjectSettingStore } from '@/store/modules/projectSetting';
import { useI18nStore } from '@/store/modules/i18n';
import { useAsyncRouteStore } from '@/store/modules/asyncRoute';
import { useUserStore } from '@/store/modules/user';
import { useInbox } from '@/composables/useInbox';
import { MOBILE_WIDTH } from '@/settings/projectSetting';

// shadcn-vue components
import { SidebarProvider, SidebarInset } from '@/components/ui/sidebar';

// 自定义组件
import AppSidebar from './components/AppSidebar/AppSidebar.vue';
import SiteHeader from './components/Header/SiteHeader.vue';

const router = useRouter();
const asyncRouteStore = useAsyncRouteStore();
const keepAliveComponents = computed(() => asyncRouteStore.keepAliveComponents);

function getCurrentComponentName() {
  const currentMatched = router.currentRoute.value.matched;
  const currentComponent = currentMatched.at(-1)?.components?.default;
  if (!currentComponent) return undefined;
  return (
    currentComponent.name || ('__name' in currentComponent ? currentComponent.__name : undefined)
  );
}

function setKeepAlive(route) {
  if (!route?.meta?.keepAlive) {
    return;
  }

  const currentName = getCurrentComponentName();
  if (currentName === undefined || route.name === undefined) {
    return;
  }
  if (!keepAliveComponents.value.includes(currentName)) {
    asyncRouteStore.keepAliveComponents.push(currentName);
  }
}

const { getDarkTheme } = useDesignSetting();
const { getMultiTabsSetting } = useProjectSettingStore();

const settingStore = useProjectSettingStore();
const i18nStore = useI18nStore();
const userStore = useUserStore();
const { initInbox } = useInbox();

const sidebarProviderClass = computed(() => ['h-svh overflow-hidden bg-background']);
const sidebarClass = computed(() => undefined);

const isMultiTabs = computed(() => {
  return getMultiTabsSetting.show;
});

const isMobile = computed<boolean>({
  get: () => settingStore.getIsMobile,
  set: (val) => settingStore.setIsMobile(val),
});

// 判断是否触发移动端模式
const checkMobileMode = () => {
  if (document.body.clientWidth <= MOBILE_WIDTH) {
    isMobile.value = true;
  } else {
    isMobile.value = false;
  }
};

const watchWidth = () => {
  checkMobileMode();
};

onMounted(() => {
  checkMobileMode();
  window.addEventListener('resize', watchWidth);
  i18nStore.initLocale();
  if (userStore.getToken) {
    void initInbox();
  }
  // 挂载在 window 方便在js中使用
  window['$loading'] = useLoadingBar();
  window['$loading'].finish();
});

onUnmounted(() => {
  window.removeEventListener('resize', watchWidth);
});
</script>
