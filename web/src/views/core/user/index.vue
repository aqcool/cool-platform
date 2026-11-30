<script lang="ts" setup>
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  EllipsisVertical,
  Eye,
  LockOpen,
  Monitor,
  Pencil,
  Plus,
  Search,
  Trash2,
} from 'lucide-vue-next';

import { computed, onMounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import type { Account } from '@/api/types/core/v1/account';
import { deleteAccount, listAccounts, unlockAccount } from '@/api/core/v1/account';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { TreeSelect } from '@/components/tree-select';
import { useConfirm } from '@/composables/useConfirm';
import { useUserStore } from '@/store/modules/user';
import { formatBefore } from '@/utils/date';
import { deptTreeOptions, loadOptions, roleTreeOptions } from './model';
import EditUser from './edit.vue';

type UserRecord = Account & {
  roleName?: string;
  deptName?: string;
  name?: string;
};

const router = useRouter();
const confirm = useConfirm();
const userStore = useUserStore();
const editRef = ref<InstanceType<typeof EditUser> | null>(null);

const searchForm = reactive({
  keyword: '',
  deptId: undefined as number | undefined,
  roleId: undefined as number | undefined,
  status: 0,
});

const selectedIds = ref<Array<UserRecord['id']>>([]);
const currentFilter = ref<string | undefined>();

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
    }),
  {
    data: (res) => (res.items || []) as UserRecord[],
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentFilter],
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

