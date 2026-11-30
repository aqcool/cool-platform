<script lang="ts" setup>
import {
  ChevronLeft,
  Copy,
  EllipsisVertical,
  KeyRound,
  LockOpen,
  LogOut,
  ShieldOff,
  Trash2,
  UserX,
} from 'lucide-vue-next';

import { computed, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { useClipboard } from '@vueuse/core';
import type { Account } from '@/api/types/core/v1/account';
import { deleteAccount, getAccount, unlockAccount, updateAccount } from '@/api/core/v1/account';
import { listSessions, revokeSession } from '@/api/core/v1/auth';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty';
import { Skeleton } from '@/components/ui/skeleton';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useConfirm } from '@/composables/useConfirm';
import { useUserStore } from '@/store/modules/user';
import { formatBefore } from '@/utils/date';
import { deptTreeOptions, loadOptions } from './model';
import UserAccessTab from './components/UserAccessTab.vue';
import UserActivityTab from './components/UserActivityTab.vue';
import UserProfileTab from './components/UserProfileTab.vue';
import UserSecurityTab from './components/UserSecurityTab.vue';

const TAB_KEYS = ['profile', 'access', 'security', 'activity'] as const;
type TabKey = (typeof TAB_KEYS)[number];

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const userStore = useUserStore();
const { copy } = useClipboard();

const loading = ref(true);
const account = ref<Account | null>(null);
const statusSaving = ref(false);
const activityKey = ref(0);

const accountId = computed(() => String(route.query.id || ''));
const activeTab = ref<TabKey>(normalizeTab(route.query.tab));

const displayName = computed(
  () => account.value?.real_name || account.value?.name || account.value?.username || '-'
);
const avatarFallback = computed(() => displayName.value.slice(0, 1).toUpperCase() || 'U');
const lockedUntil = computed(() => {
  if (!account.value?.locked_until) return null;
  const date = new Date(account.value.locked_until);
  return !Number.isNaN(date.getTime()) && date.getTime() > Date.now() ? date : null;
});
const deptName = computed(() => findDeptName(deptTreeOptions.value, account.value?.dept_id));
const lastActive = computed(() => {
  if (!account.value?.last_active_at) return '从未登录';
  const date = new Date(account.value.last_active_at);
  return Number.isNaN(date.getTime()) ? account.value.last_active_at : formatBefore(date);
});

function normalizeTab(value: unknown): TabKey {
  return TAB_KEYS.includes(value as TabKey) ? (value as TabKey) : 'profile';
}

function findDeptName(nodes: any[], id?: string): string {
  if (!id || id === '0') return '';
  for (const node of nodes) {
    if (String(node.id) === String(id)) return node.name;
    const found = findDeptName(node.children || [], id);
    if (found) return found;
  }
  return '';
}

async function loadAccount() {
  if (!accountId.value) {
    account.value = null;
    loading.value = false;
    return;
  }
  try {
    account.value = await getAccount(accountId.value);
  } catch (error: any) {
    account.value = null;
    toast.error(error?.message || '加载用户失败');
  } finally {
    loading.value = false;
  }
}

function goBack() {
  router.push('/core/user');
}

async function handleCopyId() {
  if (!account.value) return;
  await copy(String(account.value.id));
  toast.success('用户 ID 已复制');
}

async function handleToggleStatus(enabled: boolean) {
  if (!account.value) return;
  if (!enabled) {
    const ok = await confirm.show({
      title: '禁用用户',
      content: `禁用后「${displayName.value}」将无法登录。`,
      confirmText: '禁用',
      cancelText: '取消',
    });
    if (!ok) return;
  }
  statusSaving.value = true;
  try {
    await updateAccount(account.value.id, { ...account.value, status: enabled ? 1 : 2 });
    toast.success(enabled ? '已启用' : '已禁用');
    await loadAccount();
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  } finally {
    statusSaving.value = false;
  }
}

async function handleUnlock() {
  if (!account.value) return;
  try {
    await unlockAccount(account.value.id);
    toast.success('已解锁');
    await loadAccount();
  } catch (error: any) {
    toast.error(error?.message || '解锁失败');
  }
}

async function handleRevokeAllSessions() {
  if (!account.value) return;
  const ok = await confirm.show({
    title: '强制下线',
    content: `将「${displayName.value}」的全部活跃会话下线。`,
    confirmText: '全部下线',
    cancelText: '取消',
  });
  if (!ok) return;
  try {
    const res = await listSessions(account.value.id);
    const active = (res.items || []).filter((item) => item.status === 1);
    await Promise.all(active.map((item) => revokeSession(item.id)));
    toast.success(active.length ? `已下线 ${active.length} 个会话` : '没有活跃会话');
    activityKey.value += 1;
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  }
}

