<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { Plus, Trash2 } from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  CAPABILITY_CATEGORY,
  CreateIntegrationCapability,
  UpdateIntegrationCapability,
  type CapabilityBillingMetric,
  type CapabilityCategory,
  type CapabilityExecutionMode,
  type IntegrationCapability,
} from "@cool/api/mindcore/v1/integration";
import { Badge } from "@cool/ui/components/ui/badge";
import { Button } from "@cool/ui/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cool/ui/components/ui/dialog";
import { Input } from "@cool/ui/components/ui/input";
import { Label } from "@cool/ui/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { Switch } from "@cool/ui/components/ui/switch";
import { Textarea } from "@cool/ui/components/ui/textarea";

interface BillingRateRow {
  metric: CapabilityBillingMetric | "";
  unitQuantity: number;
  price: string | number;
  currency: string;
}

const props = defineProps<{
  open: boolean;
  integrationId: string;
  capability?: IntegrationCapability | null;
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  saved: [capability: IntegrationCapability];
}>();

const FEATURE_OPTIONS = [
  { value: "vision", label: "视觉" },
  { value: "reasoning", label: "思考" },
  { value: "tool_calling", label: "工具调用" },
  { value: "structured_output", label: "结构化输出" },
] as const;

const INPUT_MODALITY_OPTIONS = [
  { value: "text", label: "文本" },
  { value: "image", label: "图片" },
  { value: "audio", label: "音频" },
  { value: "video", label: "视频" },
] as const;

const OUTPUT_MODALITY_OPTIONS = [
  { value: "text", label: "文本" },
  { value: "vector", label: "向量" },
  { value: "scores", label: "分数" },
  { value: "image", label: "图片" },
  { value: "audio", label: "音频" },
  { value: "video", label: "视频" },
] as const;

const BILLING_METRIC_OPTIONS: Array<{ value: CapabilityBillingMetric; label: string }> = [
  { value: "CAPABILITY_BILLING_METRIC_INPUT_TOKENS", label: "输入 Token" },
  { value: "CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS", label: "输出 Token" },
  { value: "CAPABILITY_BILLING_METRIC_REQUEST", label: "按次" },
  { value: "CAPABILITY_BILLING_METRIC_IMAGE", label: "图片" },
  { value: "CAPABILITY_BILLING_METRIC_VIDEO", label: "视频" },
  { value: "CAPABILITY_BILLING_METRIC_AUDIO_DURATION_MS", label: "音频时长" },
  { value: "CAPABILITY_BILLING_METRIC_CHARACTER", label: "字符" },
  { value: "CAPABILITY_BILLING_METRIC_DOCUMENT_PAGE", label: "文档页" },
];

const saving = ref(false);
const form = reactive({
  category: CAPABILITY_CATEGORY.MODEL as CapabilityCategory,
  capabilityType: "chat",
  externalId: "",
  name: "",
  description: "",
  executionMode: "CAPABILITY_EXECUTION_MODE_SYNC" as CapabilityExecutionMode,
  isDefault: false,
  priority: 0,
  contextWindow: undefined as number | undefined,
  maxOutputTokens: undefined as number | undefined,
  dimensions: undefined as number | undefined,
  features: [] as string[],
  inputModalities: [] as string[],
  outputModalities: [] as string[],
  supportedFormats: "",
  billingRates: [] as BillingRateRow[],
});

const isEdit = computed(() => Boolean(props.capability?.id));
const supportsTokenLimits = computed(
  () => form.category === CAPABILITY_CATEGORY.MODEL || form.capabilityType === "ocr"
);
const supportsFileFormats = computed(() =>
  ["ocr", "document_parse", "asr", "audio_event"].includes(form.capabilityType)
);
const capabilityTypes = computed(() => {
  if (form.category === CAPABILITY_CATEGORY.MODEL) {
    return [
      { value: "chat", label: "对话模型" },
      { value: "embedding", label: "向量模型" },
      { value: "rerank", label: "重排模型" },
    ];
  }
  if (form.category === CAPABILITY_CATEGORY.PROCESSOR) {
    return [
      { value: "asr", label: "语音识别" },
      { value: "audio_event", label: "音频事件" },
      { value: "ocr", label: "OCR" },
      { value: "document_parse", label: "文档解析" },
      { value: "web_search", label: "联网搜索" },
    ];
  }
  return [
    { value: "image_generation", label: "图片生成" },
    { value: "video_generation", label: "视频生成" },
    { value: "tts", label: "语音合成" },
  ];
});

