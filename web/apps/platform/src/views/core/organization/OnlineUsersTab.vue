<script setup lang="ts">
import { LogOut, Monitor, Search } from 'lucide-vue-next';
import { computed, ref } from 'vue';
import { RouterLink } from 'vue-router';
import { watchDebounced } from '@vueuse/core';
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import { listOnlineSessions, revokeSession, type LoginSession } from '@cool/api/polaris/v1/auth';
import { Avatar, AvatarFallback, AvatarImage } from '@cool/ui/components/ui/avatar';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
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
import { useUserStore } from '@cool/shared/store/modules/user';
import { formatBefore } from '@cool/shared/utils/date';

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatDateTime(val?: string) {
  if (!val) return '—';
  const d = new Date(val);
  if (Number.isNaN(d.getTime())) return '—';
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

function formatDeviceSummary(session: LoginSession): string {
  const ua = (session.user_agent || session.device_info || '').trim();
  if (!ua) return '未知设备';

  let browser = '';
  if (ua.includes('Edg/')) browser = 'Edge';
  else if (ua.includes('Chrome/') && !ua.includes('Edg/')) browser = 'Chrome';
  else if (ua.includes('Firefox/')) browser = 'Firefox';
  else if (ua.includes('Safari/') && !ua.includes('Chrome/')) browser = 'Safari';

  let os = '';
  if (ua.includes('Mac OS X') || ua.includes('Macintosh')) os = 'macOS';
  else if (ua.includes('Windows')) os = 'Windows';
  else if (ua.includes('iPhone') || ua.includes('iPad')) os = 'iOS';
  else if (ua.includes('Android')) os = 'Android';
  else if (ua.includes('Linux')) os = 'Linux';

  if (browser && os) return `${browser} / ${os}`;
  if (browser) return browser;
  if (os) return os;
  return session.device_info || ua;
}

const confirm = useConfirm();
const { hasPermission } = usePermission();
const userStore = useUserStore();
const canRevoke = computed(() => userStore.isSuperAdmin || hasPermission(['core.auth.revoke_session']));

const keywordInput = ref('');
const currentKeyword = ref('');
const revokingId = ref<string | null>(null);

watchDebounced(
  keywordInput,
  (val) => {
    currentKeyword.value = val.trim();
  },
  { debounce: 300 }
);

const {
  loading,
  data: dataList,
  page,
  pageSize,
  pageCount,
  total,
  refresh,
} = usePagination(
  (currentPage, currentPageSize) =>
    listOnlineSessions({
      keyword: currentKeyword.value || undefined,
      page: currentPage,
      page_size: currentPageSize,
    }),
  {
    data: (res) => res.items || [],
    total: (res) => Number(res.total || 0),
    initialData: {
      items: [],
      total: 0,
    },
    initialPage: 1,
    initialPageSize: 20,
    watchingStates: [currentKeyword],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

function goToPage(target: number) {
  if (target < 1 || target > totalPages.value || target === page.value) return;
  page.value = target;
}

function handlePageSizeChange(val: unknown) {
  const next = Number(val);
  if (!Number.isFinite(next) || next <= 0) return;
  pageSize.value = next;
  page.value = 1;
}

function displayName(session: LoginSession) {
  return session.real_name || session.username || `用户 #${session.user_id}`;
}

function avatarInitial(session: LoginSession) {
  const name = session.real_name || session.username || 'U';
  return name.slice(0, 1).toUpperCase();
}

function formatLocation(session: LoginSession) {
  const parts = [session.geo_country, session.geo_city].filter(Boolean);
  return parts.join(' / ');
}

function formatRelativeActive(val?: string) {
  if (!val) return '—';
  const d = new Date(val);
  if (Number.isNaN(d.getTime())) return '—';
  return formatBefore(d) || formatDateTime(val);
}

function isRecentlyActive(val?: string): boolean {
  if (!val) return false;
  const d = new Date(val);
  if (Number.isNaN(d.getTime())) return false;
  return Date.now() - d.getTime() <= 15 * 60 * 1000;
}

async function handleForceLogout(session: LoginSession) {
  const label = displayName(session);
  const ok = await confirm.show({
    title: '强制下线',
    content: session.is_current
      ? `确定要下线当前正在使用的会话（${session.ip_address || '未知 IP'}）吗？操作后您需要重新登录。`
      : `确定要强制下线用户「${label}」（${session.ip_address || '未知 IP'}）吗？下线后该会话将立即失效。`,
    confirmText: '强制下线',
    cancelText: '取消',
  });
  if (!ok) return;

  revokingId.value = session.id;
  try {
    await revokeSession(session.id);
    toast.success('已强制下线');
    if (dataList.value.length <= 1 && page.value > 1) {
      page.value = page.value - 1;
    } else {
      await refresh();
    }
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  } finally {
    revokingId.value = null;
  }
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4">
    <!-- 浮动工具栏 -->
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-2">
      <div class="relative">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input
          v-model="keywordInput"
          placeholder="搜索用户名、姓名、IP 或设备"
          class="h-8 w-64 pl-8 text-xs"
        />
      </div>
    </div>

    <!-- 会话表格卡片 -->
    <div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="min-h-0 flex-1 overflow-auto">
        <Table class="w-full table-fixed">
          <TableHeader class="sticky top-0 z-10 bg-surface">
            <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
              <TableHead class="w-[22%] pl-5 text-xs font-medium text-muted-foreground">用户</TableHead>
              <TableHead class="w-[15%] text-xs font-medium text-muted-foreground">主属组织/组</TableHead>
              <TableHead class="w-[18%] text-xs font-medium text-muted-foreground">IP / 归属地</TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">设备</TableHead>
              <TableHead class="w-[152px] text-xs font-medium text-muted-foreground">活跃 / 登录</TableHead>
              <TableHead class="w-[76px] pr-5 text-right text-xs font-medium text-muted-foreground">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading && dataList.length === 0" class="hover:bg-transparent">
              <TableCell colspan="6" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="dataList.length === 0" class="hover:bg-transparent">
              <TableCell colspan="6" class="h-32 text-center text-sm text-muted-foreground">
                暂无在线用户会话
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="session in dataList"
                :key="session.id"
                class="h-12 border-b border-[var(--hairline)] last:border-b-0 hover:bg-surface-hover"
              >
                <TableCell class="pl-5">
                  <div class="flex min-w-0 items-center gap-2.5">
                    <Avatar class="size-8 shrink-0">
                      <AvatarImage v-if="session.avatar" :src="session.avatar" :alt="displayName(session)" />
                      <AvatarFallback class="text-xs font-medium">
                        {{ avatarInitial(session) }}
                      </AvatarFallback>
                    </Avatar>
                    <div class="min-w-0">
                      <div class="flex items-center gap-1.5">
                        <RouterLink
                          :to="{ path: '/core/user/detail', query: { id: String(session.user_id), tab: 'activity' } }"
                          class="truncate text-sm font-medium text-foreground transition-colors hover:text-pill-active-icon"
                        >
                          {{ displayName(session) }}
                        </RouterLink>
                        <span
                          class="h-1.5 w-1.5 shrink-0 rounded-full"
                          :class="isRecentlyActive(session.last_active_at) ? 'bg-emerald-500' : 'bg-muted-foreground/40'"
                          :title="isRecentlyActive(session.last_active_at) ? '近期活跃' : '静默保持中'"
                        />
                        <Badge v-if="session.is_current" variant="secondary" class="h-4 shrink-0 px-1.5 text-[10px] font-normal">
                          当前会话
                        </Badge>
                      </div>
                      <div v-if="session.username" class="truncate font-mono text-xs text-muted-foreground">
                        @{{ session.username }}
                      </div>
                    </div>
                  </div>
                </TableCell>
                <TableCell class="text-xs text-muted-foreground">
                  <span class="block truncate" :title="session.primary_group_name">
                    {{ session.primary_group_name || '—' }}
                  </span>
                </TableCell>
                <TableCell>
                  <div class="truncate font-mono text-xs text-foreground">
                    {{ session.ip_address || '—' }}
                  </div>
                  <div v-if="formatLocation(session)" class="truncate text-xs text-muted-foreground">
                    {{ formatLocation(session) }}
                  </div>
                </TableCell>
                <TableCell>
                  <div
                    class="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground"
                    :title="session.user_agent || session.device_info"
                  >
                    <Monitor class="size-3.5 shrink-0" />
                    <span class="truncate">{{ formatDeviceSummary(session) }}</span>
                  </div>
                </TableCell>
                <TableCell :title="session.expires_at ? `过期时间: ${formatDateTime(session.expires_at)}` : undefined">
                  <div class="text-xs text-foreground">
                    {{ formatRelativeActive(session.last_active_at) }}
                  </div>
                  <div class="mt-0.5 font-mono text-[11px] tabular-nums text-muted-foreground">
                    {{ formatDateTime(session.created_at) }}
                  </div>
                </TableCell>
                <TableCell class="pr-5 text-right">
                  <Button
                    v-if="canRevoke"
                    variant="ghost"
                    size="sm"
                    class="h-7 gap-1 px-2 text-xs text-destructive hover:bg-destructive/10 hover:text-destructive"
                    :disabled="revokingId === session.id"
                    @click="handleForceLogout(session)"
                  >
                    <LogOut class="size-3.5" />
                    强退
                  </Button>
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
      </div>

      <div
        class="flex shrink-0 items-center justify-between gap-4 border-t border-[var(--hairline)] px-5 py-2.5"
      >
        <div class="text-xs tabular-nums text-muted-foreground">共 {{ total ?? 0 }} 条</div>
        <div class="flex items-center gap-3">
          <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
            <SelectTrigger size="sm" class="w-fit min-w-[92px] gap-1.5 px-2.5 text-xs tabular-nums data-[size=sm]:h-7">
              <SelectValue :placeholder="`${pageSize} / 页`" />
            </SelectTrigger>
            <SelectContent side="top">
              <SelectItem v-for="size in [10, 20, 30, 50]" :key="size" :value="String(size)">
                {{ size }} / 页
              </SelectItem>
            </SelectContent>
          </Select>

          <div v-if="totalPages > 1" class="flex items-center gap-1.5">
            <Button
              variant="outline"
              size="sm"
              class="h-7 px-2.5 text-xs"
              :disabled="page <= 1 || loading"
              @click="goToPage(page - 1)"
            >
              上一页
            </Button>
            <span class="min-w-14 text-center text-xs tabular-nums text-muted-foreground">
              {{ page }} / {{ totalPages }}
            </span>
            <Button
              variant="outline"
              size="sm"
              class="h-7 px-2.5 text-xs"
              :disabled="page >= totalPages || loading"
              @click="goToPage(page + 1)"
            >
              下一页
            </Button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
