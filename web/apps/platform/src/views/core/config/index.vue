<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden">
    <!-- Header -->
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">
        系统设置
      </h1>

      <div class="flex items-center gap-3">
        <span
          v-if="saveState === 'saving'"
          class="text-xs text-muted-foreground"
        >
          保存中...
        </span>
        <span
          v-else-if="saveState === 'saved'"
          class="text-xs text-muted-foreground"
        >
          已保存
        </span>
      </div>
    </div>

    <!-- Horizontal tabs -->
    <div
      v-if="visibleTabs.length > 1"
      class="flex shrink-0 items-center gap-6 overflow-x-auto border-b border-[var(--hairline)]"
    >
      <button
        v-for="tab in visibleTabs"
        :key="tab.key"
        type="button"
        class="relative shrink-0 whitespace-nowrap pb-2.5 text-sm font-medium transition-colors"
        :class="
          currentTab?.key === tab.key
            ? 'text-pill-active-icon'
            : 'text-muted-foreground hover:text-foreground'
        "
        @click="type = tab.key"
      >
        {{ tab.name }}
        <span
          v-if="currentTab?.key === tab.key"
          class="absolute bottom-0 left-0 right-0 h-0.5 rounded-full bg-pill-active-icon"
        />
      </button>
    </div>

    <!-- Content -->
    <main
      v-if="contentLayout === 'panel'"
      class="flex min-h-0 flex-1 flex-col overflow-hidden pt-1"
    >
      <component
        :is="activeComponent"
        :key="`${type}-${currentTenantId}`"
        class="h-full min-h-0"
        @save-state="handleSaveState"
      />
    </main>

    <main
      v-else
      class="flex min-h-0 flex-1 flex-col overflow-hidden"
    >
      <div class="min-h-0 flex-1 overflow-y-auto pt-1 pb-8 pr-1">
        <component
          :is="activeComponent"
          :key="`${type}-${currentTenantId}`"
          @save-state="handleSaveState"
        />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onUnmounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { usePermission } from '@cool/shared/composables/usePermission';
import { useUserStore } from '@cool/shared/store/modules/user';

type SaveState = 'idle' | 'saving' | 'saved';

const BasicSetting = defineAsyncComponent(() => import('./basic.vue'));
const LoginSetting = defineAsyncComponent(() => import('./login.vue'));
const SecuritySetting = defineAsyncComponent(() => import('./security.vue'));
const MfaSetting = defineAsyncComponent(() => import('./mfa.vue'));
const UploadSetting = defineAsyncComponent(() => import('./storage.vue'));
const MessageSetting = defineAsyncComponent(() => import('./message.vue'));
const CertificateSetting = defineAsyncComponent(() => import('./certificates.vue'));
const AttributeSchemaSetting = defineAsyncComponent(() => import('./attribute-schemas.vue'));
const WebhookSetting = defineAsyncComponent(() => import('./webhooks.vue'));
const DomainSetting = defineAsyncComponent(() => import('./domains.vue'));
const AuthHooksSetting = defineAsyncComponent(() => import('./auth-hooks.vue'));

const typeTabList = [
  {
    name: '基本设置',
    key: 1,
    component: BasicSetting,
    layout: 'form',
    permissions: ['core.configuration.get_configuration_by_group'],
  },
  {
    name: '登录体验',
    key: 6,
    component: LoginSetting,
    layout: 'panel',
    permissions: ['core.configuration.get_configuration_by_group'],
  },
  {
    name: '安全策略',
    key: 9,
    component: SecuritySetting,
    layout: 'form',
    permissions: ['core.configuration.get_configuration_by_group'],
  },
  {
    name: '多因素认证',
    key: 12,
    component: MfaSetting,
    layout: 'form',
    permissions: ['core.configuration.get_configuration_by_group'],
  },
  {
    name: '存储配置',
    key: 8,
    component: UploadSetting,
    layout: 'form',
    permissions: ['core.configuration.get_configuration_by_group'],
  },
  {
    name: '消息设置',
    key: 10,
    component: MessageSetting,
    layout: 'panel',
    permissions: ['core.configuration.get_configuration_by_group'],
  },
  {
    name: '签名密钥',
    key: 13,
    component: CertificateSetting,
    layout: 'form',
    permissions: ['core.certificate.list_certificates'],
  },
  {
    name: '自定义属性',
    key: 14,
    component: AttributeSchemaSetting,
    layout: 'form',
    permissions: ['core.attribute_schema.list_attribute_schemas'],
  },
  {
    name: 'Webhook',
    key: 15,
    component: WebhookSetting,
    layout: 'form',
    permissions: ['core.webhook.list_webhooks'],
  },
  {
    name: '域名路由',
    key: 17,
    component: DomainSetting,
    layout: 'form',
    permissions: ['core.domain.list_domains'],
  },
  {
    name: '登录 Hook',
    key: 19,
    component: AuthHooksSetting,
    layout: 'form',
    permissions: ['core.auth_hook.list_auth_hooks'],
  },
] as const;

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const { currentTenantId } = storeToRefs(userStore);
const { hasPermission } = usePermission();

const visibleTabs = computed(() =>
  typeTabList.filter((item) => hasPermission([...item.permissions]))
);

const type = ref(Number(route.query.type || 1));
const saveState = ref<SaveState>('idle');
let savedTimer: ReturnType<typeof setTimeout> | null = null;

function clearSavedTimer() {
  if (savedTimer) {
    clearTimeout(savedTimer);
    savedTimer = null;
  }
}

function handleSaveState(state: SaveState) {
  clearSavedTimer();
  saveState.value = state;
  if (state === 'saved') {
    savedTimer = setTimeout(() => {
      saveState.value = 'idle';
      savedTimer = null;
    }, 2000);
  }
}

onUnmounted(() => {
  clearSavedTimer();
});

const currentTab = computed(
  () => visibleTabs.value.find((item) => item.key === type.value) ?? visibleTabs.value[0]
);
const activeComponent = computed(() => currentTab.value?.component ?? BasicSetting);
const contentLayout = computed(() => currentTab.value?.layout ?? 'card-form');

watch(
  [() => route.query.type, visibleTabs],
  ([next, tabs]) => {
    const requested = next ? Number(next) : undefined;
    if (requested && tabs.some((item) => item.key === requested)) {
      type.value = requested;
      return;
    }
    if (tabs.length > 0 && !tabs.some((item) => item.key === type.value)) {
      type.value = tabs[0].key;
    }
  },
  { immediate: true }
);

watch(type, (next) => {
  clearSavedTimer();
  saveState.value = 'idle';
  if (String(route.query.type || '') === String(next) && (next === 10 || !route.query.tab)) return;
  const nextQuery: Record<string, any> = { ...route.query, type: String(next) };
  if (next !== 10) {
    delete nextQuery.tab;
  }
  void router.replace({ query: nextQuery });
});
</script>
