<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { watchDebounced } from '@vueuse/core';
import { KeyRound, Plus, Search, X } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import {
  listLicenses,
  listProducts,
  updateLicenseStatus,
  type License,
  type Product,
} from '@cool/api/license/v1';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Card, CardContent } from '@cool/ui/components/ui/card';
import { Input } from '@cool/ui/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import IssueLicenseDialog from '@/components/IssueLicenseDialog.vue';
import ExportLicDialog from '@/components/ExportLicDialog.vue';
import RenewLicenseDialog from '@/components/RenewLicenseDialog.vue';
import PaginationBar from '@/components/PaginationBar.vue';

const route = useRoute();
const router = useRouter();

const KIND_OPTIONS = [
  { key: '__all__', label: '全部类型' },
  { key: 'subscription', label: '期限授权' },
  { key: 'trial', label: '试用授权' },
  { key: 'usage', label: '按件授权' },
  { key: 'perpetual', label: '永久授权' },
] as const;

const KIND_LABELS: Record<string, string> = {
  trial: '试用授权',
  subscription: '期限授权',
  timed: '期限授权',
  usage: '按件授权',
  perpetual: '永久授权',
};

function formatKind(lic: License) {
  if (lic.max_uses && lic.max_uses > 0) return '按件授权';
  return KIND_LABELS[lic.kind] || lic.kind;
}

function isExpired(lic: License) {
  return Boolean(lic.expires_at && new Date(lic.expires_at).getTime() <= Date.now());
}

const loading = ref(false);
const products = ref<Product[]>([]);
const productIconMap = computed(() => {
  const map: Record<string, string> = {};
  for (const p of products.value) {
    if (p.icon) map[p.id] = p.icon;
  }
  return map;
});
const licenses = ref<License[]>([]);
const page = ref(1);
const pageSize = ref(11);
const total = ref(0);

const filters = reactive({
  keyword: '',
  product_id: '__all__',
  owner_user_id: '',
  owner_name: '',
  kind: '__all__',
});

const issueOpen = ref(false);
const exportOpen = ref(false);
const exportTarget = ref<License | null>(null);
const renewOpen = ref(false);
const renewTarget = ref<License | null>(null);

async function fetchLicenses() {
  loading.value = true;
  try {
    const res = await listLicenses({
      page: page.value,
      page_size: pageSize.value,
      keyword: filters.keyword.trim() || undefined,
      product_id: filters.product_id === '__all__' ? undefined : filters.product_id,
      owner_user_id: filters.owner_user_id || undefined,
      kind: filters.kind === '__all__' ? undefined : filters.kind,
    });
    licenses.value = res.items || [];
    total.value = Number(res.total || 0);
  } catch (err: any) {
    toast.error(err?.message || '加载许可列表失败');
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  if (route.query.owner_user_id) {
    filters.owner_user_id = String(route.query.owner_user_id);
    filters.owner_name = String(route.query.owner_name || filters.owner_user_id);
  }
  const pRes = await listProducts({});
  products.value = pRes.items || [];
  await fetchLicenses();
});

function clearOwnerFilter() {
  filters.owner_user_id = '';
  filters.owner_name = '';
  void router.replace({ query: {} });
  void fetchLicenses();
}

function onFilterChange() {
  page.value = 1;
  void fetchLicenses();
}

watchDebounced(
  () => filters.keyword,
  () => {
    page.value = 1;
    void fetchLicenses();
  },
  { debounce: 300 },
);

watch([page, pageSize], () => {
  void fetchLicenses();
});

async function toggleRevoke(lic: License) {
  const nextStatus = lic.status === 1 ? 3 : 1;
  try {
    await updateLicenseStatus(lic.id, { status: nextStatus });
    toast.success(nextStatus === 3 ? '已吊销' : '已恢复');
    await fetchLicenses();
  } catch (err: any) {
    toast.error(err?.message || '状态更新失败');
  }
}

function handleIssued(items: License[]) {
  void fetchLicenses();
  if (items.length > 0) {
    exportTarget.value = items[0];
    exportOpen.value = true;
  }
}