async function handleDelete() {
  if (!account.value) return;
  const ok = await confirm.show({
    title: '删除用户',
    content: `删除「${displayName.value}」后不可恢复。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!ok) return;
  try {
    await deleteAccount(account.value.id);
    toast.success('已删除');
    goBack();
  } catch (error: any) {
    toast.error(error?.message || '删除失败');
  }
}

watch(activeTab, (tab) => {
  if (route.query.tab === tab) return;
  router.replace({ query: { ...route.query, tab } });
});

watch(accountId, () => {
  loading.value = true;
  loadAccount();
});

onMounted(async () => {
  await Promise.all([loadOptions(), loadAccount()]);
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-auto">
    <div v-if="loading" class="space-y-4">
      <Skeleton class="h-24 w-full rounded-lg" />
      <Skeleton class="h-9 w-96" />
      <Skeleton class="h-64 w-full rounded-lg" />
    </div>

    <template v-else-if="account">
      <div class="shrink-0 rounded-lg border bg-card p-4">
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="flex min-w-0 items-center gap-3">
            <Button variant="ghost" size="icon" class="h-8 w-8 shrink-0" @click="goBack">
              <ChevronLeft class="h-4 w-4" />
            </Button>
            <Avatar class="h-12 w-12 shrink-0">
              <AvatarImage v-if="account.avatar" :src="account.avatar" />
              <AvatarFallback class="bg-primary/10 font-medium text-primary">
                {{ avatarFallback }}
              </AvatarFallback>
            </Avatar>
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <h1 class="truncate text-base font-semibold">{{ displayName }}</h1>
                <Badge v-if="account.is_super" variant="secondary" class="bg-primary/10 text-primary">
                  超级管理员
                </Badge>
                <Badge :variant="account.status === 1 ? 'default' : 'destructive'">
                  {{ account.status === 1 ? '正常' : '已禁用' }}
                </Badge>
                <Badge
                  v-if="lockedUntil"
                  variant="outline"
                  class="border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400"
                >
                  锁定至 {{ lockedUntil.toLocaleString() }}
                </Badge>
              </div>
              <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
                <span class="font-mono">@{{ account.username }}</span>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 font-mono hover:text-foreground"
                  @click="handleCopyId"
                >
                  {{ account.id }}
                  <Copy class="h-3 w-3" />
                </button>
                <span>{{ deptName || '未分配部门' }}</span>
                <span>最近活跃 {{ lastActive }}</span>
              </div>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <Button v-if="lockedUntil" variant="outline" size="sm" @click="handleUnlock">
              <LockOpen class="mr-1.5 h-4 w-4" />
              解锁
            </Button>
            <label class="flex h-8 items-center gap-2 rounded-md border px-3 text-sm">
              启用
              <Switch
                :model-value="account.status === 1"
                :disabled="account.is_super || statusSaving"
                @update:model-value="handleToggleStatus"
              />
            </label>
            <DropdownMenu>
              <DropdownMenuTrigger as-child>
                <Button variant="outline" size="icon" class="h-8 w-8">
                  <EllipsisVertical class="h-4 w-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-48">
                <DropdownMenuItem disabled>
                  <KeyRound class="mr-2 h-4 w-4" />
                  重置密码
                  <span class="ml-auto text-[10px] text-muted-foreground">待接入</span>
                </DropdownMenuItem>
                <DropdownMenuItem disabled>
                  <ShieldOff class="mr-2 h-4 w-4" />
                  重置两步验证
                  <span class="ml-auto text-[10px] text-muted-foreground">待接入</span>
                </DropdownMenuItem>
                <DropdownMenuItem :disabled="!userStore.isSuperAdmin" @click="handleRevokeAllSessions">
                  <LogOut class="mr-2 h-4 w-4" />
                  强制下线
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  :disabled="account.is_super"
                  class="text-destructive focus:text-destructive"
                  @click="handleDelete"
                >
                  <Trash2 class="mr-2 h-4 w-4" />
                  删除用户
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
      </div>

      <Tabs v-model="activeTab" class="flex min-h-0 flex-1 flex-col gap-4">
        <TabsList class="w-fit">
          <TabsTrigger value="profile">基本信息</TabsTrigger>
          <TabsTrigger value="access">角色与权限</TabsTrigger>
          <TabsTrigger value="security">安全与身份</TabsTrigger>
          <TabsTrigger value="activity">会话与登录</TabsTrigger>
        </TabsList>
        <TabsContent value="profile" class="mt-0">
          <UserProfileTab :account="account" @saved="loadAccount" />
        </TabsContent>
        <TabsContent value="access" class="mt-0">
          <UserAccessTab :account="account" @saved="loadAccount" />
        </TabsContent>
        <TabsContent value="security" class="mt-0">
          <UserSecurityTab :account="account" :locked-until="lockedUntil" @unlock="handleUnlock" />
        </TabsContent>
        <TabsContent value="activity" class="mt-0">
          <UserActivityTab
            :key="activityKey"
            :account="account"
            @revoke-all="handleRevokeAllSessions"
          />
        </TabsContent>
      </Tabs>
    </template>

    <Empty v-else class="flex-1">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <UserX />
        </EmptyMedia>
        <EmptyTitle>用户不存在</EmptyTitle>
        <EmptyDescription>
          <Button variant="link" class="h-auto p-0" @click="goBack">返回账号管理</Button>
        </EmptyDescription>
      </EmptyHeader>
    </Empty>
  </div>
</template>
