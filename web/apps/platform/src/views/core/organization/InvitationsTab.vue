<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Ban, Copy, Link2, MailPlus, Plus } from 'lucide-vue-next';
import {
  createInvitation,
  listInvitations,
  revokeInvitation,
} from '@cool/api/polaris/v1/invitation';
import { listRoles } from '@cool/api/polaris/v1/role';
import { listGroups } from '@cool/api/polaris/v1/group';
import type { TenantInvitation } from '@cool/api/types/polaris/v1/invitation';
import type { Role } from '@cool/api/types/polaris/v1/role';
import type { UserGroup } from '@cool/api/types/polaris/v1/group';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Badge } from '@cool/ui/components/ui/badge';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';

const confirm = useConfirm();
const loading = ref(false);
const items = ref<TenantInvitation[]>([]);
const roles = ref<Role[]>([]);
const groups = ref<UserGroup[]>([]);
const createOpen = ref(false);
const submitting = ref(false);
const latestInviteUrl = ref('');

const form = reactive({
  email: '',
  role_ids: [] as string[],
  group_ids: [] as string[],
  max_uses: 1,
  expire_hours: 72,
  note: '',
});

async function loadData() {
  loading.value = true;
  try {
    const resp = await listInvitations({ page: 1, page_size: 50 });
    items.value = resp.items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载邀请列表失败');
  } finally {
    loading.value = false;
  }
}

async function loadOptions() {
  try {
    const [roleResp, groupResp] = await Promise.all([
      listRoles({ page: 1, page_size: 100 }).catch(() => ({ items: [] })),
      listGroups({ page: 1, page_size: 100 }).catch(() => ({ items: [] })),
    ]);
    roles.value = (roleResp as any).items || (roleResp as any).roles || [];
    groups.value = (groupResp as any).items || (groupResp as any).groups || [];
  } catch {
    // ignore option load errors
  }
}

function toggleSelection(list: string[], id: string) {
  const idx = list.indexOf(id);
  if (idx >= 0) {
    list.splice(idx, 1);
  } else {
    list.push(id);
  }
}

async function handleCreate() {
  submitting.value = true;
  try {
    const resp = await createInvitation({
      email: form.email.trim(),
      role_ids: [...form.role_ids],
      group_ids: [...form.group_ids],
      max_uses: Number(form.max_uses) || 1,
      expire_hours: Number(form.expire_hours) || 72,
      note: form.note.trim(),
    });
    latestInviteUrl.value = resp.invite_url || '';
    toast.success('邀请链接已生成');
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '创建邀请失败');
  } finally {
    submitting.value = false;
  }
}

async function handleRevoke(item: TenantInvitation) {
  const ok = await confirm.show({
    title: '撤销成员邀请',
    content: `确定要撤销「${item.email || '通用邀请链接'}」吗？撤销后该链接将立即失效。`,
    confirmText: '确认撤销',
    confirmVariant: 'destructive',
  });
  if (!ok) return;
  try {
    await revokeInvitation(item.id);
    toast.success('已撤销该邀请');
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '撤销失败');
  }
}

async function copyUrl(url: string) {
  try {
    await navigator.clipboard.writeText(url);
    toast.success('邀请链接已复制');
  } catch {
    toast.error('复制失败');
  }
}

function openCreate() {
  form.email = '';
  form.role_ids = [];
  form.group_ids = [];
  form.max_uses = 1;
  form.expire_hours = 72;
  form.note = '';
  latestInviteUrl.value = '';
  createOpen.value = true;
  if (roles.value.length === 0 && groups.value.length === 0) {
    void loadOptions();
  }
}

const statusMap: Record<string, { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }> = {
  pending: { label: '待接受', variant: 'default' },
  accepted: { label: '已用完', variant: 'secondary' },
  revoked: { label: '已撤销', variant: 'destructive' },
  expired: { label: '已过期', variant: 'outline' },
};

