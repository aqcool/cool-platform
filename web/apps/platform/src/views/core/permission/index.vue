<script lang="ts" setup>
import {
  Copy,
  EllipsisVertical,
  Pencil,
  Plus,
  Search,
  Trash2,
  X,
} from 'lucide-vue-next';

import { computed, onMounted, ref, watch } from 'vue';
import { useClipboard } from '@vueuse/core';
import { toast } from 'vue-sonner';
import { useRequest } from 'alova/client';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Input } from '@cool/ui/components/ui/input';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import {
  deletePermission,
  deletePermissionGroup,
  listPermissionGroups,
  listPermissions,
} from '@cool/api/polaris/v1/permission';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import type { Permission, PermissionGroup } from '@cool/api/types/polaris/v1/permission';
import EditGroup from './editGroup.vue';
import EditPermission from './editPermission.vue';

const props = withDefaults(
  defineProps<{
    embedded?: boolean;
    appId?: string;
  }>(),
  {
    embedded: false,
    appId: '0',
  }
);

const confirm = useConfirm();
const { copy } = useClipboard();
const editPermRef = ref<InstanceType<typeof EditPermission> | null>(null);
const editGroupRef = ref<InstanceType<typeof EditGroup> | null>(null);

// ===== 左侧分组 =====
const groupLoading = ref(false);
const groupList = ref<PermissionGroup[]>([]);
const selectedGroupId = ref<string>('');
const groupSearch = ref('');

const filteredGroupList = computed(() => {
  const q = groupSearch.value.trim().toLowerCase();
  if (!q) return groupList.value;
  return groupList.value.filter(
    (g) => g.name?.toLowerCase().includes(q) || g.code?.toLowerCase().includes(q)
  );
});

async function loadGroupList() {
  groupLoading.value = true;
  try {
    const res = await listPermissionGroups({
      page: 1,
      page_size: 999,
      app_id: props.appId || '0',
    });
    groupList.value = res?.items || [];
    if (
      !selectedGroupId.value ||
      !groupList.value.some((g) => String(g.id) === selectedGroupId.value)
    ) {
      selectedGroupId.value = groupList.value[0] ? String(groupList.value[0].id) : '';
    }
  } finally {
    groupLoading.value = false;
  }
}

function selectGroup(groupId: string) {
  selectedGroupId.value = groupId;
}

function openCreateGroup() {
  editGroupRef.value?.openModal(null);
}

function openEditGroup(group: PermissionGroup) {
  editGroupRef.value?.openModal(group);
}

