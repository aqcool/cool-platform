<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { RouterLink } from 'vue-router';
import { Plus, Search, ShieldPlus, Trash2 } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { getGroupRoles, setGroupRoles, type GroupInheritedRole } from '@cool/api/polaris/v1/group';
import { listOAuthClients, type OAuthClient } from '@cool/api/polaris/v1/oauth-client';
import { listRoles } from '@cool/api/polaris/v1/role';
import type { Role } from '@cool/api/types/polaris/v1/role';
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

const confirm = useConfirm();
const { hasPermission } = usePermission();

const canAssignRoles = computed(() => hasPermission(['core.group.set_group_roles']));

const loading = ref(false);
const keyword = ref('');
const boundRoles = ref<Role[]>([]);
const inheritedRoles = ref<GroupInheritedRole[]>([]);
const appNameMap = ref<Map<string, string>>(new Map());

const directRoleIds = computed(() => boundRoles.value.map((r) => String(r.id)));

const filteredRoles = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  if (!q) return boundRoles.value;
  return boundRoles.value.filter((role) =>
    [role.name, role.key, role.remark].some((text) => text?.toLowerCase().includes(q))
  );
});

const filteredInheritedRoles = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  if (!q) return inheritedRoles.value;
  return inheritedRoles.value.filter((item) =>
    [item.role?.name, item.role?.key, item.source_group_name].some((text) =>
      text?.toLowerCase().includes(q)
    )
  );
});

function scopeLabel(role: Role): string {
  const appId = String(role.app_id || '0');
  if (appId === '0') return '全局';
  return appNameMap.value.get(appId) || `应用 #${appId}`;
}

async function loadAppNames() {
  if (!hasPermission(['core.oauth_client.list'])) return;
  try {
    const res = await listOAuthClients({ page: 1, page_size: 200 });
    appNameMap.value = new Map(
      (res.items || []).map((client: OAuthClient) => [String(client.id), client.name])
    );
  } catch {
    appNameMap.value = new Map();
  }
}

async function loadGroupRoles() {
  if (!props.groupId) return;
  loading.value = true;
  try {
    const res = await getGroupRoles(props.groupId, true);
    boundRoles.value = res.items || [];
    inheritedRoles.value = res.inherited_items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载用户组角色失败');
    boundRoles.value = [];
    inheritedRoles.value = [];
  } finally {
    loading.value = false;
  }
}

watch(
  () => props.groupId,
  () => {
    keyword.value = '';
    void loadGroupRoles();
  }
);

onMounted(() => {
  void loadAppNames();
  void loadGroupRoles();
});

async function handleRevokeRole(role: Role) {
  const ok = await confirm.show({
    title: '取消分配角色',
    content: `确定要将角色「${role.name}」从用户组「${props.groupName}」取消分配吗？`,
    confirmText: '取消分配',
    cancelText: '返回',
  });
  if (!ok) return;

  try {
    const nextIds = directRoleIds.value.filter((id) => id !== String(role.id));
    await setGroupRoles(props.groupId, nextIds);
    toast.success('已取消分配');
    await loadGroupRoles();
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  }
}

// 分配角色弹窗
const assignDialogOpen = ref(false);
const rolesLoading = ref(false);
const assignSubmitting = ref(false);
const assignSearch = ref('');
const allRoles = ref<Role[]>([]);
const selectedAssignIds = ref<Set<string>>(new Set());

const availableRoles = computed(() => {
  const assignedSet = new Set(directRoleIds.value);
  const q = assignSearch.value.trim().toLowerCase();
  return allRoles.value.filter((role) => {
    if (assignedSet.has(String(role.id))) return false;
    if (!q) return true;
    return [role.name, role.key, role.remark].some((text) => text?.toLowerCase().includes(q));
  });
});

async function openAssignDialog() {
  assignDialogOpen.value = true;
  assignSearch.value = '';
  selectedAssignIds.value = new Set();
  rolesLoading.value = true;
  try {
    const res = await listRoles({ page: 1, page_size: 1000 });
    allRoles.value = res.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载角色列表失败');
    allRoles.value = [];
  } finally {
    rolesLoading.value = false;
  }
}

