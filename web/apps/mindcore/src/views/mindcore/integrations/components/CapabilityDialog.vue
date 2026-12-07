<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { toast } from "vue-sonner";
import {
  CAPABILITY_CATEGORY,
  CreateIntegrationCapability,
  UpdateIntegrationCapability,
  type CapabilityCategory,
  type CapabilityBillingMetric,
  type CapabilityExecutionMode,
  type IntegrationCapability,
} from "@cool/api/mindcore/v1/integration";
import { Button } from "@cool/ui/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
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
import { Switch } from "@cool/ui/components/ui/switch";
import { Textarea } from "@cool/ui/components/ui/textarea";

const props = defineProps<{
  open: boolean;
  integrationId: string;
  capability?: IntegrationCapability | null;
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  saved: [capability: IntegrationCapability];
}>();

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
  features: "",
  inputModalities: "",
  outputModalities: "",
  supportedFormats: "",
  billingMetric: "" as CapabilityBillingMetric | "",
  billingUnitQuantity: 1,
  billingPrice: "" as string | number,
});

const isEdit = computed(() => Boolean(props.capability?.id));
const supportsTokenLimits = computed(
  () => form.category === CAPABILITY_CATEGORY.MODEL || form.capabilityType === "ocr"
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
      { value: "asr", label: "语音识别 ASR" },
      { value: "audio_event", label: "音频事件识别" },
      { value: "ocr", label: "文字识别 OCR" },
      { value: "document_parse", label: "文档解析" },
      { value: "web_search", label: "联网搜索" },
    ];
  }
  return [
    { value: "image_generation", label: "图片生成" },
    { value: "video_generation", label: "视频生成" },
    { value: "tts", label: "语音合成 TTS" },
  ];
});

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
    form.contextWindow = item?.context_window;
    form.maxOutputTokens = item?.max_output_tokens;
    form.dimensions = item?.dimensions;
    form.features = (item?.features || []).join(", ");
    form.inputModalities = (item?.input_modalities || []).join(", ");
    form.outputModalities = (item?.output_modalities || []).join(", ");
    form.supportedFormats = (item?.supported_formats || []).join(", ");
    const rate = item?.billing_rates?.[0];
    form.billingMetric = rate?.metric || "";
    form.billingUnitQuantity = rate?.unit_quantity || 1;
    form.billingPrice = rate?.price ?? "";
  },
  { immediate: true }
);

watch(
  () => form.category,
  () => {
    if (!isEdit.value) form.capabilityType = capabilityTypes.value[0]?.value || "";
  }
);