async function handleDeleteGroup(group: PermissionGroup) {
  const ok = await confirm.show({
    title: '确认删除',
    content: `确定要删除权限分组「${group.name}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!ok) return;
  await deletePermissionGroup(group.id);
  toast.success('删除成功');
  if (selectedGroupId.value === String(group.id)) {
    selectedGroupId.value = '';
  }
  await Promise.all([loadGroupList(), loadPermData()]);
}

function onGroupSaved() {
  void loadGroupList();
}

// ===== 右侧权限列表 =====
const keyword = ref('');
const allPermissions = ref<Permission[]>([]);
const page = ref(1);
const pageSize = 30;

const { loading: permLoading, send: requestPermList } = useRequest(
  () =>
    listPermissions({
      page: 1,
      page_size: 1000,
      app_id: props.appId || '0',
    }),
  { immediate: false }
);

async function loadPermData() {
  const res = await requestPermList();
  allPermissions.value = res?.items || [];
}

const filteredPermissions = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  return allPermissions.value.filter((item) => {
    if (selectedGroupId.value && String(item.group_id) !== selectedGroupId.value) {
      return false;
    }
    if (!q) return true;
    return [item.name, item.code, item.path, item.resource, item.action, item.description].some(
      (field) => (field || '').toLowerCase().includes(q)
    );
  });
});

function openCreatePermission() {
  if (selectedGroupId.value) {
    editPermRef.value?.openModal({ group_id: selectedGroupId.value });
    return;
  }
  editPermRef.value?.openModal(null);
}

const totalPages = computed(() => Math.max(1, Math.ceil(filteredPermissions.value.length / pageSize)));

const pagedPermissions = computed(() => {
  const start = (page.value - 1) * pageSize;
  return filteredPermissions.value.slice(start, start + pageSize);
});

watch([selectedGroupId, keyword], () => {
  page.value = 1;
});

watch(totalPages, (nextTotal) => {
  if (page.value > nextTotal) {
    page.value = nextTotal;
  }
});

function methodTagClass(method: string): string {
  switch (method.toUpperCase()) {
    case 'GET':
      return 'bg-muted/70 text-foreground/80 border-border/60';
    case 'POST':
      return 'bg-blue-500/10 text-blue-700 dark:text-blue-300 border-blue-500/20';
    case 'PUT':
    case 'PATCH':
      return 'bg-amber-500/10 text-amber-700 dark:text-amber-300 border-amber-500/20';
    case 'DELETE':
      return 'bg-red-500/10 text-red-700 dark:text-red-300 border-red-500/20';
    default:
      return 'bg-muted/70 text-muted-foreground border-border/60';
  }
}

async function handleCopyCode(code?: string) {
  if (!code) return;
  await copy(code);
  toast.success('权限编码已复制');
}

function handlePermEdit(record: Permission) {
  editPermRef.value?.openModal(record);
}

async function handlePermDelete(record: Permission) {
  const ok = await confirm.show({
    title: '确认删除',
    content: `确定要删除权限「${record.name}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!ok) return;
  await deletePermission(record.id);
  toast.success('删除成功');
  await loadPermData();
}

watch(
  () => props.appId,
  () => {
    selectedGroupId.value = '';
    keyword.value = '';
    page.value = 1;
    void loadGroupList();
    void loadPermData();
  }
);

onMounted(() => {
  void loadGroupList();
  void loadPermData();
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <div v-if="!props.embedded" class="shrink-0">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">权限管理</h1>
    </div>

    <div class="flex min-h-0 flex-1 overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <!-- 左侧分组栏 -->
      <aside class="flex w-60 shrink-0 flex-col border-r border-[var(--hairline)] bg-muted/15">
        <div class="flex items-center justify-between border-b border-[var(--hairline)] px-3.5 py-3">
          <span class="text-xs font-semibold text-foreground">权限分组</span>
          <Button
            variant="ghost"
            size="icon"
            class="size-7 text-muted-foreground hover:text-foreground"
            title="添加分组"
            aria-label="添加分组"
            @click="openCreateGroup"
          >
            <Plus class="size-3.5" />
          </Button>
        </div>

        <div class="border-b border-[var(--hairline)] px-3 py-2.5">
          <div class="relative">
            <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              v-model="groupSearch"
              placeholder="搜索分组"
              class="h-8 bg-surface pl-8 text-xs"
            />
          </div>
        </div>

        <div class="min-h-0 flex-1 space-y-0.5 overflow-y-auto p-2">
          <div v-if="groupLoading" class="space-y-1 pt-1">
            <div v-for="i in 5" :key="i" class="h-8 animate-pulse rounded-lg bg-muted/70" />
          </div>

          <div
            v-else-if="filteredGroupList.length === 0"
            class="py-8 text-center text-xs text-muted-foreground"
          >
            {{ groupSearch ? '没有匹配的分组' : '暂无权限分组' }}
          </div>

          <div
            v-for="g in filteredGroupList"
            v-else
            :key="g.id"
            class="group/item flex items-center gap-1 rounded-lg px-2.5 py-1.5 text-sm transition-colors"
            :class="
              selectedGroupId === String(g.id)
                ? 'bg-pill-active font-medium text-pill-active-foreground'
                : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground'
            "
          >
            <button
              type="button"
              class="min-w-0 flex-1 truncate py-0.5 text-left"
              :title="g.name"
              @click="selectGroup(String(g.id))"
            >
              {{ g.name }}
            </button>

            <DropdownMenu>
              <DropdownMenuTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon"
                  class="size-6 shrink-0 text-muted-foreground hover:text-foreground"
                  :class="
                    selectedGroupId === String(g.id)
                      ? 'flex'
                      : 'hidden group-hover/item:flex focus-visible:flex'
                  "
                  aria-label="分组操作"
                  @click.stop
                >
                  <EllipsisVertical class="size-3.5" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-32">
                <DropdownMenuItem @select="openEditGroup(g)">
                  <Pencil class="mr-2 size-3.5" />
                  编辑分组
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem variant="destructive" @select="handleDeleteGroup(g)">
                  <Trash2 class="mr-2 size-3.5" />
                  删除分组
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
      </aside>

      <!-- 右侧权限表格 -->
      <div class="flex min-w-0 flex-1 flex-col overflow-hidden">
        <div class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-[var(--hairline)] px-4 py-3">
          <div class="relative">
            <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              v-model="keyword"
              placeholder="搜索名称、编码或接口"
              class="h-8 w-64 pl-8 pr-7 text-xs"
            />
            <button
              v-if="keyword"
              type="button"
              class="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              aria-label="清空搜索"
              @click="keyword = ''"
            >
              <X class="size-3.5" />
            </button>
          </div>
          <Button size="sm" class="h-8 text-xs" @click="openCreatePermission">
            <Plus class="mr-1.5 size-3.5" />
            添加权限
          </Button>
        </div>

        <div class="min-h-0 flex-1 overflow-auto">
          <Table>
            <TableHeader class="sticky top-0 z-10 bg-surface">
              <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
                <TableHead class="pl-4 font-medium">权限</TableHead>
                <TableHead class="font-medium">接口 / 资源</TableHead>
                <TableHead class="w-14 pr-4 text-right font-medium">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="permLoading" class="hover:bg-transparent">
                <TableCell colspan="3" class="h-32 text-center text-sm text-muted-foreground">
                  加载中...
                </TableCell>
              </TableRow>

              <TableRow v-else-if="pagedPermissions.length === 0" class="hover:bg-transparent">
                <TableCell colspan="3" class="h-44 text-center">
                  <div class="flex flex-col items-center gap-2 text-muted-foreground">
                    <span class="text-sm font-medium text-foreground">
                      {{ keyword ? '没有匹配的权限' : '暂无权限数据' }}
                    </span>
                    <Button
                      v-if="keyword"
                      variant="outline"
                      size="sm"
                      class="h-8 text-xs"
                      @click="keyword = ''"
                    >
                      清空搜索
                    </Button>
                    <Button
                      v-else
                      variant="outline"
                      size="sm"
                      class="h-8 text-xs"
                      @click="openCreatePermission"
                    >
                      <Plus class="mr-1.5 size-3.5" />
                      添加权限
                    </Button>
                  </div>
                </TableCell>
              </TableRow>

              <TableRow
                v-for="r in pagedPermissions"
                v-else
                :key="r.id"
                class="group/row h-12 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
              >
                <TableCell class="pl-4">
                  <div class="flex items-center gap-2">
                    <span class="text-sm font-medium text-foreground">{{ r.name }}</span>
                    <Badge
                      v-if="r.status !== 1"
                      variant="secondary"
                      class="h-5 px-1.5 text-[11px] font-normal text-muted-foreground"
                    >
                      禁用
                    </Badge>
                  </div>
                  <div class="mt-0.5 flex items-center gap-1.5">
                    <span class="font-mono text-xs text-muted-foreground">{{ r.code || '—' }}</span>
                    <button
                      v-if="r.code"
                      type="button"
                      class="text-muted-foreground opacity-0 transition-opacity hover:text-foreground group-hover/row:opacity-100"
                      title="复制编码"
                      aria-label="复制编码"
                      @click="handleCopyCode(r.code)"
                    >
                      <Copy class="size-3" />
                    </button>
                  </div>
                </TableCell>

                <TableCell class="max-w-xs">
                  <div v-if="r.path" class="flex min-w-0 items-center gap-2">
                    <span
                      :class="`inline-flex shrink-0 items-center rounded border px-1.5 py-0.5 font-mono text-[11px] font-medium leading-none ${methodTagClass(r.method || 'ANY')}`"
                    >
                      {{ (r.method || 'ANY').toUpperCase() }}
                    </span>
                    <span class="truncate font-mono text-xs text-muted-foreground" :title="r.path">
                      {{ r.path }}
                    </span>
                  </div>
                  <span
                    v-else-if="r.description && r.description !== r.name"
                    class="block truncate text-xs text-muted-foreground"
                    :title="r.description"
                  >
                    {{ r.description }}
                  </span>
                  <span v-else class="font-mono text-xs text-muted-foreground">
                    {{ r.resource || '—' }}
                  </span>
                </TableCell>

                <TableCell class="pr-4 text-right">
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button
                        variant="ghost"
                        size="icon"
                        class="size-7 text-muted-foreground hover:text-foreground"
                        aria-label="权限操作"
                      >
                        <EllipsisVertical class="size-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="w-32">
                      <DropdownMenuItem @select="handlePermEdit(r)">
                        <Pencil class="mr-2 size-3.5" />
                        编辑
                      </DropdownMenuItem>
                      <DropdownMenuItem v-if="r.code" @select="handleCopyCode(r.code)">
                        <Copy class="mr-2 size-3.5" />
                        复制编码
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem variant="destructive" @select="handlePermDelete(r)">
                        <Trash2 class="mr-2 size-3.5" />
                        删除
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>

        <div
          v-if="totalPages > 1"
          class="flex shrink-0 items-center justify-end gap-2 border-t border-[var(--hairline)] px-4 py-2.5"
        >
          <Button
            variant="outline"
            size="sm"
            class="h-7 px-2.5 text-xs"
            :disabled="page <= 1"
            @click="page--"
          >
            上一页
          </Button>
          <span class="text-xs tabular-nums text-muted-foreground">
            {{ page }} / {{ totalPages }}
          </span>
          <Button
            variant="outline"
            size="sm"
            class="h-7 px-2.5 text-xs"
            :disabled="page >= totalPages"
            @click="page++"
          >
            下一页
          </Button>
        </div>
      </div>
    </div>

    <EditPermission
      ref="editPermRef"
      :group-options="groupList"
      :app-id="props.appId"
      @reload-table="loadPermData"
    />
    <EditGroup ref="editGroupRef" :app-id="props.appId" @reload-table="onGroupSaved" />
  </div>
</template>
