<script setup lang="ts">
import { computed, ref, watch } from "vue";
import {
  CircleAlert,
  Copy,
  Ellipsis,
  KeyRound,
  Pencil,
  Plus,
  RefreshCw,
  Trash2,
  Zap,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  CAPABILITY_CATEGORY,
  CAPABILITY_STATUS,
  DeleteIntegration,
  DeleteIntegrationCapability,
  DisableIntegration,
  DisableIntegrationCapability,
  EnableIntegration,
  EnableIntegrationCapability,
  GetIntegration,
  GetIntegrationUsageSummary,
  GetIntegrationUsageTrend,
  INTEGRATION_STATUS,
  TestIntegration,
  type Integration,
  type IntegrationCapability,
  type UsageMetrics,
  type UsageSummary,
} from "@cool/api/mindcore/v1/integration";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cool/ui/components/ui/alert-dialog";
import { Badge } from "@cool/ui/components/ui/badge";
import { Button } from "@cool/ui/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@cool/ui/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@cool/ui/components/ui/dropdown-menu";
import { ScrollArea } from "@cool/ui/components/ui/scroll-area";
import { Skeleton } from "@cool/ui/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@cool/ui/components/ui/tabs";
import CapabilityDialog from "./CapabilityDialog.vue";
import ServiceCatalogDialog from "./ServiceCatalogDialog.vue";
import { formatBillingDeclaration } from "./billing";

const props = defineProps<{
  open: boolean;
  integrationId?: string | null;
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  edit: [integration: Integration];
  changed: [];
  deleted: [];
}>();

const loading = ref(false);
const actionLoading = ref(false);
const integration = ref<Integration | null>(null);
const activeTab = ref("overview");
const capabilityDialogOpen = ref(false);
const editingCapability = ref<IntegrationCapability | null>(null);
const deleteIntegrationOpen = ref(false);
const deletingCapability = ref<IntegrationCapability | null>(null);
const discoverOpen = ref(false);
const usageLoading = ref(false);
const usageRange = ref<1 | 7 | 30>(1);
const usage = ref<UsageSummary | null>(null);
const usageTrend = ref<Array<{ bucket_start: string; metrics: UsageMetrics }>>([]);
const trendMax = computed(() =>
  Math.max(...usageTrend.value.map((item) => Number(item.metrics.request_count || 0)), 1)
);
const usedCapabilityUsage = computed(() =>
  (usage.value?.capabilities || []).filter((item) => Number(item.metrics.request_count || 0) > 0)
);

const isActive = computed(() => integration.value?.status === INTEGRATION_STATUS.ACTIVE);
const capabilities = computed(() => integration.value?.capabilities || []);

function tokenLimit(value?: number) {
  if (!value) return "";
  if (value >= 1024 && value < 1_000_000 && value % 1024 === 0) return `${value / 1024}K`;
  if (value >= 1_000_000) return `${Number((value / 1_000_000).toFixed(2))}M`;
  if (value >= 1_000) return `${Number((value / 1_000).toFixed(1))}K`;
  return String(value);
}

watch(
  [() => props.open, () => props.integrationId],
  ([open, id]) => {
    if (open && id) void load();
    if (!open) {
      integration.value = null;
      activeTab.value = "overview";
    }
  },
  { immediate: true }
);

watch(activeTab, (tab) => {
  if (tab === "usage") void loadUsage();
});
watch(usageRange, () => {
  if (activeTab.value === "usage") void loadUsage();
});

async function load() {
  if (!props.integrationId) return;
  loading.value = true;
  try {
    integration.value = await GetIntegration(props.integrationId);
    if (activeTab.value === "usage") await loadUsage();
  } finally {
    loading.value = false;
  }
}

