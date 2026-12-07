<script setup lang="ts">
import { computed, onActivated, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ChevronDown,
  Ellipsis,
  ExternalLink,
  Pencil,
  X,
} from "lucide-vue-next";
import { KubaiIcon } from "@cool/shared/components/kubai-icons";
import { toast } from "vue-sonner";
import {
  DeleteIntegrationCapability,
  GetIntegration,
  INTEGRATION_HEALTH,
  INTEGRATION_STATUS,
  ListIntegrations,
  ListIntegrationTemplates,
  type Integration,
  type IntegrationCapability,
  type IntegrationStatus,
  type IntegrationSummary,
  type IntegrationTemplate,
} from "@cool/api/mindcore/v1/integration";
import { Badge } from "@cool/ui/components/ui/badge";
import { Button } from "@cool/ui/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@cool/ui/components/ui/card";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@cool/ui/components/ui/collapsible";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@cool/ui/components/ui/dropdown-menu";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@cool/ui/components/ui/empty";
import { Input } from "@cool/ui/components/ui/input";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Separator } from "@cool/ui/components/ui/separator";
import { Skeleton } from "@cool/ui/components/ui/skeleton";
import { useConfirm } from "@cool/shared/composables/useConfirm";
import { cn } from "@cool/ui/lib/utils";
import {
  getProviderIcon,
  usesDarkProviderIconBackground,
} from "@/views/mindcore/shared/model-icons";
import IntegrationDetailSheet from "./components/IntegrationDetailSheet.vue";
import ServiceCatalogDialog from "./components/ServiceCatalogDialog.vue";

const route = useRoute();
const router = useRouter();
const loading = ref(false);
const keyword = ref("");
const status = ref<"all" | IntegrationStatus>("all");
const integrations = ref<IntegrationSummary[]>([]);
const templates = ref<IntegrationTemplate[]>([]);
const detailOpen = ref(false);
const selectedIntegrationId = ref<string | null>(null);
const expandedIds = ref<Set<string>>(new Set());
const integrationDetails = ref<Record<string, Integration>>({});
const detailLoadingIds = ref<Set<string>>(new Set());
const catalogOpen = ref(false);
const catalogIntegrationId = ref("");
const deletingCapabilityIds = ref<Set<string>>(new Set());
const confirm = useConfirm();

const templateMap = computed(() => new Map(templates.value.map((item) => [item.key, item])));

async function loadTemplates() {
  try {
    const templateResult = await ListIntegrationTemplates();
    templates.value = templateResult.items || [];
  } catch {
    templates.value = [];
  }
}

async function load() {
  loading.value = true;
  try {
    const [, integrationResult] = await Promise.all([
      loadTemplates(),
      ListIntegrations({
        page: 1,
        page_size: 200,
        keyword: keyword.value.trim() || undefined,
        status: status.value === "all" ? undefined : status.value,
      }),
    ]);
    integrations.value = integrationResult.items || [];
  } finally {
    loading.value = false;
  }
}

function createIntegration() {
  void router.push({ name: "MindcoreIntegrationCreate" });
}

function editIntegration(item: IntegrationSummary | Integration) {
  detailOpen.value = false;
  void router.push({ name: "MindcoreIntegrationEdit", params: { id: item.id } });
}

function openDetail(id: string) {
  selectedIntegrationId.value = id;
  detailOpen.value = true;
}

async function openServiceCatalog(integrationId: string) {
  if (!integrationDetails.value[integrationId]) {
    await refreshIntegration(integrationId);
  }
  catalogIntegrationId.value = integrationId;
  catalogOpen.value = true;
}

async function refreshIntegration(id: string) {
  const detail = await GetIntegration(id);
  integrationDetails.value = { ...integrationDetails.value, [id]: detail };
  integrations.value = integrations.value.map((item) => (item.id === id ? detail : item));
}

function isCapabilityDeleting(id: string) {
  return deletingCapabilityIds.value.has(id);
}