const currentCategoryLabel = computed(() => {
  if (form.category === CAPABILITY_CATEGORY.MODEL) return "模型";
  if (form.category === CAPABILITY_CATEGORY.PROCESSOR) return "工具";
  return "生成";
});

const currentTypeLabel = computed(
  () => capabilityTypes.value.find((t) => t.value === form.capabilityType)?.label || form.capabilityType
);

function toggleListValue(list: string[], value: string) {
  const idx = list.indexOf(value);
  if (idx >= 0) list.splice(idx, 1);
  else list.push(value);
}

function addBillingRate() {
  const used = new Set(form.billingRates.map((r) => r.metric));
  const nextMetric =
    BILLING_METRIC_OPTIONS.find((opt) => !used.has(opt.value))?.value ||
    "CAPABILITY_BILLING_METRIC_REQUEST";
  const defaultUnit =
    nextMetric === "CAPABILITY_BILLING_METRIC_INPUT_TOKENS" ||
    nextMetric === "CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS"
      ? 1_000_000
      : 1;
  form.billingRates.push({
    metric: nextMetric,
    unitQuantity: defaultUnit,
    price: "",
    currency: "CNY",
  });
}

function splitValues(value: string) {
  return value
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

watch(
  () => props.open,
  (open) => {
    if (!open) return;
    const item = props.capability;
    form.category = item?.category || CAPABILITY_CATEGORY.MODEL;
    form.capabilityType = item?.capability_type || "chat";
    form.externalId = item?.external_id || "";
    form.name = item?.name || "";
    form.description = item?.description || "";
    form.executionMode = item?.execution_mode || "CAPABILITY_EXECUTION_MODE_SYNC";
    form.isDefault = Boolean(item?.is_default);
    form.priority = item?.priority || 0;
    form.contextWindow = item?.context_window || undefined;
    form.maxOutputTokens = item?.max_output_tokens || undefined;
    form.dimensions = item?.dimensions || undefined;
    form.features = [...(item?.features || [])];
    form.inputModalities = [...(item?.input_modalities || [])];
    form.outputModalities = [...(item?.output_modalities || [])];
    form.supportedFormats = (item?.supported_formats || []).join(", ");
    form.billingRates = (item?.billing_rates || []).map((rate) => ({
      metric: rate.metric,
      unitQuantity: Number(rate.unit_quantity || 1),
      price: rate.price ?? "",
      currency: rate.currency || "CNY",
    }));
  },
  { immediate: true }
);

watch(
  () => form.category,
  () => {
    if (!isEdit.value) form.capabilityType = capabilityTypes.value[0]?.value || "";
  }
);

async function save() {
  if (!form.name.trim() || !form.externalId.trim() || !form.capabilityType) {
    toast.error("请填写显示名称和上游标识");
    return;
  }
  saving.value = true;
  try {
    const billingRates = form.billingRates
      .filter((rate) => Boolean(rate.metric))
      .map((rate) => ({
        metric: rate.metric as CapabilityBillingMetric,
        unit_quantity: Number(rate.unitQuantity || 1),
        ...(rate.price === "" ? {} : { price: Number(rate.price) }),
        currency: rate.currency || "CNY",
      }));

    const values = {
      external_id: form.externalId.trim(),
      name: form.name.trim(),
      description: form.description.trim(),
      execution_mode: form.executionMode,
      is_default: form.isDefault,
      priority: Number(form.priority || 0),
      context_window: supportsTokenLimits.value ? form.contextWindow || undefined : undefined,
      max_output_tokens:
        form.capabilityType === "chat" || form.capabilityType === "ocr"
          ? form.maxOutputTokens || undefined
          : undefined,
      dimensions: form.capabilityType === "embedding" ? form.dimensions || undefined : undefined,
      features: [...form.features],
      input_modalities: [...form.inputModalities],
      output_modalities: [...form.outputModalities],
      supported_formats: supportsFileFormats.value ? splitValues(form.supportedFormats) : [],
      billing_rates: billingRates,
      metadata_available: Boolean(
        props.capability?.metadata_available ||
          billingRates.length ||
          form.contextWindow ||
          form.maxOutputTokens ||
          form.features.length
      ),
    };
    const result = isEdit.value
      ? await UpdateIntegrationCapability(props.capability!.id, values)
      : await CreateIntegrationCapability({
          integration_id: props.integrationId,
          category: form.category,
          capability_type: form.capabilityType,
          ...values,
        });
    toast.success(isEdit.value ? "已保存" : "已添加");
    emit("saved", result);
    emit("update:open", false);
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "保存失败");
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      class="flex max-h-[min(780px,calc(100vh-3rem))] w-[calc(100vw-2rem)] flex-col gap-0 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface p-0 shadow-[var(--popover-shadow)] sm:max-w-3xl"
    >
      <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4 pr-12 text-left">
        <div class="flex flex-wrap items-center gap-2">
          <DialogTitle class="text-base font-semibold tracking-tight text-foreground">
            {{ isEdit ? "编辑服务" : "添加服务" }}
          </DialogTitle>
          <template v-if="isEdit">
            <Badge variant="secondary" class="h-5 px-2 text-[11px] font-normal">
              {{ currentCategoryLabel }}
            </Badge>
            <Badge variant="outline" class="h-5 px-2 text-[11px] font-normal">
              {{ currentTypeLabel }}
            </Badge>
          </template>
        </div>
      </DialogHeader>

      <form
        id="capability-edit-form"
        class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-5"
        @submit.prevent="save"
      >
        <section class="space-y-4 rounded-xl border border-[var(--hairline)] bg-canvas/35 p-4">
          <div class="grid gap-4 sm:grid-cols-2">
            <template v-if="!isEdit">
              <div class="space-y-1.5">
                <Label class="text-xs font-medium text-foreground">服务分类</Label>
                <Select v-model="form.category">
                  <SelectTrigger
                    class="h-9 w-full rounded-xl border-[var(--hairline)] bg-surface shadow-none"
                  >
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem :value="CAPABILITY_CATEGORY.MODEL">模型</SelectItem>
                    <SelectItem :value="CAPABILITY_CATEGORY.PROCESSOR">工具</SelectItem>
                    <SelectItem :value="CAPABILITY_CATEGORY.GENERATION">生成</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs font-medium text-foreground">服务类型</Label>
                <Select v-model="form.capabilityType">
                  <SelectTrigger
                    class="h-9 w-full rounded-xl border-[var(--hairline)] bg-surface shadow-none"
                  >
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="item in capabilityTypes" :key="item.value" :value="item.value">
                      {{ item.label }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </template>

            <div class="space-y-1.5">
              <Label for="cap-name" class="text-xs font-medium text-foreground">
                显示名称 <span class="text-destructive">*</span>
              </Label>
              <Input
                id="cap-name"
                v-model="form.name"
                placeholder="例如：Qwen3.5 8B"
                class="h-9 rounded-xl border-[var(--hairline)] bg-surface shadow-none"
              />
            </div>

            <div class="space-y-1.5">
              <Label for="cap-external-id" class="text-xs font-medium text-foreground">
                上游标识 <span class="text-destructive">*</span>
              </Label>
              <Input
                id="cap-external-id"
                v-model="form.externalId"
                placeholder="模型名或服务 ID"
                class="h-9 rounded-xl border-[var(--hairline)] bg-surface font-mono text-xs shadow-none"
              />
            </div>

            <div class="space-y-1.5">
              <Label class="text-xs font-medium text-foreground">执行方式</Label>
              <Select v-model="form.executionMode">
                <SelectTrigger
                  class="h-9 w-full rounded-xl border-[var(--hairline)] bg-surface shadow-none"
                >
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="CAPABILITY_EXECUTION_MODE_SYNC">同步</SelectItem>
                  <SelectItem value="CAPABILITY_EXECUTION_MODE_STREAMING">流式</SelectItem>
                  <SelectItem value="CAPABILITY_EXECUTION_MODE_ASYNC">异步任务</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div class="space-y-1.5">
              <Label for="cap-priority" class="text-xs font-medium text-foreground">优先级</Label>
              <Input
                id="cap-priority"
                v-model.number="form.priority"
                type="number"
                min="0"
                class="h-9 rounded-xl border-[var(--hairline)] bg-surface tabular-nums shadow-none"
              />
            </div>
          </div>
        </section>

        <section class="space-y-4 rounded-xl border border-[var(--hairline)] bg-canvas/35 p-4">
          <div v-if="supportsTokenLimits" class="grid gap-4 sm:grid-cols-2">
            <div class="space-y-1.5">
              <Label for="cap-context" class="text-xs font-medium text-foreground">
                {{ form.capabilityType === "ocr" ? "最大输入 Token" : "上下文长度" }}
              </Label>
              <Input
                id="cap-context"
                v-model.number="form.contextWindow"
                type="number"
                min="1"
                placeholder="例如：131072"
                class="h-9 rounded-xl border-[var(--hairline)] bg-surface tabular-nums shadow-none"
              />
            </div>
            <div v-if="form.capabilityType !== 'rerank'" class="space-y-1.5">
              <Label for="cap-output" class="text-xs font-medium text-foreground">
                {{ form.capabilityType === "embedding" ? "向量维度" : "最大输出 Token" }}
              </Label>
              <Input
                v-if="form.capabilityType === 'embedding'"
                id="cap-output"
                v-model.number="form.dimensions"
                type="number"
                min="1"
                placeholder="例如：1024"
                class="h-9 rounded-xl border-[var(--hairline)] bg-surface tabular-nums shadow-none"
              />
              <Input
                v-else
                id="cap-output"
                v-model.number="form.maxOutputTokens"
                type="number"
                min="1"
                placeholder="例如：8192"
                class="h-9 rounded-xl border-[var(--hairline)] bg-surface tabular-nums shadow-none"
              />
            </div>
          </div>

          <div v-if="form.capabilityType === 'chat'" class="space-y-2">
            <Label class="text-xs font-medium text-foreground">能力特性</Label>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="opt in FEATURE_OPTIONS"
                :key="opt.value"
                type="button"
                class="inline-flex h-7 items-center rounded-full border px-3 text-xs font-medium transition-colors"
                :class="
                  form.features.includes(opt.value)
                    ? 'border-pill-active-icon/40 bg-pill-active text-pill-active-icon'
                    : 'border-[var(--hairline)] bg-surface text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                "
                @click="toggleListValue(form.features, opt.value)"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>

          <div class="grid gap-4 sm:grid-cols-2">
            <div class="space-y-2">
              <Label class="text-xs font-medium text-foreground">输入模态</Label>
              <div class="flex flex-wrap gap-1.5">
                <button
                  v-for="opt in INPUT_MODALITY_OPTIONS"
                  :key="opt.value"
                  type="button"
                  class="inline-flex h-7 items-center rounded-full border px-2.5 text-xs font-medium transition-colors"
                  :class="
                    form.inputModalities.includes(opt.value)
                      ? 'border-pill-active-icon/40 bg-pill-active text-pill-active-icon'
                      : 'border-[var(--hairline)] bg-surface text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                  "
                  @click="toggleListValue(form.inputModalities, opt.value)"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>

            <div class="space-y-2">
              <Label class="text-xs font-medium text-foreground">输出模态</Label>
              <div class="flex flex-wrap gap-1.5">
                <button
                  v-for="opt in OUTPUT_MODALITY_OPTIONS"
                  :key="opt.value"
                  type="button"
                  class="inline-flex h-7 items-center rounded-full border px-2.5 text-xs font-medium transition-colors"
                  :class="
                    form.outputModalities.includes(opt.value)
                      ? 'border-pill-active-icon/40 bg-pill-active text-pill-active-icon'
                      : 'border-[var(--hairline)] bg-surface text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                  "
                  @click="toggleListValue(form.outputModalities, opt.value)"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>
          </div>

          <div v-if="supportsFileFormats" class="space-y-1.5">
            <Label for="cap-formats" class="text-xs font-medium text-foreground">支持格式</Label>
            <Input
              id="cap-formats"
              v-model="form.supportedFormats"
              placeholder="逗号分隔，例如：pdf, docx, png, mp3"
              class="h-9 rounded-xl border-[var(--hairline)] bg-surface shadow-none"
            />
          </div>
        </section>

        <section class="space-y-3 rounded-xl border border-[var(--hairline)] bg-canvas/35 p-4">
          <div class="flex items-center justify-between gap-2">
            <Label class="text-xs font-medium text-foreground">计费（人民币）</Label>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              class="h-7 rounded-lg px-2 text-xs text-muted-foreground hover:text-foreground"
              @click="addBillingRate"
            >
              <Plus class="size-3.5" />添加计费项
            </Button>
          </div>

          <div v-if="form.billingRates.length" class="space-y-2">
            <div
              v-for="(rate, index) in form.billingRates"
              :key="index"
              class="grid items-center gap-2 sm:grid-cols-[1.35fr_1fr_1fr_auto]"
            >
              <Select v-model="rate.metric">
                <SelectTrigger
                  class="h-9 w-full rounded-xl border-[var(--hairline)] bg-surface shadow-none"
                >
                  <SelectValue placeholder="计费维度" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem
                    v-for="opt in BILLING_METRIC_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <Input
                v-model.number="rate.unitQuantity"
                type="number"
                min="1"
                placeholder="计费单位"
                class="h-9 rounded-xl border-[var(--hairline)] bg-surface tabular-nums shadow-none"
              />
              <Input
                v-model="rate.price"
                type="number"
                min="0"
                step="0.0001"
                placeholder="单价（元）"
                class="h-9 rounded-xl border-[var(--hairline)] bg-surface tabular-nums shadow-none"
              />
              <Button
                type="button"
                variant="ghost"
                size="icon"
                class="size-9 rounded-xl text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                @click="form.billingRates.splice(index, 1)"
              >
                <Trash2 class="size-4" />
              </Button>
            </div>
          </div>
          <p v-else class="text-xs text-muted-foreground">未配置计费项</p>
        </section>

        <section class="space-y-4 rounded-xl border border-[var(--hairline)] bg-canvas/35 p-4">
          <div class="flex items-center justify-between gap-4">
            <div>
              <Label for="cap-default" class="text-xs font-medium text-foreground">设为默认服务</Label>
              <p class="mt-0.5 text-xs text-muted-foreground">未指定同类型服务时优先使用</p>
            </div>
            <Switch id="cap-default" v-model="form.isDefault" />
          </div>

          <div class="space-y-1.5 border-t border-[var(--hairline)] pt-3.5">
            <Label for="cap-desc" class="text-xs font-medium text-foreground">说明</Label>
            <Textarea
              id="cap-desc"
              v-model="form.description"
              rows="2"
              placeholder="可选"
              class="min-h-16 resize-none rounded-xl border-[var(--hairline)] bg-surface shadow-none"
            />
          </div>
        </section>
      </form>

      <DialogFooter
        class="shrink-0 gap-2 border-t border-[var(--hairline)] bg-surface px-6 py-3.5"
      >
        <Button
          type="button"
          variant="outline"
          class="h-9 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
          :disabled="saving"
          @click="emit('update:open', false)"
        >
          取消
        </Button>
        <Button
          type="submit"
          form="capability-edit-form"
          class="h-9 rounded-xl px-5 shadow-sm"
          :disabled="saving"
        >
          <Spinner v-if="saving" data-icon="inline-start" />保存
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
