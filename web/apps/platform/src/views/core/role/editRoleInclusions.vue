<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { RouterLink } from 'vue-router';
import { ChevronDown, EllipsisVertical, Plus, Search } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { listOAuthClients, type OAuthClient } from '@cool/api/polaris/v1/oauth-client';
import { getIncludedRoles, listRoles, setIncludedRoles } from '@cool/api/polaris/v1/role';
import type { Role } from '@cool/api/types/polaris/v1/role';
import { usePermission } from '@cool/shared/composables/usePermission';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Input } from '@cool/ui/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Spinner } from '@cool/ui/components/ui/spinner';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';

type AssignMode = 'app' | 'global';

interface AssociatedRoleRow {
  key: string;
  role: Role;
  inherited: boolean;
  viaRoleName?: string;
}

const props = defineProps<{
  role: Role;
}>();

const emit = defineEmits<{
  saved: [];
}>();

const { hasPermission } = usePermission();
const canEdit = computed(() => hasPermission(['core.role.set_included_roles']));

const loading = ref(true);
const saving = ref(false);
const error = ref('');
const query = ref('');
const hideInherited = ref(true);

const allRoles = ref<Role[]>([]);
const directIncludedIds = ref<string[]>([]);
const clientNameMap = ref<Map<string, string>>(new Map());
const selectedDirectIds = ref<Set<string>>(new Set());

const assignDialogOpen = ref(false);
const assignMode = ref<AssignMode>('app');
const modalQuery = ref('');
const modalAppFilter = ref('all');
const modalSelected = ref<Set<string>>(new Set());

const roleAppId = computed(() => String(props.role.app_id || '0'));
const isGlobalRole = computed(() => roleAppId.value === '0');
const appFilterOptions = computed(() =>
  [...clientNameMap.value.entries()]
    .map(([id, name]) => ({ id, name }))
    .toSorted((a, b) => a.name.localeCompare(b.name))
);
const roleMap = computed(() => new Map(allRoles.value.map((r) => [String(r.id), r])));
const directSet = computed(() => new Set(directIncludedIds.value));

// 所有能传递包含当前角色的祖先角色都不可再被分配，避免形成包含环路。
const blockedAncestorIds = computed(() => {
  const currentId = String(props.role.id);
  const reverseAdj = new Map<string, string[]>();
  for (const r of allRoles.value) {
    const rid = String(r.id);
    for (const childId of r.included_role_ids || []) {
      const cid = String(childId);
      const parents = reverseAdj.get(cid) || [];
      parents.push(rid);
      reverseAdj.set(cid, parents);
    }
  }
  const blocked = new Set<string>();
  const queue = [currentId];
  while (queue.length > 0) {
    const curr = queue.shift();
    if (!curr) continue;
    for (const parentId of reverseAdj.get(curr) || []) {
      if (!blocked.has(parentId)) {
        blocked.add(parentId);
        queue.push(parentId);
      }
    }
  }
  return blocked;
});

function resolveAppLabel(appIdRaw?: string) {
  const appId = String(appIdRaw || '0');
  if (appId === '0') return '';
  return clientNameMap.value.get(appId) || `应用 #${appId}`;
}

const associatedRows = computed<AssociatedRoleRow[]>(() => {
  const rows: AssociatedRoleRow[] = [];
  for (const id of directIncludedIds.value) {
    const target = roleMap.value.get(id);
    if (target) {
      rows.push({ key: `direct:${id}`, role: target, inherited: false });
    }
  }

  if (!hideInherited.value) {
    const seenInherited = new Set<string>(directIncludedIds.value);
    for (const directId of directIncludedIds.value) {
      const directRole = roleMap.value.get(directId);
      if (!directRole) continue;
      const visited = new Set<string>([directId]);
      const queue = (directRole.included_role_ids || []).map(String);
      while (queue.length > 0) {
        const subId = queue.shift();
        if (!subId || visited.has(subId)) continue;
        visited.add(subId);
        const subRole = roleMap.value.get(subId);
        if (!subRole) continue;
        if (!seenInherited.has(subId)) {
          seenInherited.add(subId);
          rows.push({
            key: `inherited:${subId}`,
            role: subRole,
            inherited: true,
            viaRoleName: directRole.name,
          });
        }
        for (const nextId of subRole.included_role_ids || []) {
          const nextStr = String(nextId);
          if (!visited.has(nextStr)) {
            queue.push(nextStr);
          }
        }
      }
    }
  }

  return rows;
});

