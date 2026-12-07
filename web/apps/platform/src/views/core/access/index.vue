<script setup lang="ts">
import { defineAsyncComponent, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Plus, Search } from 'lucide-vue-next';
import { listOAuthClients, type OAuthClient } from '@cool/api/polaris/v1/oauth-client';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { usePermission } from '@cool/shared/composables/usePermission';

const RoleView = defineAsyncComponent(() => import('../role/index.vue'));

const route = useRoute();
const router = useRouter();
const { hasPermission } = usePermission();

const roleKeyword = ref('');
const roleViewRef = ref<{ openCreateModal?: () => void } | null>(null);
const appClients = ref<OAuthClient[]>([]);
const selectedAppId = ref(String(route.query.app_id || '0'));

function handleCreateRole() {
  roleViewRef.value?.openCreateModal?.();
}

function handleAppChange(value: unknown) {
  const next = String(value || '0');
  selectedAppId.value = next;
  void router.replace({
    query: {
      ...route.query,
      tab: undefined,
      app_id: next === '0' ? undefined : next,
    },
  });
}

async function loadApps() {
  if (!hasPermission(['core.oauth_client.list'])) return;
  try {
    const res = await listOAuthClients({ page: 1, page_size: 200 });
    appClients.value = res?.items || [];
  } catch {
    appClients.value = [];
  }
}

onMounted(() => {
  void loadApps();
});
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden">
    <div class="shrink-0">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">角色管理</h1>
    </div>

    <div class="flex shrink-0 flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5">
        <Select :model-value="selectedAppId" @update:model-value="handleAppChange">
          <SelectTrigger aria-label="范围" class="h-8 w-44 text-xs">
            <SelectValue placeholder="全局" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="0">全局</SelectItem>
            <SelectItem
              v-for="app in appClients"
              :key="String(app.id)"
              :value="String(app.id)"
            >
              {{ app.name }}
            </SelectItem>
          </SelectContent>
        </Select>

        <div class="relative">
          <Search
            class="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            id="role-search"
            v-model="roleKeyword"
            aria-label="搜索角色"
            placeholder="搜索角色"
            class="h-8 w-56 pl-8 text-xs sm:w-64"
          />
        </div>
      </div>

      <Button size="sm" class="h-8" @click="handleCreateRole">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        创建角色
      </Button>
    </div>

    <RoleView
      ref="roleViewRef"
      :app-id="selectedAppId"
      :keyword="roleKeyword"
      class="min-h-0 flex-1"
      @clear-keyword="roleKeyword = ''"
    />
  </div>
</template>
