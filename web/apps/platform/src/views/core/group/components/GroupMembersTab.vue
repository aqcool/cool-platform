<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { RouterLink } from 'vue-router';
import { watchDebounced } from '@vueuse/core';
import { usePagination } from 'alova/client';
import { Plus, Search, Star, UserMinus, Users } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { listAccounts } from '@cool/api/polaris/v1/account';
import {
  addGroupMembers,
  listGroupMembers,
  removeGroupMembers,
  setGroupMemberPrimary,
  type GroupMember,
} from '@cool/api/polaris/v1/group';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { Avatar, AvatarFallback, AvatarImage } from '@cool/ui/components/ui/avatar';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { usePermission } from '@cool/shared/composables/usePermission';

const props = defineProps<{
  groupId: string;
  groupName: string;
  groupDisabled?: boolean;
}>();

const emit = defineEmits<{ (e: 'changed'): void }>();

const confirm = useConfirm();
const { hasPermission } = usePermission();

const canAddMember = computed(() => hasPermission(['core.group.add_group_members']));
const canRemoveMember = computed(() => hasPermission(['core.group.remove_group_members']));
const canSetPrimary = computed(() => hasPermission(['core.group.set_group_member_primary']));
const settingPrimaryId = ref<string>('');

const keyword = ref('');
const debouncedKeyword = ref('');

watchDebounced(
  keyword,
  (val) => {
    debouncedKeyword.value = val.trim();
  },
  { debounce: 300 }
);

const queryKey = computed(() => `${props.groupId}:${debouncedKeyword.value}`);

