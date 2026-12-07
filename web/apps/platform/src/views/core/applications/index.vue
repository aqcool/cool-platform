<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Plus, Search } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { usePermission } from '@cool/shared/composables/usePermission';

const OAuthClientView = defineAsyncComponent(() => import('../oauth-client/index.vue'));
const ApiKeyView = defineAsyncComponent(() => import('../apikey/index.vue'));
const SamlAppsView = defineAsyncComponent(() => import('../config/saml-apps.vue'));

const route = useRoute();
const router = useRouter();
const { hasPermission } = usePermission();

const keyword = ref('');
const activeViewRef = ref<{ openCreateModal?: () => void } | null>(null);

const allTabs = [
  {
    key: 'mine',
    label: '我的应用',
    component: OAuthClientView,
    isThirdParty: false,
    permissions: ['core.oauth_client.list_o_auth_clients'],
  },
  {
    key: 'third-party',
    label: '第三方应用',
    component: OAuthClientView,
    isThirdParty: true,
    permissions: ['core.oauth_client.list_o_auth_clients'],
  },
  {
    key: 'apikey',
    label: '访问密钥',
    component: ApiKeyView,
    isThirdParty: false,
    permissions: ['core.apikey.list_api_keys'],
  },
  {
    key: 'saml',
    label: 'SAML 应用',
    component: SamlAppsView,
    isThirdParty: false,
    permissions: ['core.saml.list_saml_apps'],
  },
] as const;

const visibleTabs = computed(() =>
  allTabs.filter((tab) => hasPermission([...tab.permissions]))
);

const activeTab = computed(() => {
  const queryTab = String(route.query.tab || '');
  if (visibleTabs.value.some((t) => t.key === queryTab)) {
    return queryTab;
  }
  return visibleTabs.value[0]?.key || 'mine';
});

const activeTabItem = computed(
  () => visibleTabs.value.find((t) => t.key === activeTab.value) ?? visibleTabs.value[0]
);

const activeComponent = computed(() => activeTabItem.value?.component ?? OAuthClientView);
const isAppTab = computed(
  () => activeTab.value === 'mine' || activeTab.value === 'third-party'
);
const primaryActionLabel = computed(() => {
  if (activeTab.value === 'apikey') return '创建密钥';
  if (activeTab.value === 'third-party') return '创建第三方应用';
  if (activeTab.value === 'saml') return '新建 SAML 应用';
  return '创建应用';
});
const searchPlaceholder = computed(() => {
  if (activeTab.value === 'apikey') return '搜索密钥名称';
  if (activeTab.value === 'third-party') return '搜索第三方应用名称';
  if (activeTab.value === 'saml') return '搜索 SAML 应用名称或 EntityID';
  return '搜索应用名称';
});
const activeTabProps = computed(() => {
  if (isAppTab.value) {
    return {
      isThirdParty: activeTabItem.value?.isThirdParty ?? false,
      keyword: keyword.value,
    };
  }
  return {
    keyword: keyword.value,
  };
});

function setTab(key: string) {
  if (key === activeTab.value) return;
  keyword.value = '';
  void router.replace({ query: { ...route.query, tab: key } });
}

function handleCreate() {
  activeViewRef.value?.openCreateModal?.();
}

watch(
  visibleTabs,
  (tabs) => {
    if (tabs.length > 0 && route.query.tab && !tabs.some((t) => t.key === route.query.tab)) {
      void router.replace({ query: { ...route.query, tab: tabs[0].key } });
    }
  },
  { immediate: true }
);
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden">
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">应用集成</h1>
        <p class="mt-1 text-[13px] text-muted-foreground">
          管理自建应用、接入的第三方应用以及服务端访问密钥
        </p>
      </div>

      <Button
        v-if="visibleTabs.length > 0"
        size="sm"
        class="h-9 rounded-xl px-3.5 text-xs font-medium"
        @click="handleCreate"
      >
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        {{ primaryActionLabel }}
      </Button>
    </div>

    <div
      v-if="visibleTabs.length > 0"
      class="mt-5 flex shrink-0 flex-wrap items-end justify-between gap-4 border-b border-[var(--hairline)]"
    >
      <div v-if="visibleTabs.length > 1" class="flex items-center gap-7">
        <button
          v-for="tab in visibleTabs"
          :key="tab.key"
          type="button"
          class="relative pb-3 text-sm font-medium transition-colors"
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

      <div class="pb-2.5">
        <div class="relative">
          <Search
            class="absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            id="applications-search"
            v-model="keyword"
            :placeholder="searchPlaceholder"
            class="h-9 w-56 rounded-xl bg-surface pl-9 text-xs sm:w-64"
          />
        </div>
      </div>
    </div>

    <div class="mt-5 flex min-h-0 flex-1 flex-col overflow-hidden">
      <component
        :is="activeComponent"
        ref="activeViewRef"
        :key="activeTab"
        v-bind="activeTabProps"
        class="min-h-0 flex-1"
      />
    </div>
  </div>
</template>
