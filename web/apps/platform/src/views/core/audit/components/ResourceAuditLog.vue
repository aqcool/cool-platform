<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { useClipboard, watchDebounced } from '@vueuse/core';
import { Copy, Search } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { getLogList, normalizeAdminEvent, viewLog } from '@cool/api/polaris/v1/log';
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
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import {
  formatTargetLabel,
  getOperationLabel,
  getOperationTagClass,
  getOutcomeDotClass,
  getOutcomeLabel,
  getOutcomeTextClass,
  getResourceLabel,
  operationTypeOptions,
  State,
} from '../log/model';

const props = withDefaults(
  defineProps<{
    targetType: string;
    targetId?: string | number | null;
    emptyText?: string;
    active?: boolean;
  }>(),
  {
    targetId: '',
    emptyText: '暂无相关变更记录',
    active: true,
  }
);

const { copy } = useClipboard();
const loading = ref(false);
const items = ref<State[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = 10;
const keyword = ref('');
const operationType = ref('all');

const detailOpen = ref(false);
const detailLoading = ref(false);
const detailRecord = ref<State | null>(null);

const normalizedTargetId = computed(() => String(props.targetId ?? '').trim());
const maxPage = computed(() => Math.max(1, Math.ceil(total.value / pageSize)));

function secondaryTargets(record: State) {
  return record.targets.filter(
    (t) => !(t.type === props.targetType.toLowerCase() && t.id === normalizedTargetId.value)
  );
}

async function loadEvents() {
  if (!normalizedTargetId.value) {
    items.value = [];
    total.value = 0;
    return;
  }
  loading.value = true;
  try {
    const res = await getLogList({
      targetType: props.targetType,
      targetId: normalizedTargetId.value,
      page: page.value,
      pageSize,
      keyword: keyword.value.trim() || undefined,
      operationType: operationType.value === 'all' ? undefined : operationType.value,
    });
    items.value = (res.items || []).map((item) => Object.assign(new State(), normalizeAdminEvent(item)));
    total.value = Number(res.total || 0);
  } catch {
    items.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

watch(
  [normalizedTargetId, () => props.active],
  ([id, active], [prevId]) => {
    if (!id) {
      items.value = [];
      total.value = 0;
      return;
    }
    if (id !== prevId) {
      page.value = 1;
    }
    if (active) {
      void loadEvents();
    }
  },
  { immediate: true }
);

watchDebounced(
  keyword,
  () => {
    if (!props.active) return;
    page.value = 1;
    void loadEvents();
  },
  { debounce: 300 }
);

watch(operationType, () => {
  if (!props.active) return;
  page.value = 1;
  void loadEvents();
});

function goToPage(nextPage: number) {
  if (nextPage < 1 || nextPage > maxPage.value || nextPage === page.value) return;
  page.value = nextPage;
  void loadEvents();
}

async function openDetail(record: State) {
  detailRecord.value = record;
  detailOpen.value = true;
  if (!record.id) return;
  detailLoading.value = true;
  try {
    const res = await viewLog({ id: record.id });
    if (res?.detail && detailRecord.value?.id === record.id) {
      detailRecord.value = Object.assign(new State(), normalizeAdminEvent(res.detail));
    }
  } catch {
    // 保留当前行快照
  } finally {
    detailLoading.value = false;
  }
}

async function handleCopyTraceId(traceId: string) {
  await copy(traceId);
  toast.success('已复制链路 ID');
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-[var(--hairline)] px-5 py-3">
      <div class="flex flex-wrap items-center gap-2">
        <div class="relative">
          <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            v-model="keyword"
            placeholder="搜索操作人、摘要或 IP"
            class="h-8 w-56 pl-8 text-xs"
          />
        </div>
        <Select v-model="operationType">
          <SelectTrigger class="h-8 w-28 text-xs">
            <SelectValue placeholder="全部变更" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部变更</SelectItem>
            <SelectItem v-for="item in operationTypeOptions" :key="item.value" :value="item.value">
              {{ item.label }}
            </SelectItem>
          </SelectContent>
        </Select>
      </div>
      <span class="text-xs tabular-nums text-muted-foreground">共 {{ total }} 条</span>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <Table>
        <TableHeader class="sticky top-0 z-10 bg-surface">
          <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
            <TableHead class="w-40 pl-5 text-xs font-medium text-muted-foreground">时间</TableHead>
            <TableHead class="w-36 text-xs font-medium text-muted-foreground">操作人</TableHead>
            <TableHead class="w-24 text-xs font-medium text-muted-foreground">变更类型</TableHead>
            <TableHead class="text-xs font-medium text-muted-foreground">变更内容</TableHead>
            <TableHead class="w-32 text-xs font-medium text-muted-foreground">IP</TableHead>
            <TableHead class="w-20 pr-5 text-right text-xs font-medium text-muted-foreground">结果</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading && items.length === 0" class="hover:bg-transparent">
            <TableCell colspan="6" class="h-32 text-center text-sm text-muted-foreground">
              加载中...
            </TableCell>
          </TableRow>
          <TableRow v-else-if="items.length === 0" class="hover:bg-transparent">
            <TableCell colspan="6" class="h-36 text-center text-xs text-muted-foreground">
              {{ emptyText }}
            </TableCell>
          </TableRow>
          <template v-else>
            <TableRow
              v-for="item in items"
              :key="item.id"
              class="h-10 cursor-pointer border-b border-[var(--hairline)] last:border-b-0 hover:bg-surface-hover"
              @click="openDetail(item)"
            >
              <TableCell class="pl-5 font-mono text-xs tabular-nums text-muted-foreground">
                {{ item.createdAt || '—' }}
              </TableCell>
              <TableCell class="text-xs font-medium text-foreground">
                {{ item.actorName || '系统' }}
              </TableCell>
              <TableCell>
                <span
                  :class="`inline-flex items-center rounded border px-1.5 py-0.5 text-[11px] font-medium leading-none ${getOperationTagClass(item.operationType)}`"
                >
                  {{ getOperationLabel(item.operationType) }}
                </span>
              </TableCell>
              <TableCell class="text-xs text-foreground">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span>{{ item.summary || item.eventType }}</span>
                  <span
                    v-for="target in secondaryTargets(item).slice(0, 3)"
                    :key="`${target.type}:${target.id}`"
                    class="inline-flex items-center rounded border border-[var(--hairline)] bg-muted/40 px-1.5 py-0.5 text-[11px] text-muted-foreground"
                  >
                    {{ formatTargetLabel(target) }}
                  </span>
                  <span
                    v-if="secondaryTargets(item).length > 3"
                    class="font-mono text-[11px] text-muted-foreground"
                  >
                    +{{ secondaryTargets(item).length - 3 }}
                  </span>
                </div>
              </TableCell>
              <TableCell class="font-mono text-xs text-muted-foreground">
                {{ item.ip || '—' }}
              </TableCell>
              <TableCell class="pr-5 text-right text-xs">
                <span class="inline-flex items-center justify-end gap-1.5">
                  <span :class="`size-1.5 rounded-full ${getOutcomeDotClass(item.outcome)}`" />
                  <span :class="getOutcomeTextClass(item.outcome)">
                    {{ getOutcomeLabel(item.outcome) }}
                  </span>
                </span>
              </TableCell>
            </TableRow>
          </template>
        </TableBody>
      </Table>
    </div>

    <div
      v-if="total > pageSize"
      class="flex shrink-0 items-center justify-between border-t border-[var(--hairline)] px-5 py-2.5 text-xs text-muted-foreground"
    >
      <span class="tabular-nums">共 {{ total }} 条</span>
      <div class="flex items-center gap-1.5">
        <Button
          variant="outline"
          size="sm"
          class="h-7 px-2.5 text-xs"
          :disabled="page <= 1 || loading"
          @click="goToPage(page - 1)"
        >
          上一页
        </Button>
        <span class="min-w-12 text-center tabular-nums">
          {{ page }} / {{ maxPage }}
        </span>
        <Button
          variant="outline"
          size="sm"
          class="h-7 px-2.5 text-xs"
          :disabled="page >= maxPage || loading"
          @click="goToPage(page + 1)"
        >
          下一页
        </Button>
      </div>
    </div>

    <Dialog v-model:open="detailOpen">
      <DialogContent class="flex max-h-[85vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-xl">
        <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4 pr-12 text-left">
          <DialogTitle class="flex items-center gap-2 text-base font-semibold">
            <span
              v-if="detailRecord"
              :class="`inline-flex shrink-0 items-center rounded border px-1.5 py-0.5 text-[11px] font-medium leading-none ${getOperationTagClass(detailRecord.operationType)}`"
            >
              {{ getOperationLabel(detailRecord.operationType) }}
            </span>
            <span class="break-all text-sm font-medium text-foreground">
              {{ detailRecord?.summary || detailRecord?.eventType || '变更详情' }}
            </span>
          </DialogTitle>
          <DialogDescription class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
            <span v-if="detailRecord?.eventType" class="font-mono text-muted-foreground">
              {{ detailRecord.eventType }}
            </span>
            <span v-if="detailRecord?.createdAt" class="font-mono tabular-nums text-muted-foreground">
              {{ detailRecord.createdAt }}
            </span>
          </DialogDescription>
        </DialogHeader>

        <div v-if="detailRecord" class="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-5">
          <dl class="grid grid-cols-[80px_1fr] gap-x-4 gap-y-2.5 text-sm">
            <dt class="text-xs text-muted-foreground">操作人</dt>
            <dd class="font-medium text-foreground">{{ detailRecord.actorName || '系统' }}</dd>

            <dt class="text-xs text-muted-foreground">资源域</dt>
            <dd class="text-xs text-foreground">{{ getResourceLabel(detailRecord.resourceType) }}</dd>

            <dt class="text-xs text-muted-foreground">来源 IP</dt>
            <dd class="font-mono text-xs tabular-nums text-foreground">{{ detailRecord.ip || '—' }}</dd>

            <dt class="text-xs text-muted-foreground">链路 ID</dt>
            <dd class="flex min-w-0 items-center gap-1.5">
              <span class="truncate font-mono text-xs text-foreground" :title="detailRecord.traceId">
                {{ detailRecord.traceId || '—' }}
              </span>
              <Button
                v-if="detailRecord.traceId"
                variant="ghost"
                size="icon"
                class="size-6 shrink-0 text-muted-foreground hover:text-foreground"
                aria-label="复制链路 ID"
                @click="handleCopyTraceId(detailRecord.traceId)"
              >
                <Copy class="size-3.5" />
              </Button>
            </dd>
          </dl>

          <div v-if="detailRecord.targets.length > 0" class="space-y-2">
            <h3 class="text-xs font-medium text-muted-foreground">关联对象</h3>
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="target in detailRecord.targets"
                :key="`${target.type}:${target.id}`"
                class="inline-flex items-center gap-1.5 rounded-md border border-[var(--hairline)] bg-muted/40 px-2.5 py-1 text-xs text-foreground"
              >
                <span>{{ formatTargetLabel(target) }}</span>
                <span class="font-mono text-[11px] text-muted-foreground">#{{ target.id }}</span>
              </span>
            </div>
          </div>

          <div v-if="detailRecord.representation" class="space-y-1.5">
            <div class="flex items-center justify-between">
              <h3 class="text-xs font-medium text-muted-foreground">变更内容</h3>
              <span v-if="detailLoading" class="text-[11px] text-muted-foreground">同步详情中...</span>
            </div>
            <pre class="max-h-80 overflow-auto rounded-lg border border-[var(--hairline)] bg-muted/40 p-3 font-mono text-xs leading-relaxed text-foreground">{{ JSON.stringify(detailRecord.representation, null, 2) }}</pre>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