const {
  loading,
  data: members,
  page,
  pageSize,
  pageCount,
  total,
  refresh,
} = usePagination(
  (currentPage, currentPageSize) =>
    listGroupMembers({
      group_id: props.groupId,
      page: currentPage,
      page_size: currentPageSize,
      keyword: debouncedKeyword.value || undefined,
    }),
  {
    data: (res) => res.items || [],
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [queryKey],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

watch(
  () => props.groupId,
  () => {
    keyword.value = '';
    debouncedKeyword.value = '';
    page.value = 1;
  }
);

function displayName(member: { real_name?: string; username?: string; id?: string }) {
  return member.real_name || member.username || `用户 #${member.id}`;
}

function avatarInitial(member: { real_name?: string; username?: string; id?: string }) {
  return displayName(member).slice(0, 1).toUpperCase() || 'U';
}

function goToPage(target: number) {
  if (target < 1 || target > totalPages.value || target === page.value) return;
  page.value = target;
}

function handlePageSizeChange(val: unknown) {
  const next = Number(val);
  if (!Number.isFinite(next) || next <= 0) return;
  pageSize.value = next;
  page.value = 1;
}

async function handleSetPrimary(member: GroupMember) {
  settingPrimaryId.value = String(member.id);
  try {
    await setGroupMemberPrimary(props.groupId, member.id);
    toast.success(`已将「${props.groupName}」设为 ${displayName(member)} 的主归属`);
    await refresh();
    emit('changed');
  } catch (error: any) {
    toast.error(error?.message || '设置主归属失败');
  } finally {
    settingPrimaryId.value = '';
  }
}

async function handleRemoveMember(member: GroupMember) {
  const ok = await confirm.show({
    title: '移出用户组',
    content: `确定要将「${displayName(member)}」移出用户组「${props.groupName}」吗？移出后其不再继承该组角色权限。`,
    confirmText: '移出',
    cancelText: '取消',
  });
  if (!ok) return;

  try {
    await removeGroupMembers(props.groupId, [member.id]);
    toast.success('已移出用户组');
    await refresh();
    emit('changed');
  } catch (error: any) {
    toast.error(error?.message || '移出失败');
  }
}

// 添加成员弹窗
const addDialogOpen = ref(false);
const candidatesLoading = ref(false);
const addingSubmitting = ref(false);
const candidateSearch = ref('');
const candidateUsers = ref<Account[]>([]);
const existingMemberIds = ref<Set<string>>(new Set());
const selectedCandidateIds = ref<Set<string>>(new Set());

const availableCandidates = computed(() => {
  const q = candidateSearch.value.trim().toLowerCase();
  return candidateUsers.value.filter((u) => {
    if (existingMemberIds.value.has(String(u.id))) return false;
    if (!q) return true;
    return [u.username, u.real_name, u.name, u.email, u.mobile].some((field) =>
      field?.toLowerCase().includes(q)
    );
  });
});

async function openAddDialog() {
  addDialogOpen.value = true;
  candidateSearch.value = '';
  selectedCandidateIds.value = new Set();
  candidatesLoading.value = true;
  try {
    const [acctRes, existingRes] = await Promise.all([
      listAccounts({ page: 1, page_size: 500, order_by: 'id' }),
      listGroupMembers({ group_id: props.groupId, page: 1, page_size: 500 }),
    ]);
    candidateUsers.value = acctRes.items || [];
    existingMemberIds.value = new Set((existingRes.items || []).map((m) => String(m.id)));
  } catch (error: any) {
    toast.error(error?.message || '加载账号列表失败');
    candidateUsers.value = [];
  } finally {
    candidatesLoading.value = false;
  }
}

function toggleCandidate(id: string, checked: boolean | 'indeterminate') {
  const next = new Set(selectedCandidateIds.value);
  if (checked === true) next.add(id);
  else next.delete(id);
  selectedCandidateIds.value = next;
}

async function confirmAddMembers() {
  const ids = Array.from(selectedCandidateIds.value);
  if (ids.length === 0) return;

  addingSubmitting.value = true;
  try {
    await addGroupMembers(props.groupId, ids);
    toast.success(`已添加 ${ids.length} 名成员`);
    addDialogOpen.value = false;
    await refresh();
    emit('changed');
  } catch (error: any) {
    toast.error(error?.message || '添加成员失败');
  } finally {
    addingSubmitting.value = false;
  }
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <div
      v-if="groupDisabled"
      class="shrink-0 border-b border-amber-500/20 bg-amber-500/10 px-5 py-2 text-xs text-amber-700 dark:text-amber-300"
    >
      该用户组当前已禁用，成员不会通过此组继承角色权限或应用访问权限，重新启用后立即生效。
    </div>

    <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-[var(--hairline)] px-5 py-3">
      <div class="flex items-center gap-2">
        <div class="relative">
          <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            v-model="keyword"
            placeholder="搜索成员姓名、账号、邮箱或手机号"
            class="h-8 w-64 pl-8 text-xs"
          />
        </div>
        <span class="text-xs text-muted-foreground">共 {{ total ?? 0 }} 人</span>
      </div>

      <Button v-if="canAddMember" size="sm" class="h-8 text-xs" @click="openAddDialog">
        <Plus class="mr-1.5 size-3.5" />
        添加成员
      </Button>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div v-if="loading && members.length === 0" class="py-16 text-center text-sm text-muted-foreground">
        加载中...
      </div>

      <div
        v-else-if="members.length === 0"
        class="flex flex-col items-center justify-center px-6 py-16 text-center"
      >
        <div class="flex size-11 items-center justify-center rounded-full bg-muted text-muted-foreground">
          <Users class="size-5" />
        </div>
        <h3 class="mt-3 text-sm font-semibold text-foreground">
          {{ keyword ? '没有匹配的成员' : '该用户组暂无成员' }}
        </h3>
        <p class="mt-1 max-w-sm text-xs text-muted-foreground">
          {{ keyword ? '尝试更换关键词后重试。' : '将账号加入用户组后，可统一授予角色或配置应用访问权限。' }}
        </p>
        <Button v-if="canAddMember && !keyword" size="sm" class="mt-4 h-8 text-xs" @click="openAddDialog">
          <Plus class="mr-1.5 size-3.5" />
          添加成员
        </Button>
      </div>

      <Table v-else>
        <TableHeader class="sticky top-0 z-10 bg-surface">
          <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
            <TableHead class="pl-5 text-xs font-medium text-muted-foreground">成员</TableHead>
            <TableHead class="text-xs font-medium text-muted-foreground">联系方式</TableHead>
            <TableHead class="w-24 text-xs font-medium text-muted-foreground">状态</TableHead>
            <TableHead v-if="canRemoveMember || canSetPrimary" class="w-40 pr-5 text-right text-xs font-medium text-muted-foreground">
              操作
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="member in members"
            :key="member.id"
            class="h-12 border-b border-[var(--hairline)] last:border-b-0 hover:bg-surface-hover"
          >
            <TableCell class="pl-5">
              <RouterLink
                :to="{ path: '/core/user/detail', query: { id: String(member.id) } }"
                class="flex min-w-0 items-center gap-3 group"
              >
                <Avatar class="size-8 shrink-0">
                  <AvatarImage v-if="member.avatar" :src="member.avatar" />
                  <AvatarFallback class="text-xs font-medium">{{ avatarInitial(member) }}</AvatarFallback>
                </Avatar>
                <div class="min-w-0">
                  <div class="flex items-center gap-1.5">
                    <span class="truncate text-sm font-medium text-foreground group-hover:text-pill-active-icon">
                      {{ displayName(member) }}
                    </span>
                    <Badge
                      v-if="member.is_primary"
                      variant="secondary"
                      class="h-4 shrink-0 px-1.5 text-[10px] font-normal text-pill-active-icon"
                    >
                      主归属
                    </Badge>
                  </div>
                  <div class="truncate font-mono text-xs text-muted-foreground">
                    @{{ member.username || '-' }}
                  </div>
                </div>
              </RouterLink>
            </TableCell>
            <TableCell class="text-xs text-muted-foreground">
              <div>{{ member.email || '—' }}</div>
              <div v-if="member.mobile" class="font-mono text-[11px]">{{ member.mobile }}</div>
            </TableCell>
            <TableCell>
              <Badge
                v-if="member.status === 1"
                variant="secondary"
                class="h-5 px-1.5 text-[11px] font-normal text-emerald-700 dark:text-emerald-300"
              >
                正常
              </Badge>
              <Badge
                v-else
                variant="secondary"
                class="h-5 px-1.5 text-[11px] font-normal text-destructive"
              >
                已禁用
              </Badge>
            </TableCell>
            <TableCell v-if="canRemoveMember || canSetPrimary" class="pr-5 text-right">
              <div class="inline-flex items-center justify-end gap-1">
                <Button
                  v-if="canSetPrimary && !member.is_primary"
                  variant="ghost"
                  size="sm"
                  class="h-7 gap-1 px-2 text-xs text-muted-foreground hover:text-foreground"
                  :disabled="settingPrimaryId === String(member.id)"
                  @click="handleSetPrimary(member)"
                >
                  <Star class="size-3.5" />
                  设为主归属
                </Button>
                <Button
                  v-if="canRemoveMember"
                  variant="ghost"
                  size="sm"
                  class="h-7 gap-1 px-2 text-xs text-muted-foreground hover:text-destructive"
                  @click="handleRemoveMember(member)"
                >
                  <UserMinus class="size-3.5" />
                  移出
                </Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <div
      v-if="(total ?? 0) > 0"
      class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-t border-[var(--hairline)] px-5 py-2.5 text-xs text-muted-foreground"
    >
      <span class="font-mono tabular-nums">第 {{ page }} / {{ totalPages }} 页，共 {{ total ?? 0 }} 人</span>
      <div class="flex items-center gap-2">
        <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
          <SelectTrigger size="sm" class="w-fit min-w-[104px] gap-1.5 px-2.5 text-xs tabular-nums data-[size=sm]:h-7">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="10">10 条/页</SelectItem>
            <SelectItem value="20">20 条/页</SelectItem>
            <SelectItem value="50">50 条/页</SelectItem>
          </SelectContent>
        </Select>
        <Button variant="outline" size="sm" class="h-7 px-2 text-xs" :disabled="page <= 1" @click="goToPage(page - 1)">
          上一页
        </Button>
        <Button variant="outline" size="sm" class="h-7 px-2 text-xs" :disabled="page >= totalPages" @click="goToPage(page + 1)">
          下一页
        </Button>
      </div>
    </div>

    <!-- 添加成员弹窗 -->
    <Dialog :open="addDialogOpen" @update:open="(val) => !val && (addDialogOpen = false)">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>添加成员到「{{ groupName }}」</DialogTitle>
          <DialogDescription>勾选需要加入该用户组的账号，同一账号可同时属于多个用户组。</DialogDescription>
        </DialogHeader>

        <div class="space-y-3 py-1">
          <div class="relative">
            <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              v-model="candidateSearch"
              placeholder="搜索成员姓名、账号、邮箱或手机号"
              class="h-8 pl-8 text-xs"
            />
          </div>

          <div class="max-h-72 space-y-1 overflow-y-auto rounded-lg border border-[var(--hairline)] p-1.5">
            <div v-if="candidatesLoading" class="py-10 text-center text-xs text-muted-foreground">
              加载成员列表...
            </div>
            <div v-else-if="availableCandidates.length === 0" class="py-10 text-center text-xs text-muted-foreground">
              {{ candidateSearch ? '没有匹配的未入组成员' : '租户下所有成员已在该用户组内' }}
            </div>
            <label
              v-for="user in availableCandidates"
              v-else
              :key="user.id"
              class="flex cursor-pointer items-center gap-3 rounded-md px-2.5 py-2 text-xs hover:bg-surface-hover"
            >
              <Checkbox
                :model-value="selectedCandidateIds.has(String(user.id))"
                @update:model-value="(val) => toggleCandidate(String(user.id), val)"
              />
              <Avatar class="size-7 shrink-0">
                <AvatarImage v-if="user.avatar" :src="user.avatar" />
                <AvatarFallback class="text-[11px] font-medium">{{ avatarInitial(user) }}</AvatarFallback>
              </Avatar>
              <div class="min-w-0 flex-1">
                <div class="truncate font-medium text-foreground">{{ displayName(user) }}</div>
                <div class="truncate font-mono text-[11px] text-muted-foreground">@{{ user.username }}</div>
              </div>
            </label>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" size="sm" :disabled="addingSubmitting" @click="addDialogOpen = false">
            取消
          </Button>
          <Button
            size="sm"
            :disabled="selectedCandidateIds.size === 0 || addingSubmitting"
            @click="confirmAddMembers"
          >
            {{ addingSubmitting ? '添加中...' : `确认添加 (${selectedCandidateIds.size})` }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
