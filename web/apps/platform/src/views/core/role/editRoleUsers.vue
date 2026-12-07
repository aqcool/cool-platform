<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { RouterLink } from 'vue-router';
import { Search, UserPlus, Users } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import type { Account } from '@cool/api/types/polaris/v1/account';
import type { Role } from '@cool/api/types/polaris/v1/role';
import { listAccounts } from '@cool/api/polaris/v1/account';
import { listGroups, type UserGroup } from '@cool/api/polaris/v1/group';
import { assignRoleToUser, getRoleUsers, revokeRoleFromUser } from '@cool/api/polaris/v1/role';
import { usePermission } from '@cool/shared/composables/usePermission';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Input } from '@cool/ui/components/ui/input';
import { Spinner } from '@cool/ui/components/ui/spinner';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';

const props = defineProps<{ role: Role }>();
const { hasPermission } = usePermission();
const canAssign = computed(() => hasPermission(['core.role.assign_role_to_user']));
const canRevoke = computed(() => hasPermission(['core.role.revoke_role_from_user']));
const loading = ref(true);
const saving = ref(false);
const loadError = ref('');
const adding = ref(false);
const pendingRemoval = ref<string | null>(null);
const allUsers = ref<Account[]>([]);
const allGroups = ref<Map<string, UserGroup>>(new Map());
const assignedGroupIds = ref<string[]>([]);
const assigned = ref(new Set<string>());
const selected = ref(new Set<string>());
const keyword = ref('');

const assignedGroups = computed(() =>
  assignedGroupIds.value.map((id) => ({
    id,
    name: allGroups.value.get(id)?.name || `用户组 #${id}`,
    code: allGroups.value.get(id)?.code || '',
    disabled: allGroups.value.get(id)?.status === 2,
  }))
);

const shownUsers = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  return allUsers.value.filter(
    (user) =>
      assigned.value.has(String(user.id)) === !adding.value &&
      (!q ||
        [user.username, user.real_name, user.email, user.mobile].some((text) =>
          text?.toLowerCase().includes(q)
        ))
  );
});

async function loadAccounts() {
  const pageSize = 200;
  const getPage = (page: number) => listAccounts({ page, page_size: pageSize, order_by: 'id' });
  const first = await getPage(1);
  const pageCount = Math.ceil(first.total / pageSize);
  const pages = await Promise.all(
    Array.from({ length: Math.max(0, pageCount - 1) }, (_, i) => getPage(i + 2))
  );
  return [first, ...pages].flatMap((page) => page.items || []);
}

async function refreshAssigned() {
  const { user_ids, group_ids } = await getRoleUsers(props.role.id);
  assigned.value = new Set((user_ids || []).map(String));
  assignedGroupIds.value = (group_ids || []).map(String);
  for (const id of assigned.value) selected.value.delete(id);
}

async function loadData() {
  loading.value = true;
  loadError.value = '';
  try {
    const [users, groupRes] = await Promise.all([
      loadAccounts(),
      listGroups({ page: 1, page_size: 200 }).catch(() => ({ items: [] as UserGroup[] })),
      refreshAssigned(),
    ]);
    allUsers.value = users;
    allGroups.value = new Map((groupRes.items || []).map((g) => [String(g.id), g]));
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载成员失败';
  } finally {
    loading.value = false;
  }
}

function setAdding(value: boolean) {
  adding.value = value;
  selected.value.clear();
  pendingRemoval.value = null;
  keyword.value = '';
}

function selectUser(id: string, checked: boolean) {
  if (checked) selected.value.add(id);
  else selected.value.delete(id);
}

async function updateMembers(removeId?: string) {
  saving.value = true;
  try {
    if (removeId) {
      await revokeRoleFromUser(props.role.id, removeId);
      toast.success('成员已移除');
    } else {
      const ids = [...selected.value];
      await assignRoleToUser(props.role.id, ids);
      setAdding(false);
      toast.success(`已添加 ${ids.length} 名成员`);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '更新成员失败');
  } finally {
    pendingRemoval.value = null;
    try {
      await refreshAssigned();
    } catch (err) {
      loadError.value = err instanceof Error ? err.message : '加载成员失败';
    }
    saving.value = false;
  }
}

watch(
  () => props.role.id,
  () => {
    setAdding(false);
    void loadData();
  },
  { immediate: true }
);
</script>

