<script lang="ts" setup>
import {
  ChevronDown,
  ChevronRight,
  Copy,
  KeyRound,
  LockOpen,
  LogOut,
  Mail,
  Trash2,
  UserCheck,
  UserX,
} from 'lucide-vue-next';

import { computed, onMounted, reactive, ref, watch } from 'vue';
import { RouterLink, useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { useClipboard } from '@vueuse/core';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { deleteAccount, getAccount, resendAccountInvite, unlockAccount, updateAccount } from '@cool/api/polaris/v1/account';
import { impersonateAccount, listSessions, revokeSession } from '@cool/api/polaris/v1/auth';
import { Avatar, AvatarFallback, AvatarImage } from '@cool/ui/components/ui/avatar';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Switch } from '@cool/ui/components/ui/switch';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { useUserStore } from '@cool/shared/store/modules/user';
import { formatBefore } from '@cool/shared/utils/date';
import { groupOptions, loadOptions } from './model';
import UserAccessTab from './components/UserAccessTab.vue';
import UserActivityTab from './components/UserActivityTab.vue';
import UserProfileTab from './components/UserProfileTab.vue';
import UserSecurityTab from './components/UserSecurityTab.vue';
import ResetPasswordDialog from './components/ResetPasswordDialog.vue';

const DETAIL_TABS = [
  { key: 'profile', label: '基本信息' },
  { key: 'access', label: '角色与权限' },
  { key: 'security', label: '安全与身份' },
  { key: 'activity', label: '会话与登录' },
] as const;

type TabKey = (typeof DETAIL_TABS)[number]['key'];
const TAB_KEYS = new Set<string>(DETAIL_TABS.map((t) => t.key));

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const userStore = useUserStore();
const { copy } = useClipboard();

const loading = ref(true);
const account = ref<Account | null>(null);
const statusSaving = ref(false);
const activityKey = ref(0);
const resetPasswordRef = ref<InstanceType<typeof ResetPasswordDialog> | null>(null);

const accountId = computed(() => String(route.query.id || ''));

const activeTab = computed<TabKey>(() => {
  const queryTab = String(route.query.tab || '');
  return TAB_KEYS.has(queryTab) ? (queryTab as TabKey) : 'profile';
});

const visited = reactive(new Set<TabKey>());
watch(activeTab, (tab) => visited.add(tab), { immediate: true });

function setTab(tab: TabKey) {
  if (tab === activeTab.value) return;
  void router.replace({ query: { ...route.query, tab } });
}

const displayName = computed(
  () => account.value?.real_name || account.value?.name || account.value?.username || '-'
);
const avatarFallback = computed(() => displayName.value.slice(0, 1).toUpperCase() || 'U');

const lockedUntil = computed(() => {
  if (!account.value?.locked_until) return null;
  const date = new Date(account.value.locked_until);
  return !Number.isNaN(date.getTime()) && date.getTime() > Date.now() ? date : null;
});

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatMinute(date: Date): string {
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}`;
}

const primaryGroupId = computed(() =>
  account.value?.primary_group_id && String(account.value.primary_group_id) !== '0'
    ? String(account.value.primary_group_id)
    : ''
);
const userGroups = computed(() => {
  const map = new Map(groupOptions.value.map((g) => [g.value, g.label]));
  return (account.value?.group_ids || []).map((id) => ({
    id: String(id),
    name: map.get(String(id)) || `用户组 #${id}`,
    isPrimary: String(id) === primaryGroupId.value,
  }));
});
const lastActive = computed(() => {
  if (!account.value?.last_active_at) return '从未登录';
  const date = new Date(account.value.last_active_at);
  return Number.isNaN(date.getTime()) ? account.value.last_active_at : formatBefore(date);
});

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
  void router.push('/core/user');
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

async function handleResendInvite() {
  if (!account.value) return;
  try {
    await resendAccountInvite(account.value.id);
    toast.success('激活邮件已重新发送');
  } catch (error: any) {
    toast.error(error?.message || '重发邀请失败');
  }
}

