<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Box, Search } from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  CreateIntegrationCapability,
  DeleteIntegrationCapability,
  DiscoverIntegrationCapabilities,
  type DiscoveredCapability,
  type IntegrationCapability,
} from "@cool/api/mindcore/v1/integration";
import { Badge } from "@cool/ui/components/ui/badge";
import { Button } from "@cool/ui/components/ui/button";
import { Checkbox } from "@cool/ui/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cool/ui/components/ui/dialog";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@cool/ui/components/ui/empty";
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldGroup,
  FieldLabel,
  FieldSet,
  FieldTitle,
} from "@cool/ui/components/ui/field";
import { Input } from "@cool/ui/components/ui/input";
import { Skeleton } from "@cool/ui/components/ui/skeleton";
import { cn } from "@cool/ui/lib/utils";
import { getModelIcon, usesDarkModelIconBackground } from "@/views/mindcore/shared/model-icons";
import {
  formatBillingDeclaration,
  hasBillingDeclaration,
} from "@/views/mindcore/integrations/components/billing";

const props = defineProps<{
  open: boolean;
  integrationId: string;
  providerKey?: string;
  existing?: IntegrationCapability[];
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  imported: [];
}>();

const loading = ref(false);
const saving = ref(false);
const errorMessage = ref("");
const keyword = ref("");
const activeTag = ref("all");
const items = ref<DiscoveredCapability[]>([]);
const selectedKeys = ref<string[]>([]);

