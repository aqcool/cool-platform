<template>
  <div class="flex h-full flex-col gap-4">
    <div class="flex shrink-0 items-center justify-between">
      <div class="flex items-center gap-3">
        <h1 class="text-xl font-semibold tracking-tight text-foreground">
          {{ data.summary || (data.id ? `审计事件 #${data.id}` : '审计事件详情') }}
        </h1>
        <span
          v-if="data.operationType"
          :class="`inline-flex items-center rounded border px-1.5 py-0.5 text-[11px] font-medium leading-none ${getOperationTagClass(data.operationType)}`"
        >
          {{ getOperationLabel(data.operationType) }}
        </span>
      </div>
      <Button
        variant="outline"
        size="sm"
        class="h-8 gap-1.5 text-xs"
        @click="goBackOrToPage(router, { path: '/audit/index' })"
      >
        <ArrowLeft class="size-3.5" />
        返回审计日志
      </Button>
    </div>

    <div v-if="loading" class="flex items-center justify-center rounded-xl border border-[var(--hairline)] bg-surface py-16">
      <Spinner class="size-6" />
      <span class="ml-2 text-sm text-muted-foreground">正在加载...</span>
    </div>

    <div v-else class="min-h-0 flex-1 space-y-4 overflow-y-auto pb-4">
      <section class="rounded-xl border border-[var(--hairline)] bg-surface p-5">
        <h2 class="mb-4 text-sm font-medium text-foreground">事件概览</h2>
        <dl class="grid grid-cols-1 gap-x-6 gap-y-3 text-sm md:grid-cols-3">
          <div>
            <dt class="text-xs text-muted-foreground">事件类型</dt>
            <dd class="mt-1 font-mono text-xs text-foreground">{{ data.eventType || '--' }}</dd>
          </div>
          <div>
            <dt class="text-xs text-muted-foreground">资源域</dt>
            <dd class="mt-1 text-xs text-foreground">{{ getResourceLabel(data.resourceType) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-muted-foreground">结果</dt>
            <dd class="mt-1 inline-flex items-center gap-1.5 text-xs">
              <span :class="`size-1.5 rounded-full ${getOutcomeDotClass(data.outcome)}`" />
              <span :class="getOutcomeTextClass(data.outcome)">{{ getOutcomeLabel(data.outcome) }}</span>
            </dd>
          </div>
          <div>
            <dt class="text-xs text-muted-foreground">操作人</dt>
            <dd class="mt-1 text-sm text-foreground">{{ data.actorName || '系统' }}</dd>
          </div>
          <div>
            <dt class="text-xs text-muted-foreground">来源 IP</dt>
            <dd class="mt-1 font-mono text-xs tabular-nums text-foreground">{{ data.ip || '--' }}</dd>
          </div>
          <div>
            <dt class="text-xs text-muted-foreground">发生时间</dt>
            <dd class="mt-1 font-mono text-xs tabular-nums text-foreground">{{ data.createdAt || '--' }}</dd>
          </div>
          <div class="md:col-span-3">
            <dt class="text-xs text-muted-foreground">链路 ID</dt>
            <dd class="mt-1 break-all font-mono text-xs text-foreground">{{ data.traceId || '--' }}</dd>
          </div>
          <div class="md:col-span-3">
            <dt class="text-xs text-muted-foreground">User-Agent</dt>
            <dd class="mt-1 break-all font-mono text-xs text-muted-foreground">{{ data.userAgent || '--' }}</dd>
          </div>
        </dl>
      </section>

      <section v-if="data.targets.length > 0" class="rounded-xl border border-[var(--hairline)] bg-surface p-5">
        <h2 class="mb-3 text-sm font-medium text-foreground">关联对象</h2>
        <div class="flex flex-wrap gap-2">
          <span
            v-for="target in data.targets"
            :key="`${target.type}:${target.id}`"
            class="inline-flex items-center gap-1.5 rounded-md border border-[var(--hairline)] bg-muted/40 px-2.5 py-1 text-xs text-foreground"
          >
            <span>{{ formatTargetLabel(target) }}</span>
            <span class="font-mono text-[11px] text-muted-foreground">#{{ target.id }}</span>
          </span>
        </div>
      </section>

      <section v-if="data.representation" class="rounded-xl border border-[var(--hairline)] bg-surface p-5">
        <h2 class="mb-3 text-sm font-medium text-foreground">变更内容</h2>
        <pre class="overflow-auto rounded-lg border border-[var(--hairline)] bg-muted/40 p-3 font-mono text-xs leading-relaxed text-foreground">{{ JSON.stringify(data.representation, null, 2) }}</pre>
      </section>

      <section class="rounded-xl border border-[var(--hairline)] bg-surface p-5">
        <h2 class="mb-3 text-sm font-medium text-foreground">原始事件数据</h2>
        <pre class="overflow-auto rounded-lg border border-[var(--hairline)] bg-muted/40 p-3 font-mono text-xs leading-relaxed text-foreground">{{ JSON.stringify(data.raw || data, null, 2) }}</pre>
      </section>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { ArrowLeft } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { normalizeAdminEvent, View } from '@cool/api/polaris/v1/log';
import { goBackOrToPage } from '@cool/shared/utils/urlUtils';
import { Button } from '@cool/ui/components/ui/button';
import { Spinner } from '@cool/ui/components/ui/spinner';
import {
  formatTargetLabel,
  getOperationLabel,
  getOperationTagClass,
  getOutcomeDotClass,
  getOutcomeLabel,
  getOutcomeTextClass,
  getResourceLabel,
  State,
} from './model';

const router = useRouter();
const params = router.currentRoute.value.params;
const loading = ref(false);
const data = ref<State>(new State());

const getInfo = () => {
  loading.value = true;
  View({ id: String(params.id) })
    .then((res) => {
      const detail = res?.detail || (res as unknown as Record<string, any>) || {};
      data.value = Object.assign(new State(), normalizeAdminEvent(detail));
    })
    .finally(() => {
      loading.value = false;
    });
};

onMounted(() => {
  if (!params.id) {
    toast.error('日志 ID 不正确，请检查');
    return;
  }
  getInfo();
});
</script>
