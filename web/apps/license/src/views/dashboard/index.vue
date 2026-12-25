<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { ChevronRight } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import {
  getLicenseDashboard,
  type GetDashboardResponse,
} from '@cool/api/license/v1';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Card, CardContent } from '@cool/ui/components/ui/card';
import { Skeleton } from '@cool/ui/components/ui/skeleton';

const router = useRouter();
const loading = ref(false);
const dashboard = ref<GetDashboardResponse | null>(null);

async function fetchDashboard() {
  loading.value = true;
  try {
    dashboard.value = await getLicenseDashboard();
  } catch (err: any) {
    toast.error(err?.message || '加载仪表盘失败');
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void fetchDashboard();
});

const chartPoints = computed(() => {
  const pts = dashboard.value?.trend || [];
  if (!pts.length) {
    return {
      line: '',
      area: '',
      max: 6,
      mid: 3,
      last: null as { x: number; y: number } | null,
      xLabels: [] as { x: number; label: string }[],
    };
  }
  const max = Math.max(6, Math.ceil(Math.max(...pts.map((p) => p.count || 0)) / 3) * 3);
  const mid = Math.round(max / 2);
  const width = 508;
  const left = 34;
  const top = 24;
  const bottom = 114;
  const stepX = pts.length > 1 ? width / (pts.length - 1) : 0;
  const coords = pts.map((p, idx) => {
    const x = left + idx * stepX;
    const ratio = (p.count || 0) / max;
    const y = bottom - ratio * (bottom - top);
    return { x, y, date: p.date };
  });
  const line = coords.map((c, i) => `${i === 0 ? 'M' : 'L'} ${c.x.toFixed(1)} ${c.y.toFixed(1)}`).join(' ');
  const last = coords[coords.length - 1];
  const area = `${line} L ${last.x.toFixed(1)} ${bottom} L ${left} ${bottom} Z`;
  const labelIndices = [0, 7, 14, 21, pts.length - 1].filter((i, idx, arr) => i < pts.length && arr.indexOf(i) === idx);
  const xLabels = labelIndices.map((i) => ({
    x: coords[i].x,
    label: coords[i].date.slice(5),
  }));
  return { line, area, max, mid, last, xLabels };
});

