<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { EllipsisVertical, Plus, Search } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import type { Permission, PermissionGroup } from '@cool/api/types/polaris/v1/permission';
import type { Role } from '@cool/api/types/polaris/v1/role';
import { listPermissionGroups, listPermissions } from '@cool/api/polaris/v1/permission';
import { assignPermissions, getRolePermissions, listRoles } from '@cool/api/polaris/v1/role';
import { usePermission } from '@cool/shared/composables/usePermission';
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
import { Spinner } from '@cool/ui/components/ui/spinner';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';

interface PermissionRow {
  key: string;
  code: string;
  name: string;
  groupName: string;
  method: string;
  path: string;
  inherited: boolean;
  viaRoleName?: string;
}

const props = defineProps<{
  role: Role;
}>();

const emit = defineEmits<{
  saved: [];
}>();

const { hasPermission, hasEveryPermission } = usePermission();
const canReadCatalog = computed(() =>
  hasEveryPermission(['core.permission.list', 'core.permission.group.list'])
);
const editable = computed(
  () =>
    String(props.role.id) !== '1' &&
    canReadCatalog.value &&
    hasPermission(['core.role.assign_permissions'])
);

const loading = ref(true);
const saving = ref(false);
const error = ref('');
const query = ref('');
const hideInherited = ref(true);

const directCodes = ref<string[]>([]);
const catalogPermissions = ref<Permission[]>([]);
const catalogGroups = ref<PermissionGroup[]>([]);
const allRoles = ref<Role[]>([]);
const subRolePermissions = ref<Map<string, string[]>>(new Map());

const selectedDirectCodes = ref<Set<string>>(new Set());

const assignDialogOpen = ref(false);
const modalQuery = ref('');
const modalGroupId = ref('all');
const modalSelected = ref<Set<string>>(new Set());

const roleAppId = computed(() => String(props.role.app_id || '0'));
const directIncludedIds = computed(() =>
  (props.role.included_role_ids || []).map(String).filter(Boolean)
);
const isCompositeRole = computed(() => directIncludedIds.value.length > 0);
const directCodeSet = computed(() => new Set(directCodes.value));

const permByCode = computed(() => new Map(catalogPermissions.value.map((p) => [p.code, p])));
const groupById = computed(() => new Map(catalogGroups.value.map((g) => [String(g.id), g])));

function isPlatformOnlyCode(code: string) {
  const normalized = code.trim().toLowerCase();
  if (normalized === 'audit:delete' || normalized === 'core.audit.delete_audit_logs') {
    return true;
  }
  if (
    [
      'core.permission.list',
      'core.permission.group.list',
      'core.permission.get_permission',
      'core.permission.get_permission_group',
    ].includes(normalized)
  ) {
    return false;
  }
  return ['tenant:', 'menu:', 'permission:', 'core.tenant.', 'core.permission.'].some((prefix) =>
    normalized.startsWith(prefix)
  );
}

