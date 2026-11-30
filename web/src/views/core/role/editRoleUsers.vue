<script lang="ts" setup>
import { computed, ref } from 'vue';
import { Search, Trash2, UserPlus, Users } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import type { Account } from '@/api/types/core/v1/account';
import { listAccounts } from '@/api/core/v1/account';
import { assignRoleToUser, getRoleUsers, revokeRoleFromUser } from '@/api/core/v1/role';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { useConfirm } from '@/composables/useConfirm';

interface RoleRecord {
  id: string | number;
  name?: string;
}

const confirm = useConfirm();

const showModal = ref(false);
const loading = ref(false);
const submitting = ref(false);
const removingUserId = ref<string | null>(null);
const activeTab = ref<'assigned' | 'add'>('assigned');

const currentRole = ref<RoleRecord | null>(null);
const allUsers = ref<Account[]>([]);
const assignedUserIds = ref<string[]>([]);
const selectedToAdd = ref<string[]>([]);
const keyword = ref('');

const assignedIdSet = computed(() => new Set(assignedUserIds.value.map(String)));

const assignedUsers = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  return allUsers.value.filter((user) => {
    if (!assignedIdSet.value.has(String(user.id))) return false;
    if (!q) return true;
    return (
      user.username?.toLowerCase().includes(q) ||
      user.real_name?.toLowerCase().includes(q) ||
      user.email?.toLowerCase().includes(q) ||
      user.mobile?.toLowerCase().includes(q)
    );
  });
});

const unassignedUsers = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  return allUsers.value.filter((user) => {
    if (assignedIdSet.value.has(String(user.id))) return false;
    if (!q) return true;
    return (
      user.username?.toLowerCase().includes(q) ||
      user.real_name?.toLowerCase().includes(q) ||
      user.email?.toLowerCase().includes(q) ||
      user.mobile?.toLowerCase().includes(q)
    );
  });
});

async function loadData(roleId: string | number) {
  loading.value = true;
  try {
    const [roleUsersRes, accountsRes] = await Promise.all([
      getRoleUsers(roleId),
      listAccounts({ page: 1, page_size: 200 }),
    ]);
    assignedUserIds.value = (roleUsersRes.user_ids || []).map(String);
    allUsers.value = accountsRes.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载角色成员失败');
  } finally {
    loading.value = false;
  }
}

async function openModal(role: RoleRecord) {
  currentRole.value = role;
  activeTab.value = 'assigned';
  keyword.value = '';
  selectedToAdd.value = [];
  showModal.value = true;
  await loadData(role.id);
}

function closeModal() {
  showModal.value = false;
  selectedToAdd.value = [];
}

function toggleSelectUser(userId: string, checked: boolean | 'indeterminate') {
  if (checked === true) {
    if (!selectedToAdd.value.includes(userId)) {
      selectedToAdd.value = [...selectedToAdd.value, userId];
    }
    return;
  }
  selectedToAdd.value = selectedToAdd.value.filter((id) => id !== userId);
}

async function handleAssignSelected() {
  if (!currentRole.value || selectedToAdd.value.length === 0) return;

  submitting.value = true;
  try {
    await assignRoleToUser(currentRole.value.id, selectedToAdd.value);
    toast.success(`已添加 ${selectedToAdd.value.length} 名成员`);
    selectedToAdd.value = [];
    await loadData(currentRole.value.id);
    activeTab.value = 'assigned';
  } catch (error: any) {
    toast.error(error?.message || '添加成员失败');
  } finally {
    submitting.value = false;
  }
}

async function handleRevokeUser(user: Account) {
  if (!currentRole.value) return;

  const confirmed = await confirm.show({
    title: '移除角色成员',
    content: `确定要将用户 "${user.real_name || user.username}" 从角色 "${currentRole.value.name}" 中移除吗？`,
    confirmText: '移除',
    cancelText: '取消',
  });
  if (!confirmed) return;

  removingUserId.value = String(user.id);
  try {
    await revokeRoleFromUser(currentRole.value.id, user.id);
    toast.success('已移除成员');
    await loadData(currentRole.value.id);
  } catch (error: any) {
    toast.error(error?.message || '移除成员失败');
  } finally {
    removingUserId.value = null;
  }
}

defineExpose({
  openModal,
});
</script>

