<script lang="ts" setup>
import { Crown, Search } from 'lucide-vue-next';

import { computed, onMounted, ref, watch } from 'vue';
import { RouterLink } from 'vue-router';
import { toast } from 'vue-sonner';
import type { Account } from '@cool/api/types/polaris/v1/account';
import type { Permission } from '@cool/api/types/polaris/v1/permission';
import type { Role } from '@cool/api/types/polaris/v1/role';
import { assignRoles } from '@cool/api/polaris/v1/account';
import { getGroupRoles } from '@cool/api/polaris/v1/group';
import { listPermissions } from '@cool/api/polaris/v1/permission';
import { getRolePermissions, listRoles } from '@cool/api/polaris/v1/role';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Input } from '@cool/ui/components/ui/input';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import { TreeSelect } from '@cool/ui/components/tree-select';
import { groupOptions, roleTreeOptions } from '../model';

const props = defineProps<{ account: Account }>();
const emit = defineEmits<{ (e: 'saved'): void }>();

type PermissionSource = {
  key: string;
  roleId: string;
  roleName: string;
  viaRoleId?: string;
  viaRoleName?: string;
  viaGroupOrDept?: string;
};
type InheritedRoleBinding = {
  key: string;
  roleId: string;
  roleName: string;
  roleKey: string;
  sourceType: 'group';
  sourceId: string;
  sourceName: string;
  inheritedFromName?: string;
};
type EffectivePermission = {
  code: string;
  name: string;
  method: string;
  path: string;
  sources: PermissionSource[];
};

const loading = ref(false);
const loadError = ref('');
const saving = ref(false);
const keyword = ref('');
const hideIndirect = ref(false);

const roles = ref<Role[]>([]);
const permissionCatalog = ref<Map<string, Permission>>(new Map());
const rolePermissionCodes = ref<Map<string, string[]>>(new Map());
const selectedRoleIds = ref<string[]>([]);
const inheritedBindings = ref<InheritedRoleBinding[]>([]);

const roleMap = computed(() => new Map(roles.value.map((role) => [String(role.id), role])));
const directRoleIds = computed(() => (props.account.role_ids || []).map(String));
const groupNameMap = computed(() => new Map(groupOptions.value.map((item) => [item.value, item.label])));
const rolesDirty = computed(
  () => [...selectedRoleIds.value].toSorted().join(',') !== [...directRoleIds.value].toSorted().join(',')
);

function appendPermissionSource(
  result: Map<string, EffectivePermission>,
  code: string,
  source: PermissionSource
) {
  const perm = permissionCatalog.value.get(code);
  const entry =
    result.get(code) ||
    ({
      code,
      name: perm?.name || code,
      method: perm?.method || '',
      path: perm?.path || '',
      sources: [],
    } as EffectivePermission);
  if (!entry.sources.some((existing) => existing.key === source.key)) {
    entry.sources.push(source);
  }
  result.set(code, entry);
}

const effectivePermissions = computed<EffectivePermission[]>(() => {
  const result = new Map<string, EffectivePermission>();

  const collectRoleChain = (startRoleId: string, viaGroupOrDept?: string) => {
    const startRole = roleMap.value.get(startRoleId);
    if (!startRole) return;
    for (const code of rolePermissionCodes.value.get(startRoleId) || []) {
      appendPermissionSource(result, code, {
        key: `${viaGroupOrDept || 'direct'}:${startRoleId}:direct`,
        roleId: startRoleId,
        roleName: startRole.name,
        viaGroupOrDept,
      });
    }

    const visited = new Set<string>([startRoleId]);
    const queue = (startRole.included_role_ids || []).map(String);
    while (queue.length > 0) {
      const subId = queue.shift();
      if (!subId || visited.has(subId)) continue;
      visited.add(subId);
      const subRole = roleMap.value.get(subId);
      if (!subRole) continue;
      for (const code of rolePermissionCodes.value.get(subId) || []) {
        appendPermissionSource(result, code, {
          key: `${viaGroupOrDept || 'direct'}:${startRoleId}:${subId}`,
          roleId: subId,
          roleName: subRole.name,
          viaRoleId: startRoleId,
          viaRoleName: startRole.name,
          viaGroupOrDept,
        });
      }
      for (const nextId of subRole.included_role_ids || []) {
        const nextStr = String(nextId);
        if (!visited.has(nextStr)) {
          queue.push(nextStr);
        }
      }
    }
  };

  for (const directId of directRoleIds.value) {
    collectRoleChain(directId);
  }
  for (const binding of inheritedBindings.value) {
    const prefix = binding.sourceType === 'group' ? '用户组' : '上级用户组';
    collectRoleChain(binding.roleId, `${prefix}: ${binding.sourceName}`);
  }
  return [...result.values()].toSorted((a, b) => a.code.localeCompare(b.code));
});

const hasIndirectPermissions = computed(() =>
  effectivePermissions.value.some((item) =>
    item.sources.some((source) => Boolean(source.viaRoleId || source.viaGroupOrDept))
  )
);

