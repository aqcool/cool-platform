<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { watchDebounced } from '@vueuse/core';
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  EllipsisVertical,
  LogIn,
  Pencil,
  Plus,
  Settings,
  Trash2,
} from 'lucide-vue-next';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Input } from '@cool/ui/components/ui/input';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Label } from '@cool/ui/components/ui/label';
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
import { deleteTenant, listTenants, updateTenantStatus } from '@cool/api/polaris/v1/tenant';
import type { Tenant } from '@cool/api/types/polaris/v1/tenant';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { useUserStore } from '@cool/shared/store/modules/user';
import Edit from './edit.vue';

const router = useRouter();
const confirm = useConfirm();
const userStore = useUserStore();
const editRef = ref<InstanceType<typeof Edit> | null>(null);
const switchingTenantId = ref<number | null>(null);

const searchForm = ref({
  name: '',
  slug: '',
  status: 0,
});
const currentFilter = ref<string | undefined>();

const selectedIds = ref<Array<Tenant['id']>>([]);

const {
  loading,
  data: dataList,
  page,
  pageSize,
  pageCount,
  total,
  reload,
  refresh,
} = usePagination(
  (currentPage, currentPageSize) =>
    listTenants({
      page: currentPage,
      page_size: currentPageSize,
      filter: currentFilter.value,
    }),
  {
    data: (res) => (res.items || []).map(normalizeTenant),
    total: (res) => Number(res.total || 0),
    initialData: {
      items: [],
      total: 0,
    },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentFilter],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const totalPages = computed(() => Math.max(1, pageCount.value || 1));
const isAllSelected = computed(
  () =>
    dataList.value.length > 0 && dataList.value.every((item) => selectedIds.value.includes(item.id))
);
const isSomeSelected = computed(
  () => dataList.value.some((item) => selectedIds.value.includes(item.id)) && !isAllSelected.value
);

function buildFilter() {
  const filters: string[] = [];
  if (searchForm.value.name) {
    filters.push(`name="${searchForm.value.name}"`);
  }
  if (searchForm.value.slug) {
    filters.push(`slug="${searchForm.value.slug}"`);
  }
  if (searchForm.value.status) {
    filters.push(`status=${searchForm.value.status}`);
  }
  return filters.join(' && ') || undefined;
}

function normalizeTenant(item: Tenant): Tenant {
  return {
    id: item.id,
    name: item.name || '',
    slug: item.slug || '',
    logo: item.logo || '',
    type: item.type || 1,
    status: item.status || 1,
    max_users: item.max_users || 0,
    expire_at: item.expire_at || '',
    created_at: item.created_at || '',
    updated_at: item.updated_at || '',
  };
}

function formatDate(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

function pruneSelection() {
  selectedIds.value = selectedIds.value.filter((id) =>
    dataList.value.some((item) => item.id === id)
  );
}

function reloadTable() {
  const nextFilter = buildFilter();
  selectedIds.value = [];
  if (currentFilter.value === nextFilter) {
    reload().then(pruneSelection);
    return;
  }
  currentFilter.value = nextFilter;
}

watchDebounced(
  () => [searchForm.value.name, searchForm.value.slug],
  () => reloadTable(),
  { debounce: 300 }
);

watch(
  () => searchForm.value.status,
  () => reloadTable()
);

function handlePageSizeChange(value: unknown) {
  pageSize.value = Number(value);
  selectedIds.value = [];
}

function goToPage(targetPage: number) {
  const nextPage = Math.min(Math.max(targetPage, 1), totalPages.value);
  if (nextPage === page.value) return;
  selectedIds.value = [];
  page.value = nextPage;
}

function toggleAllRows(value: boolean | 'indeterminate') {
  selectedIds.value = value === true ? dataList.value.map((item) => item.id) : [];
}

function toggleRow(id: Tenant['id'], value: boolean | 'indeterminate') {
  if (value === true) {
    if (!selectedIds.value.includes(id)) {
      selectedIds.value = [...selectedIds.value, id];
    }
    return;
  }
  selectedIds.value = selectedIds.value.filter((selectedId) => selectedId !== id);
}

function handleEdit(tenant: Tenant) {
  editRef.value?.openModal(tenant);
}

async function handleDelete(tenant: Tenant) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除租户「${tenant.name}」吗？此操作不可撤销。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!result) return;

  await deleteTenant(Number(tenant.id));
  toast.success('删除成功');
  refresh().then(pruneSelection);
}

