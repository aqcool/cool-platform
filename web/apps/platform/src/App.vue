<template>
  <div class="h-screen overflow-hidden" :class="{ dark: isDark }">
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

import { LoadingBarProvider } from '@cool/ui/components/loading-bar';
import { Toaster } from '@cool/ui/components/ui/sonner';
import { TooltipProvider } from '@cool/ui/components/ui/tooltip';
import { useDarkMode, useThemeInit } from '@cool/shared/composables/useTheme';

const { isDark } = useDarkMode();
useThemeInit();
</script>
