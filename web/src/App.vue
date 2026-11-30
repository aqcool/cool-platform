<template>
  <div class="h-screen overflow-hidden" :class="{ dark: settingStore.darkTheme }">
    <LoadingBarProvider>
      <TooltipProvider>
        <RouterView />
      </TooltipProvider>
    </LoadingBarProvider>
    <Toaster />
  </div>
</template>

<script lang="ts" setup>
import 'vue-sonner/style.css';

import { LoadingBarProvider } from '@/components/loading-bar';
import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';
import { useProjectSettingStore } from '@/store/modules/projectSetting';
import { useThemeInit } from '@/composables/useTheme';

const settingStore = useProjectSettingStore();

// 初始化主题 CSS 变量（从持久化 store 恢复主题色、圆角等）
useThemeInit();
</script>

<style lang="less">
  @import '@vue-flow/core/dist/style.css';
  @import '@vue-flow/core/dist/theme-default.css';
</style>