function toggleAssignRole(id: string, checked: boolean | 'indeterminate') {
  const next = new Set(selectedAssignIds.value);
  if (checked === true) next.add(id);
  else next.delete(id);
  selectedAssignIds.value = next;
}

async function confirmAssignRoles() {
  if (selectedAssignIds.value.size === 0) return;
  assignSubmitting.value = true;
  try {
    const merged = Array.from(new Set([...directRoleIds.value, ...selectedAssignIds.value]));
    await setGroupRoles(props.groupId, merged);
    toast.success(`已分配 ${selectedAssignIds.value.size} 个角色`);
    assignDialogOpen.value = false;
    await loadGroupRoles();
  } catch (error: any) {
    toast.error(error?.message || '分配角色失败');
  } finally {
    assignSubmitting.value = false;
  }
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <div
      v-if="groupDisabled"
      class="shrink-0 border-b border-amber-500/20 bg-amber-500/10 px-5 py-2 text-xs text-amber-700 dark:text-amber-300"
    >
      该用户组当前已禁用，以下角色分配关系保留但暂不对成员生效，重新启用后立即恢复继承。
    </div>

    <div class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-[var(--hairline)] px-5 py-3">
      <div class="relative">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input
          v-model="keyword"
          placeholder="搜索角色名称或编码"
          class="h-8 w-56 pl-8 text-xs"
        />
      </div>

      <Button v-if="canAssignRoles" size="sm" class="h-8 text-xs" @click="openAssignDialog">
        <Plus class="mr-1.5 size-3.5" />
        分配角色
      </Button>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div v-if="loading && boundRoles.length === 0 && inheritedRoles.length === 0" class="py-16 text-center text-sm text-muted-foreground">
        加载中...
      </div>

      <div
        v-else-if="boundRoles.length === 0 && inheritedRoles.length === 0"
        class="flex flex-col items-center justify-center px-6 py-16 text-center"
      >
        <div class="flex size-11 items-center justify-center rounded-full bg-muted text-muted-foreground">
          <ShieldPlus class="size-5" />
        </div>
        <h3 class="mt-3 text-sm font-semibold text-foreground">此用户组暂未绑定角色</h3>
        <p class="mt-1 max-w-md text-xs text-muted-foreground">
          分配给用户组的角色会自动授予该组及所有子级用户组的启用成员。
        </p>
        <Button v-if="canAssignRoles" size="sm" class="mt-4 h-8 text-xs" @click="openAssignDialog">
          分配角色
        </Button>
      </div>

      <div v-else class="space-y-4 pb-4">
        <Table v-if="boundRoles.length > 0">
          <TableHeader class="sticky top-0 z-10 bg-surface">
            <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
              <TableHead class="pl-5 text-xs font-medium text-muted-foreground">直接角色</TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">标识</TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">作用域</TableHead>
              <TableHead v-if="canAssignRoles" class="w-28 pr-5 text-right text-xs font-medium text-muted-foreground">
                操作
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="filteredRoles.length === 0" class="hover:bg-transparent">
              <TableCell :colspan="canAssignRoles ? 4 : 3" class="py-8 text-center text-xs text-muted-foreground">
                没有匹配的直接角色
              </TableCell>
            </TableRow>
            <TableRow
              v-for="role in filteredRoles"
              v-else
              :key="role.id"
              class="h-12 border-b border-[var(--hairline)] last:border-b-0 hover:bg-surface-hover"
            >
              <TableCell class="pl-5 text-sm font-medium text-foreground">
                <RouterLink
                  :to="{ path: '/core/access/roles/' + String(role.id) }"
                  class="transition-colors hover:text-pill-active-icon"
                >
                  {{ role.name }}
                </RouterLink>
              </TableCell>
              <TableCell class="font-mono text-xs text-muted-foreground">
                {{ role.key || '—' }}
              </TableCell>
              <TableCell>
                <Badge variant="outline" class="h-5 px-1.5 text-[11px] font-normal">
                  {{ scopeLabel(role) }}
                </Badge>
              </TableCell>
              <TableCell v-if="canAssignRoles" class="pr-5 text-right">
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-7 gap-1 px-2 text-xs text-muted-foreground hover:text-destructive"
                  @click="handleRevokeRole(role)"
                >
                  <Trash2 class="size-3.5" />
                  取消分配
                </Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>

        <div v-if="inheritedRoles.length > 0" class="border-t border-[var(--hairline)] pt-3">
          <div class="mb-2 px-5 text-xs font-medium text-muted-foreground">从上级用户组继承的角色（只读）</div>
          <Table>
            <TableHeader>
              <TableRow class="h-9 border-b border-[var(--hairline)] hover:bg-transparent">
                <TableHead class="pl-5 text-xs font-medium text-muted-foreground">角色名称</TableHead>
                <TableHead class="text-xs font-medium text-muted-foreground">标识</TableHead>
                <TableHead class="text-xs font-medium text-muted-foreground">来源用户组</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="filteredInheritedRoles.length === 0" class="hover:bg-transparent">
                <TableCell colspan="3" class="py-6 text-center text-xs text-muted-foreground">
                  没有匹配的继承角色
                </TableCell>
              </TableRow>
              <TableRow
                v-for="item in filteredInheritedRoles"
                v-else
                :key="`${item.source_group_id}:${item.role?.id}`"
                class="h-11 border-b border-[var(--hairline)] last:border-b-0 hover:bg-surface-hover"
              >
                <TableCell class="pl-5 text-sm font-medium text-foreground">
                  {{ item.role?.name || '—' }}
                </TableCell>
                <TableCell class="font-mono text-xs text-muted-foreground">
                  {{ item.role?.key || '—' }}
                </TableCell>
                <TableCell>
                  <RouterLink
                    :to="{ path: '/core/organization', query: { tab: 'group', groupId: String(item.source_group_id) } }"
                    class="inline-flex items-center rounded border border-[var(--hairline)] bg-muted/40 px-2 py-0.5 text-[11px] text-muted-foreground transition-colors hover:text-foreground"
                  >
                    继承自 {{ item.source_group_name || `#${item.source_group_id}` }}
                  </RouterLink>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </div>
    </div>

    <!-- 分配角色弹窗 -->
    <Dialog :open="assignDialogOpen" @update:open="(val) => !val && (assignDialogOpen = false)">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>为用户组「{{ groupName }}」分配角色</DialogTitle>
          <DialogDescription>勾选的角色将自动授予该用户组内的全部成员。</DialogDescription>
        </DialogHeader>

        <div class="space-y-3 py-1">
          <div class="relative">
            <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              v-model="assignSearch"
              placeholder="搜索角色名称或标识"
              class="h-8 pl-8 text-xs"
            />
          </div>

          <div class="max-h-72 space-y-1 overflow-y-auto rounded-lg border border-[var(--hairline)] p-1.5">
            <div v-if="rolesLoading" class="py-10 text-center text-xs text-muted-foreground">
              加载角色列表...
            </div>
            <div v-else-if="availableRoles.length === 0" class="py-10 text-center text-xs text-muted-foreground">
              {{ assignSearch ? '没有匹配的可分配角色' : '所有可用角色均已绑定到此用户组' }}
            </div>
            <label
              v-for="role in availableRoles"
              v-else
              :key="role.id"
              class="flex cursor-pointer items-center gap-3 rounded-md px-2.5 py-2 text-xs hover:bg-surface-hover"
            >
              <Checkbox
                :model-value="selectedAssignIds.has(String(role.id))"
                @update:model-value="(val) => toggleAssignRole(String(role.id), val)"
              />
              <div class="min-w-0 flex-1">
                <div class="truncate font-medium text-foreground">{{ role.name }}</div>
                <div class="truncate font-mono text-[11px] text-muted-foreground">{{ role.key }}</div>
              </div>
              <Badge variant="outline" class="h-5 shrink-0 px-1.5 text-[10px] font-normal">
                {{ scopeLabel(role) }}
              </Badge>
            </label>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" size="sm" :disabled="assignSubmitting" @click="assignDialogOpen = false">
            取消
          </Button>
          <Button
            size="sm"
            :disabled="selectedAssignIds.size === 0 || assignSubmitting"
            @click="confirmAssignRoles"
          >
            {{ assignSubmitting ? '分配中...' : `分配 (${selectedAssignIds.size})` }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