const visiblePermissions = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  return effectivePermissions.value.filter((item) => {
    if (
      hideIndirect.value &&
      !item.sources.some((source) => !source.viaRoleId && !source.viaGroupOrDept)
    ) {
      return false;
    }
    if (!q) return true;
    return [item.code, item.name, item.path].some((text) => text.toLowerCase().includes(q));
  });
});

async function loadData() {
  loading.value = true;
  loadError.value = '';
  try {
    const accountGroupIds = (props.account.group_ids || []).map(String).filter((id) => id && id !== '0');

    const [roleRes, permRes, groupRolesResults] = await Promise.all([
      listRoles({ page: 1, page_size: 1000 }),
      listPermissions({ page: 1, page_size: 1000 }),
      Promise.allSettled(
        accountGroupIds.map(async (gid) => {
          const res = await getGroupRoles(gid, true);
          return {
            gid,
            directRoles: res.items || [],
            inheritedRoles: res.inherited_items || [],
          };
        })
      ),
    ]);
    roles.value = roleRes.items || [];
    permissionCatalog.value = new Map((permRes.items || []).map((item) => [item.code, item]));

    const nextInherited: InheritedRoleBinding[] = [];
    const seenGroupRoleKeys = new Set<string>();
    for (const item of groupRolesResults) {
      if (item.status !== 'fulfilled') continue;
      const gName = groupNameMap.value.get(item.value.gid) || `用户组 #${item.value.gid}`;
      for (const r of item.value.directRoles) {
        const k = `group:${item.value.gid}:${r.id}`;
        if (seenGroupRoleKeys.has(k)) continue;
        seenGroupRoleKeys.add(k);
        nextInherited.push({
          key: k,
          roleId: String(r.id),
          roleName: r.name,
          roleKey: r.key,
          sourceType: 'group',
          sourceId: item.value.gid,
          sourceName: gName,
        });
      }
      for (const inh of item.value.inheritedRoles) {
        if (!inh.role?.id) continue;
        const sourceId = String(inh.source_group_id || item.value.gid);
        const sourceName =
          inh.source_group_name || groupNameMap.value.get(sourceId) || `用户组 #${sourceId}`;
        const k = `group:${sourceId}:${inh.role.id}`;
        if (seenGroupRoleKeys.has(k)) continue;
        seenGroupRoleKeys.add(k);
        nextInherited.push({
          key: k,
          roleId: String(inh.role.id),
          roleName: inh.role.name,
          roleKey: inh.role.key,
          sourceType: 'group',
          sourceId,
          sourceName,
          inheritedFromName: gName,
        });
      }
    }
    inheritedBindings.value = nextInherited;

    const reachableRoleIds = new Set<string>();
    const queue = [
      ...directRoleIds.value,
      ...nextInherited.map((item) => item.roleId),
    ];
    const currentRoleMap = new Map(roles.value.map((role) => [String(role.id), role]));
    while (queue.length > 0) {
      const id = queue.shift();
      if (!id || reachableRoleIds.has(id)) continue;
      reachableRoleIds.add(id);
      const role = currentRoleMap.get(id);
      for (const childId of role?.included_role_ids || []) {
        const childStr = String(childId);
        if (!reachableRoleIds.has(childStr)) {
          queue.push(childStr);
        }
      }
    }

    const entries = await Promise.all(
      [...reachableRoleIds].map(
        async (id) => [id, (await getRolePermissions(id)).codes || []] as const
      )
    );
    rolePermissionCodes.value = new Map(entries);
  } catch (error: any) {
    loadError.value = error?.message || '加载权限失败';
  } finally {
    loading.value = false;
  }
}

async function handleSaveRoles() {
  saving.value = true;
  try {
    await assignRoles(props.account.id, selectedRoleIds.value);
    toast.success('角色已更新');
    emit('saved');
  } catch (error: any) {
    toast.error(error?.message || '保存失败');
  } finally {
    saving.value = false;
  }
}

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

watch(
  directRoleIds,
  (ids) => {
    selectedRoleIds.value = [...ids];
    if (!props.account.is_super) void loadData();
  },
  { immediate: false }
);

onMounted(() => {
  selectedRoleIds.value = [...directRoleIds.value];
  if (!props.account.is_super) void loadData();
});
</script>