async function handleToggleStatus(tenant: Tenant) {
  const newStatus = tenant.status === 1 ? 2 : 1;
  const statusText = newStatus === 1 ? '启用' : '暂停';
  const result = await confirm.show({
    title: '确认操作',
    content: `确定要${statusText}租户「${tenant.name}」吗？`,
    confirmText: statusText,
    cancelText: '取消',
  });
  if (!result) return;

  await updateTenantStatus(Number(tenant.id), newStatus);
  toast.success(`${statusText}成功`);
  refresh();
}

function addTenant() {
  editRef.value?.openModal(null);
}

function tenantTypeLabel(type: number) {
  return type === 1 ? '企业' : '个人';
}

function statusBadgeVariant(status: number) {
  if (status === 1) return 'default';
  if (status === 2) return 'secondary';
  return 'destructive';
}

function statusLabel(status: number) {
  if (status === 1) return '正常';
  if (status === 2) return '暂停';
  return '已删除';
}

async function switchToTenant(tenant: Tenant, targetPath: string) {
  const targetId = Number(tenant.id);
  if (!targetId || switchingTenantId.value !== null) return;
  if (targetId === userStore.currentTenantId) {
    void router.push(targetPath);
    return;
  }
  switchingTenantId.value = targetId;
  try {
    await userStore.switchTenant(targetId);
    window.location.href = targetPath;
  } catch (error: any) {
    toast.error(error?.message || '切换租户失败');
  } finally {
    switchingTenantId.value = null;
  }
}

function handleEnterTenant(tenant: Tenant) {
  void switchToTenant(tenant, '/');
}

