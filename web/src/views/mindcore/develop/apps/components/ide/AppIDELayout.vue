<script setup lang="ts">
import { ref, provide, computed } from 'vue';

const props = defineProps<{
  appId: string;
  projectId?: string;
}>();

// 侧边栏状态
const primarySidebarVisible = ref(true);
const secondarySidebarVisible = ref(true);

// 提供全局状态
provide('appId', computed(() => props.appId));
provide('projectId', computed(() => props.projectId));
provide('primarySidebarVisible', primarySidebarVisible);
provide('secondarySidebarVisible', secondarySidebarVisible);

function togglePrimarySidebar() {
  primarySidebarVisible.value = !primarySidebarVisible.value;
}

function toggleSecondarySidebar() {
  secondarySidebarVisible.value = !secondarySidebarVisible.value;
}

defineExpose({
  togglePrimarySidebar,
  toggleSecondarySidebar,
});
</script>

<template>
  <div class="flex h-full w-full">
    <!-- 左侧资源侧边栏 -->
    <aside
      v-show="primarySidebarVisible"
      class="w-60 shrink-0 border-r bg-white"
    >
      <slot name="primary-sidebar" />
    </aside>

    <!-- 中间编辑区 -->
    <main class="flex min-w-0 flex-1 flex-col bg-gray-50">
      <slot name="main" />
    </main>

    <!-- 右侧配置侧边栏 -->
    <aside
      v-show="secondarySidebarVisible"
      class="w-72 shrink-0 border-l bg-white"
    >
      <slot name="secondary-sidebar" />
    </aside>
  </div>
</template>