<template>
  <div class="space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="relative">
        <Search
          class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          v-model="keyword"
          aria-label="搜索成员"
          placeholder="搜索成员"
          class="h-8 w-56 pl-8 text-xs sm:w-64"
        />
      </div>

      <div v-if="canAssign && !loadError && !loading" class="flex flex-wrap items-center gap-2">
        <template v-if="adding">
          <Button variant="outline" size="sm" class="h-8" :disabled="saving" @click="setAdding(false)">
            取消
          </Button>
          <Button size="sm" class="h-8" :disabled="!selected.size || saving" @click="updateMembers()">
            <Spinner v-if="saving" /><UserPlus v-else class="mr-1.5 size-3.5" /> 确认添加
          </Button>
        </template>
        <Button v-else size="sm" class="h-8" :disabled="saving" @click="setAdding(true)">
          <UserPlus class="mr-1.5 size-3.5" /> 添加成员
        </Button>
      </div>
    </div>

    <div class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <Table>
        <TableHeader class="bg-surface">
          <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
            <TableHead v-if="adding" class="w-10 pl-4" />
            <TableHead class="w-44 font-medium" :class="{ 'pl-5': !adding }">姓名</TableHead>
            <TableHead class="w-40 font-medium">账号</TableHead>
            <TableHead class="font-medium">联系方式</TableHead>
            <TableHead class="w-24 font-medium">状态</TableHead>
            <TableHead v-if="canRevoke && !adding" class="w-32 pr-4 text-right" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading" class="hover:bg-transparent">
            <TableCell
              :colspan="4 + (adding ? 1 : 0) + (canRevoke && !adding ? 1 : 0)"
              class="h-32 text-center text-sm text-muted-foreground"
            >
              正在加载...
            </TableCell>
          </TableRow>

          <TableRow v-else-if="loadError" class="hover:bg-transparent">
            <TableCell
              :colspan="4 + (adding ? 1 : 0) + (canRevoke && !adding ? 1 : 0)"
              class="h-32 text-center text-sm text-destructive"
            >
              {{ loadError }}
              <Button size="sm" variant="link" class="ml-1 h-auto p-0" @click="loadData">
                重试
              </Button>
            </TableCell>
          </TableRow>

          <TableRow v-else-if="!shownUsers.length" class="hover:bg-transparent">
            <TableCell
              :colspan="4 + (adding ? 1 : 0) + (canRevoke && !adding ? 1 : 0)"
              class="h-32 text-center text-sm text-muted-foreground"
            >
              {{ keyword.trim() ? '没有匹配的成员' : adding ? '暂无可添加的成员' : '当前角色暂无成员' }}
            </TableCell>
          </TableRow>

          <TableRow
            v-for="user in shownUsers"
            v-else
            :key="user.id"
            class="h-11 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
          >
            <TableCell v-if="adding" class="pl-4">
              <Checkbox
                :id="'member-' + user.id"
                :model-value="selected.has(String(user.id))"
                :disabled="saving"
                :aria-label="user.real_name || user.username"
                @update:model-value="(value) => selectUser(String(user.id), value === true)"
              />
            </TableCell>
            <TableCell :class="{ 'pl-5': !adding }">
              <component
                :is="adding ? 'label' : 'span'"
                :for="adding ? 'member-' + user.id : undefined"
                class="font-medium text-foreground"
                :class="{ 'cursor-pointer': adding }"
              >
                {{ user.real_name || user.username }}
              </component>
            </TableCell>
            <TableCell class="font-mono text-xs text-muted-foreground">
              {{ user.username }}
            </TableCell>
            <TableCell class="text-sm text-muted-foreground">
              {{ user.email || user.mobile || '—' }}
            </TableCell>
            <TableCell
              class="text-sm"
              :class="user.status === 1 ? 'text-foreground' : 'text-muted-foreground'"
            >
              {{ user.status === 1 ? '正常' : '禁用' }}
            </TableCell>
            <TableCell v-if="canRevoke && !adding" class="pr-4 text-right">
              <div class="inline-flex items-center gap-1.5">
                <template v-if="pendingRemoval === String(user.id)">
                  <Button size="sm" variant="ghost" :disabled="saving" @click="pendingRemoval = null">
                    取消
                  </Button>
                  <Button
                    size="sm"
                    variant="destructive"
                    :disabled="saving"
                    @click="updateMembers(String(user.id))"
                  >
                    确认移除
                  </Button>
                </template>
                <Button
                  v-else
                  size="sm"
                  variant="ghost"
                  class="text-muted-foreground hover:text-destructive"
                  :disabled="saving"
                  @click="pendingRemoval = String(user.id)"
                >
                  移除
                </Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <div
      v-if="!loading && !loadError && !adding"
      class="space-y-2 rounded-xl border border-[var(--hairline)] bg-surface p-4"
    >
      <div class="flex items-center justify-between gap-2">
        <span class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
          <Users class="size-3.5 text-muted-foreground" />
          关联的用户组（{{ assignedGroups.length }}）
        </span>
        <span class="text-[11px] text-muted-foreground">组内启用的成员自动继承此角色权限</span>
      </div>
      <div v-if="assignedGroups.length > 0" class="flex flex-wrap gap-2">
        <RouterLink
          v-for="group in assignedGroups"
          :key="group.id"
          :to="{ path: '/core/organization', query: { tab: 'group', groupId: group.id } }"
          class="inline-flex items-center gap-1.5 rounded-lg border border-[var(--hairline)] bg-background px-2.5 py-1 text-xs transition-colors hover:border-foreground/30 hover:text-pill-active-icon"
        >
          <span class="font-medium">{{ group.name }}</span>
          <span v-if="group.code" class="font-mono text-[11px] text-muted-foreground">
            {{ group.code }}
          </span>
          <span v-if="group.disabled" class="text-[11px] text-destructive">已禁用</span>
        </RouterLink>
      </div>
      <p v-else class="text-xs text-muted-foreground">暂无绑定此角色的用户组</p>
    </div>
  </div>
</template>