function handleTenantSettings(tenant: Tenant) {
  void switchToTenant(tenant, '/core/config');
}
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <div class="flex shrink-0 items-center justify-between border-b border-[var(--hairline)] pb-4">
      <div class="flex items-center gap-3">
        <Input
          id="search-name"
          v-model="searchForm.name"
          placeholder="搜索租户名称"
          class="w-40"
          @keyup.enter="reloadTable"
        />
        <Input
          id="search-slug"
          v-model="searchForm.slug"
          placeholder="搜索标识"
          class="w-35"
          @keyup.enter="reloadTable"
        />
        <Select v-model="searchForm.status">
          <SelectTrigger id="search-status" class="w-30">
            <SelectValue placeholder="全部状态" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem :value="0">全部状态</SelectItem>
            <SelectItem :value="1">正常</SelectItem>
            <SelectItem :value="2">暂停</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <Button size="sm" @click="addTenant">
        <Plus class="mr-1.5 h-4 w-4" />
        添加租户
      </Button>
    </div>

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden">
      <div class="min-h-0 flex-1 overflow-auto">
        <Table class="min-w-[1120px]">
          <TableHeader class="sticky top-0 z-10 bg-surface">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 w-12 pl-4 font-medium">
                <Checkbox
                  :model-value="isAllSelected || (isSomeSelected && 'indeterminate')"
                  aria-label="Select all"
                  @update:model-value="toggleAllRows"
                />
              </TableHead>
              <TableHead class="h-10 font-medium">租户名称</TableHead>
              <TableHead class="h-10 font-medium">租户标识</TableHead>
              <TableHead class="h-10 font-medium">类型</TableHead>
              <TableHead class="h-10 w-[96px] font-medium">状态</TableHead>
              <TableHead class="h-10 w-[96px] font-medium">最大用户</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">过期时间</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">创建时间</TableHead>
              <TableHead class="h-10 w-[80px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="9" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="dataList.length === 0">
              <TableCell colspan="9" class="h-32 text-center text-sm text-muted-foreground">
                暂无数据
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="tenant in dataList"
                :key="tenant.id"
                :data-state="selectedIds.includes(tenant.id) ? 'selected' : undefined"
                class="h-11 border-b border-border/50 hover:bg-muted/30"
              >
                <TableCell class="pl-4">
                  <Checkbox
                    :model-value="selectedIds.includes(tenant.id)"
                    aria-label="Select row"
                    @update:model-value="(value) => toggleRow(tenant.id, value)"
                  />
                </TableCell>
                <TableCell>
                  <div class="flex items-center gap-1.5">
                    <Badge variant="secondary">{{ tenant.name }}</Badge>
                    <Badge
                      v-if="Number(tenant.id) === userStore.currentTenantId"
                      variant="outline"
                      class="text-[11px] font-normal"
                    >
                      当前
                    </Badge>
                  </div>
                </TableCell>
                <TableCell>
                  <div class="font-mono text-sm">{{ tenant.slug }}</div>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">
                    {{ tenantTypeLabel(tenant.type) }}
                  </div>
                </TableCell>
                <TableCell>
                  <Badge :variant="statusBadgeVariant(tenant.status)">
                    {{ statusLabel(tenant.status) }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">{{ tenant.max_users }}</div>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">
                    {{ tenant.expire_at ? formatDate(tenant.expire_at) : '永不过期' }}
                  </div>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">
                    {{ formatDate(tenant.created_at) }}
                  </div>
                </TableCell>
                <TableCell class="pr-4 text-right">
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button
                        variant="ghost"
                        class="h-8 w-8 p-0 text-muted-foreground hover:text-foreground"
                      >
                        <span class="sr-only">打开菜单</span>
                        <EllipsisVertical class="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem
                        :disabled="switchingTenantId !== null"
                        @click="handleEnterTenant(tenant)"
                      >
                        <LogIn class="mr-2 h-4 w-4" />
                        进入
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        :disabled="switchingTenantId !== null"
                        @click="handleTenantSettings(tenant)"
                      >
                        <Settings class="mr-2 h-4 w-4" />
                        租户设置
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem @click="handleEdit(tenant)">
                        <Pencil class="mr-2 h-4 w-4" />
                        编辑
                      </DropdownMenuItem>
                      <DropdownMenuItem @click="handleToggleStatus(tenant)">
                        <Pencil class="mr-2 h-4 w-4" />
                        {{ tenant.status === 1 ? '暂停' : '启用' }}
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem class="text-destructive" @click="handleDelete(tenant)">
                        <Trash2 class="mr-2 h-4 w-4" />
                        删除
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
      </div>

      <div class="flex shrink-0 items-center justify-end border-t border-[var(--hairline)] pt-3.5">
        <div
          v-if="selectedIds.length > 0"
          class="text-muted-foreground hidden flex-1 text-sm lg:flex"
        >
          已选中 {{ selectedIds.length }} / {{ dataList.length }} 行
        </div>
        <div v-else class="text-muted-foreground hidden flex-1 text-sm lg:flex">
          共 {{ total }} 条
        </div>
        <div class="flex w-full items-center gap-8 lg:w-fit">
          <div class="hidden items-center gap-2 lg:flex">
            <Label for="rows-per-page" class="text-sm font-medium"> 每页行数 </Label>
            <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
              <SelectTrigger id="rows-per-page" size="sm" class="w-20">
                <SelectValue :placeholder="String(pageSize)" />
              </SelectTrigger>
              <SelectContent side="top">
                <SelectItem v-for="size in [10, 20, 30, 40, 50]" :key="size" :value="String(size)">
                  {{ size }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex w-fit items-center justify-center text-sm font-medium">
            第 {{ page }} 页 / 共 {{ totalPages }} 页
          </div>
          <div class="ml-auto flex items-center gap-2 lg:ml-0">
            <Button
              variant="outline"
              class="hidden h-8 w-8 p-0 lg:flex"
              :disabled="page <= 1 || loading"
              @click="goToPage(1)"
            >
              <span class="sr-only">首页</span>
              <ChevronsLeft />
            </Button>
            <Button
              variant="outline"
              class="size-8"
              size="icon"
              :disabled="page <= 1 || loading"
              @click="goToPage(page - 1)"
            >
              <span class="sr-only">上一页</span>
              <ChevronLeft />
            </Button>
            <Button
              variant="outline"
              class="size-8"
              size="icon"
              :disabled="page >= totalPages || loading"
              @click="goToPage(page + 1)"
            >
              <span class="sr-only">下一页</span>
              <ChevronRight />
            </Button>
            <Button
              variant="outline"
              class="hidden size-8 lg:flex"
              size="icon"
              :disabled="page >= totalPages || loading"
              @click="goToPage(totalPages)"
            >
              <span class="sr-only">末页</span>
              <ChevronsRight />
            </Button>
          </div>
        </div>
      </div>
    </div>
    <Edit ref="editRef" @reload-table="reloadTable" />
  </div>
</template>
