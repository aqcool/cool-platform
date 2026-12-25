<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  Box,
  ChevronRight,
  CircleAlert,
  Copy,
  Ellipsis,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Server,
  Trash2,
  Zap,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  CAPABILITY_STATUS,
  DeleteIntegration,
  DeleteIntegrationCapability,
  DisableIntegration,
  DisableIntegrationCapability,
  DiscoverIntegrationCapabilities,
  EnableIntegration,
  EnableIntegrationCapability,
  GetIntegration,
  GetIntegrationUsageSummary,
  GetIntegrationUsageTrend,
  INTEGRATION_HEALTH,
  INTEGRATION_STATUS,
  ListIntegrationTemplates,
  TestIntegration,
  UpdateIntegration,
  UpdateIntegrationCapability,
  type FormSchemaField,
  type Integration,
  type IntegrationCapability,
  type IntegrationTemplate,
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
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@cool/ui/components/ui/dropdown-menu";
import { Input } from "@cool/ui/components/ui/input";
import { Label } from "@cool/ui/components/ui/label";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Skeleton } from "@cool/ui/components/ui/skeleton";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { Switch } from "@cool/ui/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@cool/ui/components/ui/table";
import { cn } from "@cool/ui/lib/utils";
import {
  getModelIcon,
  getProviderIcon,
  usesDarkModelIconBackground,
  usesDarkProviderIconBackground,
} from "@/views/mindcore/shared/model-icons";
import CapabilityDialog from "./components/CapabilityDialog.vue";
import ServiceCatalogDialog from "./components/ServiceCatalogDialog.vue";
import { formatBillingDeclaration, hasBillingDeclaration } from "./components/billing";

const DETAIL_TABS = [
  { key: "settings", label: "基本设置" },
  { key: "capabilities", label: "服务" },
  { key: "usage", label: "调用统计" },
] as const;

type DetailTabKey = (typeof DETAIL_TABS)[number]["key"];
const DETAIL_TAB_KEYS = new Set<string>(DETAIL_TABS.map((t) => t.key));

const route = useRoute();
const router = useRouter();
const integrationId = computed(() => String(route.params.id || ""));

const activeTab = computed<DetailTabKey>(() => {
  const queryTab = String(route.query.tab || "");
  return DETAIL_TAB_KEYS.has(queryTab) ? (queryTab as DetailTabKey) : "settings";
});

function setTab(key: DetailTabKey) {
  if (key === activeTab.value) return;
  void router.replace({ query: { ...route.query, tab: key } });
}

const loading = ref(true);
const saving = ref(false);
const syncing = ref(false);
const actionLoading = ref(false);
const integration = ref<Integration | null>(null);
const templates = ref<IntegrationTemplate[]>([]);
const capabilityDialogOpen = ref(false);
const editingCapability = ref<IntegrationCapability | null>(null);
const deleteIntegrationOpen = ref(false);
const deletingCapability = ref<IntegrationCapability | null>(null);
const discoverOpen = ref(false);
const usageLoading = ref(false);
const usageRange = ref<1 | 7 | 30>(1);
const usage = ref<UsageSummary | null>(null);
const usageTrend = ref<Array<{ bucket_start: string; metrics: UsageMetrics }>>([]);

const form = reactive({
  name: "",
  description: "",
  endpoint: "",
  config: {} as Record<string, unknown>,
  credential: {} as Record<string, unknown>,
});

const selectedTemplate = computed(() =>
  templates.value.find((item) => item.key === integration.value?.template_key) || null
);
const configFields = computed(() => selectedTemplate.value?.config_schema?.fields || []);
const endpointModeField = computed(() =>
  configFields.value.find((field) => field.name === "endpoint_mode")
);
const additionalConfigFields = computed(() =>
  configFields.value.filter((field) => field.name !== "endpoint_mode")
);
const credentialFields = computed(() => selectedTemplate.value?.credential_schema?.fields || []);
const hasCustomEndpoint = computed(
  () =>
    !selectedTemplate.value?.default_endpoint?.trim() ||
    String(form.config.endpoint_mode || "") === "custom"
);

const providerIconSrc = computed(() =>
  integration.value
    ? getProviderIcon(integration.value.provider_key, selectedTemplate.value?.icon || "")
    : ""
);
const providerDarkBg = computed(() =>
  integration.value
    ? usesDarkProviderIconBackground(
        integration.value.provider_key,
        selectedTemplate.value?.icon || ""
      )
    : false
);
const providerDisplayName = computed(
  () => selectedTemplate.value?.name || integration.value?.provider_key || ""
);