onMounted(loadData);
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden">
    <div class="flex items-center justify-between gap-3">
      <p class="text-xs text-muted-foreground">
        生成定向邮箱邀请或通用租户邀请链接，成员接受后自动归属当前租户并授予预设角色与组织分组。
      </p>
      <Button size="sm" @click="openCreate">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        邀请成员
      </Button>
    </div>

    <div class="min-h-0 flex-1 overflow-y-auto space-y-2.5 pr-1">
      <div v-if="loading" class="space-y-2.5">
        <Skeleton v-for="i in 3" :key="i" class="h-20 w-full rounded-xl" />
      </div>

      <template v-else-if="items.length > 0">
        <div
          v-for="item in items"
          :key="item.id"
          class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-3"
        >
          <div class="space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <Link2 class="h-4 w-4 text-muted-foreground" />
              <span class="text-sm font-medium text-foreground">
                {{ item.email || '通用邀请链接（不限邮箱）' }}
              </span>
              <Badge :variant="statusMap[item.status]?.variant || 'outline'">
                {{ statusMap[item.status]?.label || item.status }}
              </Badge>
              <Badge v-if="item.role_ids?.length" variant="outline" class="text-[11px]">
                预设 {{ item.role_ids.length }} 个角色
              </Badge>
              <Badge v-if="item.group_ids?.length" variant="outline" class="text-[11px]">
                预设 {{ item.group_ids.length }} 个分组
              </Badge>
            </div>
            <div class="flex flex-wrap gap-3 text-xs text-muted-foreground">
              <span>使用次数: {{ item.used_count }} / {{ item.max_uses === 0 ? '不限' : item.max_uses }}</span>
              <span v-if="item.invited_by_name">邀请人: {{ item.invited_by_name }}</span>
              <span v-if="item.expires_at">过期时间: {{ new Date(item.expires_at).toLocaleString() }}</span>
              <span v-if="item.note">备注: {{ item.note }}</span>
            </div>
          </div>
          <Button
            v-if="item.status === 'pending'"
            size="sm"
            variant="outline"
            class="h-8 text-xs"
            @click="handleRevoke(item)"
          >
            <Ban class="mr-1.5 h-3.5 w-3.5" />
            撤销
          </Button>
        </div>
      </template>

      <Empty v-else class="rounded-xl border border-dashed border-border py-10">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <MailPlus class="h-5 w-5" />
          </EmptyMedia>
          <EmptyTitle>暂无成员邀请记录</EmptyTitle>
          <EmptyDescription>
            点击右上角「邀请成员」生成定向或通用入职链接。
          </EmptyDescription>
        </EmptyHeader>
      </Empty>
    </div>

    <Dialog :open="createOpen" @update:open="createOpen = $event">
      <DialogContent class="sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle>创建租户成员邀请</DialogTitle>
        </DialogHeader>

        <div v-if="latestInviteUrl" class="space-y-3 py-2">
          <p class="text-xs text-muted-foreground">邀请链接仅展示一次，请立即复制发送给受邀成员：</p>
          <div class="flex items-center gap-2">
            <Input :model-value="latestInviteUrl" readonly class="font-mono text-xs" />
            <Button size="sm" @click="copyUrl(latestInviteUrl)">
              <Copy class="mr-1.5 h-3.5 w-3.5" />
              复制
            </Button>
          </div>
        </div>

        <div v-else class="space-y-4 py-2">
          <div class="space-y-1.5">
            <Label>受邀邮箱（留空则生成通用链接）</Label>
            <Input v-model="form.email" placeholder="alice@company.com" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label>最大使用次数（0=不限）</Label>
              <Input v-model.number="form.max_uses" type="number" min="0" />
            </div>
            <div class="space-y-1.5">
              <Label>有效时长（小时）</Label>
              <Input v-model.number="form.expire_hours" type="number" min="1" max="720" />
            </div>
          </div>

          <div v-if="roles.length > 0" class="space-y-1.5">
            <Label>预分配角色（可选）</Label>
            <div class="flex max-h-24 flex-wrap gap-1.5 overflow-y-auto rounded-lg border border-border bg-muted/20 p-2">
              <button
                v-for="r in roles"
                :key="r.id"
                type="button"
                class="rounded-md border px-2 py-1 text-xs transition-colors"
                :class="
                  form.role_ids.includes(String(r.id))
                    ? 'border-primary bg-primary/10 text-foreground font-medium'
                    : 'border-border bg-background text-muted-foreground hover:text-foreground'
                "
                @click="toggleSelection(form.role_ids, String(r.id))"
              >
                {{ r.name }}
              </button>
            </div>
          </div>

          <div v-if="groups.length > 0" class="space-y-1.5">
            <Label>预分配组织分组（可选）</Label>
            <div class="flex max-h-24 flex-wrap gap-1.5 overflow-y-auto rounded-lg border border-border bg-muted/20 p-2">
              <button
                v-for="g in groups"
                :key="g.id"
                type="button"
                class="rounded-md border px-2 py-1 text-xs transition-colors"
                :class="
                  form.group_ids.includes(String(g.id))
                    ? 'border-primary bg-primary/10 text-foreground font-medium'
                    : 'border-border bg-background text-muted-foreground hover:text-foreground'
                "
                @click="toggleSelection(form.group_ids, String(g.id))"
              >
                {{ g.name }}
              </button>
            </div>
          </div>

          <div class="space-y-1.5">
            <Label>备注</Label>
            <Input v-model="form.note" placeholder="如：研发部新成员入职" />
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" @click="createOpen = false">关闭</Button>
          <Button v-if="!latestInviteUrl" :disabled="submitting" @click="handleCreate">
            {{ submitting ? '生成中...' : '生成邀请链接' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