async function deleteCapability(item: IntegrationCapability) {
  const approved = await confirm.show({
    title: "删除服务？",
    content: `删除“${item.name}”后，项目和工作流将无法继续调用。`,
    confirmText: "删除",
    confirmVariant: "destructive",
  });
  if (!approved) return;

  deletingCapabilityIds.value = new Set(deletingCapabilityIds.value).add(item.id);
  try {
    await DeleteIntegrationCapability(item.id);
    toast.success("服务已删除");
    await refreshIntegration(item.integration_id);
  } finally {
    const next = new Set(deletingCapabilityIds.value);
    next.delete(item.id);
    deletingCapabilityIds.value = next;
  }
}

watch(
  () => route.query.detail,
  (detailId) => {
    const targetId = Array.isArray(detailId) ? detailId[0] : detailId;
    if (!targetId) return;
    selectedIntegrationId.value = String(targetId);
    detailOpen.value = true;
    void load();
    void router.replace({ query: { ...route.query, detail: undefined } });
  },
  { immediate: true }
);

function providerName(item: IntegrationSummary) {
  return templateMap.value.get(item.template_key)?.name || item.provider_key;
}

function providerIcon(item: IntegrationSummary) {
  const template = templateMap.value.get(item.template_key);
  return getProviderIcon(item.provider_key, template?.icon || "");
}

function providerIconNeedsDarkBackground(item: IntegrationSummary) {
  const template = templateMap.value.get(item.template_key);
  return usesDarkProviderIconBackground(item.provider_key, template?.icon || "");
}

function endpointHost(value: string) {
  if (!value) return "未配置地址";
  try {
    return new URL(value).host;
  } catch {
    return value;
  }
}

function statusLabel(value: string) {
  if (value === INTEGRATION_STATUS.ACTIVE) return "启动";
  if (value === INTEGRATION_STATUS.DISABLED) return "停用";
  if (value === INTEGRATION_STATUS.ERROR) return "异常";
  return "未启动";
}

function healthLabel(value: string) {
  if (value === INTEGRATION_HEALTH.HEALTHY) return "正常";
  if (value === INTEGRATION_HEALTH.UNHEALTHY) return "异常";
  return "未验证";
}

