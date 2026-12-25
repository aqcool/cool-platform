<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { listLicenseAuditLogs, listLicenses, type License } from '@cool/api/license/v1';
import type { AuditLog } from '@cool/api/types/license/v1/audit';
import { Badge } from '@cool/ui/components/ui/badge';
import { Card } from '@cool/ui/components/ui/card';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import PaginationBar from '@/components/PaginationBar.vue';

const ACTION_FILTERS = [
  { key: '__all__', label: '全部' },
  { key: 'issue', label: '签发' },
  { key: 'download_lic', label: '导出' },
  { key: 'activate', label: '激活' },
  { key: 'deactivate', label: '解绑' },
  { key: 'renew', label: '续期' },
  { key: 'revoke', label: '吊销' },
  { key: 'migrate', label: '迁移' },
] as const;

const ACTION_META: Record<string, { label: string; cls: string; dot: string }> = {
  issue: {
    label: '签发',
    cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
    dot: 'bg-emerald-500',
  },
  download_lic: {
    label: '导出',
    cls: 'bg-sky-500/10 text-sky-700 dark:text-sky-400',
    dot: 'bg-sky-500',
  },
  activate: {
    label: '激活',
    cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
    dot: 'bg-emerald-500',
  },
  deactivate: {
    label: '解绑',
    cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-400',
    dot: 'bg-amber-500',
  },
  renew: {
    label: '续期',
    cls: 'bg-violet-500/10 text-violet-700 dark:text-violet-400',
    dot: 'bg-violet-500',
  },
  revoke: {
    label: '吊销',
    cls: 'bg-rose-500/10 text-rose-700 dark:text-rose-400',
    dot: 'bg-rose-500',
  },
  restore: {
    label: '恢复',
    cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
    dot: 'bg-emerald-500',
  },
  suspend: {
    label: '暂停',
    cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-400',
    dot: 'bg-amber-500',
  },
  migrate: {
    label: '迁移',
    cls: 'bg-muted text-muted-foreground',
    dot: 'bg-muted-foreground/60',
  },
};

const loading = ref(false);
const actionFilter = ref('__all__');
const page = ref(1);
const pageSize = ref(20);
const total = ref(0);
const logs = ref<AuditLog[]>([]);
const licenseMap = ref<Record<string, License>>({});

async function fetchLogs() {
  loading.value = true;
  try {
    const res = await listLicenseAuditLogs({
      page: page.value,
      page_size: pageSize.value,
      action: actionFilter.value === '__all__' ? undefined : actionFilter.value,
    });
    logs.value = res.items || [];
    total.value = Number(res.total || logs.value.length);
  } catch (err: any) {
    toast.error(err?.message || '加载审计日志失败');
  } finally {
    loading.value = false;
  }
}

async function fetchLicenseIndex() {
  try {
    const res = await listLicenses({ page: 1, page_size: 200 });
    const map: Record<string, License> = {};
    for (const lic of res.items || []) {
      map[lic.id] = lic;
    }
    licenseMap.value = map;
  } catch {
    // 忽略索引加载失败，回退显示 ID
  }
}

onMounted(() => {
  void Promise.all([fetchLogs(), fetchLicenseIndex()]);
});

watch([page, pageSize], () => {
  void fetchLogs();
});

function selectAction(key: string) {
  if (actionFilter.value === key) return;
  actionFilter.value = key;
  page.value = 1;
  void fetchLogs();
}

function getActionMeta(action: string) {
  return (
    ACTION_META[action] || {
      label: action,
      cls: 'bg-muted text-muted-foreground',
      dot: 'bg-muted-foreground/60',
    }
  );
}

function getLicenseTitle(item: AuditLog) {
  const lic = licenseMap.value[item.license_id];
  if (lic?.name) return lic.name;
  return item.license_id ? `许可 #${item.license_id}` : '-';
}

function getProductName(item: AuditLog) {
  return licenseMap.value[item.license_id]?.product_name || '';
}

function pad2(n: number) {
  return String(n).padStart(2, '0');
}

