<script setup lang="ts">
import { computed, defineAsyncComponent, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';

const OperationLogView = defineAsyncComponent(() => import('./log/index.vue'));
const LoginLogView = defineAsyncComponent(() => import('./login-log/index.vue'));

const route = useRoute();
const router = useRouter();

const tabs = [
  { key: 'operation', label: '管理操作日志', component: OperationLogView },
  { key: 'login', label: '用户安全事件', component: LoginLogView },
] as const;

const activeTab = computed(() => {
  const queryTab = String(route.query.tab || '');
  if (tabs.some((t) => t.key === queryTab)) {
    return queryTab;
  }
  return 'operation';
});

const activeComponent = computed(
  () => tabs.find((t) => t.key === activeTab.value)?.component ?? OperationLogView
);

function setTab(key: string) {
  if (key === activeTab.value) return;
  void router.replace({ query: { ...route.query, tab: key } });
}

watch(
  () => route.query.tab,
  (val) => {
    if (val && !tabs.some((t) => t.key === String(val))) {
      void router.replace({ query: { ...route.query, tab: 'operation' } });
    }
  }
);
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden">
    <div class="shrink-0">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">审计日志</h1>
    </div>

    <div class="flex shrink-0 items-center gap-6 border-b border-[var(--hairline)]">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        class="relative pb-2.5 text-sm font-medium transition-colors"
        :class="
          activeTab === tab.key
            ? 'text-pill-active-icon'
            : 'text-muted-foreground hover:text-foreground'
        "
        @click="setTab(tab.key)"
      >
        {{ tab.label }}
        <span
          v-if="activeTab === tab.key"
          class="absolute bottom-0 left-0 right-0 h-0.5 rounded-full bg-pill-active-icon"
        />
      </button>
    </div>

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden">
      <component :is="activeComponent" :key="activeTab" class="h-full min-h-0" />
    </div>
  </div>
</template>