const trendMax = computed(() =>
  Math.max(...usageTrend.value.map((item) => Number(item.metrics.request_count || 0)), 1)
);
const usedCapabilityUsage = computed(() =>
  (usage.value?.capabilities || []).filter((item) => Number(item.metrics.request_count || 0) > 0)
);
const isActive = computed(() => integration.value?.status === INTEGRATION_STATUS.ACTIVE);
const capabilities = computed(() => integration.value?.capabilities || []);
const capabilityKeyword = ref("");
const capabilityTag = ref("all");

function supportsFeature(item: IntegrationCapability, feature: string) {
  return (item.features || []).includes(feature);
}

function supportsVision(item: IntegrationCapability) {
  return supportsFeature(item, "vision") || (item.input_modalities || []).includes("image");
}

function hasCapabilityDetails(item: IntegrationCapability) {
  return (
    item.external_id !== item.name ||
    Boolean(item.context_window) ||
    Boolean(item.max_output_tokens) ||
    hasBillingDeclaration(item)
  );
}

const availableCapabilityTags = computed(() => {
  const tags: Array<{ value: string; label: string }> = [{ value: "all", label: "全部" }];
  const seenTypes = new Set<string>();
  let hasVision = false;
  let hasReasoning = false;
  for (const item of capabilities.value) {
    if (item.capability_type && !seenTypes.has(item.capability_type)) {
      seenTypes.add(item.capability_type);
      tags.push({ value: `type:${item.capability_type}`, label: typeLabel(item.capability_type) });
    }
    if (item.capability_type === "chat" && item.metadata_available) {
      if (supportsVision(item)) hasVision = true;
      if (supportsFeature(item, "reasoning")) hasReasoning = true;
    }
  }
  if (hasVision) tags.push({ value: "feature:vision", label: "视觉" });
  if (hasReasoning) tags.push({ value: "feature:reasoning", label: "思考" });
  return tags;
});

const filteredCapabilities = computed(() => {
  const query = capabilityKeyword.value.trim().toLowerCase();
  const tag = capabilityTag.value;
  return capabilities.value.filter((item) => {
    if (tag.startsWith("type:") && item.capability_type !== tag.slice(5)) return false;
    if (
      tag === "feature:vision" &&
      !(item.capability_type === "chat" && item.metadata_available && supportsVision(item))
    ) {
      return false;
    }
    if (
      tag === "feature:reasoning" &&
      !(item.capability_type === "chat" && item.metadata_available && supportsFeature(item, "reasoning"))
    ) {
      return false;
    }
    if (!query) return true;
    return `${item.name} ${item.external_id} ${item.capability_type} ${typeLabel(item.capability_type)}`
      .toLowerCase()
      .includes(query);
  });
});

function goBack() {
  void router.push("/mindcore/integrations");
}

function hydrateForm(detail: Integration) {
  form.name = detail.name || "";
  form.description = detail.description || "";
  form.endpoint = detail.endpoint || "";
  form.config = { ...detail.config };
  form.credential = {};
}

function setConfigField(field: FormSchemaField, value: unknown) {
  form.config[field.name] = field.type === "number" && value !== "" ? Number(value) : value;
  if (field.name === "endpoint_mode") {
    const defaultEndpoint = selectedTemplate.value?.default_endpoint?.trim() || "";
    if (typeof value === "string" && value.includes("://")) form.endpoint = value;
    else if (value === "official") form.endpoint = defaultEndpoint;
    if (value === "custom" && form.endpoint.trim() === defaultEndpoint) form.endpoint = "";
  }
}

function setCredentialField(field: FormSchemaField, value: unknown) {
  form.credential[field.name] = value;
}

async function load() {
  if (!integrationId.value) return;
  loading.value = true;
  try {
    const [detail, templateResult] = await Promise.all([
      GetIntegration(integrationId.value),
      templates.value.length
        ? Promise.resolve({ items: templates.value })
        : ListIntegrationTemplates().catch(() => ({ items: [] })),
    ]);
    templates.value = templateResult.items || [];
    integration.value = detail;
    hydrateForm(detail);
    if (activeTab.value === "usage") await loadUsage();
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "加载集成详情失败");
  } finally {
    loading.value = false;
  }
}

