<script lang="ts" setup>
import { Crown, Search } from 'lucide-vue-next';

import { computed, onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import type { Account } from '@/api/types/core/v1/account';
import type { Permission } from '@/api/types/core/v1/permission';
import type { Role } from '@/api/types/core/v1/role';
import { assignRoles } from '@/api/core/v1/account';
import { listPermissions } from '@/api/core/v1/permission';
import { getRolePermissions, listRoles } from '@/api/core/v1/role';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { TreeSelect } from '@/components/tree-select';
import { roleTreeOptions } from '../model';

const props = defineProps<{ account: Account }>();
const emit = defineEmits<{ (e: 'saved'): void }>();

type PermissionSource = { roleId: string; roleName: string; inheritedFrom?: string };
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
const hideInherited = ref(false);

const roles = ref<Role[]>([]);
const permissionCatalog = ref<Map<string, Permission>>(new Map());
const rolePermissionCodes = ref<Map<string, string[]>>(new Map());
const selectedRoleIds = ref<string[]>([]);

const roleMap = computed(() => new Map(roles.value.map((role) => [String(role.id), role])));
const directRoleIds = computed(() => (props.account.role_ids || []).map(String));
const rolesDirty = computed(
  () => [...selectedRoleIds.value].toSorted().join(',') !== [...directRoleIds.value].toSorted().join(',')
);

// 角色层级通过 Casbin 角色继承生效：子角色自动获得所有祖先角色的权限，因此需要沿 pid 向上展开。
function ancestorChain(roleId: string): Role[] {
  const chain: Role[] = [];
  const visited = new Set<string>();
  let current = roleMap.value.get(roleId);
  while (current && !visited.has(String(current.id))) {
    visited.add(String(current.id));
    chain.push(current);
    current = roleMap.value.get(String(current.pid));
  }
  return chain;
}

const effectivePermissions = computed<EffectivePermission[]>(() => {
  const result = new Map<string, EffectivePermission>();
  for (const directId of directRoleIds.value) {
    const chain = ancestorChain(directId);
    const directRole = chain[0];
    if (!directRole) continue;
    chain.forEach((role, index) => {
      for (const code of rolePermissionCodes.value.get(String(role.id)) || []) {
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
        entry.sources.push(
          index === 0
            ? { roleId: String(role.id), roleName: role.name }
            : { roleId: String(role.id), roleName: role.name, inheritedFrom: directRole.name }
        );
        result.set(code, entry);
      }
    });
  }
  return [...result.values()].toSorted((a, b) => a.code.localeCompare(b.code));
});

const visiblePermissions = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  return effectivePermissions.value.filter((item) => {
    if (hideInherited.value && item.sources.every((source) => source.inheritedFrom)) return false;
    if (!q) return true;
    return [item.code, item.name, item.path].some((text) => text.toLowerCase().includes(q));
  });
});