function splitValues(value: string) {
  return value
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

async function save() {
  if (!form.name.trim() || !form.externalId.trim() || !form.capabilityType) {
    toast.error("请填写服务名称、类型和上游标识");
    return;
  }
  saving.value = true;
  try {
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
      features: splitValues(form.features),
      input_modalities: splitValues(form.inputModalities),
      output_modalities: splitValues(form.outputModalities),
      supported_formats: splitValues(form.supportedFormats),
      billing_rates: form.billingMetric
        ? [
            {
              metric: form.billingMetric,
              unit_quantity: Number(form.billingUnitQuantity || 1),
              ...(form.billingPrice === "" ? {} : { price: Number(form.billingPrice) }),
              currency: "CNY",
            },
          ]
        : [],
      metadata_available: Boolean(form.billingMetric),
    };
    const result = isEdit.value
      ? await UpdateIntegrationCapability(props.capability!.id, values)
      : await CreateIntegrationCapability({
          integration_id: props.integrationId,
          category: form.category,
          capability_type: form.capabilityType,
          ...values,
        });
    toast.success(isEdit.value ? "服务已更新" : "服务已添加");
    emit("saved", result);
    emit("update:open", false);
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="max-h-[86vh] max-w-2xl overflow-y-auto">
      <DialogHeader>
        <DialogTitle>{{ isEdit ? "编辑服务" : "添加服务" }}</DialogTitle>
        <DialogDescription>配置当前集成提供的可调用服务。</DialogDescription>
      </DialogHeader>

      <div class="grid gap-5 py-2 sm:grid-cols-2">
        <div class="space-y-2">
          <Label>服务分类</Label>
          <Select v-model="form.category" :disabled="isEdit">
            <SelectTrigger><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem :value="CAPABILITY_CATEGORY.MODEL">模型</SelectItem>
              <SelectItem :value="CAPABILITY_CATEGORY.PROCESSOR">工具</SelectItem>
              <SelectItem :value="CAPABILITY_CATEGORY.GENERATION">生成</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="space-y-2">
          <Label>服务类型</Label>
          <Select v-model="form.capabilityType" :disabled="isEdit">
            <SelectTrigger><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="item in capabilityTypes" :key="item.value" :value="item.value">{{
                item.label
              }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="space-y-2">
          <Label>显示名称</Label>
          <Input v-model="form.name" placeholder="例如：Qwen3.5 8B" />
        </div>
        <div class="space-y-2">
          <Label>上游标识</Label>
          <Input v-model="form.externalId" placeholder="模型名或供应商服务 ID" />
        </div>
        <div class="space-y-2">
          <Label>执行方式</Label>
          <Select v-model="form.executionMode">
            <SelectTrigger><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="CAPABILITY_EXECUTION_MODE_SYNC">同步</SelectItem>
              <SelectItem value="CAPABILITY_EXECUTION_MODE_STREAMING">流式</SelectItem>
              <SelectItem value="CAPABILITY_EXECUTION_MODE_ASYNC">异步任务</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="space-y-2">
          <Label>优先级</Label>
          <Input v-model.number="form.priority" type="number" min="0" />
        </div>
        <div v-if="supportsTokenLimits" class="space-y-2">
          <Label>{{ form.capabilityType === "ocr" ? "最大输入 Token" : "上下文长度" }}</Label>
          <Input v-model.number="form.contextWindow" type="number" min="1" />
        </div>
        <div v-if="supportsTokenLimits && form.capabilityType !== 'rerank'" class="space-y-2">
          <Label>{{ form.capabilityType === "embedding" ? "向量维度" : "最大输出 Token" }}</Label>
          <Input
            v-if="form.capabilityType === 'embedding'"
            v-model.number="form.dimensions"
            type="number"
            min="1"
          />
          <Input v-else v-model.number="form.maxOutputTokens" type="number" min="1" />
        </div>
        <div class="space-y-2 sm:col-span-2">
          <Label>服务特性</Label>
          <Input
            v-model="form.features"
            placeholder="逗号分隔，例如 tool_calling, reasoning, vision"
          />
        </div>
        <div class="space-y-2">
          <Label>输入模态</Label>
          <Input v-model="form.inputModalities" placeholder="text, image, audio" />
        </div>
        <div class="space-y-2">
          <Label>输出模态</Label>
          <Input v-model="form.outputModalities" placeholder="text, vector, image" />
        </div>
        <div class="space-y-2 sm:col-span-2">
          <Label>支持格式</Label>
          <Input v-model="form.supportedFormats" placeholder="pdf, docx, png, mp3" />
        </div>
        <div class="space-y-2 sm:col-span-2">
          <Label>计费声明</Label>
          <div class="grid gap-2 sm:grid-cols-[1.4fr_1fr_1fr]">
            <Select v-model="form.billingMetric">
              <SelectTrigger><SelectValue placeholder="选择计费维度" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="CAPABILITY_BILLING_METRIC_REQUEST">按次</SelectItem>
                <SelectItem value="CAPABILITY_BILLING_METRIC_INPUT_TOKENS">输入 Token</SelectItem>
                <SelectItem value="CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS">输出 Token</SelectItem>
                <SelectItem value="CAPABILITY_BILLING_METRIC_IMAGE">图片</SelectItem>
                <SelectItem value="CAPABILITY_BILLING_METRIC_VIDEO">视频</SelectItem>
                <SelectItem value="CAPABILITY_BILLING_METRIC_AUDIO_DURATION_MS"
                  >音频时长</SelectItem
                >
                <SelectItem value="CAPABILITY_BILLING_METRIC_CHARACTER">字符</SelectItem>
                <SelectItem value="CAPABILITY_BILLING_METRIC_DOCUMENT_PAGE">文档页</SelectItem>
              </SelectContent>
            </Select>
            <Input
              v-model.number="form.billingUnitQuantity"
              type="number"
              min="1"
              placeholder="计费单位"
            />
            <Input
              v-model="form.billingPrice"
              type="number"
              min="0"
              step="0.0001"
              placeholder="单价（元）"
            />
          </div>
          <p class="text-xs text-muted-foreground">只声明已确认的人民币价格；未知价格可留空。</p>
        </div>
        <div class="space-y-2 sm:col-span-2">
          <Label>说明</Label>
          <Textarea v-model="form.description" placeholder="服务用途、限制或计费说明" />
        </div>
        <div
          class="flex items-center justify-between rounded-md border border-border px-3 py-3 sm:col-span-2"
        >
          <div>
            <Label>设为同类型默认服务</Label>
            <p class="mt-1 text-xs text-muted-foreground">未指定服务时优先使用。</p>
          </div>
          <Switch v-model:checked="form.isDefault" />
        </div>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="emit('update:open', false)">取消</Button>
        <Button :disabled="saving" @click="save">{{ saving ? "保存中…" : "保存服务" }}</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