async function copyText(text: string) {
  await navigator.clipboard.writeText(text);
  toast.success('已复制');
}

function pad2(n: number) {
  return String(n).padStart(2, '0');
}

function formatExpiry(iso?: string) {
  if (!iso) return '永久有效';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso.slice(0, 10);
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

function formatQuota(lic: License) {
  const parts: string[] = [];
  if (lic.max_uses && lic.max_uses > 0) {
    parts.push(`${lic.max_uses.toLocaleString()} 件`);
  }
  parts.push(`${lic.max_machines || 1} 台`);
  return parts.join(' · ');
}
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden">
    <!-- 画布页头 -->
    <div class="shrink-0">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">许可管理</h1>
      <p class="mt-1 text-[13px] text-muted-foreground">查看、签发和导出许可证</p>
    </div>

    <!-- 筛选工具栏：应用 + 授权类型 + 搜索 -->
    <div class="mt-4 flex shrink-0 flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5">
        <Select v-model="filters.product_id" @update:model-value="onFilterChange">
          <SelectTrigger class="h-9 w-36 rounded-xl bg-surface text-xs">
            <SelectValue placeholder="全部应用" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">全部应用</SelectItem>
            <SelectItem v-for="p in products" :key="p.id" :value="p.id">
              {{ p.name }}
            </SelectItem>
          </SelectContent>
        </Select>

        <Select v-model="filters.kind" @update:model-value="onFilterChange">
          <SelectTrigger class="h-9 w-32 rounded-xl bg-surface text-xs">
            <SelectValue placeholder="全部类型" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="opt in KIND_OPTIONS" :key="opt.key" :value="opt.key">
              {{ opt.label }}
            </SelectItem>
          </SelectContent>
        </Select>

        <Badge
          v-if="filters.owner_user_id"
          variant="secondary"
          class="h-9 gap-1.5 rounded-xl px-3 text-xs"
        >
          <span>客户：{{ filters.owner_name }}</span>
          <button type="button" class="hover:text-foreground cursor-pointer" @click="clearOwnerFilter">
            <X class="h-3.5 w-3.5" />
          </button>
        </Badge>
      </div>

      <div class="relative">
        <Search class="absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input
          v-model="filters.keyword"
          placeholder="搜索客户、指纹或邮箱"
          class="h-9 w-56 rounded-xl bg-surface pl-9 text-xs sm:w-64"
          @keyup.enter="onFilterChange"
        />
      </div>
    </div>

    <!-- 紧凑 4 列卡片网格 -->
    <div class="mt-4 min-h-0 flex-1 overflow-y-auto pr-0.5 pb-4">
      <div v-if="loading && !licenses.length" class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <Skeleton v-for="i in 8" :key="i" class="h-32 rounded-2xl" />
      </div>

      <div v-else class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <button
          type="button"
          class="group flex min-h-[124px] flex-col items-center justify-center gap-1.5 rounded-2xl border border-[var(--hairline)] bg-surface p-3.5 text-muted-foreground shadow-[var(--card-shadow)] transition-all hover:border-foreground/15 hover:text-foreground hover:shadow-md cursor-pointer"
          @click="issueOpen = true"
        >
          <div class="flex h-8 w-8 items-center justify-center rounded-xl bg-muted/70 text-muted-foreground transition-colors group-hover:bg-primary/10 group-hover:text-primary">
            <Plus class="h-4 w-4" />
          </div>
          <span class="text-xs font-medium">签发许可</span>
        </button>

        <Card
          v-for="l in licenses"
          :key="l.id"
          class="group rounded-2xl border-[var(--hairline)] bg-surface shadow-[var(--card-shadow)] transition-all duration-150 hover:border-foreground/15 hover:shadow-md"
        >
          <CardContent class="flex h-full min-h-[124px] flex-col justify-between p-3.5">
            <div class="flex items-start justify-between gap-2">
              <div class="flex min-w-0 items-center gap-2.5">
                <img
                  v-if="productIconMap[l.product_id]"
                  :src="productIconMap[l.product_id]"
                  :alt="l.product_name"
                  class="h-8 w-8 shrink-0 rounded-lg object-contain"
                />
                <div
                  v-else
                  class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary"
                >
                  <KeyRound class="h-3.5 w-3.5" />
                </div>
                <div class="min-w-0">
                  <div class="truncate text-[13px] font-semibold leading-snug text-foreground">
                    {{ l.name || '未命名' }}
                  </div>
                  <div class="mt-0.5 flex items-center gap-1.5 truncate text-[11px] text-muted-foreground">
                    <span class="truncate">{{ l.product_name }}</span>
                    <template v-if="l.fingerprint">
                      <span>·</span>
                      <button
                        type="button"
                        class="truncate font-mono hover:text-primary cursor-pointer"
                        :title="l.fingerprint"
                        @click="copyText(l.fingerprint)"
                      >
                        {{ l.fingerprint.length > 14 ? `${l.fingerprint.slice(0, 8)}…${l.fingerprint.slice(-4)}` : l.fingerprint }}
                      </button>
                    </template>
                  </div>
                </div>
              </div>
              <Badge
                v-if="l.status === 1 && !isExpired(l)"
                variant="secondary"
                class="shrink-0 px-1.5 py-0.5 text-[10px] bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />有效
              </Badge>
              <Badge
                v-else-if="l.status === 1 && isExpired(l)"
                variant="secondary"
                class="shrink-0 px-1.5 py-0.5 text-[10px] bg-rose-500/10 text-rose-700 dark:text-rose-400"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-rose-500" />已过期
              </Badge>
              <Badge
                v-else-if="l.status === 2"
                variant="secondary"
                class="shrink-0 px-1.5 py-0.5 text-[10px] bg-amber-500/10 text-amber-700 dark:text-amber-400"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-amber-500" />暂停
              </Badge>
              <Badge v-else variant="secondary" class="shrink-0 px-1.5 py-0.5 text-[10px] text-muted-foreground">
                <span class="h-1.5 w-1.5 rounded-full bg-muted-foreground/50" />已吊销
              </Badge>
            </div>

            <div class="mt-2.5 flex flex-wrap items-center justify-between gap-1.5 text-[11px] text-muted-foreground">
              <div class="flex items-center gap-1.5 tabular-nums">
                <span class="rounded bg-muted/60 px-1.5 py-0.5 text-[10px] text-foreground/80">
                  {{ formatKind(l) }}
                </span>
                <span class="font-medium text-foreground">{{ formatQuota(l) }}</span>
              </div>
              <span class="tabular-nums">{{ formatExpiry(l.expires_at) }}</span>
            </div>

            <div class="mt-2.5 flex items-center justify-between border-t border-[var(--hairline)] pt-2">
              <Button
                v-if="l.status !== 3"
                variant="outline"
                size="sm"
                class="h-6 rounded-lg px-2 text-[11px]"
                @click="
                  exportTarget = l;
                  exportOpen = true;
                "
              >
                导出
              </Button>
              <span v-else />
              <div class="flex items-center gap-0.5">
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-6 rounded-lg px-1.5 text-[11px] text-muted-foreground hover:text-foreground"
                  @click="
                    renewTarget = l;
                    renewOpen = true;
                  "
                >
                  续期
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-6 rounded-lg px-1.5 text-[11px] text-muted-foreground hover:text-foreground"
                  @click="toggleRevoke(l)"
                >
                  {{ l.status === 1 ? '吊销' : '恢复' }}
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      <PaginationBar
        v-model:page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-size-options="[11, 23, 47]"
      />
    </div>

    <IssueLicenseDialog v-model:open="issueOpen" :products="products" @issued="handleIssued" />
    <ExportLicDialog v-model:open="exportOpen" :license="exportTarget" />
    <RenewLicenseDialog v-model:open="renewOpen" :license="renewTarget" @renewed="fetchLicenses" />
  </div>
</template>
