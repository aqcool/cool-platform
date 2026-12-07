<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { RouterLink, useRoute, useRouter } from 'vue-router';
import { useRequest } from 'alova/client';
import { useClipboard } from '@vueuse/core';
import { ChevronDown, ChevronRight, Copy, Trash2 } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { listOAuthClients, type OAuthClient } from '@cool/api/polaris/v1/oauth-client';
import { deleteRole, getRole } from '@cool/api/polaris/v1/role';
import type { Role } from '@cool/api/types/polaris/v1/role';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { usePermission } from '@cool/shared/composables/usePermission';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@cool/ui/components/ui/empty';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import RoleBasicSettings from './editRoleBasic.vue';
import RolePermissions from './editPermissionAuth.vue';
import RoleInclusions from './editRoleInclusions.vue';
import RoleMembers from './editRoleUsers.vue';

type RoleTabKey = 'basic' | 'permissions' | 'inclusions' | 'members';

const props = defineProps<{ id: string }>();
const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const { copy } = useClipboard();
const { hasPermission, hasEveryPermission } = usePermission();
const { data: role, loading, error, send: loadRole } = useRequest(() => getRole(props.id));

watch(
  () => props.id,
  () => {
    void loadRole();
  }
);

const canEdit = computed(() => hasPermission(['core.role.update_role']));
const canDelete = computed(
  () => !role.value?.is_builtin && props.id !== '1' && hasPermission(['core.role.delete_role'])
);
const canViewPermissions = computed(() => hasPermission(['core.role.get_role_permissions']));
const canViewInclusions = computed(() => hasPermission(['core.role.get_included_roles']));
const canViewMembers = computed(() =>
  hasEveryPermission(['core.role.get_role_users', 'core.account.list_accounts'])
);

const isAppRole = computed(() => String(role.value?.app_id || '0') !== '0');
const listRoute = computed(() => ({
  name: 'access',
  ...(isAppRole.value ? { query: { app_id: String(role.value?.app_id) } } : {}),
}));

const clientNameMap = ref<Map<string, string>>(new Map());
const appLabel = computed(() => {
  const appId = String(role.value?.app_id || '0');
  if (appId === '0') return '全局';
  return clientNameMap.value.get(appId) || `应用 #${appId}`;
});

onMounted(async () => {
  if (!hasPermission(['core.oauth_client.list'])) return;
  try {
    const res = await listOAuthClients({ page: 1, page_size: 200 });
    clientNameMap.value = new Map(
      (res.items || []).map((client: OAuthClient) => [String(client.id), client.name] as const)
    );
  } catch {
    clientNameMap.value = new Map();
  }
});

// 路线 B（对齐 Keycloak）：全局角色不展示散装 API 权限配置，仅做角色组合；应用角色展示权限配置。
const visibleTabs = computed(() => {
  const tabs: Array<{ key: RoleTabKey; label: string }> = [{ key: 'basic', label: '基本设置' }];
  if (isAppRole.value && canViewPermissions.value) {
    tabs.push({ key: 'permissions', label: '权限配置' });
  }
  if (canViewInclusions.value) {
    tabs.push({ key: 'inclusions', label: '关联的角色' });
  }
  if (canViewMembers.value) {
    tabs.push({ key: 'members', label: '成员管理' });
  }
  return tabs;
});

const tab = computed<RoleTabKey>(() => {
  const queryTab = String(route.query.tab || '');
  const matched = visibleTabs.value.find((item) => item.key === queryTab);
  return matched ? matched.key : visibleTabs.value[0].key;
});

const visited = reactive(new Set<RoleTabKey>());
watch(tab, (value) => visited.add(value), { immediate: true });

function setTab(key: RoleTabKey) {
  if (key === tab.value) return;
  void router.replace({ query: { ...route.query, tab: key } });
}

async function copyRoleKey(key: string) {
  if (!key) return;
  await copy(key);
  toast.success('角色编码已复制');
}

