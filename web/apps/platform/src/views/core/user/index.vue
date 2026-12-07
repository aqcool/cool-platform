<script lang="ts" setup>
import {
  Download,
  EllipsisVertical,
  Eye,
  KeyRound,
  LockOpen,
  Mail,
  Monitor,
  Pencil,
  Plus,
  Search,
  Trash2,
  Upload,
} from 'lucide-vue-next';

import { computed, onMounted, reactive, ref, watch } from 'vue';
import { watchDebounced } from '@vueuse/core';
import { RouterLink, useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import type { Account } from '@cool/api/types/polaris/v1/account';
import {
  batchImportAccounts,
  deleteAccount,
  exportAccounts,
  listAccounts,
  resendAccountInvite,
  unlockAccount,
} from '@cool/api/polaris/v1/account';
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
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Switch } from '@cool/ui/components/ui/switch';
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
import { TreeSelect } from '@cool/ui/components/tree-select';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { usePermission } from '@cool/shared/composables/usePermission';
import { useUserStore } from '@cool/shared/store/modules/user';
import { formatBefore } from '@cool/shared/utils/date';
import { groupOptions, groupTreeOptions, loadOptions, roleTreeOptions } from './model';
import EditUser from './edit.vue';
import OnlineUsersTab from '../organization/OnlineUsersTab.vue';
import ResetPasswordDialog from './components/ResetPasswordDialog.vue';

type UserRecord = Account & {
  roleName?: string;
  name?: string;
};

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const { hasPermission } = usePermission();
const userStore = useUserStore();
const editRef = ref<InstanceType<typeof EditUser> | null>(null);
const resetPasswordRef = ref<InstanceType<typeof ResetPasswordDialog> | null>(null);

const canViewSessions = computed(
  () => userStore.isSuperAdmin || hasPermission(['core.auth.list_sessions'])
);
const activeSubTab = computed<'list' | 'sessions'>(() => {
  if (canViewSessions.value && String(route.query.subTab || '') === 'sessions') {
    return 'sessions';
  }
  return 'list';
});

function setSubTab(subTab: 'list' | 'sessions') {
  if (subTab === activeSubTab.value) return;
  void router.replace({
    query: {
      ...route.query,
      subTab: subTab === 'sessions' ? 'sessions' : undefined,
    },
  });
}

const searchForm = reactive({
  keyword: '',
  roleId: undefined as number | undefined,
  groupId: null as string | null,
  status: 0,
});

const selectedIds = ref<Array<UserRecord['id']>>([]);
const currentFilter = ref<string | undefined>(undefined);
const currentGroupId = ref<string | undefined>(undefined);

const groupNameMap = computed(() => new Map(groupOptions.value.map((g) => [g.value, g.label])));