const visibleRows = computed(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) return associatedRows.value;
  return associatedRows.value.filter((row) =>
    [row.role.name, row.role.key, row.role.remark, resolveAppLabel(row.role.app_id)].some((text) =>
      text?.toLowerCase().includes(q)
    )
  );
});

const visibleDirectIds = computed(() =>
  visibleRows.value.filter((row) => !row.inherited).map((row) => String(row.role.id))
);

const allDirectChecked = computed(() => {
  if (!visibleDirectIds.value.length) return false;
  const checkedCount = visibleDirectIds.value.filter((id) =>
    selectedDirectIds.value.has(id)
  ).length;
  if (checkedCount === 0) return false;
  return checkedCount === visibleDirectIds.value.length ? true : 'indeterminate';
});

const modalCandidateRoles = computed(() => {
  const selfId = String(props.role.id);
  const q = modalQuery.value.trim().toLowerCase();

  return allRoles.value
    .filter((item) => {
      const id = String(item.id);
      if (id === selfId || directSet.value.has(id)) return false;
      const itemAppId = String(item.app_id || '0');
      if (!isGlobalRole.value) {
        return itemAppId === roleAppId.value;
      }
      if (assignMode.value === 'global') {
        return itemAppId === '0';
      }
      if (itemAppId === '0') return false;
      return modalAppFilter.value === 'all' || itemAppId === modalAppFilter.value;
    })
    .filter((item) => {
      if (!q) return true;
      return [item.name, item.key, item.remark, resolveAppLabel(item.app_id)].some((text) =>
        text?.toLowerCase().includes(q)
      );
    });
});

const selectableModalIds = computed(() =>
  modalCandidateRoles.value
    .filter((item) => !blockedAncestorIds.value.has(String(item.id)))
    .map((item) => String(item.id))
);

const allModalChecked = computed(() => {
  if (!selectableModalIds.value.length) return false;
  const checkedCount = selectableModalIds.value.filter((id) => modalSelected.value.has(id)).length;
  if (checkedCount === 0) return false;
  return checkedCount === selectableModalIds.value.length ? true : 'indeterminate';
});

function toggleAllDirect(checked: boolean) {
  const next = new Set(selectedDirectIds.value);
  for (const id of visibleDirectIds.value) {
    if (checked) next.add(id);
    else next.delete(id);
  }
  selectedDirectIds.value = next;
}

function toggleDirectRow(roleId: string, checked: boolean) {
  const next = new Set(selectedDirectIds.value);
  if (checked) next.add(roleId);
  else next.delete(roleId);
  selectedDirectIds.value = next;
}

function toggleAllModal(checked: boolean) {
  const next = new Set(modalSelected.value);
  for (const id of selectableModalIds.value) {
    if (checked) next.add(id);
    else next.delete(id);
  }
  modalSelected.value = next;
}

function toggleModalRow(roleId: string, checked: boolean) {
  if (checked && blockedAncestorIds.value.has(roleId)) return;
  const next = new Set(modalSelected.value);
  if (checked) next.add(roleId);
  else next.delete(roleId);
  modalSelected.value = next;
}

function openAssignModal(mode: AssignMode) {
  assignMode.value = mode;
  modalQuery.value = '';
  modalAppFilter.value = 'all';
  modalSelected.value = new Set();
  assignDialogOpen.value = true;
}

async function persistInclusions(nextIds: string[], successMessage: string) {
  if (!canEdit.value || saving.value) return;
  saving.value = true;
  try {
    await setIncludedRoles(props.role.id, nextIds);
    directIncludedIds.value = nextIds;
    selectedDirectIds.value = new Set();
    toast.success(successMessage);
    emit('saved');
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '更新关联角色失败');
  } finally {
    saving.value = false;
  }
}