async function removeRole(record: Role) {
  const confirmed = await confirm.show({
    title: '删除角色',
    content: `确定要删除角色“${record.name}”吗？此操作不可撤销。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!confirmed) return;
  try {
    await deleteRole(record.id);
    toast.success('角色已删除');
    await router.replace(listRoute.value);
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '删除角色失败');
  }
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <nav class="flex shrink-0 items-center gap-1.5 text-xs text-muted-foreground" aria-label="面包屑">
      <RouterLink :to="listRoute" class="transition-colors hover:text-foreground">
        角色管理
      </RouterLink>
      <template v-if="appLabel">
        <ChevronRight class="size-3.5" />
        <span>{{ appLabel }}</span>
      </template>
      <ChevronRight class="size-3.5" />
      <span class="text-foreground">角色详情</span>
    </nav>

    <template v-if="role">
      <header class="flex shrink-0 flex-wrap items-start justify-between gap-4">
        <div class="min-w-0 space-y-1">
          <div class="flex flex-wrap items-center gap-2.5">
            <h1 class="break-all text-2xl font-semibold tracking-tight text-foreground">
              {{ role.name }}
            </h1>
            <button
              v-if="role.included_role_ids?.length && canViewInclusions"
              type="button"
              class="rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              @click="setTab('inclusions')"
            >
              <Badge
                variant="secondary"
                class="cursor-pointer font-normal hover:bg-muted"
              >
                复合
              </Badge>
            </button>
            <Badge
              v-else-if="role.included_role_ids?.length"
              variant="secondary"
              class="font-normal"
            >
              复合
            </Badge>
            <Badge v-if="role.status !== 1" variant="secondary" class="font-normal text-muted-foreground">
              禁用
            </Badge>
          </div>
          <p v-if="role.remark" class="text-[13px] text-muted-foreground">
            {{ role.remark }}
          </p>
        </div>

        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <Button variant="outline" size="sm" class="shrink-0 bg-surface">
              操作 <ChevronDown class="ml-1 size-3.5 text-muted-foreground" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuGroup>
              <DropdownMenuItem @select="copyRoleKey(role.key)">
                <Copy /> 复制角色编码
              </DropdownMenuItem>
            </DropdownMenuGroup>
            <template v-if="canDelete">
              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuItem variant="destructive" @select="removeRole(role)">
                  <Trash2 /> 删除角色
                </DropdownMenuItem>
              </DropdownMenuGroup>
            </template>
          </DropdownMenuContent>
        </DropdownMenu>
      </header>

      <div class="shrink-0 border-b border-[var(--hairline)]">
        <div class="flex items-center gap-7" role="tablist" aria-label="角色详情">
          <button
            v-for="item in visibleTabs"
            :key="item.key"
            type="button"
            role="tab"
            :aria-selected="tab === item.key"
            class="relative pb-3 text-sm font-medium transition-colors"
            :class="
              tab === item.key
                ? 'text-pill-active-icon'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="setTab(item.key)"
          >
            {{ item.label }}
            <span
              v-if="tab === item.key"
              class="absolute bottom-0 left-0 right-0 h-0.5 rounded-full bg-pill-active-icon"
            />
          </button>
        </div>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto pr-1 pb-4">
        <RoleBasicSettings
          v-if="visited.has('basic')"
          v-show="tab === 'basic'"
          :role="role"
          :editable="canEdit"
          @saved="loadRole()"
        />
        <RolePermissions
          v-if="isAppRole && canViewPermissions && visited.has('permissions')"
          v-show="tab === 'permissions'"
          :role="role"
          @saved="loadRole()"
        />
        <RoleInclusions
          v-if="canViewInclusions && visited.has('inclusions')"
          v-show="tab === 'inclusions'"
          :role="role"
          @saved="loadRole()"
        />
        <RoleMembers
          v-if="canViewMembers && visited.has('members')"
          v-show="tab === 'members'"
          :role="role"
        />
      </div>
    </template>

    <div v-else-if="loading" class="space-y-4">
      <Skeleton class="h-12 w-64 rounded-xl" />
      <Skeleton class="h-9 w-72 rounded-lg" />
      <Skeleton class="h-64 w-full rounded-2xl" />
    </div>

    <Empty v-else>
      <EmptyHeader>
        <EmptyTitle>无法加载角色详情</EmptyTitle>
        <EmptyDescription v-if="error">{{ error.message }}</EmptyDescription>
      </EmptyHeader>
      <Button variant="outline" size="sm" @click="loadRole()">重试</Button>
    </Empty>
  </div>
</template>
