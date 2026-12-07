<script lang="ts" setup>
import { LogOut, RefreshCw } from 'lucide-vue-next';

import { computed, onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import type { Account } from '@cool/api/types/polaris/v1/account';
import type { LoginSession } from '@cool/api/types/polaris/v1/auth';
import { listSessions, revokeSession } from '@cool/api/polaris/v1/auth';
import { List as listLoginLogs, normalizeLoginLog } from '@cool/api/polaris/v1/login-log';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { useUserStore } from '@cool/shared/store/modules/user';

const props = defineProps<{ account: Account }>();
const emit = defineEmits<{ (e: 'revoke-all'): void }>();

const confirm = useConfirm();
const userStore = useUserStore();

const sessionsLoading = ref(false);
const sessions = ref<LoginSession[]>([]);
const logsLoading = ref(false);
const loginLogs = ref<Record<string, any>[]>([]);

const activeSessionCount = computed(
  () => sessions.value.filter((item) => item.status === 1).length
);

// 后端只对超级管理员放行按 user_id 查询会话，其他调用方会被静默改成查询自己，
// 因此非超管不发请求，避免把操作者自己的会话误显示成目标用户的会话。
async function loadSessions() {
  if (!userStore.isSuperAdmin) return;
  sessionsLoading.value = true;
  try {
    const res = await listSessions(props.account.id);
    sessions.value = (res.items || []).toSorted((a, b) => a.status - b.status);
  } catch (error: any) {
    toast.error(error?.message || '加载会话失败');
  } finally {
    sessionsLoading.value = false;
  }
}

async function loadLoginLogs() {
  logsLoading.value = true;
  try {
    const res = await listLoginLogs({ page: 1, pageSize: 20, username: props.account.username });
    loginLogs.value = (res.items || []).map(normalizeLoginLog);
  } catch (error: any) {
    toast.error(error?.message || '加载登录记录失败');
  } finally {
    logsLoading.value = false;
  }
}

async function handleRevoke(session: LoginSession) {
  const ok = await confirm.show({
    title: '下线会话',
    content: `将设备「${session.device_info || session.ip_address}」下线。`,
    confirmText: '下线',
    cancelText: '取消',
  });
  if (!ok) return;
  try {
    await revokeSession(session.id);
    toast.success('已下线');
    await loadSessions();
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  }
}

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatDateTime(value?: string) {
  if (!value) return '—';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`;
}

function sessionStatusInfo(status: number) {
  if (status === 1) {
    return { label: '活跃', dotClass: 'bg-emerald-500', textClass: 'text-foreground' };
  }
  if (status === 2) {
    return { label: '已登出', dotClass: 'bg-muted-foreground/40', textClass: 'text-muted-foreground' };
  }
  return { label: '已过期', dotClass: 'bg-muted-foreground/40', textClass: 'text-muted-foreground' };
}

function formatClientEnv(browser?: string, os?: string) {
  const b = browser && browser !== 'Unknown' ? browser : '';
  const o = os && os !== 'Unknown' ? os : '';
  return [b, o].filter(Boolean).join(' · ') || '—';
}

onMounted(() => {
  void loadSessions();
  void loadLoginLogs();
});
</script>

<template>
  <div class="space-y-6">
    <section class="space-y-3">
      <div class="flex items-center justify-between">
        <div class="flex items-baseline gap-2">
          <h2 class="text-sm font-semibold text-foreground">活跃会话</h2>
          <span v-if="userStore.isSuperAdmin" class="font-mono text-xs tabular-nums text-muted-foreground">
            {{ activeSessionCount }} 个活跃
          </span>
        </div>
        <div v-if="userStore.isSuperAdmin" class="flex items-center gap-2">
          <Button
            variant="ghost"
            size="sm"
            class="h-8 gap-1.5 text-xs text-muted-foreground hover:text-foreground"
            :disabled="sessionsLoading"
            @click="loadSessions"
          >
            <RefreshCw class="size-3.5" :class="{ 'animate-spin': sessionsLoading }" />
            刷新
          </Button>
          <Button
            variant="outline"
            size="sm"
            class="h-8 text-xs text-destructive hover:text-destructive"
            :disabled="activeSessionCount === 0"
            @click="emit('revoke-all')"
          >
            <LogOut class="mr-1.5 size-3.5" />
            全部下线
          </Button>
        </div>
      </div>

      <div
        v-if="!userStore.isSuperAdmin"
        class="rounded-xl border border-[var(--hairline)] bg-surface px-5 py-8 text-center text-sm text-muted-foreground"
      >
        查看他人会话需要超级管理员权限
      </div>
      <div v-else class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
        <Table>
          <TableHeader class="bg-surface">
            <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
              <TableHead class="pl-5 font-medium">设备</TableHead>
              <TableHead class="font-medium">IP</TableHead>
              <TableHead class="font-medium">状态</TableHead>
              <TableHead class="font-medium">最近活跃</TableHead>
              <TableHead class="font-medium">过期时间</TableHead>
              <TableHead class="pr-5 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="sessionsLoading" class="hover:bg-transparent">
              <TableCell colspan="6" class="p-4">
                <Skeleton class="h-16 w-full" />
              </TableCell>
            </TableRow>
            <TableRow v-else-if="sessions.length === 0" class="hover:bg-transparent">
              <TableCell colspan="6" class="h-24 text-center text-sm text-muted-foreground">
                暂无会话
              </TableCell>
            </TableRow>
            <TableRow
              v-for="session in sessions"
              v-else
              :key="session.id"
              class="h-12 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
            >
              <TableCell class="max-w-72 pl-5">
                <div class="flex items-center gap-1.5 truncate text-sm font-medium text-foreground">
                  <span class="truncate">{{ session.device_info || '未知设备' }}</span>
                  <Badge v-if="session.is_current" variant="secondary" class="h-4 shrink-0 px-1.5 text-[10px] font-normal">
                    当前会话
                  </Badge>
                </div>
                <div class="truncate text-xs text-muted-foreground" :title="session.user_agent">
                  {{ session.user_agent }}
                </div>
              </TableCell>
              <TableCell class="font-mono text-xs tabular-nums text-foreground">
                {{ session.ip_address || '—' }}
              </TableCell>
              <TableCell>
                <span class="inline-flex items-center gap-1.5 text-xs">
                  <span :class="`size-1.5 rounded-full ${sessionStatusInfo(session.status).dotClass}`" />
                  <span :class="sessionStatusInfo(session.status).textClass">
                    {{ sessionStatusInfo(session.status).label }}
                  </span>
                </span>
              </TableCell>
              <TableCell class="whitespace-nowrap font-mono text-xs tabular-nums text-muted-foreground">
                {{ formatDateTime(session.last_active_at) }}
              </TableCell>
              <TableCell class="whitespace-nowrap font-mono text-xs tabular-nums text-muted-foreground">
                {{ formatDateTime(session.expires_at) }}
              </TableCell>
              <TableCell class="pr-5 text-right">
                <Button
                  v-if="session.status === 1"
                  variant="ghost"
                  size="sm"
                  class="h-7 px-2 text-xs text-destructive hover:text-destructive"
                  @click="handleRevoke(session)"
                >
                  下线
                </Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </section>

    <section class="space-y-3">
      <div class="flex items-center justify-between">
        <h2 class="text-sm font-semibold text-foreground">最近登录记录</h2>
        <Button
          variant="ghost"
          size="sm"
          class="h-8 gap-1.5 text-xs text-muted-foreground hover:text-foreground"
          :disabled="logsLoading"
          @click="loadLoginLogs"
        >
          <RefreshCw class="size-3.5" :class="{ 'animate-spin': logsLoading }" />
          刷新
        </Button>
      </div>

      <div class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
        <Table>
          <TableHeader class="bg-surface">
            <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
              <TableHead class="pl-5 font-medium">登录时间</TableHead>
              <TableHead class="font-medium">结果</TableHead>
              <TableHead class="font-medium">登录 IP</TableHead>
              <TableHead class="pr-5 font-medium">客户端环境</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="logsLoading" class="hover:bg-transparent">
              <TableCell colspan="4" class="p-4">
                <Skeleton class="h-16 w-full" />
              </TableCell>
            </TableRow>
            <TableRow v-else-if="loginLogs.length === 0" class="hover:bg-transparent">
              <TableCell colspan="4" class="h-24 text-center text-sm text-muted-foreground">
                暂无登录记录
              </TableCell>
            </TableRow>
            <TableRow
              v-for="log in loginLogs"
              v-else
              :key="log.id"
              class="h-11 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
            >
              <TableCell class="whitespace-nowrap pl-5 font-mono text-xs tabular-nums text-muted-foreground">
                {{ log.loginAt || '—' }}
              </TableCell>
              <TableCell>
                <span v-if="log.status === 1" class="inline-flex items-center gap-1.5 text-xs text-foreground">
                  <span class="size-1.5 rounded-full bg-emerald-500" />
                  成功
                </span>
                <span v-else class="inline-flex items-center gap-1.5 text-xs text-destructive">
                  <span class="size-1.5 rounded-full bg-destructive" />
                  {{ log.errMsg || '失败' }}
                </span>
              </TableCell>
              <TableCell>
                <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
                  <span class="font-mono tabular-nums text-foreground/90">{{ log.loginIp || '—' }}</span>
                  <span v-if="log.cityLabel">· {{ log.cityLabel }}</span>
                </div>
              </TableCell>
              <TableCell class="pr-5 text-xs text-muted-foreground">
                {{ formatClientEnv(log.browser, log.os) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </section>
  </div>
</template>