async function loadUsage() {
  if (!integration.value) return;
  usageLoading.value = true;
  try {
    const end = new Date();
    const start = new Date(end);
    start.setHours(0, 0, 0, 0);
    if (usageRange.value > 1) start.setDate(start.getDate() - usageRange.value + 1);
    const range = {
      integration_id: integration.value.id,
      start_at: start.toISOString(),
      end_at: end.toISOString(),
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    };
    const [summary, trend] = await Promise.all([
      GetIntegrationUsageSummary(range),
      GetIntegrationUsageTrend({
        ...range,
        granularity: usageRange.value === 1 ? "USAGE_GRANULARITY_HOUR" : "USAGE_GRANULARITY_DAY",
      }),
    ]);
    usage.value = summary;
    usageTrend.value = trend.items || [];
  } finally {
    usageLoading.value = false;
  }
}

async function testConnection() {
  if (!integration.value) return;
  actionLoading.value = true;
  try {
    const result = await TestIntegration(integration.value.id);
    if (result.success) {
      toast.success(`连接正常 · ${result.latency_ms} ms`);
    } else {
      toast.error(result.message || "连接测试失败");
    }
    await load();
    emit("changed");
  } finally {
    actionLoading.value = false;
  }
}

async function toggleIntegration() {
  if (!integration.value) return;
  actionLoading.value = true;
  try {
    integration.value = isActive.value
      ? await DisableIntegration(integration.value.id)
      : await EnableIntegration(integration.value.id);
    toast.success(isActive.value ? "集成已启用" : "集成已停用");
    emit("changed");
  } finally {
    actionLoading.value = false;
  }
}

function openCapabilityDialog(item: IntegrationCapability) {
  editingCapability.value = item;
  capabilityDialogOpen.value = true;
}

async function toggleCapability(item: IntegrationCapability) {
  if (item.status === CAPABILITY_STATUS.ACTIVE) await DisableIntegrationCapability(item.id);
  else await EnableIntegrationCapability(item.id);
  toast.success(item.status === CAPABILITY_STATUS.ACTIVE ? "服务已停用" : "服务已启用");
  await load();
  emit("changed");
}

async function confirmDeleteCapability() {
  if (!deletingCapability.value) return;
  await DeleteIntegrationCapability(deletingCapability.value.id);
  toast.success("服务已删除");
  deletingCapability.value = null;
  await load();
  emit("changed");
}

async function confirmDeleteIntegration() {
  if (!integration.value) return;
  await DeleteIntegration(integration.value.id);
  toast.success("集成已删除");
  deleteIntegrationOpen.value = false;
  emit("update:open", false);
  emit("deleted");
}

async function copyEndpoint() {
  if (!integration.value?.endpoint) return;
  await navigator.clipboard.writeText(integration.value.endpoint);
  toast.success("服务地址已复制");
}

function categoryLabel(category: string) {
  if (category === CAPABILITY_CATEGORY.MODEL) return "模型";
  if (category === CAPABILITY_CATEGORY.PROCESSOR) return "工具";
  if (category === CAPABILITY_CATEGORY.GENERATION) return "生成";
  return category;
}

function typeLabel(type: string) {
  return (
    (
      {
        chat: "对话",
        embedding: "向量",
        rerank: "重排",
        asr: "ASR",
        audio_event: "音频事件",
        tts: "TTS",
        ocr: "OCR",
        document_parse: "文档解析",
        web_search: "搜索",
        image_generation: "生图",
        video_generation: "视频生成",
      } as Record<string, string>
    )[type] || type
  );
}

function statusLabel(status?: string) {
  if (status?.endsWith("ACTIVE")) return "启动";
  if (status?.endsWith("DISABLED")) return "停用";
  if (status?.endsWith("ERROR")) return "异常";
  return "未启动";
}

function healthLabel(health?: string) {
  if (health?.endsWith("HEALTHY")) return "正常";
  if (health?.endsWith("UNHEALTHY")) return "异常";
  return "未验证";
}