function formatDate(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

function buildFilter() {
  const filterParts: string[] = [];
  if (searchForm.keyword) {
    filterParts.push(
      `(username="${searchForm.keyword}" OR name="${searchForm.keyword}" OR mobile="${searchForm.keyword}")`
    );
  }
  if (searchForm.deptId) {
    filterParts.push(`dept_id=${searchForm.deptId}`);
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
  if (currentFilter.value === nextFilter) {
    reload().then(pruneSelection);
    return;
  }
  page.value = 1;
  currentFilter.value = nextFilter;
}

function handleSearch() {
  reloadTable();
}

function handleReset() {
  searchForm.keyword = '';
  searchForm.deptId = undefined;
  searchForm.roleId = undefined;
  searchForm.status = 0;
  reloadTable();
}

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

onMounted(() => {
  loadOptions();
});
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <div class="shrink-0 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <Label for="search-keyword" class="text-sm">账号</Label>
        <div class="relative">
          <Search
            class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            id="search-keyword"
            v-model="searchForm.keyword"
            placeholder="用户名、姓名、手机号"
            class="w-56 pl-8"
            @keyup.enter="handleSearch"
          />
        </div>

        <Label for="search-dept" class="text-sm">部门</Label>
        <TreeSelect
          id="search-dept"
          v-model="searchForm.deptId"
          :options="deptTreeOptions"
          key-field="id"
          label-field="name"
          children-field="children"
          clearable
          placeholder="选择部门"
          class="w-40"
        />

        <Label for="search-role" class="text-sm">角色</Label>
        <TreeSelect
          id="search-role"
          v-model="searchForm.roleId"
          :options="roleTreeOptions"
          key-field="id"
          label-field="name"
          children-field="children"
          clearable
          placeholder="选择角色"
          class="w-40"
        />

        <Label for="search-status" class="text-sm">状态</Label>
        <Select v-model="searchForm.status">
          <SelectTrigger id="search-status" class="w-32">
            <SelectValue placeholder="全部状态" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem :value="0">全部</SelectItem>
            <SelectItem :value="1">正常</SelectItem>
            <SelectItem :value="2">禁用</SelectItem>
          </SelectContent>
        </Select>

        <Button size="sm" @click="handleSearch"> 查询 </Button>
        <Button variant="outline" size="sm" @click="handleReset"> 重置 </Button>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          :disabled="selectedIds.length === 0"
          @click="handleBatchDelete"
        >
          批量删除
          <Badge v-if="selectedIds.length > 0" variant="secondary">
            {{ selectedIds.length }}
          </Badge>
        </Button>
        <Button size="sm" @click="handleAdd">
          <Plus class="mr-1.5 h-4 w-4" />
          添加用户
        </Button>
      </div>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[1280px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 w-12 pl-4 font-medium">
                <Checkbox
                  :model-value="isAllSelected || (isSomeSelected && 'indeterminate')"
                  :disabled="selectableRecords.length === 0"
                  aria-label="Select all"
                  @update:model-value="toggleAllRows"
                />
              </TableHead>
              <TableHead class="h-10 min-w-[140px] font-medium">用户名</TableHead>
              <TableHead class="h-10 min-w-[120px] font-medium">姓名</TableHead>
              <TableHead class="h-10 w-[80px] font-medium">头像</TableHead>
              <TableHead class="h-10 min-w-[140px] font-medium">绑定角色</TableHead>
              <TableHead class="h-10 min-w-[140px] font-medium">所属部门</TableHead>
              <TableHead class="h-10 w-[100px] font-medium">状态</TableHead>
              <TableHead class="h-10 min-w-[130px] font-medium">最近活跃</TableHead>
              <TableHead class="h-10 min-w-[180px] font-medium">创建时间</TableHead>
              <TableHead class="h-10 w-[80px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="10" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="tableData.length === 0">
              <TableCell colspan="10" class="h-32 text-center text-sm text-muted-foreground">
                暂无数据
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="record in tableData"
                :key="record.id"
                :data-state="selectedIds.includes(record.id) ? 'selected' : undefined"
                class="h-11 cursor-pointer border-b border-border/50 hover:bg-muted/30"
                @click="handleViewDetail(record)"
              >
                <TableCell class="pl-4" @click.stop>
                  <Checkbox
                    :model-value="selectedIds.includes(record.id)"
                    :disabled="record.is_super"
                    aria-label="Select row"
                    @update:model-value="(value) => toggleRow(record.id, value)"
                  />
                </TableCell>
                <TableCell>
                  <div class="font-mono text-sm font-medium text-primary hover:underline">
                    {{ record.username || '-' }}
                  </div>
                </TableCell>
                <TableCell>
                  <div class="max-w-[140px] truncate text-sm">
                    {{ getUserDisplayName(record) }}
                  </div>
                </TableCell>
                <TableCell>
                  <Avatar class="h-8 w-8">
                    <AvatarImage v-if="record.avatar" :src="record.avatar" />
                    <AvatarFallback>{{ getAvatarFallback(record) }}</AvatarFallback>
                  </Avatar>
                </TableCell>
                <TableCell>
                  <Badge v-if="record.roleName" class="max-w-[160px] truncate">
                    {{ record.roleName }}
                  </Badge>
                  <span v-else class="text-sm text-muted-foreground">未绑定</span>
                </TableCell>
                <TableCell>
                  <Badge v-if="record.deptName" variant="secondary" class="max-w-[160px] truncate">
                    {{ record.deptName }}
                  </Badge>
                  <span v-else class="text-sm text-muted-foreground">未分配</span>
                </TableCell>
                <TableCell>
                  <div class="flex flex-wrap items-center gap-1.5">
                    <Badge :variant="record.status === 1 ? 'default' : 'destructive'">
                      {{ record.status === 1 ? '正常' : '已禁用' }}
                    </Badge>
                    <Badge
                      v-if="isAccountLocked(record)"
                      variant="outline"
                      class="border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400"
                    >
                      已锁定
                    </Badge>
                  </div>
                </TableCell>
                <TableCell class="text-sm text-muted-foreground">
                  {{ formatRecentActive(record.last_active_at) }}
                </TableCell>
                <TableCell class="text-sm text-muted-foreground">
                  {{ formatDate(record.created_at) }}
                </TableCell>
                <TableCell class="pr-4 text-right" @click.stop>
                  <DropdownMenu v-if="!record.is_super">
                    <DropdownMenuTrigger as-child>
                      <Button
                        variant="ghost"
                        size="icon"
                        class="h-8 w-8 text-muted-foreground hover:text-foreground"
                      >
                        <EllipsisVertical class="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="w-36">
                      <DropdownMenuItem @click="handleViewDetail(record)">
                        <Eye class="mr-2 h-4 w-4" />
                        查看详情
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        v-if="userStore.isSuperAdmin"
                        @click="handleViewDetail(record, 'activity')"
                      >
                        <Monitor class="mr-2 h-4 w-4" />
                        登录会话
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        v-if="isAccountLocked(record)"
                        @click="handleUnlock(record)"
                      >
                        <LockOpen class="mr-2 h-4 w-4" />
                        解锁账号
                      </DropdownMenuItem>
                      <DropdownMenuItem @click="handleEdit(record)">
                        <Pencil class="mr-2 h-4 w-4" />
                        编辑
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        class="text-destructive focus:text-destructive"
                        @click="handleDelete(record)"
                      >
                        <Trash2 class="mr-2 h-4 w-4" />
                        删除
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                  <Button
                    v-else
                    variant="ghost"
                    size="sm"
                    @click.stop="handleViewDetail(record)"
                  >
                    查看详情
                  </Button>
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
      </div>

      <div class="shrink-0 flex items-center justify-between gap-4 p-4">
        <div class="text-sm text-muted-foreground">共 {{ total }} 条</div>
        <div class="flex items-center gap-6 lg:gap-8">
          <div class="flex items-center gap-2">
            <p class="text-sm font-medium">每页行数</p>
            <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
              <SelectTrigger class="h-8 w-[70px]">
                <SelectValue :placeholder="String(pageSize)" />
              </SelectTrigger>
              <SelectContent side="top">
                <SelectItem v-for="size in [10, 20, 30, 40, 50]" :key="size" :value="String(size)">
                  {{ size }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex w-[100px] items-center justify-center text-sm font-medium">
            第 {{ page }} / {{ totalPages }} 页
          </div>
          <div class="flex items-center gap-2">
            <Button
              variant="outline"
              size="icon"
              class="hidden h-8 w-8 lg:flex"
              :disabled="page <= 1"
              @click="goToPage(1)"
            >
              <ChevronsLeft />
            </Button>
            <Button
              variant="outline"
              size="icon"
              class="h-8 w-8"
              :disabled="page <= 1"
              @click="goToPage(page - 1)"
            >
              <ChevronLeft />
            </Button>
            <Button
              variant="outline"
              size="icon"
              class="h-8 w-8"
              :disabled="page >= totalPages"
              @click="goToPage(page + 1)"
            >
              <ChevronRight />
            </Button>
            <Button
              variant="outline"
              size="icon"
              class="hidden h-8 w-8 lg:flex"
              :disabled="page >= totalPages"
              @click="goToPage(totalPages)"
            >
              <ChevronsRight />
            </Button>
          </div>
        </div>
      </div>
    </div>

    <EditUser ref="editRef" @reload-table="reloadTable" />
  </div>
</template>