const availableTags = computed(() => {
  const tags: Array<{ value: string; label: string }> = [{ value: "all", label: "全部" }];
  if (selectedKeys.value.length > 0) {
    tags.push({ value: "__selected", label: "已选" });
  }
  const seenTypes = new Set<string>();
  let hasVision = false;
  let hasReasoning = false;
  for (const item of items.value) {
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

const filteredItems = computed(() => {
  const query = keyword.value.trim().toLowerCase();
  const tag = activeTag.value;
  const selectedSet = tag === "__selected" ? new Set(selectedKeys.value) : null;
  return items.value.filter((item) => {
    if (tag === "__selected" && !selectedSet?.has(itemKey(item))) return false;
    if (tag.startsWith("type:") && item.capability_type !== tag.slice(5)) return false;
    if (tag === "feature:vision" && !(item.capability_type === "chat" && item.metadata_available && supportsVision(item))) {
      return false;
    }
    if (tag === "feature:reasoning" && !(item.capability_type === "chat" && item.metadata_available && supportsFeature(item, "reasoning"))) {
      return false;
    }
    if (!query) return true;
    return `${item.name} ${item.external_id} ${item.capability_type} ${typeLabel(item.capability_type)}`
      .toLowerCase()
      .includes(query);
  });
});

const existingMap = computed(
  () => new Map((props.existing || []).map((item) => [itemKey(item), item]))
);

const selectedItems = computed(() => {
  const selected = new Set(selectedKeys.value);
  return items.value.filter((item) => selected.has(itemKey(item)));
});

const addedItems = computed(() =>
  selectedItems.value.filter((item) => !existingMap.value.has(itemKey(item)))
);

const removedItems = computed(() => {
  const selected = new Set(selectedKeys.value);
  return (props.existing || []).filter((item) => !selected.has(itemKey(item)));
});

const hasChanges = computed(() => addedItems.value.length > 0 || removedItems.value.length > 0);

const allFilteredSelected = computed(
  () =>
    filteredItems.value.length > 0 &&
    filteredItems.value.every((item) => selectedKeys.value.includes(itemKey(item)))
);

watch(
  () => [props.open, props.integrationId] as const,
  ([open]) => {
    if (open) void loadCatalog();
  },
  { immediate: true }
);

function itemKey(item: Pick<DiscoveredCapability, "category" | "capability_type" | "external_id">) {
  return `${item.category}:${item.capability_type}:${item.external_id}`;
}

function isSelected(item: DiscoveredCapability) {
  return selectedKeys.value.includes(itemKey(item));
}

function setSelected(item: DiscoveredCapability, checked: boolean | "indeterminate") {
  const selected = new Set(selectedKeys.value);
  const key = itemKey(item);
  if (checked === true) selected.add(key);
  else selected.delete(key);
  selectedKeys.value = [...selected];
}

function toggleFiltered() {
  const selected = new Set(selectedKeys.value);
  for (const item of filteredItems.value) {
    const key = itemKey(item);
    if (allFilteredSelected.value) selected.delete(key);
    else selected.add(key);
  }
  selectedKeys.value = [...selected];
}

function toDiscovered(item: IntegrationCapability): DiscoveredCapability {
  return {
    category: item.category,
    capability_type: item.capability_type,
    external_id: item.external_id,
    name: item.name,
    description: item.description,
    execution_mode: item.execution_mode,
    features: item.features || [],
    input_modalities: item.input_modalities || [],
    output_modalities: item.output_modalities || [],
    context_window: item.context_window,
    max_output_tokens: item.max_output_tokens,
    billing_rates: item.billing_rates || [],
    metadata_available: item.metadata_available,
  };
}

async function loadCatalog() {
  if (!props.integrationId) return;
  loading.value = true;
  errorMessage.value = "";
  keyword.value = "";
  activeTag.value = "all";
  items.value = [];
  selectedKeys.value = [];
  try {
    const result = await DiscoverIntegrationCapabilities(props.integrationId);
    const merged = new Map<string, DiscoveredCapability>();
    for (const item of result.items || []) {
      merged.set(itemKey(item), item);
    }
    const existingList = props.existing || [];
    for (const item of existingList) {
      const key = itemKey(item);
      if (!merged.has(key)) merged.set(key, toDiscovered(item));
    }
    const existingKeys = new Set(existingList.map(itemKey));
    items.value = [...merged.values()].toSorted((left, right) => {
      const leftExisting = existingKeys.has(itemKey(left)) ? 0 : 1;
      const rightExisting = existingKeys.has(itemKey(right)) ? 0 : 1;
      if (leftExisting !== rightExisting) return leftExisting - rightExisting;
      return (left.name || "").localeCompare(right.name || "");
    });
    selectedKeys.value = [...existingKeys];
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : "服务目录加载失败";
  } finally {
    loading.value = false;
  }
}

async function saveSelection() {
  if (!hasChanges.value) return;
  saving.value = true;
  try {
    const toRemove = removedItems.value;
    const toAdd = addedItems.value;
    if (toRemove.length) {
      await Promise.all(toRemove.map((item) => DeleteIntegrationCapability(item.id)));
    }
    if (toAdd.length) {
      await Promise.all(
        toAdd.map((item, index) =>
          CreateIntegrationCapability({
            integration_id: props.integrationId,
            category: item.category,
            capability_type: item.capability_type,
            external_id: item.external_id,
            name: item.name,
            description: item.description,
            execution_mode: item.execution_mode,
            priority: (props.existing?.length || 0) + index,
            context_window: item.context_window,
            max_output_tokens: item.max_output_tokens,
            features: item.features,
            input_modalities: item.input_modalities,
            output_modalities: item.output_modalities,
            billing_rates: item.billing_rates,
            metadata_available: item.metadata_available,
          })
        )
      );
    }
    if (toAdd.length && toRemove.length) {
      toast.success(`已添加 ${toAdd.length} 项，移除 ${toRemove.length} 项服务`);
    } else if (toRemove.length) {
      toast.success(`已移除 ${toRemove.length} 项服务`);
    } else {
      toast.success(`已添加 ${toAdd.length} 项服务`);
    }
    emit("update:open", false);
    emit("imported");
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "保存服务变更失败");
  } finally {
    saving.value = false;
  }
}

function typeLabel(type: string) {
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
  };
  return labels[type] || type;
}

function supportsFeature(item: DiscoveredCapability, feature: string) {
  return (item.features || []).includes(feature);
}

function supportsVision(item: DiscoveredCapability) {
  return supportsFeature(item, "vision") || (item.input_modalities || []).includes("image");
}

function formatTokenLimit(value?: number) {
  if (!value) return "";
  if (value >= 1024 && value < 1_000_000 && value % 1024 === 0) return `${value / 1024}K`;
  if (value >= 1_000_000) return `${Number((value / 1_000_000).toFixed(2))}M`;
  if (value >= 1_000) return `${Number((value / 1_000).toFixed(1))}K`;
  return String(value);
}

function inputLimitLabel(item: DiscoveredCapability) {
  return item.capability_type === "ocr" ? "最大输入" : "上下文";
}

function outputLimitLabel(item: DiscoveredCapability) {
  return item.capability_type === "ocr" ? "最大输出" : "输出";
}

function hasTokenLimit(value?: number) {
  return value !== undefined && value !== null && value > 0;
}

function hasItemDetails(item: DiscoveredCapability) {
  return (
    item.external_id !== item.name ||
    hasTokenLimit(item.context_window) ||
    hasTokenLimit(item.max_output_tokens) ||
    hasBillingDeclaration(item)
  );
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      class="flex h-[calc(100vh-2rem)] max-h-[800px] flex-col gap-0 overflow-hidden p-0 sm:h-[88vh] sm:max-w-4xl"
    >
      <DialogHeader class="shrink-0 px-6 pt-5 pb-4 text-left">
        <DialogTitle>管理服务</DialogTitle>
      </DialogHeader>

      <div class="flex min-h-0 flex-1 flex-col gap-3 border-y px-6 py-4">
        <div class="flex shrink-0 items-center gap-3">
          <div class="relative min-w-0 flex-1">
            <Search
              class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input v-model="keyword" class="pl-9" placeholder="搜索" />
          </div>
          <Button
            variant="outline"
            :disabled="loading || !filteredItems.length"
            @click="toggleFiltered"
          >
            {{ allFilteredSelected ? "取消全选" : "全选" }}
          </Button>
        </div>

        <div
          v-if="!loading && availableTags.length > 1"
          class="flex shrink-0 flex-wrap items-center gap-1.5"
        >
          <button
            v-for="tag in availableTags"
            :key="tag.value"
            type="button"
            class="inline-flex h-7 items-center rounded-full border px-2.5 text-xs font-medium transition-colors"
            :class="
              activeTag === tag.value
                ? 'border-pill-active-icon/40 bg-pill-active text-pill-active-icon'
                : 'border-[var(--hairline)] bg-surface text-muted-foreground hover:bg-surface-hover hover:text-foreground'
            "
            @click="activeTag = tag.value"
          >
            {{ tag.label }}
          </button>
        </div>

        <div
          v-if="loading"
          class="grid min-h-0 flex-1 content-start gap-2 overflow-hidden sm:grid-cols-2"
        >
          <Skeleton v-for="index in 8" :key="index" class="h-24 rounded-lg" />
        </div>

        <Empty v-else-if="errorMessage" class="min-h-0 flex-1">
          <EmptyHeader>
            <EmptyMedia variant="icon"><Box /></EmptyMedia>
            <EmptyTitle>服务目录加载失败</EmptyTitle>
            <EmptyDescription>{{ errorMessage }}</EmptyDescription>
          </EmptyHeader>
          <Button variant="outline" @click="loadCatalog">重新加载</Button>
        </Empty>

        <Empty v-else-if="!items.length" class="min-h-0 flex-1">
          <EmptyHeader>
            <EmptyMedia variant="icon"><Box /></EmptyMedia>
            <EmptyTitle>暂无可用服务</EmptyTitle>
            <EmptyDescription>当前集成未发现可配置的服务。</EmptyDescription>
          </EmptyHeader>
        </Empty>

        <FieldSet
          v-else
          aria-label="选择要启用的服务"
          class="min-h-0 flex-1 gap-2 overflow-y-auto pr-1"
        >
          <div class="flex flex-col gap-0.5 sm:flex-row sm:items-center sm:justify-between">
            <div class="text-sm font-medium">勾选需要保留或新增的服务</div>
            <FieldDescription class="mt-0! text-xs">
              已选 {{ selectedItems.length }} / {{ items.length }} 项
              <template v-if="addedItems.length"> · 新增 {{ addedItems.length }}</template>
              <template v-if="removedItems.length"> · 移除 {{ removedItems.length }}</template>
            </FieldDescription>
          </div>
          <FieldGroup class="grid gap-2 sm:grid-cols-2">
            <Field
              v-for="item in filteredItems"
              :key="itemKey(item)"
              orientation="horizontal"
              :class="
                cn(
                  'items-start rounded-lg border p-3 transition-colors',
                  isSelected(item) && 'border-primary/50 bg-primary/[0.03]'
                )
              "
            >
              <Checkbox
                :id="`catalog-${itemKey(item)}`"
                class="mt-0.5"
                :model-value="isSelected(item)"
                @update:model-value="setSelected(item, $event)"
              />
              <span
                :class="
                  cn(
                    'flex size-8 shrink-0 items-center justify-center rounded-md bg-muted/70',
                    usesDarkModelIconBackground(item.external_id, providerKey) && 'bg-slate-950'
                  )
                "
              >
                <img
                  v-if="getModelIcon(item.external_id, providerKey)"
                  :src="getModelIcon(item.external_id, providerKey)"
                  alt=""
                  aria-hidden="true"
                  class="size-5 object-contain"
                />
                <Box v-else class="size-4 text-muted-foreground" aria-hidden="true" />
              </span>
              <FieldContent class="min-w-0 gap-2">
                <div class="flex min-w-0 items-center gap-2">
                  <FieldLabel
                    :for="`catalog-${itemKey(item)}`"
                    class="min-w-0 flex-1 cursor-pointer"
                  >
                    <FieldTitle class="truncate text-sm">{{ item.name }}</FieldTitle>
                  </FieldLabel>
                  <Badge variant="secondary">{{ typeLabel(item.capability_type) }}</Badge>
                  <template v-if="item.capability_type === 'chat' && item.metadata_available">
                    <Badge variant="outline">{{ supportsVision(item) ? "视觉" : "纯文本" }}</Badge>
                    <Badge variant="outline">{{
                      supportsFeature(item, "reasoning") ? "思考" : "非思考"
                    }}</Badge>
                  </template>
                </div>
                <div v-if="hasItemDetails(item)" class="flex min-w-0 items-center gap-2 text-xs">
                  <span
                    v-if="item.external_id !== item.name"
                    class="min-w-0 flex-1 truncate font-mono text-muted-foreground"
                  >
                    {{ item.external_id }}
                  </span>
                  <span v-else class="min-w-0 flex-1" />
                  <span
                    v-if="hasTokenLimit(item.context_window)"
                    class="shrink-0 text-muted-foreground"
                    >{{ inputLimitLabel(item) }}
                    <strong class="ml-1 font-medium text-foreground tabular-nums">{{
                      formatTokenLimit(item.context_window)
                    }}</strong></span
                  >
                  <span
                    v-if="hasTokenLimit(item.max_output_tokens)"
                    class="shrink-0 text-muted-foreground"
                    >{{ outputLimitLabel(item) }}
                    <strong class="ml-1 font-medium text-foreground tabular-nums">{{
                      formatTokenLimit(item.max_output_tokens)
                    }}</strong></span
                  >
                  <span
                    v-if="hasBillingDeclaration(item)"
                    class="max-w-48 shrink-0 truncate text-muted-foreground"
                    :title="formatBillingDeclaration(item)"
                  >
                    <strong class="ml-1 font-medium text-foreground tabular-nums">{{
                      formatBillingDeclaration(item)
                    }}</strong></span
                  >
                </div>
              </FieldContent>
            </Field>
          </FieldGroup>
        </FieldSet>
      </div>

      <DialogFooter class="shrink-0 px-6 py-4">
        <Button variant="outline" @click="emit('update:open', false)">取消</Button>
        <Button :disabled="saving || !hasChanges" @click="saveSelection">
          {{ saving ? "保存中…" : "保存" }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