function openResetPassword() {
  if (!account.value) return;
  resetPasswordRef.value?.openDialog(account.value);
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

const canImpersonate = computed(() => {
  if (!account.value) return false;
  if (account.value.is_super) return false;
  return String(account.value.id) !== String(userStore.info?.id || '');
});

async function handleImpersonate() {
  if (!account.value || !canImpersonate.value) return;
  const ok = await confirm.show({
    title: '模拟用户登录',
    content: `即将以「${displayName.value} (@${account.value.username})」的受限短期会话视角访问系统，全过程将记入安全审计日志。`,
    confirmText: '开始模拟',
    cancelText: '取消',
  });
  if (!ok) return;
  try {
    const res = await impersonateAccount({
      target_account_id: account.value.id,
      reason: '管理员控制台排查问题',
      ttl_minutes: 30,
    });
    const backup = {
      token: userStore.getToken,
      targetUsername: res.target_username || account.value.username,
      targetName: displayName.value,
      startedAt: new Date().toISOString(),
    };
    sessionStorage.setItem('polaris_impersonation_backup', JSON.stringify(backup));
    userStore.setToken(res.access_token, res.expires_in);
    toast.success(`已切换至模拟视角：${backup.targetName}`);
    window.location.href = '/overview/index';
  } catch (error: any) {
    toast.error(error?.message || '模拟登录失败');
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

watch(accountId, () => {
  loading.value = true;
  void loadAccount();
});

onMounted(async () => {
  await Promise.all([loadOptions(), loadAccount()]);
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <nav class="flex shrink-0 items-center gap-1.5 text-xs text-muted-foreground" aria-label="面包屑">
      <RouterLink to="/core/user" class="transition-colors hover:text-foreground">
        用户管理
      </RouterLink>
      <ChevronRight class="size-3.5" />
      <span class="text-foreground">用户详情</span>
    </nav>

    <div v-if="loading" class="space-y-4">
      <div class="flex items-center gap-4">
        <Skeleton class="size-14 rounded-2xl" />
        <div class="space-y-2">
          <Skeleton class="h-7 w-48" />
          <Skeleton class="h-4 w-72" />
        </div>
      </div>
      <Skeleton class="h-9 w-80" />
      <Skeleton class="h-64 w-full max-w-4xl rounded-xl" />
    </div>

    <template v-else-if="account">
      <header class="flex shrink-0 flex-wrap items-center justify-between gap-4">
        <div class="flex min-w-0 items-center gap-4">
          <Avatar class="size-14 shrink-0 rounded-2xl border border-[var(--hairline)] bg-surface">
            <AvatarImage v-if="account.avatar" :src="account.avatar" class="rounded-2xl" />
            <AvatarFallback class="rounded-2xl bg-primary/10 text-lg font-semibold text-primary">
              {{ avatarFallback }}
            </AvatarFallback>
          </Avatar>

          <div class="min-w-0 space-y-1.5">
            <div class="flex flex-wrap items-center gap-2.5">
              <h1 class="truncate text-2xl font-semibold tracking-tight text-foreground">
                {{ displayName }}
              </h1>
              <span class="inline-flex items-center gap-1.5 text-xs">
                <span
                  :class="
                    account.status === 1
                      ? 'bg-emerald-500'
                      : account.status === 3
                        ? 'bg-amber-500'
                        : 'bg-destructive'
                  "
                  class="size-1.5 rounded-full"
                />
                <span
                  :class="
                    account.status === 1
                      ? 'text-foreground'
                      : account.status === 3
                        ? 'text-amber-600 dark:text-amber-400'
                        : 'text-destructive'
                  "
                >
                  {{ account.status === 1 ? '正常' : account.status === 3 ? '未激活' : '已禁用' }}
                </span>
              </span>
              <Badge v-if="account.is_super" variant="secondary" class="font-normal">
                超级管理员
              </Badge>
              <span
                v-if="account.must_change_password"
                class="inline-flex items-center rounded-md border border-amber-500/30 bg-amber-500/10 px-2 py-0.5 text-xs text-amber-700 dark:text-amber-300"
              >
                需首次改密
              </span>
              <span
                v-if="lockedUntil"
                class="inline-flex items-center rounded-md border border-amber-500/30 bg-amber-500/10 px-2 py-0.5 text-xs text-amber-700 dark:text-amber-300"
              >
                锁定至 {{ formatMinute(lockedUntil) }}
              </span>
            </div>

            <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-muted-foreground">
              <span class="font-mono">@{{ account.username }}</span>
              <span aria-hidden="true">·</span>
              <button
                type="button"
                class="inline-flex items-center gap-1 font-mono transition-colors hover:text-foreground"
                @click="handleCopyId"
              >
                ID {{ account.id }}
                <Copy class="size-3" />
              </button>
              <template v-if="userGroups.length">
                <span aria-hidden="true">·</span>
                <span class="inline-flex flex-wrap items-center gap-1">
                  <RouterLink
                    v-for="g in userGroups"
                    :key="g.id"
                    :to="{ path: '/core/organization', query: { tab: 'group', groupId: g.id } }"
                    class="inline-flex items-center gap-1 rounded border border-[var(--hairline)] bg-surface px-1.5 py-0.5 text-[11px] text-foreground transition-colors hover:border-foreground/30 hover:text-pill-active-icon"
                  >
                    <span>{{ g.name }}</span>
                    <span
                      v-if="g.isPrimary"
                      class="rounded bg-pill-active-icon/15 px-1 text-[10px] font-medium text-pill-active-icon"
                    >
                      主
                    </span>
                  </RouterLink>
                </span>
              </template>
              <template v-else>
                <span aria-hidden="true">·</span>
                <span>未分组</span>
              </template>
              <span aria-hidden="true">·</span>
              <span>最近活跃 {{ lastActive }}</span>
            </div>
          </div>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <Button
            v-if="account.status === 3"
            variant="outline"
            size="sm"
            class="h-8 bg-surface"
            @click="handleResendInvite"
          >
            <Mail class="mr-1.5 size-3.5" />
            重发邀请
          </Button>
          <Button
            v-if="lockedUntil"
            variant="outline"
            size="sm"
            class="h-8 bg-surface"
            @click="handleUnlock"
          >
            <LockOpen class="mr-1.5 size-3.5" />
            解锁
          </Button>

          <label class="flex h-8 cursor-pointer items-center gap-2 rounded-lg border border-[var(--hairline)] bg-surface px-3 text-xs font-medium text-foreground select-none">
            <span>{{ account.status === 1 ? '已启用' : account.status === 3 ? '未激活' : '已禁用' }}</span>
            <Switch
              :model-value="account.status === 1"
              :disabled="account.is_super || account.status === 3 || statusSaving"
              @update:model-value="handleToggleStatus"
            />
          </label>

          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button variant="outline" size="sm" class="h-8 bg-surface">
                操作
                <ChevronDown class="ml-1 size-3.5 text-muted-foreground" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-44">
              <DropdownMenuGroup>
                <DropdownMenuItem @select="handleCopyId">
                  <Copy class="size-4" />
                  复制用户 ID
                </DropdownMenuItem>
                <DropdownMenuItem
                  v-if="account.status !== 3"
                  @select="openResetPassword"
                >
                  <KeyRound class="size-4" />
                  重置密码
                </DropdownMenuItem>
                <DropdownMenuItem
                  v-if="canImpersonate"
                  @select="handleImpersonate"
                >
                  <UserCheck class="size-4" />
                  模拟登录
                </DropdownMenuItem>
                <DropdownMenuItem
                  :disabled="!userStore.isSuperAdmin"
                  @select="handleRevokeAllSessions"
                >
                  <LogOut class="size-4" />
                  强制下线
                </DropdownMenuItem>
              </DropdownMenuGroup>
              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuItem
                  variant="destructive"
                  :disabled="account.is_super"
                  @select="handleDelete"
                >
                  <Trash2 class="size-4" />
                  删除用户
                </DropdownMenuItem>
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </header>

      <div class="shrink-0 border-b border-[var(--hairline)]">
        <div class="flex items-center gap-7" role="tablist" aria-label="用户详情">
          <button
            v-for="item in DETAIL_TABS"
            :key="item.key"
            type="button"
            role="tab"
            :aria-selected="activeTab === item.key"
            class="relative pb-3 text-sm font-medium transition-colors"
            :class="
              activeTab === item.key
                ? 'text-pill-active-icon'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="setTab(item.key)"
          >
            {{ item.label }}
            <span
              v-if="activeTab === item.key"
              class="absolute bottom-0 left-0 right-0 h-0.5 rounded-full bg-pill-active-icon"
            />
          </button>
        </div>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto pr-1 pb-6">
        <UserProfileTab
          v-if="visited.has('profile')"
          v-show="activeTab === 'profile'"
          :account="account"
          @saved="loadAccount"
        />
        <UserAccessTab
          v-if="visited.has('access')"
          v-show="activeTab === 'access'"
          :account="account"
          @saved="loadAccount"
        />
        <UserSecurityTab
          v-if="visited.has('security')"
          v-show="activeTab === 'security'"
          :account="account"
          :locked-until="lockedUntil"
          @unlock="handleUnlock"
          @reset-password="openResetPassword"
          @mfa-reset="loadAccount"
        />
        <UserActivityTab
          v-if="visited.has('activity')"
          v-show="activeTab === 'activity'"
          :key="activityKey"
          :account="account"
          @revoke-all="handleRevokeAllSessions"
        />
      </div>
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

    <ResetPasswordDialog ref="resetPasswordRef" @done="loadAccount" />
  </div>
</template>