function formatDate(value?: string) {
  if (!value) return "—";
  return new Intl.DateTimeFormat("zh-CN", { dateStyle: "medium", timeStyle: "short" }).format(
    new Date(value)
  );
}

function metricNumber(value: string | number | undefined) {
  return new Intl.NumberFormat("zh-CN", {
    notation: Number(value || 0) > 99999 ? "compact" : "standard",
  }).format(Number(value || 0));
}

function duration(value: string | number | undefined) {
  const ms = Number(value || 0);
  if (ms >= 60_000) return `${(ms / 60_000).toFixed(1)} 分钟`;
  if (ms >= 1000) return `${(ms / 1000).toFixed(1)} 秒`;
  return `${ms} ms`;
}

function primaryUsage(item: { capability_type: string; metrics: UsageMetrics }) {
  const metrics = item.metrics;
  if (item.capability_type === "image_generation")
    return `${metricNumber(metrics.image_count)} 张图片`;
  if (item.capability_type === "video_generation")
    return `${metricNumber(metrics.video_count)} 个视频`;
  if (item.capability_type === "asr" || item.capability_type === "tts")
    return duration(metrics.audio_duration_ms);
  if (item.capability_type === "ocr" || item.capability_type === "document_parse")
    return `${metricNumber(metrics.document_page_count)} 页`;
  if (item.capability_type === "web_search") return `${metricNumber(metrics.request_count)} 次搜索`;
  return `${metricNumber(metrics.total_tokens)} tokens`;
}

function secondaryUsage(item: { capability_type: string; metrics: UsageMetrics }) {
  const metrics = item.metrics;
  if (["chat", "embedding", "rerank"].includes(item.capability_type)) {
    return `输入 ${metricNumber(metrics.input_tokens)} · 输出 ${metricNumber(
      metrics.output_tokens
    )}`;
  }
  if (item.capability_type === "tts") return `${metricNumber(metrics.character_count)} 字符`;
  return "";
}

function formatCost(micros: string | number | undefined, currency?: string) {
  const value = Number(micros || 0) / 1_000_000;
  if (!value) return "";
  return new Intl.NumberFormat("zh-CN", {
    style: currency ? "currency" : "decimal",
    currency: currency || undefined,
    maximumFractionDigits: 4,
  }).format(value);
}

