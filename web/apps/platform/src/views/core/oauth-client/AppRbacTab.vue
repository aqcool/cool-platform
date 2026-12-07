<script setup lang="ts">
import { computed, defineAsyncComponent, ref } from 'vue';
import { Plus, Search } from 'lucide-vue-next';
import type { OAuthClient } from '@cool/api/polaris/v1/oauth-client';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { usePermission } from '@cool/shared/composables/usePermission';

const RoleView = defineAsyncComponent(() => import('../role/index.vue'));
const PermissionView = defineAsyncComponent(() => import('../permission/index.vue'));

const props = defineProps<{
  client: OAuthClient;
}>();

const { hasPermission } = usePermission();

const activeSubTab = ref<'role' | 'permission'>('role');
const roleKeyword = ref('');
const roleViewRef = ref<{ openCreateModal?: () => void } | null>(null);

const appId = computed(() => String(props.client.id || '0'));

const visibleTabs = computed(() => {
  const tabs: Array<{ key: 'role' | 'permission'; label: string }> = [];
  if (hasPermission(['core.role.list'])) {
    tabs.push({ key: 'role', label: '应用角色' });
  }
  if (hasPermission(['core.permission.list', 'core.permission.group.list'])) {
    tabs.push({ key: 'permission', label: '应用权限' });
  }
  return tabs;
});

function handleCreateRole() {
  roleViewRef.value?.openCreateModal?.();
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-3">
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-3">
      <div
        v-if="visibleTabs.length > 1"
        class="inline-flex rounded-lg border border-[var(--hairline)] bg-surface p-0.5"
      >
        <button
          v-for="tab in visibleTabs"
          :key="tab.key"
          type="button"
          class="rounded-md px-3 py-1 text-xs font-medium transition-colors"
          :class="
            activeSubTab === tab.key
              ? 'bg-muted text-foreground'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="activeSubTab = tab.key"
        >
          {{ tab.label }}
        </button>
      </div>

      <div v-if="activeSubTab === 'role'" class="flex flex-wrap items-center gap-2">
        <div class="relative">
          <Search
            class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            v-model="roleKeyword"
            aria-label="搜索应用角色"
            placeholder="搜索角色名称、编码"
            class="h-8 w-44 pl-8 text-xs sm:w-56"
          />
        </div>
        <Button size="sm" class="h-8" @click="handleCreateRole">
          <Plus class="mr-1.5 size-3.5" />
          添加角色
        </Button>
      </div>
    </div>

    <div class="min-h-0 flex-1">
      <RoleView
        v-if="activeSubTab === 'role'"
        ref="roleViewRef"
        :app-id="appId"
        :keyword="roleKeyword"
        class="h-full"
        @clear-keyword="roleKeyword = ''"
      />
      <PermissionView v-else :app-id="appId" :embedded="true" class="h-full" />
    </div>
  </div>
</template>