const {
  loading,
  data: tableData,
  page,
  pageSize,
  pageCount,
  total,
  reload,
  refresh,
} = usePagination(
  (currentPage, currentPageSize) =>
    listAccounts({
      page: currentPage,
      page_size: currentPageSize,
      filter: currentFilter.value,
      group_id: currentGroupId.value,
    }),
  {
    data: (res) => (res.items || []) as UserRecord[],
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentFilter, currentGroupId],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const totalPages = computed(() => Math.max(1, pageCount.value || 1));
const selectableRecords = computed(() => tableData.value.filter((item) => !item.is_super));
const isAllSelected = computed(
  () =>
    selectableRecords.value.length > 0 &&
    selectableRecords.value.every((item) => selectedIds.value.includes(item.id))
);
const isSomeSelected = computed(
  () =>
    selectableRecords.value.some((item) => selectedIds.value.includes(item.id)) &&
    !isAllSelected.value
);

function getUserDisplayName(record: UserRecord) {
  return record.real_name || record.name || '-';
}

function getAvatarFallback(record: UserRecord) {
  const name = record.real_name || record.name || record.username || '';
  return name.slice(0, record.real_name || record.name ? 1 : 2).toUpperCase() || 'U';
}

function formatRecentActive(value?: string) {
  if (!value) return '从未登录';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return formatBefore(date);
}

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatDate(value?: string) {
  if (!value) return '—';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}`;
}

function buildFilter() {
  const filterParts: string[] = [];
  if (searchForm.keyword) {
    filterParts.push(
      `(username="${searchForm.keyword}" OR name="${searchForm.keyword}" OR mobile="${searchForm.keyword}")`
    );
  }
  if (searchForm.roleId) {
    filterParts.push(`role_id=${searchForm.roleId}`);
  }
  if (searchForm.status && searchForm.status !== 0) {
    filterParts.push(`status=${searchForm.status}`);
  }
  return filterParts.join(' && ') || undefined;
}

function pruneSelection() {
  selectedIds.value = selectedIds.value.filter((id) =>
    selectableRecords.value.some((item) => item.id === id)
  );
}

function reloadTable() {
  selectedIds.value = [];
  const nextFilter = buildFilter();
  const nextGroupId =
    searchForm.groupId && String(searchForm.groupId) !== '0'
      ? String(searchForm.groupId)
      : undefined;
  if (currentFilter.value === nextFilter && currentGroupId.value === nextGroupId) {
    reload().then(pruneSelection);
    return;
  }
  page.value = 1;
  currentFilter.value = nextFilter;
  currentGroupId.value = nextGroupId;
}

watchDebounced(
  () => searchForm.keyword,
  () => reloadTable(),
  { debounce: 300 }
);

watch(
  () => [searchForm.roleId, searchForm.groupId, searchForm.status],
  () => reloadTable()
);

function handlePageSizeChange(value: unknown) {
  pageSize.value = Number(value);
  selectedIds.value = [];
  page.value = 1;
}

function goToPage(targetPage: number) {
  const nextPage = Math.min(Math.max(targetPage, 1), totalPages.value);
  if (nextPage === page.value) return;
  selectedIds.value = [];
  page.value = nextPage;
}

function toggleAllRows(value: boolean | 'indeterminate') {
  selectedIds.value = value === true ? selectableRecords.value.map((item) => item.id) : [];
}

function toggleRow(id: UserRecord['id'], value: boolean | 'indeterminate') {
  if (value === true) {
    if (!selectedIds.value.includes(id)) {
      selectedIds.value = [...selectedIds.value, id];
    }
    return;
  }
  selectedIds.value = selectedIds.value.filter((selectedId) => selectedId !== id);
}

function handleAdd() {
  editRef.value?.openModal(null);
}

function handleEdit(record: UserRecord) {
  editRef.value?.openModal(record);
}

function handleViewDetail(record: UserRecord, tab?: string) {
  router.push({
    path: '/core/user/detail',
    query: tab ? { id: String(record.id), tab } : { id: String(record.id) },
  });
}

function isAccountLocked(record: UserRecord) {
  if (!record.locked_until) return false;
  const lockedUntil = new Date(record.locked_until);
  return !Number.isNaN(lockedUntil.getTime()) && lockedUntil.getTime() > Date.now();
}

async function handleUnlock(record: UserRecord) {
  const result = await confirm.show({
    title: '解锁账号',
    content: `确定要解除用户 "${record.username}" 的登录锁定状态吗？`,
    confirmText: '解锁',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    await unlockAccount(record.id);
    toast.success('账号已解锁');
    refresh();
  } catch (error: any) {
    toast.error(error?.message || '解锁失败');
  }
}

async function handleDelete(record: UserRecord) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除用户 "${record.username}" 吗?此操作不可撤销。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!result) return;

  await deleteAccount(record.id);
  toast.success('删除成功');
  refresh().then(pruneSelection);
}

async function handleResendInvite(record: UserRecord) {
  try {
    await resendAccountInvite(record.id);
    toast.success('激活邮件已重新发送');
  } catch (error: any) {
    toast.error(error?.message || '重发邀请失败');
  }
}

function handleOpenResetPassword(record: UserRecord) {
  resetPasswordRef.value?.openDialog(record);
}

async function handleBatchDelete() {
  if (selectedIds.value.length === 0) return;

  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除选中的 ${selectedIds.value.length} 个用户吗?此操作不可撤销。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!result) return;

  await Promise.all(selectedIds.value.map((id) => deleteAccount(id)));
  toast.success('删除成功');
  selectedIds.value = [];
  refresh().then(pruneSelection);
}

const importOpen = ref(false);
const importing = ref(false);
const exporting = ref(false);
const importCsvText = ref('');
const importSkipExisting = ref(true);
const importMustChangePassword = ref(true);
const importResult = ref<{
  created_count: number;
  skipped_count: number;
  errors?: Array<{ row_index: number; username: string; message: string }>;
} | null>(null);

function openImportDialog() {
  importCsvText.value = '';
  importSkipExisting.value = true;
  importMustChangePassword.value = true;
  importResult.value = null;
  importOpen.value = true;
}

function handleCsvFileChange(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onload = () => {
    importCsvText.value = String(reader.result || '');
  };
  reader.readAsText(file);
  input.value = '';
}

function parseCsvRows(raw: string) {
  const lines = raw
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean);
  if (lines.length === 0) return [];
  const startIdx = lines[0].toLowerCase().startsWith('username') ? 1 : 0;
  return lines
    .slice(startIdx)
    .map((line) => {
      const cols = line.split(',').map((c) => c.trim().replace(/^"|"$/g, ''));
      return {
        username: cols[0] || '',
        real_name: cols[1] || undefined,
        email: cols[2] || undefined,
        mobile: cols[3] || undefined,
        password: cols[4] || undefined,
      };
    })
    .filter((r) => r.username);
}

async function handleBatchImport() {
  const rows = parseCsvRows(importCsvText.value);
  if (rows.length === 0) {
    toast.error('请上传或粘贴至少一条包含 username 的 CSV 数据');
    return;
  }
  importing.value = true;
  try {
    const res = await batchImportAccounts({
      rows,
      skip_existing: importSkipExisting.value,
      must_change_password: importMustChangePassword.value,
    });
    importResult.value = res;
    toast.success(`导入完成：新增 ${res.created_count} 人，跳过 ${res.skipped_count} 人`);
    refresh();
  } catch (error: any) {
    toast.error(error?.message || '批量导入失败');
  } finally {
    importing.value = false;
  }
}

async function handleExportCsv() {
  exporting.value = true;
  try {
    const res = await exportAccounts({
      keyword: searchForm.keyword.trim() || undefined,
      status: searchForm.status || undefined,
    });
    const blob = new Blob([res.csv_content || ''], {
      type: res.content_type || 'text/csv;charset=utf-8',
    });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = res.filename || `accounts-${Date.now()}.csv`;
    link.click();
    URL.revokeObjectURL(url);
    toast.success(`已导出 ${res.total ?? 0} 条账号记录`);
  } catch (error: any) {
    toast.error(error?.message || '导出失败');
  } finally {
    exporting.value = false;
  }
}

onMounted(() => {
  loadOptions();
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-3">
    <div v-if="canViewSessions" class="flex shrink-0 items-center">
      <div class="inline-flex rounded-lg border border-[var(--hairline)] bg-surface p-0.5">
        <button
          type="button"
          class="rounded-md px-3 py-1 text-xs font-medium transition-colors"
          :class="
            activeSubTab === 'list'
              ? 'bg-muted text-foreground shadow-xs'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="setSubTab('list')"
        >
          成员列表
        </button>
        <button
          type="button"
          class="rounded-md px-3 py-1 text-xs font-medium transition-colors"
          :class="
            activeSubTab === 'sessions'
              ? 'bg-muted text-foreground shadow-xs'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="setSubTab('sessions')"
        >
          活跃会话
        </button>
      </div>
    </div>

    <OnlineUsersTab v-if="activeSubTab === 'sessions'" class="min-h-0 flex-1" />

    <template v-else>
      <div class="flex shrink-0 flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="search-keyword"
              v-model="searchForm.keyword"
              placeholder="搜索用户名、姓名、手机号"
              class="h-8 w-56 pl-8 text-xs"
              @keyup.enter="reloadTable"
            />
          </div>

          <TreeSelect
            id="search-group"
            v-model="searchForm.groupId"
            :options="groupTreeOptions"
            key-field="id"
            label-field="name"
            children-field="children"
            clearable
            placeholder="全部用户组"
            class="h-8 w-40 text-xs"
          />

          <TreeSelect
            id="search-role"
            v-model="searchForm.roleId"
            :options="roleTreeOptions"
            key-field="id"
            label-field="name"
            children-field="children"
            clearable
            placeholder="全部角色"
            class="h-8 w-36 text-xs"
          />

          <Select v-model="searchForm.status">
          <SelectTrigger id="search-status" size="sm" class="w-28 text-xs">
            <SelectValue placeholder="全部状态" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem :value="0">全部状态</SelectItem>
            <SelectItem :value="1">正常</SelectItem>
            <SelectItem :value="2">禁用</SelectItem>
            <SelectItem :value="3">未激活</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div class="flex items-center gap-2">
        <Button
          v-if="selectedIds.length > 0"
          variant="outline"
          size="sm"
          class="h-8 gap-1.5 text-xs text-destructive hover:text-destructive"
          @click="handleBatchDelete"
        >
          批量删除 ({{ selectedIds.length }})
        </Button>
        <Button variant="outline" size="sm" class="h-8 text-xs" @click="openImportDialog">
          <Upload class="mr-1.5 size-3.5" />
          批量导入
        </Button>
        <Button
          variant="outline"
          size="sm"
          class="h-8 text-xs"
          :disabled="exporting"
          @click="handleExportCsv"
        >
          <Download class="mr-1.5 size-3.5" />
          {{ exporting ? '导出中...' : '导出 CSV' }}
        </Button>
        <Button size="sm" class="h-8 text-xs" @click="handleAdd">
          <Plus class="mr-1.5 size-3.5" />
          添加用户
        </Button>
      </div>
    </div>

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="min-h-0 flex-1 overflow-auto">
        <Table>
          <TableHeader class="sticky top-0 z-10 bg-surface">
            <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
              <TableHead class="w-11 pl-5 text-xs font-medium text-muted-foreground">
                <Checkbox
                  :model-value="isAllSelected || (isSomeSelected && 'indeterminate')"
                  :disabled="selectableRecords.length === 0"
                  aria-label="Select all"
                  @update:model-value="toggleAllRows"
                />
              </TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">成员</TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">角色</TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">组织 / 用户组</TableHead>
              <TableHead class="w-28 text-xs font-medium text-muted-foreground">最近活跃</TableHead>
              <TableHead class="w-36 text-xs font-medium text-muted-foreground">创建时间</TableHead>
              <TableHead class="w-14 pr-5 text-right text-xs font-medium text-muted-foreground">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading" class="hover:bg-transparent">
              <TableCell colspan="7" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="tableData.length === 0" class="hover:bg-transparent">
              <TableCell colspan="7" class="h-32 text-center text-sm text-muted-foreground">
                暂无成员数据
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="record in tableData"
                :key="record.id"
                :data-state="selectedIds.includes(record.id) ? 'selected' : undefined"
                class="h-12 cursor-pointer border-b border-[var(--hairline)] last:border-b-0 hover:bg-surface-hover"
                @click="handleViewDetail(record)"
              >
                  <TableCell class="pl-5" @click.stop>
                    <Checkbox
                      :model-value="selectedIds.includes(record.id)"
                      :disabled="record.is_super"
                      aria-label="Select row"
                      @update:model-value="(value) => toggleRow(record.id, value)"
                    />
                  </TableCell>
                  <TableCell>
                    <div class="flex min-w-0 items-center gap-3">
                      <Avatar class="size-8 shrink-0">
                        <AvatarImage v-if="record.avatar" :src="record.avatar" />
                        <AvatarFallback class="text-xs font-medium">{{ getAvatarFallback(record) }}</AvatarFallback>
                      </Avatar>
                      <div class="min-w-0">
                        <div class="flex items-center gap-1.5">
                          <span class="truncate text-sm font-medium text-foreground">
                            {{ getUserDisplayName(record) }}
                          </span>
                          <Badge
                            v-if="record.status === 3"
                            variant="outline"
                            class="h-5 border-amber-500/30 bg-amber-500/10 px-1.5 text-[11px] font-normal text-amber-600 dark:text-amber-400"
                          >
                            未激活
                          </Badge>
                          <Badge
                            v-else-if="record.status !== 1"
                            variant="secondary"
                            class="h-5 px-1.5 text-[11px] font-normal text-destructive"
                          >
                            已禁用
                          </Badge>
                          <Badge
                            v-if="record.must_change_password"
                            variant="outline"
                            class="h-5 border-amber-500/30 bg-amber-500/10 px-1.5 text-[11px] font-normal text-amber-600 dark:text-amber-400"
                          >
                            需改密
                          </Badge>
                          <Badge
                            v-if="isAccountLocked(record)"
                            variant="outline"
                            class="h-5 border-amber-500/30 bg-amber-500/10 px-1.5 text-[11px] font-normal text-amber-600 dark:text-amber-400"
                          >
                            已锁定
                          </Badge>
                        </div>
                        <div class="truncate font-mono text-xs text-muted-foreground">
                          @{{ record.username || '-' }}
                        </div>
                      </div>
                    </div>
                  </TableCell>
                  <TableCell class="max-w-40 text-xs text-foreground">
                    <span class="block truncate" :title="record.roleName">
                      {{ record.roleName || '—' }}
                    </span>
                  </TableCell>
                  <TableCell class="max-w-52 text-xs text-muted-foreground" @click.stop>
                    <div v-if="record.group_ids?.length" class="flex flex-wrap gap-1">
                      <RouterLink
                        v-for="gid in record.group_ids"
                        :key="String(gid)"
                        :to="{ path: '/core/organization', query: { tab: 'group', groupId: String(gid) } }"
                        class="inline-flex items-center gap-1 rounded border border-[var(--hairline)] bg-muted/40 px-1.5 py-0.5 text-[11px] text-foreground transition-colors hover:border-foreground/30 hover:text-pill-active-icon"
                      >
                        <span>{{ groupNameMap.get(String(gid)) || `#${gid}` }}</span>
                        <span
                          v-if="record.primary_group_id && String(gid) === String(record.primary_group_id)"
                          class="rounded bg-pill-active-icon/15 px-1 text-[10px] font-medium text-pill-active-icon"
                        >
                          主
                        </span>
                      </RouterLink>
                    </div>
                    <span v-else>—</span>
                  </TableCell>
                  <TableCell class="whitespace-nowrap text-xs text-muted-foreground">
                    {{ formatRecentActive(record.last_active_at) }}
                  </TableCell>
                  <TableCell class="whitespace-nowrap font-mono text-xs tabular-nums text-muted-foreground">
                    {{ formatDate(record.created_at) }}
                  </TableCell>
                  <TableCell class="pr-5 text-right" @click.stop>
                    <DropdownMenu>
                      <DropdownMenuTrigger as-child>
                        <Button
                          variant="ghost"
                          size="icon"
                          class="size-7 text-muted-foreground hover:text-foreground"
                          aria-label="用户操作"
                        >
                          <EllipsisVertical class="size-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" class="w-36">
                        <DropdownMenuItem @click="handleViewDetail(record)">
                          <Eye class="mr-2 size-3.5" />
                          查看详情
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          v-if="canViewSessions"
                          @click="handleViewDetail(record, 'activity')"
                        >
                          <Monitor class="mr-2 size-3.5" />
                          登录会话
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          v-if="!record.is_super && isAccountLocked(record)"
                          @click="handleUnlock(record)"
                        >
                          <LockOpen class="mr-2 size-3.5" />
                          解锁账号
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          v-if="!record.is_super && record.status === 3"
                          @click="handleResendInvite(record)"
                        >
                          <Mail class="mr-2 size-3.5" />
                          重发邀请
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          v-if="!record.is_super && record.status !== 3"
                          @click="handleOpenResetPassword(record)"
                        >
                          <KeyRound class="mr-2 size-3.5" />
                          重置密码
                        </DropdownMenuItem>
                        <DropdownMenuItem v-if="!record.is_super" @click="handleEdit(record)">
                          <Pencil class="mr-2 size-3.5" />
                          编辑
                        </DropdownMenuItem>
                        <template v-if="!record.is_super">
                          <DropdownMenuSeparator />
                          <DropdownMenuItem
                            class="text-destructive focus:text-destructive"
                            @click="handleDelete(record)"
                          >
                            <Trash2 class="mr-2 size-3.5" />
                            删除
                          </DropdownMenuItem>
                        </template>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
            </template>
          </TableBody>
        </Table>
      </div>

      <div
        class="flex shrink-0 items-center justify-between gap-4 border-t border-[var(--hairline)] px-5 py-2.5"
      >
        <div class="text-xs tabular-nums text-muted-foreground">共 {{ total ?? 0 }} 条</div>
        <div class="flex items-center gap-3">
          <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
            <SelectTrigger size="sm" class="w-fit min-w-[92px] gap-1.5 px-2.5 text-xs tabular-nums data-[size=sm]:h-7">
              <SelectValue :placeholder="`${pageSize} / 页`" />
            </SelectTrigger>
            <SelectContent side="top">
              <SelectItem v-for="size in [10, 20, 30, 50]" :key="size" :value="String(size)">
                {{ size }} / 页
              </SelectItem>
            </SelectContent>
          </Select>

          <div v-if="totalPages > 1" class="flex items-center gap-1.5">
            <Button
              variant="outline"
              size="sm"
              class="h-7 px-2.5 text-xs"
              :disabled="page <= 1"
              @click="goToPage(page - 1)"
            >
              上一页
            </Button>
            <span class="min-w-14 text-center text-xs tabular-nums text-muted-foreground">
              {{ page }} / {{ totalPages }}
            </span>
            <Button
              variant="outline"
              size="sm"
              class="h-7 px-2.5 text-xs"
              :disabled="page >= totalPages"
              @click="goToPage(page + 1)"
            >
              下一页
            </Button>
          </div>
        </div>
      </div>
    </div>

    <EditUser ref="editRef" @reload-table="reloadTable" />
    <ResetPasswordDialog ref="resetPasswordRef" @done="refresh" />

    <Dialog :open="importOpen" @update:open="importOpen = $event">
      <DialogContent class="sm:max-w-[540px]">
        <DialogHeader>
          <DialogTitle>批量导入账号（CSV）</DialogTitle>
          <DialogDescription>
            列顺序：username, real_name, email, mobile, password（首行表头可选）
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-4 py-2">
          <div class="flex items-center justify-between gap-2">
            <Label class="text-xs">上传 CSV 文件或直接粘贴内容</Label>
            <label class="cursor-pointer rounded-md border border-border bg-muted/40 px-2.5 py-1 text-xs hover:bg-muted">
              选择 CSV 文件
              <input type="file" accept=".csv,text/csv" class="hidden" @change="handleCsvFileChange" />
            </label>
          </div>
          <textarea
            v-model="importCsvText"
            rows="6"
            placeholder="username,real_name,email,mobile,password&#10;alice,张爱丽,alice@corp.com,13800138000,InitPass@2026"
            class="w-full rounded-lg border border-input bg-background p-2.5 font-mono text-xs focus:outline-none focus:ring-1 focus:ring-ring"
          />
          <div class="grid grid-cols-2 gap-3">
            <div class="flex items-center justify-between rounded-lg border border-border px-3 py-2">
              <Label class="text-xs">跳过已存在用户名</Label>
              <Switch
                :model-value="importSkipExisting"
                @update:model-value="(v) => (importSkipExisting = Boolean(v))"
              />
            </div>
            <div class="flex items-center justify-between rounded-lg border border-border px-3 py-2">
              <Label class="text-xs">要求首次登录改密</Label>
              <Switch
                :model-value="importMustChangePassword"
                @update:model-value="(v) => (importMustChangePassword = Boolean(v))"
              />
            </div>
          </div>

          <div v-if="importResult" class="space-y-2 rounded-lg border border-border bg-muted/30 p-3 text-xs">
            <div class="font-medium text-foreground">
              导入结果：成功 {{ importResult.created_count }} 条，跳过 {{ importResult.skipped_count }} 条，失败 {{ importResult.errors?.length || 0 }} 条
            </div>
            <div v-if="importResult.errors?.length" class="max-h-28 space-y-1 overflow-y-auto font-mono text-[11px] text-destructive">
              <div v-for="(err, idx) in importResult.errors" :key="idx">
                第 {{ err.row_index }} 行 ({{ err.username || '-' }}): {{ err.message }}
              </div>
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="importOpen = false">关闭</Button>
          <Button :disabled="importing" @click="handleBatchImport">
            {{ importing ? '导入中...' : '开始导入' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
    </template>
  </div>
</template>