async function handleAssignConfirm() {
  if (!modalSelected.value.size) return;
  const merged = [...new Set([...directIncludedIds.value, ...modalSelected.value])];
  await persistInclusions(merged, '已分配所选角色');
  assignDialogOpen.value = false;
  modalSelected.value = new Set();
}

async function handleUnassignSingle(roleId: string) {
  const nextIds = directIncludedIds.value.filter((id) => id !== roleId);
  await persistInclusions(nextIds, '已取消分配角色');
}

async function handleUnassignSelected() {
  if (!selectedDirectIds.value.size) return;
  const nextIds = directIncludedIds.value.filter((id) => !selectedDirectIds.value.has(id));
  await persistInclusions(nextIds, '已取消分配所选角色');
}

async function loadData() {
  loading.value = true;
  error.value = '';
  try {
    const rolesParams = isGlobalRole.value
      ? { page: 1, page_size: 1000 }
      : { page: 1, page_size: 1000, app_id: roleAppId.value };

    const [includedRes, rolesRes] = await Promise.all([
      getIncludedRoles(props.role.id),
      listRoles(rolesParams),
    ]);

    try {
      const clientRes = await listOAuthClients({ page: 1, page_size: 200 });
      clientNameMap.value = new Map(
        (clientRes.items || []).map((c: OAuthClient) => [String(c.id), c.name] as const)
      );
    } catch {
      clientNameMap.value = new Map();
    }

    allRoles.value = rolesRes.items || [];
    directIncludedIds.value = (includedRes.included_role_ids || []).map(String);
    selectedDirectIds.value = new Set();
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载关联角色失败';
  } finally {
    loading.value = false;
  }
}

watch(
  () => props.role.id,
  () => {
    void loadData();
  },
  { immediate: true }
);
</script>

