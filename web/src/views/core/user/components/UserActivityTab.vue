<script lang="ts" setup>
import { LogOut, RefreshCw } from 'lucide-vue-next';

import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import type { Account } from '@/api/types/core/v1/account';
import type { LoginSession } from '@/api/types/core/v1/auth';
import { listSessions, revokeSession } from '@/api/core/v1/auth';
import { List as listLoginLogs, normalizeLoginLog } from '@/api/core/v1/login-log';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { useConfirm } from '@/composables/useConfirm';
import { useUserStore } from '@/store/modules/user';

const props = defineProps<{ account: Account }>();
const emit = defineEmits<{ (e: 'revoke-all'): void }>();

const confirm = useConfirm();
const userStore = useUserStore();

const sessionsLoading = ref(false);
const sessions = ref<LoginSession[]>([]);
const logsLoading = ref(false);
const loginLogs = ref<Record<string, any>[]>([]);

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

function formatDateTime(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}

function sessionStatus(status: number) {
  if (status === 1) return { label: '活跃', variant: 'default' as const };
  if (status === 2) return { label: '已登出', variant: 'secondary' as const };
  return { label: '已过期', variant: 'outline' as const };
}

onMounted(() => {
  loadSessions();
  loadLoginLogs();
});
</script>

<template>
  <div class="space-y-6">
    <section class="space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-medium">
          会话
          <span class="ml-1 text-muted-foreground">
            {{ sessions.filter((item) => item.status === 1).length }} 活跃
          </span>
        </h3>
        <div v-if="userStore.isSuperAdmin" class="flex gap-2">
          <Button variant="ghost" size="sm" :disabled="sessionsLoading" @click="loadSessions">
            <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': sessionsLoading }" />
            刷新
          </Button>
          <Button
            variant="outline"
            size="sm"
            class="text-destructive hover:text-destructive"
            :disabled="!sessions.some((item) => item.status === 1)"
            @click="emit('revoke-all')"
          >
            <LogOut class="mr-1.5 h-3.5 w-3.5" />
            全部下线
          </Button>
        </div>
      </div>

      <div
        v-if="!userStore.isSuperAdmin"
        class="rounded-lg border border-dashed px-4 py-6 text-center text-sm text-muted-foreground"
      >
        查看他人会话需要超级管理员权限
      </div>
      <div v-else class="overflow-hidden rounded-md border">
        <Table>
          <TableHeader class="bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 pl-4 font-medium">设备</TableHead>
              <TableHead class="h-10 font-medium">IP</TableHead>
              <TableHead class="h-10 font-medium">状态</TableHead>
              <TableHead class="h-10 font-medium">最近活跃</TableHead>
              <TableHead class="h-10 font-medium">过期时间</TableHead>
              <TableHead class="h-10 pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="sessionsLoading">
              <TableCell colspan="6" class="p-4"><Skeleton class="h-16 w-full" /></TableCell>
            </TableRow>
            <TableRow v-else-if="sessions.length === 0">
              <TableCell colspan="6" class="h-24 text-center text-sm text-muted-foreground">暂无会话</TableCell>
            </TableRow>
            <TableRow
              v-for="session in sessions"
              v-else
              :key="session.id"
              class="h-11 border-b border-border/50 hover:bg-muted/30"
            >
              <TableCell class="max-w-72 pl-4">
                <div class="truncate text-sm">{{ session.device_info || '未知设备' }}</div>
                <div class="truncate text-xs text-muted-foreground">{{ session.user_agent }}</div>
              </TableCell>
              <TableCell class="font-mono text-sm">{{ session.ip_address || '-' }}</TableCell>
              <TableCell>
                <Badge :variant="sessionStatus(session.status).variant">
                  {{ sessionStatus(session.status).label }}
                </Badge>
              </TableCell>
              <TableCell class="text-sm text-muted-foreground">{{ formatDateTime(session.last_active_at) }}</TableCell>
              <TableCell class="text-sm text-muted-foreground">{{ formatDateTime(session.expires_at) }}</TableCell>
              <TableCell class="pr-4 text-right">
                <Button
                  v-if="session.status === 1"
                  variant="ghost"
                  size="sm"
                  class="text-destructive hover:text-destructive"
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
        <h3 class="text-sm font-medium">最近登录</h3>
        <Button variant="ghost" size="sm" :disabled="logsLoading" @click="loadLoginLogs">
          <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': logsLoading }" />
          刷新
        </Button>
      </div>
      <div class="overflow-hidden rounded-md border">
        <Table>
          <TableHeader class="bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 pl-4 font-medium">时间</TableHead>
              <TableHead class="h-10 font-medium">结果</TableHead>
              <TableHead class="h-10 font-medium">IP</TableHead>
              <TableHead class="h-10 font-medium">归属地</TableHead>
              <TableHead class="h-10 pr-4 font-medium">浏览器 / 系统</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="logsLoading">
              <TableCell colspan="5" class="p-4"><Skeleton class="h-16 w-full" /></TableCell>
            </TableRow>
            <TableRow v-else-if="loginLogs.length === 0">
              <TableCell colspan="5" class="h-24 text-center text-sm text-muted-foreground">暂无登录记录</TableCell>
            </TableRow>
            <TableRow
              v-for="log in loginLogs"
              v-else
              :key="log.id"
              class="h-11 border-b border-border/50 hover:bg-muted/30"
            >
              <TableCell class="pl-4 text-sm">{{ formatDateTime(log.loginAt) }}</TableCell>
              <TableCell>
                <Badge
                  v-if="log.status === 1"
                  variant="outline"
                  class="border-emerald-500/30 bg-emerald-500/10 text-emerald-600"
                >
                  成功
                </Badge>
                <Badge v-else variant="outline" class="border-red-500/30 bg-red-500/10 text-red-600">
                  {{ log.errMsg || '失败' }}
                </Badge>
              </TableCell>
              <TableCell class="font-mono text-sm">{{ log.loginIp || '-' }}</TableCell>
              <TableCell class="text-sm text-muted-foreground">{{ log.cityLabel || '-' }}</TableCell>
              <TableCell class="pr-4 text-sm text-muted-foreground">{{ log.browser }} / {{ log.os }}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </section>
  </div>
</template>
