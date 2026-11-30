<template>
  <div class="flex flex-col w-full flex-1 min-h-0 overflow-auto gap-4">
    <!-- 欢迎区域 -->
    <WelcomeHeader class="animate-fade-in shrink-0" />

    <!-- 快速开始 -->
    <QuickStart class="animate-fade-in-up animation-delay-100 shrink-0" />

    <!-- 最近活动 + 资源概览 -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 animate-fade-in-up animation-delay-200 flex-1 min-h-0">
      <RecentActivity class="min-h-0" />
      <ResourcesOverview class="min-h-0" />
    </div>
  </div>
</template>

<script lang="ts" setup>
import WelcomeHeader from './components/WelcomeHeader.vue';
import QuickStart from './components/QuickStart.vue';
import RecentActivity from './components/RecentActivity.vue';
import ResourcesOverview from './components/ResourcesOverview.vue';
</script>