function trendLabel(value: string) {
  const date = new Date(value);
  return usageRange.value === 1
    ? new Intl.DateTimeFormat("zh-CN", { hour: "2-digit", minute: "2-digit" }).format(date)
    : new Intl.DateTimeFormat("zh-CN", { month: "numeric", day: "numeric" }).format(date);
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      class="flex h-[calc(100vh-2rem)] max-h-[800px] w-[calc(100vw-2rem)] flex-col gap-0 overflow-hidden p-0 sm:h-[88vh] sm:max-w-5xl"
    >
      <DialogHeader class="border-b border-[var(--hairline)] px-6 py-5 text-left">
        <div v-if="loading" class="flex flex-col gap-2">
          <Skeleton class="h-6 w-48" />
          <Skeleton class="h-4 w-72" />
        </div>
        <template v-else-if="integration">
          <div class="flex items-start justify-between gap-4 pr-8">
            <div class="min-w-0">
              <div class="mb-2 flex flex-wrap items-center gap-2">
                <DialogTitle class="truncate">{{ integration.name }}</DialogTitle>
                <Badge variant="outline">{{ statusLabel(integration.status) }}</Badge>
                <Badge variant="secondary">{{ healthLabel(integration.health) }}</Badge>
              </div>
              <DialogDescription>{{
                integration.description || `${integration.provider_key} 集成连接`
              }}</DialogDescription>
            </div>
            <div class="flex shrink-0 gap-2">
              <Button variant="outline" size="sm" :disabled="actionLoading" @click="testConnection">
                <RefreshCw data-icon="inline-start" :class="actionLoading && 'animate-spin'" />
                测试
              </Button>
              <Button
                size="sm"
                :variant="isActive ? 'outline' : 'default'"
                :disabled="actionLoading"
                @click="toggleIntegration"
              >
                {{ isActive ? "停用" : "启用" }}
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger as-child
                  ><Button variant="ghost" size="icon-sm"><Ellipsis /></Button
                ></DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem @click="emit('edit', integration)"
                    ><Pencil />编辑连接</DropdownMenuItem
                  >
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    class="text-destructive focus:text-destructive"
                    @click="deleteIntegrationOpen = true"
                    ><Trash2 />删除集成</DropdownMenuItem
                  >
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>
        </template>
      </DialogHeader>

      <Tabs v-if="integration" v-model="activeTab" class="flex min-h-0 flex-1 flex-col">
        <div class="border-b border-[var(--hairline)] px-6">
          <TabsList class="-mb-px h-10 justify-start gap-6 rounded-none bg-transparent p-0">
            <TabsTrigger
              value="overview"
              class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
            >
              概览
            </TabsTrigger>
            <TabsTrigger
              value="capabilities"
              class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
            >
              服务 {{ capabilities.length }}
            </TabsTrigger>
            <TabsTrigger
              value="usage"
              class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
            >
              调用统计
            </TabsTrigger>
          </TabsList>
        </div>

        <ScrollArea class="min-h-0 flex-1">
          <TabsContent value="overview" class="m-0 flex flex-col gap-6 p-6">
            <section class="rounded-2xl border border-[var(--hairline)] bg-canvas/45">
              <div class="border-b border-[var(--hairline)] px-4 py-3 text-sm font-semibold text-foreground">连接信息</div>
              <dl class="divide-y divide-[var(--hairline)] text-sm">
                <div class="grid gap-2 px-4 py-3 sm:grid-cols-[160px_1fr]">
                  <dt class="text-muted-foreground">服务商</dt>
                  <dd>{{ integration.provider_key }}</dd>
                </div>
                <div class="grid gap-2 px-4 py-3 sm:grid-cols-[160px_1fr]">
                  <dt class="text-muted-foreground">服务地址</dt>
                  <dd class="flex min-w-0 items-center gap-2">
                    <span class="truncate font-mono text-xs">{{ integration.endpoint }}</span
                    ><Button variant="ghost" size="icon-sm" @click="copyEndpoint"><Copy /></Button>
                  </dd>
                </div>
                <div class="grid gap-2 px-4 py-3 sm:grid-cols-[160px_1fr]">
                  <dt class="text-muted-foreground">最近验证</dt>
                  <dd>{{ formatDate(integration.last_test_at) }}</dd>
                </div>
              </dl>
            </section>

            <section class="rounded-lg border border-border bg-card">
              <div
                class="flex items-center gap-2 border-b border-border px-4 py-3 text-sm font-medium"
              >
                <KeyRound class="size-4" />访问凭据
              </div>
              <div class="flex items-center justify-between gap-4 px-4 py-4">
                <div>
                  <div class="font-medium">{{ integration.credential?.name || "未配置凭据" }}</div>
                  <p v-if="integration.credential" class="mt-1 text-xs text-muted-foreground">
                    {{ integration.credential.display_hint || "已保存" }} ·
                    {{ integration.credential.status }}
                  </p>
                </div>
                <Badge variant="outline">{{
                  integration.credential?.credential_type || "无凭据"
                }}</Badge>
              </div>
            </section>

            <section
              v-if="integration.last_error_message"
              class="rounded-lg border border-destructive/30 bg-destructive/5 p-4"
            >
              <div class="flex items-start gap-3">
                <CircleAlert class="mt-0.5 size-4 text-destructive" />
                <div>
                  <div class="text-sm font-medium text-destructive">
                    {{ integration.last_error_code || "连接异常" }}
                  </div>
                  <p class="mt-1 text-sm text-muted-foreground">
                    {{ integration.last_error_message }}
                  </p>
                </div>
              </div>
            </section>
          </TabsContent>

          <TabsContent value="capabilities" class="m-0 p-6">
            <div class="mb-4 flex items-center justify-between gap-3">
              <div>
                <h3 class="text-sm font-medium">可用服务</h3>
                <p class="mt-1 text-xs text-muted-foreground">
                  模型、工具和生成服务在这里统一配置。
                </p>
              </div>
              <div class="flex gap-2">
                <Button size="sm" @click="discoverOpen = true"><Plus />添加服务</Button>
              </div>
            </div>
            <div v-if="capabilities.length" class="grid gap-3 sm:grid-cols-2">
              <div
                v-for="item in capabilities"
                :key="item.id"
                class="rounded-lg border border-border bg-card p-4"
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <div class="truncate font-medium">{{ item.name }}</div>
                    <div class="mt-1 truncate font-mono text-xs text-muted-foreground">
                      {{ item.external_id }}
                    </div>
                  </div>
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button variant="ghost" size="icon-sm"><Ellipsis /></Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem @click="openCapabilityDialog(item)"
                        ><Pencil />编辑</DropdownMenuItem
                      >
                      <DropdownMenuItem @click="toggleCapability(item)">
                        <Zap />{{ item.status === CAPABILITY_STATUS.ACTIVE ? "停用" : "启用" }}
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        class="text-destructive focus:text-destructive"
                        @click="deletingCapability = item"
                      >
                        <Trash2 />删除
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
                <div class="mt-3 flex flex-wrap items-center gap-1.5">
                  <Badge variant="secondary">{{ categoryLabel(item.category) }}</Badge>
                  <Badge variant="outline">{{ typeLabel(item.capability_type) }}</Badge>
                  <Badge
                    :variant="item.status === CAPABILITY_STATUS.ACTIVE ? 'default' : 'secondary'"
                  >
                    {{ statusLabel(item.status) }}
                  </Badge>
                </div>
                <div class="mt-3 grid grid-cols-2 gap-x-4 gap-y-2 text-xs text-muted-foreground">
                  <span v-if="item.context_window">
                    {{ item.capability_type === "ocr" ? "最大输入" : "上下文" }}
                    {{ tokenLimit(item.context_window) }}
                  </span>
                  <span v-if="item.max_output_tokens">
                    {{ item.capability_type === "ocr" ? "最大输出" : "输出" }}
                    {{ tokenLimit(item.max_output_tokens) }}
                  </span>
                  <span v-if="item.dimensions">{{ metricNumber(item.dimensions) }} 维</span>
                  <span>{{
                    item.execution_mode.endsWith("ASYNC")
                      ? "异步"
                      : item.execution_mode.endsWith("STREAMING")
                      ? "流式"
                      : "同步"
                  }}</span>
                </div>
                <div
                  v-if="formatBillingDeclaration(item)"
                  class="mt-3 border-t border-border pt-3 text-xs text-muted-foreground"
                >
                  计费：<span class="text-foreground">{{ formatBillingDeclaration(item) }}</span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="rounded-lg border border-dashed border-border py-12 text-center text-sm text-muted-foreground"
            >
              尚未添加服务
            </div>
          </TabsContent>

          <TabsContent value="usage" class="m-0 flex flex-col gap-5 p-6">
            <div class="flex items-center justify-between gap-3">
              <div>
                <h3 class="text-sm font-medium">真实上游调用</h3>
                <p class="mt-1 text-xs text-muted-foreground">
                  按每次服务调用记录，失败请求也计入次数。
                </p>
              </div>
              <div class="flex rounded-md border border-border p-0.5">
                <Button
                  v-for="range in [1, 7, 30] as const"
                  :key="range"
                  size="sm"
                  :variant="usageRange === range ? 'secondary' : 'ghost'"
                  class="h-7"
                  @click="usageRange = range"
                  >{{ range === 1 ? "今天" : `近 ${range} 天` }}</Button
                >
              </div>
            </div>
            <div v-if="usageLoading" class="flex flex-col gap-3">
              <Skeleton class="h-16 w-full" /><Skeleton class="h-48 w-full" />
            </div>
            <template v-else>
              <div
                class="flex flex-wrap items-center gap-x-8 gap-y-3 rounded-lg border border-border bg-muted/30 px-4 py-3 text-sm"
              >
                <span
                  ><span class="text-muted-foreground">调用</span>
                  <strong class="ml-1">{{ metricNumber(usage?.total.request_count) }}</strong></span
                >
                <span
                  ><span class="text-muted-foreground">Token</span>
                  <strong class="ml-1">{{ metricNumber(usage?.total.total_tokens) }}</strong></span
                >
                <span v-if="Number(usage?.total.image_count || 0)"
                  ><span class="text-muted-foreground">图片</span>
                  <strong class="ml-1">{{ metricNumber(usage?.total.image_count) }}</strong></span
                >
                <span v-if="Number(usage?.total.video_count || 0)"
                  ><span class="text-muted-foreground">视频</span>
                  <strong class="ml-1">{{ metricNumber(usage?.total.video_count) }}</strong></span
                >
                <span v-if="Number(usage?.total.audio_duration_ms || 0)"
                  ><span class="text-muted-foreground">音频</span>
                  <strong class="ml-1">{{ duration(usage?.total.audio_duration_ms) }}</strong></span
                >
                <span v-if="Number(usage?.total.document_page_count || 0)"
                  ><span class="text-muted-foreground">文档</span>
                  <strong class="ml-1"
                    >{{ metricNumber(usage?.total.document_page_count) }} 页</strong
                  ></span
                >
                <span
                  ><span class="text-muted-foreground">成功率</span>
                  <strong class="ml-1">{{
                    Number(usage?.total.request_count || 0)
                      ? `${Math.round(
                          (Number(usage?.total.success_count || 0) /
                            Number(usage?.total.request_count || 1)) *
                            100
                        )}%`
                      : "—"
                  }}</strong></span
                >
                <span
                  ><span class="text-muted-foreground">平均耗时</span>
                  <strong class="ml-1">{{
                    duration(usage?.total.average_duration_ms)
                  }}</strong></span
                >
                <span v-if="Number(usage?.total.total_cost_micros || 0)"
                  ><span class="text-muted-foreground">费用</span>
                  <strong class="ml-1">{{
                    formatCost(usage?.total.total_cost_micros, usage?.total.currency)
                  }}</strong></span
                >
              </div>
              <div v-if="usageTrend.length" class="rounded-lg border border-border px-4 py-3">
                <div class="mb-3 flex items-center justify-between">
                  <h3 class="text-sm font-medium">调用趋势</h3>
                  <span class="text-xs text-muted-foreground">按时间桶统计调用次数</span>
                </div>
                <div class="flex h-28 items-end gap-1.5 overflow-x-auto">
                  <div
                    v-for="point in usageTrend"
                    :key="point.bucket_start"
                    class="flex h-full min-w-8 flex-1 flex-col items-center justify-end gap-1"
                  >
                    <span class="text-[10px] tabular-nums text-muted-foreground">
                      {{ metricNumber(point.metrics.request_count) }}
                    </span>
                    <div
                      class="w-full rounded-t-sm bg-primary/70"
                      :style="{
                        height: `${Math.max(
                          8,
                          Math.round((Number(point.metrics.request_count || 0) / trendMax) * 100)
                        )}%`,
                      }"
                    />
                    <span class="whitespace-nowrap text-[10px] text-muted-foreground">
                      {{ trendLabel(point.bucket_start) }}
                    </span>
                  </div>
                </div>
              </div>
              <div class="overflow-hidden rounded-lg border border-border">
                <Table
                  ><TableHeader
                    ><TableRow
                      ><TableHead>服务</TableHead><TableHead>主要消耗</TableHead
                      ><TableHead>调用次数</TableHead><TableHead>成功 / 失败</TableHead
                      ><TableHead>平均耗时</TableHead></TableRow
                    ></TableHeader
                  ><TableBody
                    ><TableRow v-if="!usedCapabilityUsage.length"
                      ><TableCell colspan="5" class="h-32 text-center text-muted-foreground"
                        >当前时间范围暂无调用</TableCell
                      ></TableRow
                    ><TableRow v-for="item in usedCapabilityUsage" :key="item.capability_id"
                      ><TableCell
                        ><div class="font-medium">{{ item.capability_name }}</div>
                        <div class="mt-1 text-xs text-muted-foreground">
                          {{ typeLabel(item.capability_type) }}
                        </div></TableCell
                      ><TableCell
                        ><div class="font-medium">{{ primaryUsage(item) }}</div>
                        <div v-if="secondaryUsage(item)" class="mt-1 text-xs text-muted-foreground">
                          {{ secondaryUsage(item) }}
                        </div></TableCell
                      ><TableCell>{{ metricNumber(item.metrics.request_count) }}</TableCell
                      ><TableCell
                        ><span class="text-emerald-600">{{
                          metricNumber(item.metrics.success_count)
                        }}</span
                        ><span class="mx-1 text-muted-foreground">/</span
                        ><span class="text-destructive">{{
                          metricNumber(item.metrics.failure_count)
                        }}</span></TableCell
                      ><TableCell>{{
                        duration(item.metrics.average_duration_ms)
                      }}</TableCell></TableRow
                    ></TableBody
                  ></Table
                >
              </div>
            </template>
          </TabsContent>
        </ScrollArea>
      </Tabs>
    </DialogContent>
  </Dialog>

  <CapabilityDialog
    v-if="integration"
    v-model:open="capabilityDialogOpen"
    :integration-id="integration.id"
    :capability="editingCapability"
    @saved="
      load();
      emit('changed');
    "
  />

  <ServiceCatalogDialog
    v-if="integration"
    v-model:open="discoverOpen"
    :integration-id="integration.id"
    :provider-key="integration.provider_key"
    :existing="capabilities"
    @imported="
      load();
      emit('changed');
    "
  />

  <AlertDialog
    :open="Boolean(deletingCapability)"
    @update:open="!$event && (deletingCapability = null)"
    ><AlertDialogContent
      ><AlertDialogHeader
        ><AlertDialogTitle>删除服务？</AlertDialogTitle
        ><AlertDialogDescription
          >删除后 Agent
          或工作流将无法再选择此服务。已被引用时后端会拒绝删除。</AlertDialogDescription
        ></AlertDialogHeader
      ><AlertDialogFooter
        ><AlertDialogCancel>取消</AlertDialogCancel
        ><AlertDialogAction
          class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
          @click="confirmDeleteCapability"
          >删除</AlertDialogAction
        ></AlertDialogFooter
      ></AlertDialogContent
    ></AlertDialog
  >

  <AlertDialog v-model:open="deleteIntegrationOpen"
    ><AlertDialogContent
      ><AlertDialogHeader
        ><AlertDialogTitle>删除整个集成？</AlertDialogTitle
        ><AlertDialogDescription
          >连接和服务配置会被删除，历史调用统计继续保留用于审计。此操作无法在界面中撤销。</AlertDialogDescription
        ></AlertDialogHeader
      ><AlertDialogFooter
        ><AlertDialogCancel>取消</AlertDialogCancel
        ><AlertDialogAction
          class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
          @click="confirmDeleteIntegration"
          >确认删除</AlertDialogAction
        ></AlertDialogFooter
      ></AlertDialogContent
    ></AlertDialog
  >
</template>