async function loadData() {
  loading.value = true;
  loadError.value = '';
  try {
    const [roleRes, permRes] = await Promise.all([
      listRoles({ page: 1, page_size: 1000 }),
      listPermissions({ page: 1, page_size: 1000 }),
    ]);
    roles.value = roleRes.items || [];
    permissionCatalog.value = new Map((permRes.items || []).map((item) => [item.code, item]));

    const involved = new Set<string>();
    directRoleIds.value.forEach((id) => ancestorChain(id).forEach((role) => involved.add(String(role.id))));
    const entries = await Promise.all(
      [...involved].map(async (id) => [id, (await getRolePermissions(id)).codes || []] as const)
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

function methodClass(method: string) {
  switch (method.toUpperCase()) {
    case 'GET':
      return 'border-emerald-500/30 bg-emerald-500/10 text-emerald-600';
    case 'POST':
      return 'border-blue-500/30 bg-blue-500/10 text-blue-600';
    case 'DELETE':
      return 'border-red-500/30 bg-red-500/10 text-red-600';
    default:
      return 'border-amber-500/30 bg-amber-500/10 text-amber-600';
  }
}

watch(
  directRoleIds,
  (ids) => {
    selectedRoleIds.value = [...ids];
    if (!props.account.is_super) loadData();
  },
  { immediate: false }
);

onMounted(() => {
  selectedRoleIds.value = [...directRoleIds.value];
  if (!props.account.is_super) loadData();
});
</script>

<template>
  <div class="space-y-6">
    <div
      v-if="account.is_super"
      class="flex items-center gap-3 rounded-lg border border-primary/20 bg-primary/5 px-4 py-3 text-sm"
    >
      <Crown class="h-4 w-4 text-primary" />
      超级管理员拥有平台全部权限，不受角色约束。
    </div>

    <template v-else>
      <section class="space-y-3">
        <h3 class="text-sm font-medium">分配的角色</h3>
        <div class="flex flex-wrap items-center gap-3 rounded-lg border bg-card p-4">
          <TreeSelect
            v-model="selectedRoleIds"
            :options="roleTreeOptions"
            key-field="id"
            label-field="name"
            children-field="children"
            multiple
            clearable
            placeholder="未分配角色"
            class="min-w-80 flex-1"
          />
          <template v-if="rolesDirty">
            <Button variant="outline" size="sm" :disabled="saving" @click="selectedRoleIds = [...directRoleIds]">
              放弃
            </Button>
            <Button size="sm" :disabled="saving" @click="handleSaveRoles">
              {{ saving ? '保存中...' : '保存' }}
            </Button>
          </template>
        </div>
      </section>

      <section class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h3 class="text-sm font-medium">
            有效权限
            <span class="ml-1 text-muted-foreground">{{ effectivePermissions.length }}</span>
          </h3>
          <div class="flex items-center gap-4">
            <label class="flex items-center gap-2 text-sm">
              <Checkbox :model-value="hideInherited" @update:model-value="(v) => (hideInherited = v === true)" />
              隐藏继承
            </label>
            <div class="relative">
              <Search class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input v-model="keyword" placeholder="权限名称、标识、接口" class="h-8 w-60 pl-8" />
            </div>
          </div>
        </div>

        <div class="overflow-hidden rounded-md border">
          <Table>
            <TableHeader class="bg-muted/50">
              <TableRow class="hover:bg-transparent">
                <TableHead class="h-10 pl-4 font-medium">权限</TableHead>
                <TableHead class="h-10 font-medium">接口</TableHead>
                <TableHead class="h-10 pr-4 font-medium">来源</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="loading">
                <TableCell colspan="3" class="p-4">
                  <Skeleton class="h-24 w-full" />
                </TableCell>
              </TableRow>
              <TableRow v-else-if="loadError">
                <TableCell colspan="3" class="h-24 text-center text-sm text-destructive">
                  {{ loadError }}
                </TableCell>
              </TableRow>
              <TableRow v-else-if="visiblePermissions.length === 0">
                <TableCell colspan="3" class="h-24 text-center text-sm text-muted-foreground">
                  {{ directRoleIds.length ? '没有匹配的权限' : '未分配角色，暂无权限' }}
                </TableCell>
              </TableRow>
              <TableRow
                v-for="item in visiblePermissions"
                v-else
                :key="item.code"
                class="h-11 border-b border-border/50 hover:bg-muted/30"
              >
                <TableCell class="pl-4">
                  <div class="text-sm">{{ item.name }}</div>
                  <div class="font-mono text-xs text-muted-foreground">{{ item.code }}</div>
                </TableCell>
                <TableCell>
                  <div v-if="item.path" class="flex items-center gap-2">
                    <Badge variant="outline" :class="['font-mono text-[10px]', methodClass(item.method)]">
                      {{ item.method || 'ANY' }}
                    </Badge>
                    <span class="font-mono text-xs text-muted-foreground">{{ item.path }}</span>
                  </div>
                  <span v-else class="text-xs text-muted-foreground">-</span>
                </TableCell>
                <TableCell class="pr-4">
                  <div class="flex flex-wrap gap-1.5">
                    <Badge
                      v-for="source in item.sources"
                      :key="`${source.roleId}-${source.inheritedFrom || ''}`"
                      :variant="source.inheritedFrom ? 'outline' : 'secondary'"
                      class="font-normal"
                    >
                      {{ source.roleName }}
                      <span v-if="source.inheritedFrom" class="ml-1 text-muted-foreground">
                        · 经 {{ source.inheritedFrom }} 继承
                      </span>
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
