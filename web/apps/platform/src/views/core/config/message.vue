<script setup lang="ts">
import { computed, defineAsyncComponent, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { usePermission } from '@cool/shared/composables/usePermission';

const EmailServicePanel = defineAsyncComponent(
  () => import('./components/message-email-service.vue')
);
const SmsServicePanel = defineAsyncComponent(
  () => import('./components/message-sms-service.vue')
);

type MessageTabKey = 'email' | 'sms';

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const route = useRoute();
const router = useRouter();
const { hasPermission } = usePermission();

const visibleTabs = computed(() => {
  const tabs: Array<{ key: MessageTabKey; label: string }> = [];
  const hasConfigPerm = hasPermission(['core.configuration.get_configuration_by_group']);
  if (hasConfigPerm) {
    tabs.push({ key: 'email', label: '邮件服务' });
    tabs.push({ key: 'sms', label: '短信服务' });
  }
  return tabs;
});

const activeTab = computed<MessageTabKey>(() => {
  const queryTab = String(route.query.tab || '') as MessageTabKey;
  if (visibleTabs.value.some((t) => t.key === queryTab)) {
    return queryTab;
  }
  return visibleTabs.value[0]?.key || 'email';
});

function setTab(key: MessageTabKey) {
  if (key === activeTab.value) return;
  void router.replace({
    query: {
      ...route.query,
      tab: key,
    },
  });
}

watch(
  visibleTabs,
  (tabs) => {
    const queryTab = String(route.query.tab || '');
    if (tabs.length > 0 && queryTab && !tabs.some((t) => t.key === queryTab)) {
      void router.replace({ query: { ...route.query, tab: tabs[0].key } });
    }
  },
  { immediate: true }
);
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden">
    <div v-if="visibleTabs.length > 1" class="shrink-0">
      <div
        class="inline-flex items-center gap-0.5 rounded-lg border border-[var(--hairline)] bg-surface p-0.5"
      >
        <button
          v-for="tab in visibleTabs"
          :key="tab.key"
          type="button"
          class="h-7 rounded-md px-3 text-xs font-medium transition-colors"
          :class="
            activeTab === tab.key
              ? 'bg-foreground text-background'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="setTab(tab.key)"
        >
          {{ tab.label }}
        </button>
      </div>
    </div>

    <div class="min-h-0 flex-1 overflow-hidden">
      <EmailServicePanel
        v-if="activeTab === 'email'"
        @save-state="(state) => emit('save-state', state)"
      />
      <SmsServicePanel
        v-else-if="activeTab === 'sms'"
        @save-state="(state) => emit('save-state', state)"
      />
    </div>
  </div>
</template>
