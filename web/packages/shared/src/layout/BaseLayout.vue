<template>
  <div class="flex h-svh flex-col overflow-hidden bg-canvas text-foreground transition-colors duration-200">
    <!-- 顶部无边框导航栏 -->
    <SiteHeader @open-mobile-nav="mobileNavOpen = true">
      <template #header-actions>
        <slot name="header-actions" />
      </template>
    </SiteHeader>

    <div class="flex min-h-0 flex-1 overflow-hidden">
      <!-- 桌面端左侧平铺导航 -->
      <aside class="hidden w-56 shrink-0 flex-col overflow-y-auto px-3.5 pb-6 pt-1 md:flex">
        <AppSidebar />
      </aside>

      <!-- 移动端抽屉导航 -->
      <Sheet v-model:open="mobileNavOpen">
        <SheetContent
          side="left"
          class="w-64 border-r border-[var(--hairline)] bg-canvas p-0 [&>button]:hidden"
        >
          <SheetHeader class="sr-only">
            <SheetTitle>{{ t('layout.header.navMenu') }}</SheetTitle>
          </SheetHeader>
          <div class="flex h-full flex-col overflow-y-auto px-3 py-4">
            <AppSidebar @navigate="mobileNavOpen = false" />
          </div>
        </SheetContent>
      </Sheet>

      <!-- 主内容区域：画布型页面直接悬浮卡片，其余业务页统一输出画布页头 + 无边框浮起白卡 -->
      <main class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden px-4 pb-4 pt-1 md:px-6 md:pb-6">
        <div
          :class="[
            'flex min-h-0 w-full flex-1 flex-col',
            isFixedWidth && CONTENT_FIXED_MAX_WIDTH_CLASS,
          ]"
        >
          <slot name="banner" />
          <div v-if="!isCanvasLayout && !hidePageHeader && pageTitle" class="mb-4 shrink-0">
            <h1 class="text-2xl font-semibold tracking-tight text-foreground">{{ pageTitle }}</h1>
          </div>
          <div
            :class="
              isCanvasLayout
                ? 'flex min-h-0 flex-1 flex-col overflow-hidden'
                : 'flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]'
            "
          >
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
      </main>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '@cool/ui/components/ui/sheet';
import { useLoadingBar } from '@cool/ui/composables/useLoadingBar';
import { translateRouteTitle } from '../locale/index';
import { useProjectSettingStore } from '../store/modules/projectSetting';
import { useI18nStore } from '../store/modules/i18n';
import { useAsyncRouteStore } from '../store/modules/asyncRoute';
import {
  CONTENT_FIXED_MAX_WIDTH_CLASS,
  MOBILE_WIDTH,
  normalizeContentWidth,
} from '../settings/projectSetting';

import AppSidebar from './components/AppSidebar/AppSidebar.vue';
import SiteHeader from './components/Header/SiteHeader.vue';

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const asyncRouteStore = useAsyncRouteStore();
const settingStore = useProjectSettingStore();
const keepAliveComponents = computed(() => asyncRouteStore.keepAliveComponents);
const isCanvasLayout = computed(() => Boolean(route.meta?.canvasLayout));
const pageTitle = computed(() =>
  translateRouteTitle(route.meta?.title as string | undefined, route.name)
);
const hidePageHeader = computed(() => Boolean(route.meta?.hidePageHeader));
const isFixedWidth = computed(
  () =>
    normalizeContentWidth(settingStore.contentWidth) === 'fixed' &&
    !route.meta?.fullBleed
);
const mobileNavOpen = ref(false);

function getCurrentComponentName() {
  const currentMatched = router.currentRoute.value.matched;
  const currentComponent = currentMatched.at(-1)?.components?.default as
    | { name?: string; __name?: string }
    | undefined;
  if (!currentComponent) return undefined;
  return currentComponent.name || currentComponent.__name;
}

function setKeepAlive(currentRoute: any) {
  if (!currentRoute?.meta?.keepAlive) {
    return;
  }

  const currentName = getCurrentComponentName();
  if (currentName === undefined || currentRoute.name === undefined) {
    return;
  }
  if (!keepAliveComponents.value.includes(currentName)) {
    asyncRouteStore.keepAliveComponents.push(currentName);
  }
}

const i18nStore = useI18nStore();

const isMobile = computed<boolean>({
  get: () => settingStore.getIsMobile,
  set: (val) => settingStore.setIsMobile(val),
});

const checkMobileMode = () => {
  isMobile.value = document.body.clientWidth <= MOBILE_WIDTH;
  if (!isMobile.value) {
    mobileNavOpen.value = false;
  }
};

const watchWidth = () => {
  checkMobileMode();
};

onMounted(() => {
  checkMobileMode();
  window.addEventListener('resize', watchWidth);
  i18nStore.initLocale();
  (window as any)['$loading'] = useLoadingBar();
  (window as any)['$loading'].finish();
});

onUnmounted(() => {
  window.removeEventListener('resize', watchWidth);
});
</script>
