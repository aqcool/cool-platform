<script setup lang="ts">
import { computed, defineAsyncComponent, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { usePermission } from '@cool/shared/composables/usePermission';

const UserView = defineAsyncComponent(() => import('../user/index.vue'));
const GroupView = defineAsyncComponent(() => import('../group/index.vue'));
const InvitationsTab = defineAsyncComponent(() => import('./InvitationsTab.vue'));
const ScimSyncTab = defineAsyncComponent(() => import('../config/scim-sync.vue'));

const route = useRoute();
const router = useRouter();
const { hasPermission } = usePermission();

const allTabs = [
  {
    key: 'member',
    label: '成员',
    permissions: ['core.account.list_accounts'],
  },
  {
    key: 'group',
    label: '用户组',
    permissions: ['core.group.list_groups'],
  },
  {
    key: 'invitation',
    label: '成员邀请',
    permissions: ['core.invitation.list_invitations'],
  },
  {
    key: 'scim',
    label: 'SCIM 同步',
    permissions: ['core.directory_sync.list_scim_tokens'],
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
  return visibleTabs.value[0]?.key || 'member';
});

function setTab(key: string) {
  if (key === activeTab.value) return;
  void router.replace({
    query: {
      ...route.query,
      tab: key,
      subTab: key === 'member' ? route.query.subTab : undefined,
      groupId: key === 'group' ? route.query.groupId : undefined,
    },
  });
}

watch(
  [visibleTabs, () => route.query.tab],
  ([tabs, rawTab]) => {
    const queryTab = String(rawTab || '');
    if (queryTab === 'dept') {
      void router.replace({ query: { ...route.query, tab: 'group' } });
      return;
    }
    if (queryTab === 'online') {
      void router.replace({ query: { ...route.query, tab: 'member', subTab: 'sessions' } });
      return;
    }
    if (tabs.length > 0 && queryTab && !tabs.some((t) => t.key === queryTab)) {
      void router.replace({ query: { ...route.query, tab: tabs[0].key } });
    }
  },
  { immediate: true }
);
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden">
    <div class="shrink-0">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">组织架构</h1>
    </div>

    <div
      v-if="visibleTabs.length > 1"
      class="flex shrink-0 items-center gap-6 border-b border-[var(--hairline)]"
    >
      <button
        v-for="tab in visibleTabs"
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

    <UserView v-if="activeTab === 'member'" class="min-h-0 flex-1" />
    <GroupView v-else-if="activeTab === 'group'" class="min-h-0 flex-1" />
    <InvitationsTab v-else-if="activeTab === 'invitation'" class="min-h-0 flex-1" />
    <div v-else-if="activeTab === 'scim'" class="min-h-0 flex-1 overflow-y-auto pt-1 pb-6">
      <ScimSyncTab />
    </div>
  </div>
</template>