function formatDate(value: string) {
  return new Intl.DateTimeFormat("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

function capabilityTypeLabel(value: string) {
  const labels: Record<string, string> = {
    chat: "对话",
    embedding: "向量",
    rerank: "重排",
    image_generation: "生图",
    video_generation: "视频",
    asr: "语音识别",
    audio_event: "音频事件",
    tts: "语音合成",
    ocr: "OCR",
    document_parse: "文档解析",
    web_search: "搜索",
    music_generation: "音乐",
    realtime_voice: "实时语音",
  };
  return labels[value] || value;
}

function isExpanded(id: string) {
  return expandedIds.value.has(id);
}

function isDetailLoading(id: string) {
  return detailLoadingIds.value.has(id);
}

async function setExpanded(item: IntegrationSummary, open: boolean) {
  const next = new Set(expandedIds.value);
  if (open) next.add(item.id);
  else next.delete(item.id);
  expandedIds.value = next;
  if (!open || integrationDetails.value[item.id] || detailLoadingIds.value.has(item.id)) return;

  detailLoadingIds.value = new Set(detailLoadingIds.value).add(item.id);
  try {
    const detail = await GetIntegration(item.id);
    integrationDetails.value = { ...integrationDetails.value, [item.id]: detail };
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "加载集成详情失败");
  } finally {
    const loadingIds = new Set(detailLoadingIds.value);
    loadingIds.delete(item.id);
    detailLoadingIds.value = loadingIds;
  }
}

onMounted(load);
onActivated(() => {
  void load();
});
</script>

<template>
  <div class="flex h-full min-h-0 w-full flex-col gap-5">
    <header class="flex shrink-0 flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">集成管理</h1>
        <p class="mt-1 text-[13px] text-muted-foreground">统一管理模型与外部服务接入。</p>
      </div>
      <Button size="sm" data-kubai-trigger class="h-9 shrink-0 rounded-xl px-3.5 text-xs font-medium shadow-sm" @click="createIntegration">
        <KubaiIcon name="plus" :size="16" surface="surface" />新增
      </Button>
    </header>

    <div class="flex shrink-0 flex-wrap items-center gap-2.5">
      <div class="relative min-w-[260px] flex-1 sm:max-w-md">
        <KubaiIcon
          name="search"
          :size="16"
          surface="surface"
          trigger="none"
          class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          v-model="keyword"
          class="h-9 rounded-xl border-border/50 bg-surface pl-9 shadow-[var(--mc-elev-pill)]"
          placeholder="搜索名称、服务商或地址"
          @keyup.enter="load"
        />
      </div>
      <Select v-model="status" @update:model-value="load">
        <SelectTrigger
          class="h-9 w-[140px] rounded-xl border-border/50 bg-surface shadow-[var(--mc-elev-pill)]"
        >
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            <SelectItem value="all">全部状态</SelectItem>
            <SelectItem :value="INTEGRATION_STATUS.ACTIVE">启动</SelectItem>
            <SelectItem :value="INTEGRATION_STATUS.DRAFT">未启动</SelectItem>
            <SelectItem :value="INTEGRATION_STATUS.DISABLED">停用</SelectItem>
            <SelectItem :value="INTEGRATION_STATUS.ERROR">异常</SelectItem>
          </SelectGroup>
        </SelectContent>
      </Select>
      <Button variant="outline" class="h-9 rounded-xl border-border/50 bg-surface" @click="load">
        查询
      </Button>
    </div>

    <main class="min-h-0 flex-1 overflow-auto">
      <div v-if="loading" class="grid items-start gap-4 pb-4 md:grid-cols-2 xl:grid-cols-3">
        <Skeleton v-for="index in 6" :key="index" class="h-[184px] w-full rounded-2xl" />
      </div>

      <Empty
        v-else-if="!integrations.length"
        class="min-h-[360px] rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/50"
      >
        <EmptyHeader>
          <EmptyMedia variant="icon" data-kubai-trigger>
            <KubaiIcon name="plug-zap" :size="22" variant="solid-tint" surface="surface" />
          </EmptyMedia>
          <EmptyTitle>暂无集成</EmptyTitle>
          <EmptyDescription>先创建服务连接，再添加可调用服务。</EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <Button size="sm" data-kubai-trigger @click="createIntegration">
            <KubaiIcon name="plus" :size="15" surface="surface" />新增
          </Button>
        </EmptyContent>
      </Empty>

      <div v-else class="grid items-start gap-4 pb-4 md:grid-cols-2 xl:grid-cols-3">
        <Collapsible
          v-for="item in integrations"
          :key="item.id"
          class="min-w-0"
          :open="isExpanded(item.id)"
          @update:open="setExpanded(item, $event)"
        >
          <Card data-kubai-trigger class="gap-0 overflow-hidden rounded-2xl border-0 bg-surface py-0 shadow-[var(--card-shadow)]">
            <CardHeader class="flex flex-row items-start gap-3 p-5 pb-3">
              <span
                :class="
                  cn(
                    'flex size-11 shrink-0 items-center justify-center rounded-lg bg-muted',
                    providerIconNeedsDarkBackground(item) && 'bg-foreground'
                  )
                "
              >
                <img
                  v-if="providerIcon(item)"
                  :src="providerIcon(item)"
                  :alt="providerName(item)"
                  class="size-6 object-contain"
                />
                <KubaiIcon v-else name="plug-zap" :size="20" variant="solid-tint" surface="surface" />
              </span>

              <div class="min-w-0 flex-1">
                <CardTitle class="truncate text-base">{{ item.name }}</CardTitle>
                <CardDescription class="mt-1 truncate font-mono text-xs">
                  {{ endpointHost(item.endpoint) }}
                </CardDescription>
              </div>

              <div class="shrink-0" @click.stop>
                <DropdownMenu>
                  <DropdownMenuTrigger as-child>
                    <Button variant="ghost" size="icon-sm"><Ellipsis /></Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuGroup>
                      <DropdownMenuItem @click="openDetail(item.id)">
                        <ExternalLink />查看详情
                      </DropdownMenuItem>
                      <DropdownMenuItem @click="editIntegration(item)">
                        <Pencil />编辑连接
                      </DropdownMenuItem>
                    </DropdownMenuGroup>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </CardHeader>

            <CardContent class="flex flex-col gap-3 px-5 pb-4">
              <div class="flex flex-wrap gap-1.5">
                <Badge
                  :variant="
                    item.health === INTEGRATION_HEALTH.UNHEALTHY
                      ? 'destructive'
                      : item.health === INTEGRATION_HEALTH.HEALTHY
                      ? 'secondary'
                      : 'outline'
                  "
                >
                  {{ healthLabel(item.health) }}
                </Badge>
                <Badge
                  :variant="item.status === INTEGRATION_STATUS.ERROR ? 'destructive' : 'outline'"
                >
                  {{ statusLabel(item.status) }}
                </Badge>
                <Badge variant="outline">{{ item.capability_count }} 项服务</Badge>
              </div>
            </CardContent>

            <CollapsibleContent>
              <Separator />
              <CardContent class="flex flex-col gap-4 px-5 py-4">
                <div class="flex min-w-0 flex-col gap-1.5">
                  <div class="text-xs font-medium text-muted-foreground">服务地址</div>
                  <div class="break-all font-mono text-sm text-foreground">
                    {{ item.endpoint }}
                  </div>
                  <p v-if="item.description" class="line-clamp-3 text-sm text-muted-foreground">
                    {{ item.description }}
                  </p>
                </div>

                <div class="flex min-w-0 flex-col gap-2">
                  <div class="flex items-center justify-between gap-2">
                    <div class="text-xs font-medium text-muted-foreground">可用服务</div>
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      data-kubai-trigger
                      aria-label="添加服务"
                      :disabled="isDetailLoading(item.id)"
                      @click="openServiceCatalog(item.id)"
                    >
                      <KubaiIcon name="plus" :size="15" surface="surface" />
                    </Button>
                  </div>
                  <div v-if="isDetailLoading(item.id)" class="flex flex-wrap gap-2">
                    <Skeleton v-for="index in 4" :key="index" class="h-6 w-24" />
                  </div>
                  <div
                    v-else-if="integrationDetails[item.id]?.capabilities.length"
                    class="flex flex-wrap gap-2"
                  >
                    <Badge
                      v-for="capability in integrationDetails[item.id].capabilities"
                      :key="capability.id"
                      variant="outline"
                      class="max-w-full pr-1"
                    >
                      <span class="truncate">{{ capability.name }}</span>
                      <span class="text-muted-foreground">
                        {{ capabilityTypeLabel(capability.capability_type) }}
                      </span>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        class="-my-1 -mr-0.5 size-5 rounded-full"
                        :disabled="isCapabilityDeleting(capability.id)"
                        :aria-label="`删除 ${capability.name}`"
                        @click="deleteCapability(capability)"
                      >
                        <X />
                      </Button>
                    </Badge>
                  </div>
                  <p v-else class="text-sm text-muted-foreground">尚未配置可调用服务。</p>
                </div>
              </CardContent>
            </CollapsibleContent>

            <Separator />
            <CardFooter class="justify-between gap-3 px-5 py-3">
              <span class="truncate font-mono text-xs text-muted-foreground">
                更新于 {{ formatDate(item.updated_at) }}
              </span>
              <CollapsibleTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  class="shrink-0"
                  :aria-label="isExpanded(item.id) ? '收起详情' : '展开详情'"
                >
                  <ChevronDown
                    :class="
                      cn('transition-transform duration-200', isExpanded(item.id) && 'rotate-180')
                    "
                  />
                </Button>
              </CollapsibleTrigger>
            </CardFooter>
          </Card>
        </Collapsible>
      </div>
    </main>

    <ServiceCatalogDialog
      v-if="catalogIntegrationId"
      v-model:open="catalogOpen"
      :integration-id="catalogIntegrationId"
      :provider-key="integrationDetails[catalogIntegrationId]?.provider_key"
      :existing="integrationDetails[catalogIntegrationId]?.capabilities"
      @imported="refreshIntegration(catalogIntegrationId)"
    />
    <IntegrationDetailSheet
      v-model:open="detailOpen"
      :integration-id="selectedIntegrationId"
      @edit="editIntegration"
      @changed="load"
      @deleted="load"
    />
  </div>
</template>