function formatTime(iso?: string) {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso.replace('T', ' ').slice(0, 19);
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`;
}

function summarizeDetail(item: AuditLog) {
  const detail = item.detail;
  if (!detail) return '';
  const parts: string[] = [];
  if (detail.name) parts.push(String(detail.name));
  if (detail.fingerprint) parts.push(`设备 ${String(detail.fingerprint).slice(0, 12)}`);
  if (detail.old_max_uses != null && detail.new_max_uses != null) {
    const from = Number(detail.old_max_uses) === 0 ? '不限' : Number(detail.old_max_uses).toLocaleString();
    const to = Number(detail.new_max_uses) === 0 ? '不限' : Number(detail.new_max_uses).toLocaleString();
    parts.push(`配额 ${from} → ${to}`);
  }
  if (detail.extend_days) parts.push(`顺延 ${detail.extend_days} 天`);
  if (detail.perpetual) parts.push('转为永久');
  if (detail.expires_at && !detail.perpetual) {
    parts.push(`到期 ${formatTime(String(detail.expires_at)).slice(0, 16)}`);
  }
  if (detail.reason) parts.push(String(detail.reason));
  if (item.action === 'migrate' && !parts.length) {
    parts.push('从历史系统导入');
  }
  return parts.join(' · ');
}
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden">
    <div class="shrink-0">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">审计日志</h1>
      <p class="mt-1 text-[13px] text-muted-foreground">查看许可签发与变更记录</p>
    </div>

    <!-- 紧凑动作筛选胶囊 -->
    <div class="mt-4 flex shrink-0 flex-wrap items-center gap-1.5">
      <button
        v-for="tab in ACTION_FILTERS"
        :key="tab.key"
        type="button"
        class="h-8 rounded-xl px-3 text-xs font-medium transition-colors cursor-pointer"
        :class="
          actionFilter === tab.key
            ? 'bg-foreground text-background shadow-xs'
            : 'bg-surface text-muted-foreground border border-[var(--hairline)] hover:text-foreground'
        "
        @click="selectAction(tab.key)"
      >
        {{ tab.label }}
      </button>
    </div>

    <!-- 紧凑事件流卡片 -->
    <div class="mt-4 min-h-0 flex-1 overflow-y-auto pr-0.5 pb-4">
      <Card v-if="loading && !logs.length" class="overflow-hidden rounded-2xl border-0 bg-surface p-4 shadow-[var(--card-shadow)] space-y-2.5">
        <Skeleton v-for="i in 6" :key="i" class="h-10 rounded-xl" />
      </Card>

      <Card
        v-else-if="!logs.length"
        class="rounded-2xl border-0 bg-surface py-16 text-center text-sm text-muted-foreground shadow-[var(--card-shadow)]"
      >
        暂无记录
      </Card>

      <Card
        v-else
        class="overflow-hidden rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]"
      >
        <div class="divide-y divide-[var(--hairline)]">
          <div
            v-for="item in logs"
            :key="item.id"
            class="grid grid-cols-1 items-center gap-2 px-5 py-3 transition-colors hover:bg-canvas/50 sm:grid-cols-[76px_minmax(0,1.1fr)_minmax(0,1.2fr)_auto] sm:gap-4"
          >
            <div>
              <Badge variant="secondary" class="px-2 py-0.5 text-[11px]" :class="getActionMeta(item.action).cls">
                <span class="h-1.5 w-1.5 rounded-full" :class="getActionMeta(item.action).dot" />
                {{ getActionMeta(item.action).label }}
              </Badge>
            </div>

            <div class="flex min-w-0 items-center gap-2">
              <span class="truncate text-[13px] font-medium text-foreground">
                {{ getLicenseTitle(item) }}
              </span>
              <span
                v-if="getProductName(item)"
                class="shrink-0 rounded-md bg-muted/70 px-1.5 py-0.5 text-[10px] text-muted-foreground"
              >
                {{ getProductName(item) }}
              </span>
            </div>

            <div class="truncate text-xs text-muted-foreground">
              {{ summarizeDetail(item) || '—' }}
            </div>

            <div class="flex items-center justify-end gap-3 text-xs text-muted-foreground whitespace-nowrap">
              <span>{{ item.actor_user_id ? '管理员' : '系统' }}</span>
              <span class="font-mono text-[11px] tabular-nums text-muted-foreground/80">
                {{ formatTime(item.created_at) }}
              </span>
            </div>
          </div>
        </div>
      </Card>

      <PaginationBar
        v-model:page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-size-options="[20, 50, 100]"
      />
    </div>
  </div>
</template>