<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeModal()">
    <DialogContent class="sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          <Users class="h-5 w-5 text-primary" />
          角色成员管理 - {{ currentRole?.name }}
        </DialogTitle>
        <DialogDescription>
          查看当前角色下的成员，或将本租户用户批量分配到该角色。
        </DialogDescription>
      </DialogHeader>

      <div class="space-y-3">
        <!-- 切换标签与搜索 -->
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-1 rounded-lg bg-muted p-1">
            <button
              type="button"
              class="rounded-md px-3 py-1 text-xs font-medium transition-colors"
              :class="
                activeTab === 'assigned'
                  ? 'bg-background text-foreground shadow-xs'
                  : 'text-muted-foreground hover:text-foreground'
              "
              @click="activeTab = 'assigned'"
            >
              已分配成员 ({{ assignedUserIds.length }})
            </button>
            <button
              type="button"
              class="rounded-md px-3 py-1 text-xs font-medium transition-colors"
              :class="
                activeTab === 'add'
                  ? 'bg-background text-foreground shadow-xs'
                  : 'text-muted-foreground hover:text-foreground'
              "
              @click="activeTab = 'add'"
            >
              添加成员 ({{ unassignedUsers.length }})
            </button>
          </div>

          <div class="relative w-56">
            <Search
              class="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="keyword"
              placeholder="搜索用户名、姓名、邮箱"
              class="h-8 pl-8 text-xs"
            />
          </div>
        </div>

        <!-- 列表主体 -->
        <div class="max-h-[400px] min-h-[220px] overflow-y-auto rounded-md border">
          <div v-if="loading" class="flex h-48 items-center justify-center">
            <Spinner />
            <span class="ml-2 text-sm text-muted-foreground">加载中...</span>
          </div>

          <!-- 已分配成员列表 -->
          <template v-else-if="activeTab === 'assigned'">
            <div
              v-if="assignedUsers.length === 0"
              class="flex h-48 items-center justify-center text-sm text-muted-foreground"
            >
              当前角色暂无成员
            </div>
            <div v-else class="divide-y">
              <div
                v-for="user in assignedUsers"
                :key="user.id"
                class="flex items-center justify-between gap-3 px-3 py-2.5 hover:bg-muted/30"
              >
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <span class="text-sm font-medium truncate">
                      {{ user.real_name || user.username }}
                    </span>
                    <code class="rounded bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
                      @{{ user.username }}
                    </code>
                    <Badge
                      :variant="user.status === 1 ? 'outline' : 'destructive'"
                      class="text-[11px]"
                    >
                      {{ user.status === 1 ? '正常' : '禁用' }}
                    </Badge>
                  </div>
                  <div class="mt-0.5 truncate text-xs text-muted-foreground">
                    {{ user.email || user.mobile || '未填写联系方式' }}
                  </div>
                </div>
                <Button
                  variant="ghost"
                  size="sm"
                  class="shrink-0 text-destructive hover:text-destructive"
                  :disabled="removingUserId === String(user.id)"
                  @click="handleRevokeUser(user)"
                >
                  <Trash2 class="mr-1 h-3.5 w-3.5" />
                  移除
                </Button>
              </div>
            </div>
          </template>

          <!-- 可添加成员列表 -->
          <template v-else>
            <div
              v-if="unassignedUsers.length === 0"
              class="flex h-48 items-center justify-center text-sm text-muted-foreground"
            >
              没有可添加的用户
            </div>
            <div v-else class="divide-y">
              <label
                v-for="user in unassignedUsers"
                :key="user.id"
                class="flex cursor-pointer items-center gap-3 px-3 py-2.5 hover:bg-muted/30"
              >
                <Checkbox
                  :model-value="selectedToAdd.includes(String(user.id))"
                  @update:model-value="(val) => toggleSelectUser(String(user.id), val)"
                />
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <span class="text-sm font-medium truncate">
                      {{ user.real_name || user.username }}
                    </span>
                    <code class="rounded bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
                      @{{ user.username }}
                    </code>
                  </div>
                  <div class="mt-0.5 truncate text-xs text-muted-foreground">
                    {{ user.email || user.mobile || '未填写联系方式' }}
                  </div>
                </div>
              </label>
            </div>
          </template>
        </div>
      </div>

      <DialogFooter class="gap-2 sm:gap-2">
        <Button type="button" variant="outline" @click="closeModal">关闭</Button>
        <Button
          v-if="activeTab === 'add'"
          type="button"
          :disabled="selectedToAdd.length === 0 || submitting"
          @click="handleAssignSelected"
        >
          <UserPlus class="mr-1.5 h-4 w-4" />
          {{ submitting ? '添加中...' : `添加所选 (${selectedToAdd.length})` }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