function goApp(productId: string) {
  void router.push({ path: '/center/apps', query: { id: productId } });
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col overflow-y-auto pr-0.5 pb-6 space-y-5">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">仪表盘</h1>
      <p class="mt-1 text-sm text-muted-foreground">授权状态与签发统计</p>
    </div>

    <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
      <Card class="rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
        <CardContent class="flex min-h-[112px] flex-col justify-between p-5">
          <div class="text-xs text-muted-foreground">许可证总数</div>
          <div class="mt-4 flex items-baseline justify-between">
            <span class="text-[28px] font-semibold leading-none tabular-nums text-foreground">
              {{ dashboard?.total_licenses ?? '0' }}
            </span>
            <Badge variant="secondary" class="bg-emerald-500/10 text-emerald-700 dark:text-emerald-400">
              有效 {{ dashboard?.active_licenses ?? '0' }}
            </Badge>
          </div>
        </CardContent>
      </Card>

      <Card class="rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
        <CardContent class="flex min-h-[112px] flex-col justify-between p-5">
          <div class="text-xs text-muted-foreground">已管理应用</div>
          <div class="mt-4 flex items-baseline justify-between">
            <span class="text-[28px] font-semibold leading-none tabular-nums text-foreground">
              {{ dashboard?.total_products ?? '0' }}
            </span>
            <Badge variant="secondary">运行中</Badge>
          </div>
        </CardContent>
      </Card>

      <Card class="rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
        <CardContent class="flex min-h-[112px] flex-col justify-between p-5">
          <div class="text-xs text-muted-foreground">30 天内到期</div>
          <div class="mt-4 flex items-baseline justify-between">
            <span class="text-[28px] font-semibold leading-none tabular-nums text-foreground">
              {{ dashboard?.expiring_soon_count ?? '0' }}
            </span>
            <Badge variant="secondary" class="bg-amber-500/10 text-amber-700 dark:text-amber-400">待续期</Badge>
          </div>
        </CardContent>
      </Card>
    </div>

    <div class="grid grid-cols-1 gap-4 lg:grid-cols-12">
      <Card class="lg:col-span-8 rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
        <CardContent class="flex flex-col justify-between gap-4 p-5">
          <div class="flex items-start justify-between gap-2">
            <div>
              <div class="text-xs text-muted-foreground">签发趋势</div>
              <div class="mt-1.5 flex items-baseline gap-2">
                <span class="text-2xl font-semibold tabular-nums text-foreground">
                  {{ dashboard?.issued_count_30d ?? '0' }}
                </span>
                <span class="text-xs font-medium text-emerald-600">近 30 天</span>
              </div>
            </div>
            <Badge variant="secondary">近 30 天</Badge>
          </div>

        <div class="w-full overflow-hidden">
          <svg viewBox="0 0 560 144" class="h-36 w-full">
            <defs>
              <linearGradient id="licenseTrendGrad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="currentColor" stop-opacity="0.16" />
                <stop offset="100%" stop-color="currentColor" stop-opacity="0.01" />
              </linearGradient>
            </defs>
            <line x1="30" y1="24" x2="544" y2="24" stroke="currentColor" stroke-opacity="0.08" />
            <line x1="30" y1="69" x2="544" y2="69" stroke="currentColor" stroke-opacity="0.08" />
            <line x1="30" y1="114" x2="544" y2="114" stroke="currentColor" stroke-opacity="0.08" />
            <text x="6" y="28" fill="currentColor" fill-opacity="0.45" font-size="11">{{ chartPoints.max }}</text>
            <text x="6" y="73" fill="currentColor" fill-opacity="0.45" font-size="11">{{ chartPoints.mid }}</text>
            <text x="12" y="118" fill="currentColor" fill-opacity="0.45" font-size="11">0</text>
            <path v-if="chartPoints.area" :d="chartPoints.area" fill="url(#licenseTrendGrad)" class="text-primary" />
            <path
              v-if="chartPoints.line"
              :d="chartPoints.line"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              class="text-primary"
            />
            <circle
              v-if="chartPoints.last"
              :cx="chartPoints.last.x"
              :cy="chartPoints.last.y"
              r="3.5"
              fill="currentColor"
              class="text-primary"
            />
            <text
              v-for="xl in chartPoints.xLabels"
              :key="xl.label"
              :x="Math.min(516, Math.max(26, xl.x - 14))"
              y="136"
              fill="currentColor"
              fill-opacity="0.45"
              font-size="11"
            >
              {{ xl.label }}
            </text>
          </svg>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="rounded-xl border border-[var(--hairline)] bg-canvas/50 p-3.5 flex items-baseline justify-between">
            <div>
              <div class="text-xs text-muted-foreground">30 天内到期</div>
              <div class="mt-1 text-lg font-semibold tabular-nums text-foreground">
                {{ dashboard?.expiring_soon_count ?? '0' }}
              </div>
            </div>
            <Badge variant="secondary" class="bg-amber-500/10 text-amber-700 dark:text-amber-400">需关注</Badge>
          </div>
          <div class="rounded-xl border border-[var(--hairline)] bg-canvas/50 p-3.5 flex items-baseline justify-between">
            <div>
              <div class="text-xs text-muted-foreground">离线证书导出（30 天）</div>
              <div class="mt-1 text-lg font-semibold tabular-nums text-foreground">
                {{ dashboard?.export_count_30d ?? '0' }}
              </div>
            </div>
            <Badge variant="secondary" class="bg-emerald-500/10 text-emerald-700 dark:text-emerald-400">.lic</Badge>
          </div>
        </div>
        </CardContent>
      </Card>

      <Card class="lg:col-span-4 rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
        <CardContent class="flex flex-col gap-3 p-5">
          <div class="flex items-center justify-between">
            <div class="text-sm font-semibold text-foreground">应用</div>
            <Button variant="link" size="sm" class="h-auto p-0 text-xs" @click="router.push('/center/apps')">
              全部
            </Button>
          </div>

          <div v-if="loading" class="space-y-2.5 pt-1">
            <Skeleton v-for="i in 3" :key="i" class="h-16 rounded-xl" />
          </div>
          <div v-else-if="!dashboard?.products?.length" class="py-10 text-center text-xs text-muted-foreground">
            暂无应用
          </div>
          <div v-else class="mt-1 space-y-2.5">
            <Button
              v-for="p in dashboard.products"
              :key="p.id"
              variant="outline"
              class="h-auto w-full justify-between rounded-xl border-[var(--hairline)] bg-canvas/40 p-3.5 text-left font-normal hover:bg-muted/50"
              @click="goApp(p.id)"
            >
              <div class="flex min-w-0 items-center gap-3">
                <img
                  v-if="p.icon"
                  :src="p.icon"
                  :alt="p.name"
                  class="h-8 w-8 shrink-0 rounded-lg object-contain"
                />
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <span v-if="!p.icon" class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                    <span class="truncate text-sm font-medium text-foreground">{{ p.name }}</span>
                  </div>
                  <div class="mt-1 truncate text-xs font-mono text-muted-foreground">
                    {{ p.slug }}
                  </div>
                </div>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-muted-foreground/60" />
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  </div>
</template>