<template>
  <div class="space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-3">
        <div class="relative">
          <Search
            class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            v-model="query"
            aria-label="搜索关联角色"
            placeholder="搜索角色"
            class="h-8 w-56 pl-8 text-xs sm:w-64"
          />
        </div>
        <label class="flex cursor-pointer items-center gap-2 text-xs text-muted-foreground select-none">
          <Checkbox
            :model-value="hideInherited"
            @update:model-value="(value) => (hideInherited = value === true)"
          />
          <span>隐藏继承的角色</span>
        </label>
      </div>

      <div v-if="canEdit && !loading && !error" class="flex flex-wrap items-center gap-2">
        <DropdownMenu v-if="isGlobalRole">
          <DropdownMenuTrigger as-child>
            <Button size="sm" class="h-8" :disabled="saving">
              <Plus class="mr-1.5 size-3.5" /> 分配角色 <ChevronDown class="ml-1 size-3.5 opacity-80" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem @select="openAssignModal('app')">应用角色</DropdownMenuItem>
            <DropdownMenuItem @select="openAssignModal('global')">全局角色</DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <Button v-else size="sm" class="h-8" :disabled="saving" @click="openAssignModal('app')">
          <Plus class="mr-1.5 size-3.5" /> 分配角色
        </Button>

        <Button
          variant="outline"
          size="sm"
          class="h-8"
          :disabled="!selectedDirectIds.size || saving"
          @click="handleUnassignSelected"
        >
          取消分配
        </Button>
      </div>
    </div>

    <div class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <Table>
        <TableHeader class="bg-surface">
          <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
            <TableHead v-if="canEdit" class="w-10 pl-4">
              <Checkbox
                :model-value="allDirectChecked"
                :disabled="!visibleDirectIds.length || saving"
                aria-label="全选直接关联角色"
                @update:model-value="(value) => toggleAllDirect(value === true)"
              />
            </TableHead>
            <TableHead class="w-52 font-medium" :class="{ 'pl-5': !canEdit }">角色名称</TableHead>
            <TableHead v-if="isGlobalRole" class="w-32 font-medium">所属</TableHead>
            <TableHead class="w-48 font-medium">角色编码</TableHead>
            <TableHead class="w-32 font-medium">继承</TableHead>
            <TableHead class="font-medium">描述</TableHead>
            <TableHead v-if="canEdit" class="w-12 pr-4" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading" class="hover:bg-transparent">
            <TableCell
              :colspan="(canEdit ? 2 : 0) + (isGlobalRole ? 1 : 0) + 4"
              class="h-32 text-center text-sm text-muted-foreground"
            >
              正在加载...
            </TableCell>
          </TableRow>

          <TableRow v-else-if="error" class="hover:bg-transparent">
            <TableCell
              :colspan="(canEdit ? 2 : 0) + (isGlobalRole ? 1 : 0) + 4"
              class="h-32 text-center text-sm text-destructive"
            >
              {{ error }}
              <Button variant="link" size="sm" class="ml-1 h-auto p-0" @click="loadData">
                重试
              </Button>
            </TableCell>
          </TableRow>

          <TableRow v-else-if="!visibleRows.length" class="hover:bg-transparent">
            <TableCell
              :colspan="(canEdit ? 2 : 0) + (isGlobalRole ? 1 : 0) + 4"
              class="h-32 text-center text-sm text-muted-foreground"
            >
              {{ query ? '没有匹配的关联角色' : '暂无关联角色' }}
            </TableCell>
          </TableRow>

          <TableRow
            v-for="row in visibleRows"
            v-else
            :key="row.key"
            class="h-11 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
          >
            <TableCell v-if="canEdit" class="pl-4">
              <Checkbox
                :model-value="!row.inherited && selectedDirectIds.has(String(row.role.id))"
                :disabled="row.inherited || saving"
                :aria-label="row.role.name"
                @update:model-value="(value) => toggleDirectRow(String(row.role.id), value === true)"
              />
            </TableCell>
            <TableCell :class="{ 'pl-5': !canEdit }">
              <div class="flex items-center gap-2">
                <RouterLink
                  :to="{ name: 'role_detail', params: { id: row.role.id } }"
                  class="font-medium text-foreground transition-colors hover:text-pill-active-icon"
                >
                  {{ row.role.name }}
                </RouterLink>
                <Badge
                  v-if="row.role.included_role_ids?.length"
                  variant="secondary"
                  class="h-5 px-1.5 text-[11px] font-normal"
                >
                  复合
                </Badge>
              </div>
            </TableCell>
            <TableCell v-if="isGlobalRole" class="text-sm text-muted-foreground">
              {{ resolveAppLabel(row.role.app_id) || '全局' }}
            </TableCell>
            <TableCell class="font-mono text-xs text-muted-foreground">
              {{ row.role.key }}
            </TableCell>
            <TableCell class="text-sm text-muted-foreground">
              {{ row.inherited ? (row.viaRoleName ? `经 ${row.viaRoleName}` : '是') : '否' }}
            </TableCell>
            <TableCell class="max-w-md truncate text-sm text-muted-foreground" :title="row.role.remark">
              {{ row.role.remark || '—' }}
            </TableCell>
            <TableCell v-if="canEdit" class="pr-4 text-right">
              <DropdownMenu v-if="!row.inherited">
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="size-8 text-muted-foreground"
                    aria-label="角色操作"
                  >
                    <EllipsisVertical class="size-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem
                    variant="destructive"
                    :disabled="saving"
                    @select="handleUnassignSingle(String(row.role.id))"
                  >
                    取消分配
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>
  </div>

  <Dialog v-model:open="assignDialogOpen">
    <DialogContent class="flex h-[min(560px,80vh)] flex-col gap-0 overflow-hidden p-0 sm:max-w-3xl">
      <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4">
        <DialogTitle>
          {{ assignMode === 'app' ? '分配应用角色' : '分配全局角色' }}
        </DialogTitle>
      </DialogHeader>

      <div class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
        <div class="flex shrink-0 flex-wrap items-center gap-2.5 border-b border-[var(--hairline)] px-6 py-3">
          <Select
            v-if="assignMode === 'app' && isGlobalRole && appFilterOptions.length > 1"
            v-model="modalAppFilter"
          >
            <SelectTrigger aria-label="按应用筛选" class="h-8 w-44 text-xs">
              <SelectValue placeholder="全部应用" />
            </SelectTrigger>
            <SelectContent class="max-h-64">
              <SelectItem value="all">全部应用</SelectItem>
              <SelectItem v-for="app in appFilterOptions" :key="app.id" :value="app.id">
                {{ app.name }}
              </SelectItem>
            </SelectContent>
          </Select>

          <div class="relative min-w-0 flex-1">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="modalQuery"
              aria-label="搜索候选角色"
              placeholder="搜索角色名称、编码或描述"
              class="h-8 pl-8 text-xs"
            />
          </div>
        </div>

        <div
          v-if="!modalCandidateRoles.length"
          class="flex flex-1 items-center justify-center p-8 text-center text-sm text-muted-foreground"
        >
          {{ modalQuery ? '没有匹配的候选角色' : '暂无可分配角色' }}
        </div>

        <div
          v-else
          class="min-h-0 flex-1 overflow-hidden [&>[data-slot=table-container]]:h-full [&>[data-slot=table-container]]:overflow-y-auto [&>[data-slot=table-container]]:overflow-x-hidden"
        >
          <Table class="table-fixed">
            <TableHeader class="sticky top-0 z-10 bg-surface">
              <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
                <TableHead class="w-10 pl-4">
                  <Checkbox
                    :model-value="allModalChecked"
                    :disabled="!selectableModalIds.length || saving"
                    aria-label="全选候选角色"
                    @update:model-value="(value) => toggleAllModal(value === true)"
                  />
                </TableHead>
                <TableHead class="w-44 font-medium">角色名称</TableHead>
                <TableHead class="w-44 font-medium">角色编码</TableHead>
                <TableHead v-if="assignMode === 'app'" class="w-28 font-medium">所属应用</TableHead>
                <TableHead class="font-medium">描述</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="item in modalCandidateRoles"
                :key="item.id"
                class="h-10 border-b border-border/50 last:border-b-0"
                :class="
                  blockedAncestorIds.has(String(item.id))
                    ? 'cursor-not-allowed opacity-60'
                    : 'cursor-pointer hover:bg-muted/30'
                "
                @click="
                  toggleModalRow(String(item.id), !modalSelected.has(String(item.id)))
                "
              >
                <TableCell class="pl-4" @click.stop>
                  <Checkbox
                    :model-value="modalSelected.has(String(item.id))"
                    :disabled="blockedAncestorIds.has(String(item.id)) || saving"
                    :aria-label="item.name"
                    @update:model-value="(value) => toggleModalRow(String(item.id), value === true)"
                  />
                </TableCell>
                <TableCell :title="item.name">
                  <div class="flex min-w-0 items-center gap-1.5">
                    <span class="truncate font-medium text-foreground">{{ item.name }}</span>
                    <Badge
                      v-if="blockedAncestorIds.has(String(item.id))"
                      variant="outline"
                      class="h-4 shrink-0 px-1 text-[10px] font-normal text-muted-foreground"
                    >
                      循环依赖
                    </Badge>
                  </div>
                </TableCell>
                <TableCell class="truncate font-mono text-xs text-muted-foreground" :title="item.key">
                  {{ item.key }}
                </TableCell>
                <TableCell
                  v-if="assignMode === 'app'"
                  class="truncate text-sm text-muted-foreground"
                  :title="resolveAppLabel(item.app_id)"
                >
                  {{ resolveAppLabel(item.app_id) }}
                </TableCell>
                <TableCell class="truncate text-sm text-muted-foreground" :title="item.remark">
                  {{ item.remark || '—' }}
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </div>

      <DialogFooter
        class="flex shrink-0 flex-row items-center justify-between gap-3 border-t border-[var(--hairline)] px-6 py-3.5 sm:justify-between"
      >
        <div class="flex items-center gap-2 text-xs text-muted-foreground">
          <template v-if="modalSelected.size > 0">
            <span>已选 {{ modalSelected.size }} 项</span>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              class="h-6 px-1.5 text-xs text-muted-foreground"
              :disabled="saving"
              @click="modalSelected = new Set()"
            >
              清空
            </Button>
          </template>
        </div>
        <div class="flex items-center gap-2">
          <Button variant="outline" size="sm" :disabled="saving" @click="assignDialogOpen = false">
            取消
          </Button>
          <Button size="sm" :disabled="!modalSelected.size || saving" @click="handleAssignConfirm">
            <Spinner v-if="saving" /> 确定
          </Button>
        </div>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