async function saveSettings() {
  if (!integration.value) return;
  if (!form.name.trim()) {
    toast.error("请输入集成名称");
    return;
  }
  if (!form.endpoint.trim()) {
    toast.error("请输入服务地址");
    return;
  }
  const hasCredential = Object.values(form.credential).some((value) =>
    String(value || "").trim()
  );
  saving.value = true;
  try {
    const updated = await UpdateIntegration(integration.value.id, {
      name: form.name.trim(),
      description: form.description.trim(),
      endpoint: form.endpoint.trim(),
      config: form.config,
      credential: hasCredential ? { data: form.credential } : undefined,
    });
    integration.value = updated;
    hydrateForm(updated);
    toast.success("已保存");
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "保存失败");
  } finally {
    saving.value = false;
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
}

async function syncCapabilitiesMetadata() {
  if (!integration.value || !capabilities.value.length) return;
  syncing.value = true;
  try {
    const discovery = await DiscoverIntegrationCapabilities(integration.value.id);
    const catalogByKey = new Map(
      (discovery.items || []).map((item) => [
        `${item.category}:${item.capability_type}:${item.external_id}`,
        item,
      ])
    );
    const toUpdate = capabilities.value
      .map((existing) => ({
        existing,
        fresh: catalogByKey.get(
          `${existing.category}:${existing.capability_type}:${existing.external_id}`
        ),
      }))
      .filter(
        (pair): pair is { existing: IntegrationCapability; fresh: NonNullable<typeof pair.fresh> } =>
          Boolean(pair.fresh)
      );

    if (!toUpdate.length) {
      toast.info("未发现可同步的服务信息");
      return;
    }

    const batchSize = 10;
    for (let i = 0; i < toUpdate.length; i += batchSize) {
      const batch = toUpdate.slice(i, i + batchSize);
      await Promise.all(
        batch.map(({ existing, fresh }) =>
          UpdateIntegrationCapability(existing.id, {
            name: fresh.name,
            description: fresh.description,
            context_window: fresh.context_window,
            max_output_tokens: fresh.max_output_tokens,
            features: fresh.features || [],
            input_modalities: fresh.input_modalities || [],
            output_modalities: fresh.output_modalities || [],
            billing_rates: fresh.billing_rates || [],
            metadata_available: fresh.metadata_available,
          })
        )
      );
    }
    await load();
    toast.success(`已同步 ${toUpdate.length} 项服务信息`);
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "同步服务信息失败");
  } finally {
    syncing.value = false;
  }
}

async function confirmDeleteCapability() {
  if (!deletingCapability.value) return;
  await DeleteIntegrationCapability(deletingCapability.value.id);
  toast.success("服务已删除");
  deletingCapability.value = null;
  await load();
}

async function confirmDeleteIntegration() {
  if (!integration.value) return;
  await DeleteIntegration(integration.value.id);
  toast.success("集成已删除");
  deleteIntegrationOpen.value = false;
  goBack();
}

async function copyEndpoint() {
  if (!integration.value?.endpoint) return;
  await navigator.clipboard.writeText(integration.value.endpoint);
  toast.success("服务地址已复制");
}

function tokenLimit(value?: number) {
  if (!value) return "";
  if (value >= 1024 && value < 1_000_000 && value % 1024 === 0) return `${value / 1024}K`;
  if (value >= 1_000_000) return `${Number((value / 1_000_000).toFixed(2))}M`;
  if (value >= 1_000) return `${Number((value / 1_000).toFixed(1))}K`;
  return String(value);
}

function typeLabel(type: string) {
  return (
    (
      {
        chat: "对话",
        embedding: "向量",
        rerank: "重排",
        asr: "语音识别",
        audio_event: "音频事件",
        tts: "语音合成",
        ocr: "OCR",
        document_parse: "文档解析",
        web_search: "搜索",
        image_generation: "生图",
        video_generation: "视频",
      } as Record<string, string>
    )[type] || type
  );
}

function statusLabel(status?: string) {
  if (status?.endsWith("ACTIVE")) return "已启用";
  if (status?.endsWith("DISABLED")) return "已停用";
  if (status?.endsWith("ERROR")) return "异常";
  return "未启动";
}