<template>
  <div class="space-y-5">
    <div
      v-if="account.is_super"
      class="flex max-w-4xl items-center gap-3.5 rounded-xl border border-[var(--hairline)] bg-surface px-5 py-4"
    >
      <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
        <Crown class="size-4" />
      </div>
      <div>
        <div class="text-sm font-semibold text-foreground">超级管理员权限</div>
        <p class="mt-0.5 text-xs text-muted-foreground">
          该账号拥有平台全部管理权限，不受角色配置约束。
        </p>
      </div>
    </div>

    <template v-else>
      <section class="space-y-3 rounded-xl border border-[var(--hairline)] bg-surface p-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="text-sm font-semibold text-foreground">分配的角色</h2>
          <div v-if="rolesDirty" class="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              class="h-8"
              :disabled="saving"
              @click="selectedRoleIds = [...directRoleIds]"
            >
              放弃
            </Button>
            <Button size="sm" class="h-8" :disabled="saving" @click="handleSaveRoles">
              {{ saving ? '保存中...' : '保存角色' }}
            </Button>
          </div>
        </div>
        <TreeSelect
          v-model="selectedRoleIds"
          :options="roleTreeOptions"
          key-field="id"
          label-field="name"
          children-field="children"
          multiple
          clearable
          placeholder="未分配角色"
          class="w-full"
        />
      </section>

      <section
        v-if="inheritedBindings.length > 0"
        class="space-y-2.5 rounded-xl border border-[var(--hairline)] bg-surface p-5"
      >
        <div class="flex items-baseline justify-between gap-2">
          <h2 class="text-sm font-semibold text-foreground">继承的角色</h2>
          <span class="text-xs text-muted-foreground">通过用户组（含上级组）自动继承，可在对应用户组中调整</span>
        </div>
        <div class="flex flex-wrap gap-2">
          <RouterLink
            v-for="binding in inheritedBindings"
            :key="binding.key"
            :to="{
              path: '/core/organization',
              query: { tab: 'group', groupId: binding.sourceId },
            }"
            class="inline-flex items-center gap-1.5 rounded-lg border border-[var(--hairline)] bg-background px-2.5 py-1 text-xs transition-colors hover:border-foreground/30"
          >
            <span class="font-medium text-foreground">{{ binding.roleName }}</span>
            <span class="text-muted-foreground">
              · 用户组「{{ binding.sourceName }}」
            </span>
          </RouterLink>
        </div>
      </section>

      <section class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-baseline gap-2">
            <h2 class="text-sm font-semibold text-foreground">有效权限</h2>
            <span class="font-mono text-xs tabular-nums text-muted-foreground">
              {{ effectivePermissions.length }}
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-4">
            <label
              v-if="hasIndirectPermissions"
              class="flex cursor-pointer items-center gap-2 text-xs text-muted-foreground select-none"
            >
              <Checkbox
                :model-value="hideIndirect"
                @update:model-value="(value) => (hideIndirect = value === true)"
              />
              <span>隐藏间接包含</span>
            </label>
            <div class="relative">
              <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input
                v-model="keyword"
                placeholder="搜索权限名称、标识或接口"
                class="h-8 w-64 pl-8 text-sm"
              />
            </div>
          </div>
        </div>

        <div class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
          <Table>
            <TableHeader class="bg-surface">
              <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
                <TableHead class="pl-5 font-medium">权限</TableHead>
                <TableHead class="font-medium">接口</TableHead>
                <TableHead class="pr-5 font-medium">来源</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="loading" class="hover:bg-transparent">
                <TableCell colspan="3" class="p-4">
                  <Skeleton class="h-24 w-full" />
                </TableCell>
              </TableRow>
              <TableRow v-else-if="loadError" class="hover:bg-transparent">
                <TableCell colspan="3" class="h-24 text-center text-sm text-destructive">
                  {{ loadError }}
                </TableCell>
              </TableRow>
              <TableRow v-else-if="visiblePermissions.length === 0" class="hover:bg-transparent">
                <TableCell colspan="3" class="h-24 text-center text-sm text-muted-foreground">
                  {{ directRoleIds.length || inheritedBindings.length ? '没有匹配的权限' : '未分配或继承角色，暂无有效权限' }}
                </TableCell>
              </TableRow>
              <TableRow
                v-for="item in visiblePermissions"
                v-else
                :key="item.code"
                class="h-12 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
              >
                <TableCell class="pl-5">
                  <div class="text-sm font-medium text-foreground">{{ item.name }}</div>
                  <div class="font-mono text-xs text-muted-foreground">{{ item.code }}</div>
                </TableCell>
                <TableCell>
                  <div v-if="item.path" class="flex items-center gap-2">
                    <span
                      :class="`inline-flex shrink-0 items-center rounded border px-1.5 py-0.5 font-mono text-[11px] font-medium leading-none ${methodTagClass(item.method || 'ANY')}`"
                    >
                      {{ (item.method || 'ANY').toUpperCase() }}
                    </span>
                    <span class="font-mono text-xs text-muted-foreground">{{ item.path }}</span>
                  </div>
                  <span v-else class="text-xs text-muted-foreground">—</span>
                </TableCell>
                <TableCell class="pr-5">
                  <div class="flex flex-wrap gap-1.5">
                    <Badge
                      v-for="source in item.sources"
                      :key="source.key"
                      :variant="source.viaRoleName || source.viaGroupOrDept ? 'outline' : 'secondary'"
                      class="font-normal"
                    >
                      {{
                        [
                          source.roleName,
                          source.viaRoleName ? `经 ${source.viaRoleName}` : '',
                          source.viaGroupOrDept || '',
                        ]
                          .filter(Boolean)
                          .join(' · ')
                      }}
                    </Badge>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </section>
    </template>
  </div>
</template>
