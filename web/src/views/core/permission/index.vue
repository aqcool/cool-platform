<script lang="ts" setup>
import {
  EllipsisVertical,
  Pencil,
  Plus,
  Search,
  Shield,
  Trash2,
  UsersRound,
} from 'lucide-vue-next';

import { computed, onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useRequest } from 'alova/client';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  deletePermission,
  listPermissions,
  deletePermissionGroup,
  listPermissionGroups,
} from '@/api/core/v1/permission';
import { useConfirm } from '@/composables/useConfirm';
import type { Permission, PermissionGroup } from '@/api/types/core/v1/permission';
import { permissionTypeOptions } from './model';
import EditPermission from './editPermission.vue';
import EditGroup from './editGroup.vue';

const confirm = useConfirm();
const editPermRef = ref<InstanceType<typeof EditPermission> | null>(null);
const editGroupRef = ref<InstanceType<typeof EditGroup> | null>(null);

// ===== Group sidebar =====
const groupLoading = ref(false);
const groupList = ref<PermissionGroup[]>([]);
const selectedGroupId = ref<string | number>(0);
const selectedGroupName = ref('');
const selectedGroup = ref<PermissionGroup | null>(null);
const groupSearchPattern = ref('');

const filteredGroupList = computed(() => {
  if (!groupSearchPattern.value) return groupList.value;
  const p = groupSearchPattern.value.toLowerCase();
  return groupList.value.filter(
    (g) => g.name?.toLowerCase().includes(p) || g.code?.toLowerCase().includes(p)
  );
});

async function loadGroupList() {
  groupLoading.value = true;
  try {
    const res = await listPermissionGroups({ page: 1, page_size: 999 });
    groupList.value = res?.items || [];
  } finally {
    groupLoading.value = false;
  }
}

function selectGroup(item: PermissionGroup | null) {
  if (item) {
    selectedGroupId.value = item.id;
    selectedGroupName.value = item.name;
    selectedGroup.value = item;
  } else {
    selectedGroupId.value = 0;
    selectedGroupName.value = '';
    selectedGroup.value = null;
  }
  reloadPerm();
}

function openCreateGroup() {
  editGroupRef.value?.openModal(null);
}

function openEditGroup() {
  if (selectedGroup.value) {
    editGroupRef.value?.openModal(selectedGroup.value);
  }
}