function healthLabel(health?: string) {
  if (health === INTEGRATION_HEALTH.HEALTHY) return "连接正常";
  if (health === INTEGRATION_HEALTH.UNHEALTHY) return "连接异常";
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

watch(
  integrationId,
  () => {
    void load();
  },
  { immediate: true }
);

watch(activeTab, (tab) => {
  if (tab === "usage") void loadUsage();
});

watch(usageRange, () => {
  if (activeTab.value === "usage") void loadUsage();
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <nav class="flex shrink-0 items-center gap-1.5 text-xs text-muted-foreground" aria-label="面包屑">
      <button type="button" class="transition-colors hover:text-foreground" @click="goBack">
        集成管理
      </button>
      <ChevronRight class="size-3.5" />
      <span class="text-foreground">集成详情</span>
    </nav>

    <div v-if="loading && !integration" class="space-y-4">
      <div class="flex items-center gap-4">
        <Skeleton class="size-14 rounded-2xl" />
        <div class="space-y-2">
          <Skeleton class="h-7 w-52" />
          <Skeleton class="h-4 w-72" />
        </div>
      </div>
      <Skeleton class="h-9 w-80" />
      <Skeleton class="h-64 w-full max-w-4xl rounded-xl" />
    </div>

    <template v-else-if="integration">
      <header class="flex shrink-0 flex-wrap items-center justify-between gap-4">
        <div class="flex min-w-0 items-center gap-4">
          <div
            :class="
              cn(
                'flex size-14 shrink-0 items-center justify-center overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface',
                providerDarkBg && 'bg-slate-950'
              )
            "
          >
            <img
              v-if="providerIconSrc"
              :src="providerIconSrc"
              :alt="providerDisplayName"
              class="size-8 object-contain"
            />
            <Server v-else class="size-6 text-muted-foreground" />
          </div>

          <div class="min-w-0 space-y-1.5">
            <div class="flex flex-wrap items-center gap-2">
              <h1 class="truncate text-2xl font-semibold tracking-tight text-foreground">
                {{ integration.name }}
              </h1>
              <Badge variant="outline" class="font-normal">{{ statusLabel(integration.status) }}</Badge>
              <Badge variant="secondary" class="font-normal">{{ healthLabel(integration.health) }}</Badge>
            </div>

            <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-muted-foreground">
              <span>{{ providerDisplayName }}</span>
              <span aria-hidden="true">·</span>
              <button
                type="button"
                class="inline-flex max-w-full items-center gap-1 transition-colors hover:text-foreground"
                @click="copyEndpoint"
              >
                <span class="truncate font-mono">{{ integration.endpoint }}</span>
                <Copy class="size-3 shrink-0" />
              </button>
            </div>
          </div>
        </div>
      </header>

      <div class="shrink-0 border-b border-[var(--hairline)]">
        <div class="flex items-center gap-7 overflow-x-auto" role="tablist" aria-label="集成详情">
          <button
            v-for="tab in DETAIL_TABS"
            :key="tab.key"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.key"
            class="relative shrink-0 whitespace-nowrap pb-3 text-sm font-medium transition-colors"
            :class="
              activeTab === tab.key
                ? 'text-pill-active-icon'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="setTab(tab.key)"
          >
            {{ tab.label }}
            <span
              v-if="activeTab === tab.key"
              class="absolute right-0 bottom-0 left-0 h-0.5 rounded-full bg-pill-active-icon"
            />
          </button>
        </div>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto pr-1 pb-6">
        <form
          v-if="activeTab === 'settings'"
          class="max-w-4xl space-y-5"
          @submit.prevent="saveSettings"
        >
          <section
            v-if="integration.last_error_message"
            class="rounded-xl border border-destructive/30 bg-destructive/5 p-4"
          >
            <div class="flex items-start gap-3">
              <CircleAlert class="mt-0.5 size-4 shrink-0 text-destructive" />
              <div>
                <div class="text-sm font-medium text-destructive">
                  {{ integration.last_error_code || "连接异常" }}
                </div>
                <p class="mt-1 text-xs text-muted-foreground">
                  {{ integration.last_error_message }}
                </p>
              </div>
            </div>
          </section>

          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h2 class="text-sm font-semibold text-foreground">基本信息</h2>
            </div>

            <div class="divide-y divide-[var(--hairline)] px-6">
              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="flex items-center gap-1 md:pt-2">
                  <Label for="integration-detail-name">名称</Label>
                  <span class="text-xs text-destructive">*</span>
                </div>
                <Input
                  id="integration-detail-name"
                  v-model="form.name"
                  placeholder="请输入集成名称"
                />
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="integration-detail-desc">描述</Label>
                </div>
                <Input
                  id="integration-detail-desc"
                  v-model="form.description"
                  placeholder="可选"
                />
              </div>

              <div
                v-if="endpointModeField"
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="integration-detail-endpoint-mode">接入方式</Label>
                </div>
                <Select
                  :model-value="String(form.config.endpoint_mode ?? 'official')"
                  @update:model-value="setConfigField(endpointModeField!, $event)"
                >
                  <SelectTrigger id="integration-detail-endpoint-mode">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem
                        v-for="option in endpointModeField.options || []"
                        :key="option.value"
                        :value="option.value"
                      >
                        {{ option.label }}
                      </SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="integration-detail-endpoint">服务地址</Label>
                </div>
                <Input
                  id="integration-detail-endpoint"
                  v-model="form.endpoint"
                  :disabled="!hasCustomEndpoint && Boolean(selectedTemplate?.default_endpoint)"
                  class="font-mono text-xs"
                />
              </div>

              <div
                v-for="field in additionalConfigFields"
                :key="field.name"
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label :for="`integration-detail-config-${field.name}`">
                    {{ field.label || field.name }}
                  </Label>
                </div>
                <Select
                  v-if="field.type === 'select'"
                  :model-value="String(form.config[field.name] ?? '')"
                  @update:model-value="setConfigField(field, $event)"
                >
                  <SelectTrigger :id="`integration-detail-config-${field.name}`">
                    <SelectValue :placeholder="field.placeholder" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem
                        v-for="option in field.options || []"
                        :key="option.value"
                        :value="option.value"
                      >
                        {{ option.label }}
                      </SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
                <Input
                  v-else
                  :id="`integration-detail-config-${field.name}`"
                  :type="field.type === 'number' ? 'number' : 'text'"
                  :model-value="String(form.config[field.name] ?? '')"
                  :placeholder="field.placeholder"
                  @update:model-value="setConfigField(field, $event)"
                />
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6"
              >
                <Label for="integration-detail-enabled">启用状态</Label>
                <div class="flex items-center gap-3">
                  <Switch
                    id="integration-detail-enabled"
                    :model-value="isActive"
                    :disabled="actionLoading"
                    @update:model-value="toggleIntegration"
                  />
                  <span class="text-xs text-muted-foreground">
                    {{ isActive ? "已启用" : statusLabel(integration.status) }}
                  </span>
                </div>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6"
              >
                <span class="text-sm text-muted-foreground">最近验证</span>
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <span class="text-sm text-foreground">{{ formatDate(integration.last_test_at) }}</span>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    class="h-8 rounded-lg border-[var(--hairline)] bg-surface hover:bg-surface-hover"
                    :disabled="actionLoading"
                    @click="testConnection"
                  >
                    <RefreshCw data-icon="inline-start" :class="actionLoading && 'animate-spin'" />
                    测试连接
                  </Button>
                </div>
              </div>
            </div>

            <template v-if="credentialFields.length">
              <div class="flex items-center justify-between gap-4 border-y border-[var(--hairline)] px-6 py-3.5">
                <h2 class="text-sm font-semibold text-foreground">访问凭据</h2>
                <span v-if="integration.credential?.display_hint" class="font-mono text-xs text-muted-foreground">
                  {{ integration.credential.display_hint }}
                </span>
              </div>

              <div class="divide-y divide-[var(--hairline)] px-6">
                <div
                  v-for="field in credentialFields"
                  :key="field.name"
                  class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
                >
                  <div class="md:pt-2">
                    <Label :for="`integration-detail-credential-${field.name}`">
                      {{ field.label || field.name }}
                    </Label>
                  </div>
                  <Input
                    :id="`integration-detail-credential-${field.name}`"
                    :type="field.secret || field.type === 'password' ? 'password' : 'text'"
                    :model-value="String(form.credential[field.name] ?? '')"
                    placeholder="留空保持不变"
                    autocomplete="new-password"
                    @update:model-value="setCredentialField(field, $event)"
                  />
                </div>
              </div>
            </template>

            <div class="flex items-center justify-end border-t border-[var(--hairline)] px-6 py-3.5">
              <Button type="submit" size="sm" class="h-9 rounded-xl px-5 shadow-sm" :disabled="saving">
                <Spinner v-if="saving" data-icon="inline-start" />保存
              </Button>
            </div>
          </section>

          <section class="rounded-xl border border-destructive/25 bg-surface">
            <div class="flex flex-wrap items-center justify-between gap-4 px-6 py-4">
              <div>
                <h2 class="text-sm font-semibold text-destructive">删除集成</h2>
                <p class="mt-1 text-xs text-muted-foreground">
                  删除后连接与服务配置将被清除，历史调用统计保留。
                </p>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                class="h-9 rounded-xl border-destructive/30 text-destructive hover:bg-destructive/10 hover:text-destructive"
                @click="deleteIntegrationOpen = true"
              >
                <Trash2 data-icon="inline-start" />删除
              </Button>
            </div>
          </section>
        </form>

        <div v-else-if="activeTab === 'capabilities'" class="flex flex-col gap-3.5">
          <div class="flex flex-wrap items-center justify-between gap-2.5">
            <div class="flex min-w-0 flex-1 flex-wrap items-center gap-2.5">
              <div class="relative min-w-52 flex-1 sm:max-w-xs">
                <Search
                  class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  v-model="capabilityKeyword"
                  class="h-8 rounded-xl border-border/50 bg-surface pl-9 text-xs shadow-[var(--mc-elev-pill)]"
                  placeholder="搜索服务"
                />
              </div>
              <div
                v-if="availableCapabilityTags.length > 1"
                class="flex flex-wrap items-center gap-1.5"
              >
                <button
                  v-for="tag in availableCapabilityTags"
                  :key="tag.value"
                  type="button"
                  class="inline-flex h-7 items-center rounded-full border px-2.5 text-xs font-medium transition-colors"
                  :class="
                    capabilityTag === tag.value
                      ? 'border-pill-active-icon/40 bg-pill-active text-pill-active-icon'
                      : 'border-[var(--hairline)] bg-surface text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                  "
                  @click="capabilityTag = tag.value"
                >
                  {{ tag.label }}
                </button>
              </div>
            </div>
            <Button
              v-if="capabilities.length"
              variant="outline"
              size="sm"
              class="h-8 shrink-0 rounded-xl border-[var(--hairline)] bg-surface text-xs hover:bg-surface-hover"
              :disabled="syncing"
              @click="syncCapabilitiesMetadata"
            >
              <RefreshCw data-icon="inline-start" :class="syncing && 'animate-spin'" />
              {{ syncing ? "同步中" : "同步信息" }}
            </Button>
          </div>

          <div class="grid gap-2.5 sm:grid-cols-2 xl:grid-cols-3">
            <button
              type="button"
              class="group flex min-h-[68px] items-center justify-center gap-2 rounded-xl bg-surface px-3.5 py-3 text-muted-foreground shadow-[var(--card-shadow)] transition-all duration-200 hover:-translate-y-0.5 hover:text-foreground hover:shadow-[var(--card-shadow-hover)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              @click="discoverOpen = true"
            >
              <span
                class="flex size-7 items-center justify-center rounded-lg bg-canvas text-muted-foreground transition-colors group-hover:bg-accent-soft group-hover:text-pill-active-icon"
              >
                <Plus class="size-4" />
              </span>
              <span class="text-sm font-medium">管理服务</span>
            </button>

            <div
              v-for="item in filteredCapabilities"
              :key="item.id"
              class="group flex min-h-[68px] items-start gap-2.5 rounded-xl bg-surface px-3.5 py-3 shadow-[var(--card-shadow)]"
            >
              <span
                :class="
                  cn(
                    'mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-hover',
                    usesDarkModelIconBackground(item.external_id, integration.provider_key) &&
                      'bg-slate-950'
                  )
                "
              >
                <img
                  v-if="getModelIcon(item.external_id, integration.provider_key)"
                  :src="getModelIcon(item.external_id, integration.provider_key)"
                  alt=""
                  class="size-5 object-contain"
                />
                <Box v-else class="size-4 text-muted-foreground" />
              </span>

              <div class="min-w-0 flex-1 space-y-1.5">
                <div class="flex min-w-0 items-center gap-1.5">
                  <span class="min-w-0 flex-1 truncate text-sm font-medium text-foreground" :title="item.name">
                    {{ item.name }}
                  </span>
                  <Badge variant="secondary" class="h-5 px-1.5 text-[11px] font-normal">
                    {{ typeLabel(item.capability_type) }}
                  </Badge>
                  <template v-if="item.capability_type === 'chat' && (item.metadata_available || supportsVision(item) || supportsFeature(item, 'reasoning'))">
                    <Badge
                      v-if="item.metadata_available || supportsVision(item)"
                      variant="outline"
                      class="h-5 px-1.5 text-[11px] font-normal"
                    >
                      {{ supportsVision(item) ? "视觉" : "纯文本" }}
                    </Badge>
                    <Badge
                      v-if="item.metadata_available || supportsFeature(item, 'reasoning')"
                      variant="outline"
                      class="h-5 px-1.5 text-[11px] font-normal"
                    >
                      {{ supportsFeature(item, "reasoning") ? "思考" : "非思考" }}
                    </Badge>
                  </template>
                  <Badge
                    v-if="item.status !== CAPABILITY_STATUS.ACTIVE"
                    variant="outline"
                    class="h-5 border-border bg-muted px-1.5 text-[11px] font-normal text-muted-foreground"
                  >
                    {{ statusLabel(item.status) }}
                  </Badge>
                </div>

                <div
                  v-if="hasCapabilityDetails(item)"
                  class="flex min-w-0 items-center gap-2 text-xs text-muted-foreground"
                >
                  <span
                    v-if="item.external_id !== item.name"
                    class="min-w-0 flex-1 truncate font-mono"
                    :title="item.external_id"
                  >
                    {{ item.external_id }}
                  </span>
                  <span v-else class="min-w-0 flex-1" />
                  <span v-if="item.context_window" class="shrink-0">
                    {{ item.capability_type === "ocr" ? "最大输入" : "上下文" }}
                    <strong class="ml-0.5 font-medium text-foreground tabular-nums">
                      {{ tokenLimit(item.context_window) }}
                    </strong>
                  </span>
                  <span v-if="item.max_output_tokens" class="shrink-0">
                    {{ item.capability_type === "ocr" ? "最大输出" : "输出" }}
                    <strong class="ml-0.5 font-medium text-foreground tabular-nums">
                      {{ tokenLimit(item.max_output_tokens) }}
                    </strong>
                  </span>
                  <span
                    v-if="hasBillingDeclaration(item)"
                    class="max-w-44 shrink-0 truncate"
                    :title="formatBillingDeclaration(item)"
                  >
                    <strong class="font-medium text-foreground tabular-nums">
                      {{ formatBillingDeclaration(item) }}
                    </strong>
                  </span>
                </div>
              </div>

              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="size-7 shrink-0 rounded-lg text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100 data-[state=open]:opacity-100"
                  >
                    <Ellipsis class="size-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem @click="openCapabilityDialog(item)">
                    <Pencil />编辑
                  </DropdownMenuItem>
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
          </div>
        </div>

        <div v-else-if="activeTab === 'usage'" class="flex flex-col gap-4">
          <div class="flex items-center justify-between gap-3">
            <h2 class="text-sm font-semibold text-foreground">调用统计</h2>
            <div class="flex rounded-xl border border-[var(--hairline)] bg-surface p-0.5">
              <Button
                v-for="range in [1, 7, 30] as const"
                :key="range"
                size="sm"
                :variant="usageRange === range ? 'secondary' : 'ghost'"
                class="h-7 rounded-lg"
                @click="usageRange = range"
              >
                {{ range === 1 ? "今天" : `近 ${range} 天` }}
              </Button>
            </div>
          </div>

          <div v-if="usageLoading" class="flex flex-col gap-3">
            <Skeleton class="h-16 w-full rounded-2xl" />
            <Skeleton class="h-48 w-full rounded-2xl" />
          </div>
          <template v-else>
            <div
              class="flex flex-wrap items-center gap-x-8 gap-y-3 rounded-2xl bg-surface px-5 py-4 text-sm shadow-[var(--card-shadow)]"
            >
              <span>
                <span class="text-muted-foreground">调用</span>
                <strong class="ml-1.5 tabular-nums">{{
                  metricNumber(usage?.total.request_count)
                }}</strong>
              </span>
              <span>
                <span class="text-muted-foreground">Token</span>
                <strong class="ml-1.5 tabular-nums">{{
                  metricNumber(usage?.total.total_tokens)
                }}</strong>
              </span>
              <span v-if="Number(usage?.total.image_count || 0)">
                <span class="text-muted-foreground">图片</span>
                <strong class="ml-1.5 tabular-nums">{{
                  metricNumber(usage?.total.image_count)
                }}</strong>
              </span>
              <span v-if="Number(usage?.total.video_count || 0)">
                <span class="text-muted-foreground">视频</span>
                <strong class="ml-1.5 tabular-nums">{{
                  metricNumber(usage?.total.video_count)
                }}</strong>
              </span>
              <span v-if="Number(usage?.total.audio_duration_ms || 0)">
                <span class="text-muted-foreground">音频</span>
                <strong class="ml-1.5 tabular-nums">{{
                  duration(usage?.total.audio_duration_ms)
                }}</strong>
              </span>
              <span v-if="Number(usage?.total.document_page_count || 0)">
                <span class="text-muted-foreground">文档</span>
                <strong class="ml-1.5 tabular-nums"
                  >{{ metricNumber(usage?.total.document_page_count) }} 页</strong
                >
              </span>
              <span>
                <span class="text-muted-foreground">成功率</span>
                <strong class="ml-1.5 tabular-nums">{{
                  Number(usage?.total.request_count || 0)
                    ? `${Math.round(
                        (Number(usage?.total.success_count || 0) /
                          Number(usage?.total.request_count || 1)) *
                          100
                      )}%`
                    : "—"
                }}</strong>
              </span>
              <span>
                <span class="text-muted-foreground">平均耗时</span>
                <strong class="ml-1.5 tabular-nums">{{
                  duration(usage?.total.average_duration_ms)
                }}</strong>
              </span>
              <span v-if="Number(usage?.total.total_cost_micros || 0)">
                <span class="text-muted-foreground">费用</span>
                <strong class="ml-1.5 tabular-nums">{{
                  formatCost(usage?.total.total_cost_micros, usage?.total.currency)
                }}</strong>
              </span>
            </div>

            <div
              v-if="usageTrend.length"
              class="rounded-2xl bg-surface px-5 py-4 shadow-[var(--card-shadow)]"
            >
              <div class="mb-3 flex items-center justify-between">
                <h3 class="text-sm font-semibold text-foreground">调用趋势</h3>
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

            <div class="overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>服务</TableHead>
                    <TableHead>主要消耗</TableHead>
                    <TableHead>调用次数</TableHead>
                    <TableHead>成功 / 失败</TableHead>
                    <TableHead>平均耗时</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow v-if="!usedCapabilityUsage.length">
                    <TableCell colspan="5" class="h-32 text-center text-muted-foreground">
                      当前时间范围暂无调用
                    </TableCell>
                  </TableRow>
                  <TableRow v-for="item in usedCapabilityUsage" :key="item.capability_id">
                    <TableCell>
                      <div class="font-medium">{{ item.capability_name }}</div>
                      <div class="mt-1 text-xs text-muted-foreground">
                        {{ typeLabel(item.capability_type) }}
                      </div>
                    </TableCell>
                    <TableCell>
                      <div class="font-medium">{{ primaryUsage(item) }}</div>
                      <div v-if="secondaryUsage(item)" class="mt-1 text-xs text-muted-foreground">
                        {{ secondaryUsage(item) }}
                      </div>
                    </TableCell>
                    <TableCell>{{ metricNumber(item.metrics.request_count) }}</TableCell>
                    <TableCell>
                      <span class="text-emerald-600">{{
                        metricNumber(item.metrics.success_count)
                      }}</span>
                      <span class="mx-1 text-muted-foreground">/</span>
                      <span class="text-destructive">{{
                        metricNumber(item.metrics.failure_count)
                      }}</span>
                    </TableCell>
                    <TableCell>{{ duration(item.metrics.average_duration_ms) }}</TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
          </template>
        </div>
      </div>
    </template>

    <CapabilityDialog
      v-if="integration"
      v-model:open="capabilityDialogOpen"
      :integration-id="integration.id"
      :capability="editingCapability"
      @saved="load"
    />

    <ServiceCatalogDialog
      v-if="integration"
      v-model:open="discoverOpen"
      :integration-id="integration.id"
      :provider-key="integration.provider_key"
      :existing="capabilities"
      @imported="load"
    />

    <AlertDialog
      :open="Boolean(deletingCapability)"
      @update:open="!$event && (deletingCapability = null)"
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除服务？</AlertDialogTitle>
          <AlertDialogDescription>
            删除后项目和工作流将无法再选择此服务。
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>取消</AlertDialogCancel>
          <AlertDialogAction
            class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            @click="confirmDeleteCapability"
          >
            删除
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>

    <AlertDialog v-model:open="deleteIntegrationOpen">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除集成？</AlertDialogTitle>
          <AlertDialogDescription>
            删除后该集成的连接与服务配置将被清除，历史调用统计仍会保留。
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>取消</AlertDialogCancel>
          <AlertDialogAction
            class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            @click="confirmDeleteIntegration"
          >
            确认删除
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>