const permissionRows = computed<PermissionRow[]>(() => {
  const rows: PermissionRow[] = [];

  for (const code of directCodes.value) {
    const perm = permByCode.value.get(code);
    const group = perm?.group_id ? groupById.value.get(String(perm.group_id)) : undefined;
    rows.push({
      key: `direct:${code}`,
      code,
      name: perm?.name || code,
      groupName: group?.name || '',
      method: perm?.method || '',
      path: perm?.path || '',
      inherited: false,
    });
  }

  if (isCompositeRole.value && !hideInherited.value) {
    const roleMap = new Map(allRoles.value.map((r) => [String(r.id), r]));
    const seenInherited = new Set<string>(directCodes.value);

    for (const directId of directIncludedIds.value) {
      const visited = new Set<string>();
      const queue = [directId];
      while (queue.length > 0) {
        const subId = queue.shift();
        if (!subId || visited.has(subId)) continue;
        visited.add(subId);
        const subRole = roleMap.get(subId);
        for (const code of subRolePermissions.value.get(subId) || []) {
          if (seenInherited.has(code)) continue;
          seenInherited.add(code);
          const perm = permByCode.value.get(code);
          const group = perm?.group_id ? groupById.value.get(String(perm.group_id)) : undefined;
          rows.push({
            key: `inherited:${code}`,
            code,
            name: perm?.name || code,
            groupName: group?.name || '',
            method: perm?.method || '',
            path: perm?.path || '',
            inherited: true,
            viaRoleName: subRole?.name,
          });
        }
        for (const nextId of subRole?.included_role_ids || []) {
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
  if (!q) return permissionRows.value;
  return permissionRows.value.filter((row) =>
    [row.name, row.code, row.groupName, row.path, row.viaRoleName].some((text) =>
      text?.toLowerCase().includes(q)
    )
  );
});

const visibleDirectCodes = computed(() =>
  visibleRows.value.filter((row) => !row.inherited).map((row) => row.code)
);

const allDirectChecked = computed(() => {
  if (!visibleDirectCodes.value.length) return false;
  const checkedCount = visibleDirectCodes.value.filter((code) =>
    selectedDirectCodes.value.has(code)
  ).length;
  if (checkedCount === 0) return false;
  return checkedCount === visibleDirectCodes.value.length ? true : 'indeterminate';
});

const modalGroups = computed(() => {
  const activeGroupIds = new Set(
    catalogPermissions.value
      .filter((perm) => !directCodeSet.value.has(perm.code) && !isPlatformOnlyCode(perm.code))
      .map((perm) => String(perm.group_id))
  );
  return catalogGroups.value.filter((group) => activeGroupIds.has(String(group.id)));
});

const selectedCountByGroup = computed(() => {
  const counts = new Map<string, number>();
  for (const code of modalSelected.value) {
    const groupId = permByCode.value.get(code)?.group_id;
    if (!groupId) continue;
    const key = String(groupId);
    counts.set(key, (counts.get(key) || 0) + 1);
  }
  return counts;
});

const modalCandidatePermissions = computed(() => {
  const q = modalQuery.value.trim().toLowerCase();
  return catalogPermissions.value
    .filter((perm) => {
      if (directCodeSet.value.has(perm.code)) return false;
      if (isPlatformOnlyCode(perm.code)) return false;
      if (modalGroupId.value !== 'all' && String(perm.group_id) !== modalGroupId.value) {
        return false;
      }
      if (!q) return true;
      const groupName = groupById.value.get(String(perm.group_id))?.name || '';
      return [perm.name, perm.code, perm.path, groupName].some((text) =>
        text?.toLowerCase().includes(q)
      );
    })
    .toSorted((a, b) => a.code.localeCompare(b.code));
});

const allModalChecked = computed(() => {
  if (!modalCandidatePermissions.value.length) return false;
  const checkedCount = modalCandidatePermissions.value.filter((p) =>
    modalSelected.value.has(p.code)
  ).length;
  if (checkedCount === 0) return false;
  return checkedCount === modalCandidatePermissions.value.length ? true : 'indeterminate';
});

function toggleAllDirect(checked: boolean) {
  const next = new Set(selectedDirectCodes.value);
  for (const code of visibleDirectCodes.value) {
    if (checked) next.add(code);
    else next.delete(code);
  }
  selectedDirectCodes.value = next;
}

function toggleDirectRow(code: string, checked: boolean) {
  const next = new Set(selectedDirectCodes.value);
  if (checked) next.add(code);
  else next.delete(code);
  selectedDirectCodes.value = next;
}

function toggleAllModal(checked: boolean) {
  const next = new Set(modalSelected.value);
  for (const perm of modalCandidatePermissions.value) {
    if (checked) next.add(perm.code);
    else next.delete(perm.code);
  }
  modalSelected.value = next;
}

function toggleModalRow(code: string, checked: boolean) {
  const next = new Set(modalSelected.value);
  if (checked) next.add(code);
  else next.delete(code);
  modalSelected.value = next;
}

function openAssignModal() {
  modalQuery.value = '';
  modalGroupId.value = 'all';
  modalSelected.value = new Set();
  assignDialogOpen.value = true;
}

async function persistPermissions(nextCodes: string[], successMessage: string) {
  if (!editable.value || saving.value) return;
  saving.value = true;
  try {
    await assignPermissions(props.role.id, nextCodes);
    directCodes.value = nextCodes;
    selectedDirectCodes.value = new Set();
    toast.success(successMessage);
    emit('saved');
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '更新权限失败');
  } finally {
    saving.value = false;
  }
}

async function handleAssignConfirm() {
  if (!modalSelected.value.size) return;
  const merged = [...new Set([...directCodes.value, ...modalSelected.value])];
  await persistPermissions(merged, '已赋予所选权限');
  assignDialogOpen.value = false;
  modalSelected.value = new Set();
}

async function handleUnassignSingle(code: string) {
  const nextCodes = directCodes.value.filter((item) => item !== code);
  await persistPermissions(nextCodes, '已取消分配权限');
}

async function handleUnassignSelected() {
  if (!selectedDirectCodes.value.size) return;
  const nextCodes = directCodes.value.filter((code) => !selectedDirectCodes.value.has(code));
  await persistPermissions(nextCodes, '已取消分配所选权限');
}

async function loadPermissions() {
  loading.value = true;
  error.value = '';
  try {
    const appId = roleAppId.value;
    const includedIds = directIncludedIds.value;

    const [assigned, catalog, groupList] = await Promise.all([
      getRolePermissions(props.role.id),
      canReadCatalog.value ? listPermissions({ app_id: appId }) : undefined,
      canReadCatalog.value ? listPermissionGroups({ app_id: appId }) : undefined,
    ]);

    directCodes.value = assigned.codes || [];
    catalogPermissions.value = catalog?.items || [];
    catalogGroups.value = groupList?.items || [];
    selectedDirectCodes.value = new Set();

    if (includedIds.length > 0) {
      const rolesRes = await listRoles({ page: 1, page_size: 1000, app_id: appId });
      allRoles.value = rolesRes.items || [];
      const localRoleMap = new Map(allRoles.value.map((r) => [String(r.id), r]));
      const reachableIds = new Set<string>();
      const queue = [...includedIds];
      while (queue.length > 0) {
        const id = queue.shift();
        if (!id || reachableIds.has(id)) continue;
        reachableIds.add(id);
        const target = localRoleMap.get(id);
        for (const childId of target?.included_role_ids || []) {
          const childStr = String(childId);
          if (!reachableIds.has(childStr)) {
            queue.push(childStr);
          }
        }
      }
      const permEntries = await Promise.all(
        [...reachableIds].map(
          async (id) => [id, (await getRolePermissions(id)).codes || []] as const
        )
      );
      subRolePermissions.value = new Map(permEntries);
    } else {
      allRoles.value = [];
      subRolePermissions.value = new Map();
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载角色权限失败';
  } finally {
    loading.value = false;
  }
}

watch(
  () => [props.role.id, directIncludedIds.value.join(',')],
  () => {
    void loadPermissions();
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
            aria-label="搜索权限"
            placeholder="搜索权限"
            class="h-8 w-56 pl-8 text-xs sm:w-64"
          />
        </div>
        <label
          v-if="isCompositeRole"
          class="flex cursor-pointer items-center gap-2 text-xs text-muted-foreground select-none"
        >
          <Checkbox
            :model-value="hideInherited"
            @update:model-value="(value) => (hideInherited = value === true)"
          />
          <span>隐藏继承的权限</span>
        </label>
      </div>

      <div v-if="editable && !loading && !error" class="flex flex-wrap items-center gap-2">
        <Button size="sm" class="h-8" :disabled="saving" @click="openAssignModal">
          <Plus class="mr-1.5 size-3.5" /> 分配权限
        </Button>
        <Button
          variant="outline"
          size="sm"
          class="h-8"
          :disabled="!selectedDirectCodes.size || saving"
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
            <TableHead v-if="editable" class="w-10 pl-4">
              <Checkbox
                :model-value="allDirectChecked"
                :disabled="!visibleDirectCodes.length || saving"
                aria-label="全选直接权限"
                @update:model-value="(value) => toggleAllDirect(value === true)"
              />
            </TableHead>
            <TableHead class="w-44 font-medium" :class="{ 'pl-5': !editable }">权限名称</TableHead>
            <TableHead class="w-32 font-medium">分组</TableHead>
            <TableHead class="w-56 font-medium">权限编码</TableHead>
            <TableHead class="font-medium">接口</TableHead>
            <TableHead v-if="isCompositeRole" class="w-32 font-medium">继承</TableHead>
            <TableHead v-if="editable" class="w-12 pr-4" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading" class="hover:bg-transparent">
            <TableCell
              :colspan="4 + (editable ? 2 : 0) + (isCompositeRole ? 1 : 0)"
              class="h-32 text-center text-sm text-muted-foreground"
            >
              正在加载...
            </TableCell>
          </TableRow>

          <TableRow v-else-if="error" class="hover:bg-transparent">
            <TableCell
              :colspan="4 + (editable ? 2 : 0) + (isCompositeRole ? 1 : 0)"
              class="h-32 text-center text-sm text-destructive"
            >
              {{ error }}
              <Button variant="link" size="sm" class="ml-1 h-auto p-0" @click="loadPermissions">
                重试
              </Button>
            </TableCell>
          </TableRow>

          <TableRow v-else-if="!visibleRows.length" class="hover:bg-transparent">
            <TableCell
              :colspan="4 + (editable ? 2 : 0) + (isCompositeRole ? 1 : 0)"
              class="h-32 text-center text-sm text-muted-foreground"
            >
              {{ query ? '没有匹配的权限' : '暂无已分配权限' }}
            </TableCell>
          </TableRow>

          <TableRow
            v-for="row in visibleRows"
            v-else
            :key="row.key"
            class="h-11 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
          >
            <TableCell v-if="editable" class="pl-4">
              <Checkbox
                :model-value="!row.inherited && selectedDirectCodes.has(row.code)"
                :disabled="row.inherited || saving"
                :aria-label="row.name"
                @update:model-value="(value) => toggleDirectRow(row.code, value === true)"
              />
            </TableCell>
            <TableCell class="font-medium text-foreground" :class="{ 'pl-5': !editable }">
              {{ row.name }}
            </TableCell>
            <TableCell class="text-sm text-muted-foreground">
              {{ row.groupName || '—' }}
            </TableCell>
            <TableCell class="font-mono text-xs text-muted-foreground">
              {{ row.code }}
            </TableCell>
            <TableCell class="font-mono text-xs text-muted-foreground">
              <span v-if="row.path">{{ row.method ? `${row.method} ` : '' }}{{ row.path }}</span>
              <span v-else>—</span>
            </TableCell>
            <TableCell v-if="isCompositeRole" class="text-sm text-muted-foreground">
              {{ row.inherited ? (row.viaRoleName ? `经 ${row.viaRoleName}` : '是') : '否' }}
            </TableCell>
            <TableCell v-if="editable" class="pr-4 text-right">
              <DropdownMenu v-if="!row.inherited">
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="size-8 text-muted-foreground"
                    aria-label="权限操作"
                  >
                    <EllipsisVertical class="size-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem
                    variant="destructive"
                    :disabled="saving"
                    @select="handleUnassignSingle(row.code)"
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
    <DialogContent class="flex h-[min(640px,82vh)] flex-col gap-0 overflow-hidden p-0 sm:max-w-4xl">
      <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4">
        <DialogTitle>分配权限</DialogTitle>
      </DialogHeader>

      <div class="flex min-h-0 flex-1 overflow-hidden">
        <aside
          class="w-48 shrink-0 space-y-0.5 overflow-y-auto border-r border-[var(--hairline)] bg-canvas/30 p-2"
        >
          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-1.5 text-left text-xs transition-colors"
            :class="
              modalGroupId === 'all'
                ? 'bg-surface font-medium text-foreground shadow-2xs ring-1 ring-[var(--hairline)]'
                : 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'
            "
            @click="modalGroupId = 'all'"
          >
            <span class="truncate">全部分组</span>
          </button>

          <button
            v-for="group in modalGroups"
            :key="group.id"
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-1.5 text-left text-xs transition-colors"
            :class="
              modalGroupId === String(group.id)
                ? 'bg-surface font-medium text-foreground shadow-2xs ring-1 ring-[var(--hairline)]'
                : 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'
            "
            :title="group.name"
            @click="modalGroupId = String(group.id)"
          >
            <span class="truncate">{{ group.name }}</span>
            <span
              v-if="selectedCountByGroup.get(String(group.id))"
              class="shrink-0 text-[11px] tabular-nums text-muted-foreground"
            >
              {{ selectedCountByGroup.get(String(group.id)) }}
            </span>
          </button>
        </aside>

        <div class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
          <div class="shrink-0 border-b border-[var(--hairline)] px-4 py-2.5">
            <div class="relative">
              <Search
                class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
              />
              <Input
                v-model="modalQuery"
                aria-label="搜索候选权限"
                placeholder="搜索权限名称、编码或接口"
                class="h-8 pl-8 text-xs"
              />
            </div>
          </div>

          <div
            v-if="!modalCandidatePermissions.length"
            class="flex flex-1 items-center justify-center p-8 text-center text-sm text-muted-foreground"
          >
            {{ modalQuery || modalGroupId !== 'all' ? '没有匹配的候选权限' : '暂无可分配权限' }}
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
                      :disabled="saving"
                      aria-label="全选候选权限"
                      @update:model-value="(value) => toggleAllModal(value === true)"
                    />
                  </TableHead>
                  <TableHead class="w-36 font-medium">权限名称</TableHead>
                  <TableHead v-if="modalGroupId === 'all'" class="w-28 font-medium">分组</TableHead>
                  <TableHead class="w-48 font-medium">权限编码</TableHead>
                  <TableHead class="font-medium">接口</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow
                  v-for="perm in modalCandidatePermissions"
                  :key="perm.code"
                  class="h-10 cursor-pointer border-b border-border/50 last:border-b-0 hover:bg-muted/30"
                  @click="toggleModalRow(perm.code, !modalSelected.has(perm.code))"
                >
                  <TableCell class="pl-4" @click.stop>
                    <Checkbox
                      :model-value="modalSelected.has(perm.code)"
                      :disabled="saving"
                      :aria-label="perm.name"
                      @update:model-value="(value) => toggleModalRow(perm.code, value === true)"
                    />
                  </TableCell>
                  <TableCell class="truncate font-medium text-foreground" :title="perm.name">
                    {{ perm.name }}
                  </TableCell>
                  <TableCell
                    v-if="modalGroupId === 'all'"
                    class="truncate text-sm text-muted-foreground"
                    :title="groupById.get(String(perm.group_id))?.name"
                  >
                    {{ groupById.get(String(perm.group_id))?.name || '—' }}
                  </TableCell>
                  <TableCell
                    class="truncate font-mono text-xs text-muted-foreground"
                    :title="perm.code"
                  >
                    {{ perm.code }}
                  </TableCell>
                  <TableCell
                    class="truncate font-mono text-xs text-muted-foreground"
                    :title="perm.path ? `${perm.method ? `${perm.method} ` : ''}${perm.path}` : ''"
                  >
                    <span v-if="perm.path">{{ perm.method ? `${perm.method} ` : '' }}{{ perm.path }}</span>
                    <span v-else>—</span>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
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