async function handleDeleteGroup() {
  if (!selectedGroup.value) return;
  const ok = await confirm.show({
    title: '确认删除',
    content: `确定要删除权限分组「${selectedGroup.value.name}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (ok) {
    await deletePermissionGroup(selectedGroup.value.id);
    toast.success('删除成功');
    selectedGroupId.value = 0;
    selectedGroupName.value = '';
    selectedGroup.value = null;
    loadGroupList();
    reloadPerm();
  }
}

function onGroupSaved() {
  loadGroupList();
}

// ===== Permission table =====
const permSearch = reactive({ name: '', code: '' });
const permData = ref<Permission[]>([]);
const permTotal = ref(0);
const permPage = ref(1);
const permPageSize = ref(20);
const permFilter = ref<string | undefined>();

const { loading: permLoading, send: requestPermList } = useRequest(
  () =>
    listPermissions({
      page: permPage.value,
      page_size: permPageSize.value,
      filter: permFilter.value,
    }),
  { immediate: false }
);

async function loadPermData() {
  const res = await requestPermList();
  permData.value = res?.items || [];
  permTotal.value = res?.total || 0;
}

function buildPermFilter() {
  const f: string[] = [];
  if (permSearch.name) f.push(`name="${permSearch.name}"`);
  if (permSearch.code) f.push(`code="${permSearch.code}"`);
  if (selectedGroupId.value) f.push(`group_id=${selectedGroupId.value}`);
  return f.join(' && ') || undefined;
}

function reloadPerm() {
  permFilter.value = buildPermFilter();
  permPage.value = 1;
  loadPermData();
}

function resetPerm() {
  permSearch.name = '';
  permSearch.code = '';
  reloadPerm();
}

function handlePermEdit(r: Permission) {
  editPermRef.value?.openModal(r);
}

async function handlePermDelete(r: Permission) {
  const ok = await confirm.show({
    title: '确认删除',
    content: `确定要删除权限「${r.name}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (ok) {
    await deletePermission(r.id);
    toast.success('删除成功');
    reloadPerm();
  }
}

function getGroupName(gid: number | string) {
  return groupList.value.find((g) => String(g.id) === String(gid))?.name || '-';
}

function getTypeLabel(type: number) {
  return permissionTypeOptions.find((t) => t.value === type)?.label || '未知';
}

const typeVariantMap: Record<number, 'default' | 'secondary' | 'outline' | 'destructive'> = {
  1: 'secondary',
  2: 'default',
  3: 'outline',
  4: 'destructive',
  5: 'outline',
};

onMounted(() => {
  loadGroupList();
  loadPermData();
});
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <div class="flex min-h-0 flex-1 gap-4 overflow-hidden">
      <!-- Left: Group Sidebar -->
      <div class="flex w-64 shrink-0 flex-col overflow-hidden rounded-lg bg-card">
        <div class="border-b px-4 py-3">
          <div class="flex items-center justify-between gap-3">
            <span class="text-sm font-medium">权限分组</span>
            <div class="flex gap-1">
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-7 w-7" @click="openCreateGroup">
                    <Plus class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>添加分组</TooltipContent>
              </Tooltip>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-7 w-7"
                    :disabled="!selectedGroup"
                    @click="openEditGroup"
                  >
                    <Pencil class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>编辑分组</TooltipContent>
              </Tooltip>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-7 w-7 text-destructive hover:text-destructive"
                    :disabled="!selectedGroup"
                    @click="handleDeleteGroup"
                  >
                    <Trash2 class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>删除分组</TooltipContent>
              </Tooltip>
            </div>
          </div>
          <div class="relative mt-3">
            <Search
              class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input v-model="groupSearchPattern" placeholder="搜索分组" class="h-8 pl-8 text-sm" />
          </div>
        </div>

        <div class="flex-1 overflow-auto p-2">
          <div v-if="groupLoading" class="space-y-1 p-1">
            <div v-for="i in 4" :key="i" class="h-8 animate-pulse rounded-md bg-muted" />
          </div>
          <div
            v-else-if="filteredGroupList.length === 0"
            class="flex flex-col items-center gap-1.5 py-8 text-center text-muted-foreground"
          >
            <UsersRound class="h-5 w-5 opacity-30" />
            <span class="text-xs">暂无分组</span>
          </div>
          <div v-else class="space-y-0.5">
            <!-- All permissions -->
            <div
              :class="[
                'flex cursor-pointer items-center gap-2.5 rounded-md border-l-2 py-2 pl-2.5 pr-2 text-sm transition-all',
                selectedGroupId === 0
                  ? 'border-primary bg-primary/5 font-medium text-primary'
                  : 'border-transparent text-muted-foreground hover:border-muted-foreground/20 hover:bg-muted/60 hover:text-foreground',
              ]"
              @click="selectGroup(null)"
            >
              <Shield class="h-4 w-4 shrink-0" />
              <span class="flex-1 truncate">全部权限</span>
              <span
                class="rounded-full bg-muted px-1.5 py-0.5 text-[10px] tabular-nums text-muted-foreground"
                >{{ permTotal }}</span
              >
            </div>
            <!-- Group items -->
            <div
              v-for="g in filteredGroupList"
              :key="g.id"
              :class="[
                'flex cursor-pointer items-center gap-2.5 rounded-md border-l-2 py-2 pl-2.5 pr-2 text-sm transition-all',
                String(selectedGroupId) === String(g.id)
                  ? 'border-primary bg-primary/5 font-medium text-primary'
                  : 'border-transparent text-muted-foreground hover:border-muted-foreground/20 hover:bg-muted/60 hover:text-foreground',
              ]"
              @click="selectGroup(g)"
            >
              <UsersRound class="h-4 w-4 shrink-0" />
              <span class="flex-1 truncate">{{ g.name }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Right: Permission Table -->
      <div class="flex min-w-0 flex-1 flex-col overflow-hidden rounded-lg bg-card">
        <div class="shrink-0 flex flex-wrap items-center justify-between gap-4 p-4">
          <div class="flex flex-wrap items-center gap-3">
            <Label for="p-name" class="text-sm">权限名称</Label>
            <Input
              id="p-name"
              v-model="permSearch.name"
              placeholder="搜索权限名称"
              class="w-35"
              @keyup.enter="reloadPerm"
            />
            <Label for="p-code" class="text-sm">权限编码</Label>
            <Input
              id="p-code"
              v-model="permSearch.code"
              placeholder="搜索编码"
              class="w-35"
              @keyup.enter="reloadPerm"
            />
            <Button type="button" size="sm" :disabled="permLoading" @click="reloadPerm"
              >查询</Button
            >
            <Button
              type="button"
              variant="outline"
              size="sm"
              :disabled="permLoading"
              @click="resetPerm"
              >重置</Button
            >
          </div>
          <Button size="sm" @click="editPermRef?.openModal(null)">
            <Plus class="mr-1.5 h-4 w-4" />
            添加权限
          </Button>
        </div>

        <!-- Table -->
        <div class="min-h-0 flex-1 flex flex-col gap-4 overflow-auto">
          <div class="overflow-auto rounded-md border">
            <Table class="min-w-[1080px]">
              <TableHeader class="sticky top-0 z-10 bg-muted/50">
                <TableRow class="hover:bg-transparent">
                  <TableHead class="h-10 min-w-37.5 pl-4 font-medium">权限名称</TableHead>
                  <TableHead class="h-10 min-w-32.5 font-medium">权限编码</TableHead>
                  <TableHead class="h-10 font-medium">分组</TableHead>
                  <TableHead class="h-10 w-18 font-medium">类型</TableHead>
                  <TableHead class="h-10 font-medium">资源</TableHead>
                  <TableHead class="h-10 font-medium">操作</TableHead>
                  <TableHead class="h-10 w-18 font-medium">状态</TableHead>
                  <TableHead class="h-10 w-14 text-right font-medium">排序</TableHead>
                  <TableHead class="h-10 w-14 pr-4 text-right font-medium">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="permLoading">
                  <TableCell colspan="9" class="h-32 text-center text-sm text-muted-foreground"
                    >加载中...</TableCell
                  >
                </TableRow>
                <TableRow v-else-if="permData.length === 0">
                  <TableCell colspan="9" class="h-40">
                    <div class="flex flex-col items-center gap-1.5 text-muted-foreground">
                      <div
                        class="flex h-12 w-12 items-center justify-center rounded-full bg-muted/60"
                      >
                        <Shield class="h-6 w-6 opacity-40" />
                      </div>
                      <span class="text-sm font-medium">暂无权限数据</span>
                      <span class="text-xs text-muted-foreground/70"
                        >点击下方按钮添加第一条权限</span
                      >
                      <Button
                        variant="outline"
                        size="sm"
                        class="mt-2"
                        @click="editPermRef?.openModal(null)"
                      >
                        <Plus class="mr-1.5 h-3.5 w-3.5" />
                        添加权限
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
                <TableRow
                  v-for="r in permData"
                  v-else
                  :key="r.id"
                  class="group/row h-11 border-b border-border/50 transition-colors hover:bg-muted/30"
                >
                  <TableCell class="pl-4">
                    <Badge variant="secondary" class="max-w-45 truncate font-medium">{{
                      r.name
                    }}</Badge>
                  </TableCell>
                  <TableCell>
                    <code class="rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">{{
                      r.code || '-'
                    }}</code>
                  </TableCell>
                  <TableCell>
                    <span class="text-sm text-muted-foreground">{{
                      getGroupName(r.group_id)
                    }}</span>
                  </TableCell>
                  <TableCell>
                    <Badge :variant="typeVariantMap[r.type] || 'outline'" class="text-xs">{{
                      getTypeLabel(r.type)
                    }}</Badge>
                  </TableCell>
                  <TableCell>
                    <code class="text-xs text-muted-foreground">{{ r.resource || '-' }}</code>
                  </TableCell>
                  <TableCell>
                    <code class="text-xs text-muted-foreground">{{ r.action || '-' }}</code>
                  </TableCell>
                  <TableCell>
                    <div class="flex items-center gap-1.5">
                      <div
                        :class="[
                          'h-1.5 w-1.5 rounded-full',
                          r.status === 1 ? 'bg-emerald-500' : 'bg-muted-foreground/30',
                        ]"
                      />
                      <span class="text-xs text-muted-foreground">{{
                        r.status === 1 ? '启用' : '禁用'
                      }}</span>
                    </div>
                  </TableCell>
                  <TableCell class="text-right tabular-nums text-muted-foreground">{{
                    r.sort
                  }}</TableCell>
                  <TableCell class="pr-4 text-right">
                    <DropdownMenu>
                      <DropdownMenuTrigger as-child>
                        <Button
                          variant="ghost"
                          size="icon"
                          class="h-8 w-8 text-muted-foreground opacity-0 transition-opacity hover:text-foreground group-hover/row:opacity-100"
                        >
                          <EllipsisVertical class="h-4 w-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" class="w-32">
                        <DropdownMenuItem @click="handlePermEdit(r)">
                          <Pencil class="mr-2 h-3.5 w-3.5" />编辑
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem class="text-destructive" @click="handlePermDelete(r)">
                          <Trash2 class="mr-2 h-3.5 w-3.5" />删除
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>

          <!-- Pagination -->
          <div v-if="permTotal > 0" class="shrink-0 flex items-center justify-between p-4">
            <span class="text-sm text-muted-foreground">共 {{ permTotal }} 条</span>
            <div v-if="permTotal > permPageSize" class="flex items-center gap-1.5">
              <Button
                variant="outline"
                size="sm"
                :disabled="permPage <= 1"
                @click="
                  permPage--;
                  loadPermData();
                "
                >上一页</Button
              >
              <span class="min-w-8 text-center text-sm tabular-nums text-muted-foreground">{{
                permPage
              }}</span>
              <Button
                variant="outline"
                size="sm"
                :disabled="permPage * permPageSize >= permTotal"
                @click="
                  permPage++;
                  loadPermData();
                "
                >下一页</Button
              >
            </div>
          </div>
        </div>
      </div>
    </div>

    <EditPermission ref="editPermRef" :group-options="groupList" @reload-table="reloadPerm" />
    <EditGroup ref="editGroupRef" @reload-table="onGroupSaved" />
  </div>
</template>
