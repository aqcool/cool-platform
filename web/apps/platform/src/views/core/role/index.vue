<template>
  <div class="flex h-full min-h-0 flex-col overflow-hidden">
    <div class="min-h-0 flex-1 overflow-y-auto pb-2" :aria-busy="loading">
      <div class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
        <Table aria-label="角色列表">
          <TableHeader class="bg-surface">
            <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
              <TableHead class="w-52 pl-5 font-medium">角色名称</TableHead>
              <TableHead class="w-52 font-medium">角色编码</TableHead>
              <TableHead class="w-20 font-medium">复合</TableHead>
              <TableHead class="font-medium">描述</TableHead>
              <TableHead class="w-12 pr-4" />
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading && !roles.length" class="hover:bg-transparent">
              <TableCell :colspan="5" class="h-32 text-center text-sm text-muted-foreground">
                正在加载...
              </TableCell>
            </TableRow>

            <TableRow v-else-if="!visibleRoles.length" class="hover:bg-transparent">
              <TableCell :colspan="5" class="h-32 text-center text-sm text-muted-foreground">
                <span>{{ query ? '没有匹配的角色' : '暂无角色' }}</span>
                <Button
                  v-if="query"
                  variant="link"
                  size="sm"
                  class="ml-1 h-auto p-0 text-sm"
                  @click="emit('clearKeyword')"
                >
                  清空搜索
                </Button>
              </TableCell>
            </TableRow>

            <TableRow
              v-for="record in visibleRoles"
              v-else
              :key="record.id"
              class="h-11 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
            >
              <TableCell class="pl-5">
                <div class="flex items-center gap-2">
                  <RouterLink
                    v-if="canOpenDetail"
                    :to="{ name: 'role_detail', params: { id: record.id } }"
                    class="font-medium text-foreground transition-colors hover:text-pill-active-icon"
                  >
                    {{ record.name }}
                  </RouterLink>
                  <span v-else class="font-medium text-foreground">{{ record.name }}</span>
                  <Badge
                    v-if="record.status !== 1"
                    variant="secondary"
                    class="h-5 px-1.5 text-[11px] font-normal text-muted-foreground"
                  >
                    禁用
                  </Badge>
                </div>
              </TableCell>
              <TableCell class="font-mono text-xs text-muted-foreground">
                {{ record.key }}
              </TableCell>
              <TableCell class="text-sm text-muted-foreground">
                {{ record.included_role_ids?.length ? '是' : '否' }}
              </TableCell>
              <TableCell class="max-w-lg truncate text-sm text-muted-foreground" :title="record.remark">
                {{ record.remark || '—' }}
              </TableCell>
              <TableCell class="pr-4 text-right">
                <DropdownMenu>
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
                    <DropdownMenuItem v-if="canOpenDetail" @select="openRoleDetail(record)">
                      查看详情
                    </DropdownMenuItem>
                    <DropdownMenuItem v-if="record.key" @select="handleCopyKey(record.key)">
                      复制编码
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      v-if="canDeleteRole(record)"
                      variant="destructive"
                      @select="handleDeleteRole(record)"
                    >
                      删除角色
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </div>

    <EditRole ref="editRoleRef" :app-id="props.appId" @reload-table="loadRoles" />
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from 'vue';
import { RouterLink, useRouter } from 'vue-router';
import { useClipboard } from '@vueuse/core';
import { EllipsisVertical } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { deleteRole, listRoles } from '@cool/api/polaris/v1/role';
import type { Role } from '@cool/api/types/polaris/v1/role';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { usePermission } from '@cool/shared/composables/usePermission';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import EditRole from './editRole.vue';

const props = withDefaults(
  defineProps<{
    keyword?: string;
    appId?: string;
  }>(),
  {
    keyword: '',
    appId: '0',
  }
);
const emit = defineEmits<{
  clearKeyword: [];
}>();

const router = useRouter();
const confirm = useConfirm();
const { hasPermission } = usePermission();
const canOpenDetail = computed(() => hasPermission(['core.role.get_role']));
const canDelete = computed(() => hasPermission(['core.role.delete_role']));
const { copy } = useClipboard();

const roles = ref<Role[]>([]);
const loading = ref(false);
const editRoleRef = ref<InstanceType<typeof EditRole> | null>(null);

const query = computed(() => props.keyword.trim().toLowerCase());
const visibleRoles = computed(() => {
  const keyword = query.value;
  if (!keyword) return roles.value;
  return roles.value.filter((role) =>
    [role.name, role.key, role.remark].some((value) => value?.toLowerCase().includes(keyword))
  );
});

function canDeleteRole(record: Role) {
  return !record.is_builtin && String(record.id) !== '1' && canDelete.value;
}

function openRoleDetail(record: Role) {
  void router.push({ name: 'role_detail', params: { id: record.id } });
}

async function handleCopyKey(key: string) {
  if (!key) return;
  await copy(key);
  toast.success('角色编码已复制');
}

async function handleDeleteRole(record: Role) {
  const confirmed = await confirm.show({
    title: '删除角色',
    content: `确定要删除角色“${record.name}”吗？此操作不可撤销。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!confirmed) return;
  try {
    await deleteRole(record.id);
    toast.success('角色已删除');
    await loadRoles();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '删除角色失败');
  }
}

async function loadRoles() {
  loading.value = true;
  try {
    const res = await listRoles({ page: 1, page_size: 1000, app_id: props.appId || '0' });
    roles.value = res.items ?? [];
  } finally {
    loading.value = false;
  }
}

function openCreateModal() {
  editRoleRef.value?.openModal({ app_id: props.appId || '0' });
}

watch(
  () => props.appId,
  () => {
    void loadRoles();
  }
);

defineExpose({ openCreateModal });
onMounted(loadRoles);
</script>
