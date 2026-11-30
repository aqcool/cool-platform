<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from "vue";
import { Box, Check, CheckCircle2, CloudOff, PlugZap, Search, Server } from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  CreateIntegrationCapability,
  CreateIntegration,
  DeleteIntegrationCapability,
  DiscoverIntegrationCapabilities,
  DiscoverIntegrationCapabilitiesInput,
  TestIntegration,
  TestIntegrationInput,
  UpdateIntegration,
  type DiscoveredCapability,
  type FormSchemaField,
  type Integration,
  type IntegrationCapability,
  type IntegrationCapabilityInput,
  type IntegrationServiceDescriptor,
  type IntegrationServiceType,
  type IntegrationTemplate,
} from "@/api/mindcore/v1/integration";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
  FieldTitle,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { ScrollArea } from "@/components/ui/scroll-area";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { useConfirm } from "@/composables/useConfirm";
import {
  Stepper,
  StepperIndicator,
  StepperItem,
  StepperSeparator,
  StepperTitle,
  StepperTrigger,
} from "@/components/ui/stepper";
import { Textarea } from "@/components/ui/textarea";
import { cn } from "@/lib/utils";
import {
  getModelIcon,
  getProviderIcon,
  usesDarkModelIconBackground,
  usesDarkProviderIconBackground,
} from "@/views/mindcore/shared/model-icons";
import {
  formatBillingDeclaration,
  hasBillingDeclaration,
} from "@/views/mindcore/integrations/components/billing";

const props = defineProps<{
  open: boolean;
  templates: IntegrationTemplate[];
  templatesLoading?: boolean;
  templatesError?: string;
  integration?: Integration | null;
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  "retry-templates": [];
  saved: [integration: Integration];
}>();

const selectedTemplateKey = ref("");
const formStep = ref(1);
const maxVisitedStep = ref(1);
const saving = ref(false);
const testing = ref(false);
const discovering = ref(false);
const testPassed = ref(false);
const testMessage = ref("");
const discoveryError = ref("");
const discoveredCapabilities = ref<DiscoveredCapability[]>([]);
const selectedCapabilityKeys = ref<string[]>([]);
const capabilityKeyword = ref("");
const providerKeyword = ref("");
const providerFilter = ref("all");
const confirm = useConfirm();
const form = reactive({
  name: "",
  description: "",
  endpoint: "",
  config: {} as Record<string, unknown>,
  credential: {} as Record<string, unknown>,
});

const isEdit = computed(() => Boolean(props.integration?.id));
const selectedTemplate = computed(() =>
  props.templates.find((item) => item.key === selectedTemplateKey.value)
);
const usesGrpcEndpoint = computed(() => selectedTemplate.value?.key === "turboocr");
const endpointLabel = computed(() => (usesGrpcEndpoint.value ? "gRPC 地址" : "服务地址"));
const endpointPlaceholder = computed(() =>
  usesGrpcEndpoint.value ? "grpc://127.0.0.1:50051" : "https://api.example.com/v1"
);
const providerFilters: Array<{
  value: string;
  label: string;
  types: IntegrationServiceType[];
}> = [
  { value: "all", label: "全部", types: [] },
  {
    value: "model",
    label: "模型",
    types: [
      "INTEGRATION_SERVICE_TYPE_CHAT",
      "INTEGRATION_SERVICE_TYPE_EMBEDDING",
      "INTEGRATION_SERVICE_TYPE_RERANK",
    ],
  },
  {
    value: "visual",
    label: "图像与视频",
    types: [
      "INTEGRATION_SERVICE_TYPE_IMAGE_GENERATION",
      "INTEGRATION_SERVICE_TYPE_VIDEO_GENERATION",
    ],
  },
  {
    value: "audio",
    label: "语音与音频",
    types: [
      "INTEGRATION_SERVICE_TYPE_ASR",
      "INTEGRATION_SERVICE_TYPE_AUDIO_EVENT",
      "INTEGRATION_SERVICE_TYPE_TTS",
      "INTEGRATION_SERVICE_TYPE_REALTIME_VOICE",
      "INTEGRATION_SERVICE_TYPE_MUSIC_GENERATION",
    ],
  },
  {
    value: "document",
    label: "文档与识别",
    types: ["INTEGRATION_SERVICE_TYPE_OCR", "INTEGRATION_SERVICE_TYPE_DOCUMENT_PARSE"],
  },
  {
    value: "search",
    label: "联网检索",
    types: ["INTEGRATION_SERVICE_TYPE_WEB_SEARCH"],
  },
];
const availableProviderFilters = computed(() =>
  providerFilters.filter(
    (filter) =>
      filter.value === "all" ||
      props.templates.some((template) =>
        template.services?.some((service) => filter.types.includes(service.type))
      )
  )
);
const activeProviderFilter = computed(() =>
  providerFilters.find((filter) => filter.value === providerFilter.value)
);
const visibleTemplates = computed(() => {
  if (isEdit.value && selectedTemplate.value) return [selectedTemplate.value];
  const keyword = providerKeyword.value.trim().toLowerCase();
  const activeServiceTypes = activeProviderFilter.value?.types || [];
  return props.templates.filter((template) => {
    const matchesKeyword =
      !keyword ||
      `${template.name} ${template.provider_key} ${template.description} ${(template.services || [])
        .map((service) => serviceTypeLabel(service.type))
        .join(" ")}`
        .toLowerCase()
        .includes(keyword);
    const matchesService =
      !activeServiceTypes.length ||
      template.services?.some((service) => activeServiceTypes.includes(service.type));
    return matchesKeyword && matchesService;
  });
});
const hasCustomEndpoint = computed(
  () =>
    !selectedTemplate.value?.default_endpoint?.trim() ||
    String(form.config.endpoint_mode || "") === "custom"
);
const configFields = computed(() => selectedTemplate.value?.config_schema?.fields || []);
const endpointModeField = computed(() =>
  configFields.value.find((field) => field.name === "endpoint_mode")
);
const additionalConfigFields = computed(() =>
  configFields.value.filter((field) => field.name !== "endpoint_mode")
);
const credentialFields = computed(() => selectedTemplate.value?.credential_schema?.fields || []);
const isModelIntegration = computed(
  () =>
    selectedTemplate.value?.capability_categories.length === 1 &&
    selectedTemplate.value.capability_categories[0] === "CAPABILITY_CATEGORY_MODEL"
);
const steps = computed(() => [
  { step: 1, title: "服务商" },
  { step: 2, title: "连接" },
  { step: 3, title: isModelIntegration.value ? "模型" : "服务" },
]);
const verificationBusy = computed(() => testing.value || discovering.value);
const filteredCapabilities = computed(() => {
  const keyword = capabilityKeyword.value.trim().toLowerCase();
  if (!keyword) return discoveredCapabilities.value;
  return discoveredCapabilities.value.filter((item) =>
    `${item.name} ${item.external_id} ${item.capability_type}`.toLowerCase().includes(keyword)
  );
});
const selectedCapabilities = computed(() => {
  const selected = new Set(selectedCapabilityKeys.value);
  return discoveredCapabilities.value.filter((item) => selected.has(capabilityKey(item)));
});
const allFilteredSelected = computed(
  () =>
    filteredCapabilities.value.length > 0 &&
    filteredCapabilities.value.every((item) =>
      selectedCapabilityKeys.value.includes(capabilityKey(item))
    )
);

function handleOpenAutoFocus(event: Event) {
  if (isEdit.value) return;
  event.preventDefault();
  void nextTick(() => {
    document
      .querySelector<HTMLElement>(
        '[data-slot="dialog-content"][data-state="open"] [data-slot="dialog-title"]'
      )
      ?.focus();
  });
}

watch(
  () => props.open,
  (open) => {
    if (!open) return;
    const integration = props.integration;
    selectedTemplateKey.value = integration?.template_key || "";
    formStep.value = integration ? 3 : 1;
    maxVisitedStep.value = integration ? 3 : 1;
    form.name = integration?.name || "";
    form.description = integration?.description || "";
    form.endpoint = integration?.endpoint || "";
    form.config = { ...integration?.config };
    form.credential = {};
    providerKeyword.value = "";
    providerFilter.value = "all";
    resetVerification();
    // 已保存的连接与服务是编辑态的基线，不应依赖再次发现才能显示。
    // 用户修改连接字段时，invalidateVerification 会重新要求验证。
    if (integration) {
      testPassed.value = true;
      void refreshEditCatalog(integration);
    }
  },
  { immediate: true }
);

function resetVerification() {
  testPassed.value = false;
  testMessage.value = "";
  discoveryError.value = "";
  if (isEdit.value) {
    hydrateExistingCapabilities();
  } else {
    discoveredCapabilities.value = [];
    selectedCapabilityKeys.value = [];
  }
  capabilityKeyword.value = "";
}

function invalidateVerification() {
  resetVerification();
  maxVisitedStep.value = Math.min(maxVisitedStep.value, 2);
}

function selectTemplate(template: IntegrationTemplate) {
  if (isEdit.value) return;
  selectedTemplateKey.value = template.key;
  form.endpoint = template.default_endpoint || "";
  form.name = template.name;
  form.description = "";
  form.config = {};
  form.credential = {};
  for (const field of template.config_schema?.fields || []) {
    if (field.default !== undefined) form.config[field.name] = field.default;
  }
  resetVerification();
  maxVisitedStep.value = 1;
}

function handleStepChange(step: number | undefined) {
  if (!step || step > maxVisitedStep.value) return;
  formStep.value = step;
}

function visitStep(step: number) {
  formStep.value = step;
  maxVisitedStep.value = Math.max(maxVisitedStep.value, step);
}

function previousStep() {
  if (formStep.value > 1) formStep.value -= 1;
}

function setConfigField(field: FormSchemaField, value: unknown) {
  form.config[field.name] = field.type === "number" && value !== "" ? Number(value) : value;
  if (field.name === "endpoint_mode") {
    const defaultEndpoint = selectedTemplate.value?.default_endpoint?.trim() || "";
    if (typeof value === "string" && value.includes("://")) form.endpoint = value;
    else if (value === "official") form.endpoint = defaultEndpoint;
    if (value === "custom" && form.endpoint.trim() === defaultEndpoint) form.endpoint = "";
  }
  invalidateVerification();
}

function setCredentialField(field: FormSchemaField, value: unknown) {
  form.credential[field.name] = value;
  invalidateVerification();
}

function isGrpcEndpoint(value: string) {
  const match = value.trim().match(/^(?:(?:grpc|grpcs):\/\/)?(?:\[[^\]]+\]|[^\s/:?#]+):(\d+)$/i);
  if (!match) return false;
  const port = Number(match[1]);
  return Number.isInteger(port) && port >= 1 && port <= 65535;
}

function validateConnection() {
  const template = selectedTemplate.value;
  if (!template) return "请选择服务商";
  if (!form.name.trim()) return "请输入名称";
  if (!form.endpoint.trim()) return usesGrpcEndpoint.value ? "请输入 gRPC 地址" : "请输入服务地址";
  if (usesGrpcEndpoint.value && !isGrpcEndpoint(form.endpoint)) {
    return "gRPC 地址格式应为 host:port、grpc://host:port 或 grpcs://host:port";
  }
  for (const field of configFields.value) {
    if (field.required && !form.config[field.name]) return `请填写${field.label || field.name}`;
  }
  if (!isEdit.value) {
    for (const field of credentialFields.value) {
      if (field.required && !form.credential[field.name])
        return `请填写${field.label || field.name}`;
    }
  }
  return "";
}

function connectionInput() {
  return {
    template_key: selectedTemplateKey.value,
    endpoint: form.endpoint.trim(),
    config: form.config,
    credential: { data: form.credential },
  };
}

async function enterCapabilitySelection() {
  const message = validateConnection();
  if (message) {
    toast.error(message);
    return;
  }
  const passed = await verifyAndDiscover();
  if (!passed) {
    toast.error(testMessage.value || "连接验证失败");
    return;
  }
  visitStep(3);
}

async function verifyAndDiscover(): Promise<boolean> {
  testing.value = true;
  discovering.value = false;
  testPassed.value = false;
  testMessage.value = "";
  discoveryError.value = "";
  if (isEdit.value) {
    hydrateExistingCapabilities();
  } else {
    discoveredCapabilities.value = [];
    selectedCapabilityKeys.value = [];
  }
  try {
    const hasCredential = Object.values(form.credential).some((value) =>
      String(value || "").trim()
    );
    const useSavedConnection = isEdit.value && !hasCredential;
    const result = useSavedConnection
      ? await TestIntegration(props.integration!.id)
      : await TestIntegrationInput(connectionInput());
    testPassed.value = result.success;
    testMessage.value = result.success ? `连接成功 · ${result.latency_ms} ms` : result.message;
    if (!result.success) return false;

    testing.value = false;
    discovering.value = true;
    try {
      const discovery = useSavedConnection
        ? await DiscoverIntegrationCapabilities(props.integration!.id)
        : await DiscoverIntegrationCapabilitiesInput(connectionInput());
      let catalog = [...(discovery.items || [])];
      if (isEdit.value) {
        catalog = mergeWithExistingCapabilities(catalog, props.integration!.capabilities || []);
        selectedCapabilityKeys.value = (props.integration!.capabilities || []).map(capabilityKey);
      }
      discoveredCapabilities.value = catalog.toSorted((left, right) =>
        left.name.localeCompare(right.name)
      );
      if (!discoveredCapabilities.value.length) {
        discoveryError.value = "没有发现可用服务";
      }
    } catch (error) {
      discoveryError.value = error instanceof Error ? error.message : "服务目录加载失败";
    }
    return true;
  } catch (error) {
    testMessage.value = error instanceof Error ? error.message : "连接测试失败";
    return false;
  } finally {
    testing.value = false;
    discovering.value = false;
  }
}

function capabilityKey(
  item: Pick<DiscoveredCapability, "category" | "capability_type" | "external_id">
) {
  return `${item.category}:${item.capability_type}:${item.external_id}`;
}

function existingCapability(item: IntegrationCapability): DiscoveredCapability {
  return {
    category: item.category,
    capability_type: item.capability_type,
    external_id: item.external_id,
    name: item.name,
    description: item.description,
    execution_mode: item.execution_mode,
    features: item.features,
    input_modalities: item.input_modalities,
    output_modalities: item.output_modalities,
    context_window: item.context_window,
    max_output_tokens: item.max_output_tokens,
    billing_rates: item.billing_rates || [],
    metadata_available: item.metadata_available,
  };
}

function hydrateExistingCapabilities() {
  const existing = props.integration?.capabilities || [];
  discoveredCapabilities.value = existing
    .map(existingCapability)
    .toSorted((left, right) => left.name.localeCompare(right.name));
  selectedCapabilityKeys.value = existing.map(capabilityKey);
}

function mergeWithExistingCapabilities(
  catalog: DiscoveredCapability[],
  existing: IntegrationCapability[]
) {
  const merged = new Map(catalog.map((item) => [capabilityKey(item), item]));
  for (const item of existing) {
    const key = capabilityKey(item);
    if (!merged.has(key)) merged.set(key, existingCapability(item));
  }
  return [...merged.values()];
}

async function refreshEditCatalog(integration: Integration) {
  discovering.value = true;
  discoveryError.value = "";
  try {
    const discovery = await DiscoverIntegrationCapabilities(integration.id);
    if (!props.open || props.integration?.id !== integration.id) return;
    discoveredCapabilities.value = mergeWithExistingCapabilities(
      discovery.items || [],
      integration.capabilities || []
    ).toSorted((left, right) => left.name.localeCompare(right.name));
    selectedCapabilityKeys.value = integration.capabilities.map(capabilityKey);
  } catch (error) {
    if (props.open && props.integration?.id === integration.id) {
      discoveryError.value = error instanceof Error ? error.message : "服务目录加载失败";
    }
  } finally {
    if (props.integration?.id === integration.id) discovering.value = false;
  }
}

function isCapabilitySelected(item: DiscoveredCapability) {
  return selectedCapabilityKeys.value.includes(capabilityKey(item));
}

function setCapabilitySelected(item: DiscoveredCapability, checked: boolean | "indeterminate") {
  const key = capabilityKey(item);
  const selected = new Set(selectedCapabilityKeys.value);
  if (checked === true) {
    selected.add(key);
  } else {
    selected.delete(key);
  }
  selectedCapabilityKeys.value = [...selected];
}

function toggleFilteredCapabilities() {
  const selected = new Set(selectedCapabilityKeys.value);
  for (const item of filteredCapabilities.value) {
    const key = capabilityKey(item);
    if (allFilteredSelected.value) {
      selected.delete(key);
    } else {
      selected.add(key);
    }
  }
  selectedCapabilityKeys.value = [...selected];
}

function capabilityTypeLabel(type: string) {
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
  return labels[type] || type;
}

function serviceTypeLabel(type: IntegrationServiceType) {
  const labels: Record<IntegrationServiceType, string> = {
    INTEGRATION_SERVICE_TYPE_CHAT: "对话",
    INTEGRATION_SERVICE_TYPE_EMBEDDING: "向量",
    INTEGRATION_SERVICE_TYPE_RERANK: "重排",
    INTEGRATION_SERVICE_TYPE_IMAGE_GENERATION: "生图",
    INTEGRATION_SERVICE_TYPE_VIDEO_GENERATION: "视频",
    INTEGRATION_SERVICE_TYPE_ASR: "语音识别",
    INTEGRATION_SERVICE_TYPE_AUDIO_EVENT: "音频事件",
    INTEGRATION_SERVICE_TYPE_TTS: "语音合成",
    INTEGRATION_SERVICE_TYPE_OCR: "OCR",
    INTEGRATION_SERVICE_TYPE_DOCUMENT_PARSE: "文档解析",
    INTEGRATION_SERVICE_TYPE_WEB_SEARCH: "搜索",
    INTEGRATION_SERVICE_TYPE_MUSIC_GENERATION: "音乐",
    INTEGRATION_SERVICE_TYPE_REALTIME_VOICE: "实时语音",
  };
  return labels[type];
}

function orderedTemplateServices(template: IntegrationTemplate): IntegrationServiceDescriptor[] {
  const activeTypes = activeProviderFilter.value?.types || [];
  const services = template.services || [];
  const activeServices = services.filter((service) => activeTypes.includes(service.type));
  const remainingServices = services.filter((service) => !activeTypes.includes(service.type));
  return [
    ...activeServices.filter((service) => service.discoverable),
    ...activeServices.filter((service) => !service.discoverable),
    ...remainingServices.filter((service) => service.discoverable),
    ...remainingServices.filter((service) => !service.discoverable),
  ];
}

function previewTemplateServices(template: IntegrationTemplate) {
  return orderedTemplateServices(template).slice(0, 3);
}

function hiddenTemplateServiceCount(template: IntegrationTemplate) {
  return Math.max((template.services?.length || 0) - 3, 0);
}

function templateServiceSummary(template: IntegrationTemplate) {
  return (template.services || []).map((service) => serviceTypeLabel(service.type)).join("、");
}

function supportsFeature(item: DiscoveredCapability, feature: string) {
  return item.features.includes(feature);
}

function supportsVision(item: DiscoveredCapability) {
  return supportsFeature(item, "vision") || item.input_modalities.includes("image");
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

function hasCapabilityDetails(item: DiscoveredCapability) {
  return (
    item.external_id !== item.name ||
    hasTokenLimit(item.context_window) ||
    hasTokenLimit(item.max_output_tokens) ||
    hasBillingDeclaration(item)
  );
}

function selectedCapabilityPayload(): IntegrationCapabilityInput[] {
  const defaultTypes = new Set<string>();
  return selectedCapabilities.value.map((item, index) => {
    const isDefault = !defaultTypes.has(item.capability_type);
    defaultTypes.add(item.capability_type);
    return {
      category: item.category,
      capability_type: item.capability_type,
      external_id: item.external_id,
      name: item.name,
      description: item.description,
      execution_mode: item.execution_mode,
      context_window: item.context_window,
      max_output_tokens: item.max_output_tokens,
      features: item.features,
      input_modalities: item.input_modalities,
      output_modalities: item.output_modalities,
      billing_rates: item.billing_rates,
      metadata_available: item.metadata_available,
      is_default: isDefault,
      priority: index,
    };
  });
}

function editCapabilityChanges() {
  const existing = props.integration?.capabilities || [];
  const existingKeys = new Set(existing.map(capabilityKey));
  const selectedKeys = new Set(selectedCapabilityKeys.value);
  return {
    added: selectedCapabilities.value.filter((item) => !existingKeys.has(capabilityKey(item))),
    removed: existing.filter((item) => !selectedKeys.has(capabilityKey(item))),
  };
}

async function syncEditCapabilities() {
  if (!props.integration) return;
  const { added, removed } = editCapabilityChanges();
  await Promise.all(removed.map((item) => DeleteIntegrationCapability(item.id)));

  const existingTypes = new Set(
    props.integration.capabilities
      .filter((item) => !removed.some((removedItem) => removedItem.id === item.id))
      .map((item) => item.capability_type)
  );
  await Promise.all(
    added.map((item, index) => {
      const isDefault = !existingTypes.has(item.capability_type);
      existingTypes.add(item.capability_type);
      return CreateIntegrationCapability({
        integration_id: props.integration!.id,
        category: item.category,
        capability_type: item.capability_type,
        external_id: item.external_id,
        name: item.name,
        description: item.description,
        execution_mode: item.execution_mode,
        is_default: isDefault,
        priority: props.integration!.capabilities.length + index,
        context_window: item.context_window,
        max_output_tokens: item.max_output_tokens,
        features: item.features,
        input_modalities: item.input_modalities,
        output_modalities: item.output_modalities,
        billing_rates: item.billing_rates,
        metadata_available: item.metadata_available,
      });
    })
  );
}

async function save() {
  const message = validateConnection();
  if (message) {
    toast.error(message);
    return;
  }
  if (!testPassed.value || !selectedCapabilities.value.length) {
    toast.error("请完成连接验证并选择要启用的服务");
    return;
  }
  if (isEdit.value) {
    const { removed } = editCapabilityChanges();
    if (removed.length) {
      const approved = await confirm.show({
        title: `移除 ${removed.length} 项服务？`,
        content: "保存后，项目和工作流将不能再调用这些服务。",
        confirmText: "移除并保存",
        confirmVariant: "destructive",
      });
      if (!approved) return;
    }
  }
  saving.value = true;
  try {
    const hasCredential = Object.values(form.credential).some((value) =>
      String(value || "").trim()
    );
    const credential = hasCredential ? { data: form.credential } : undefined;
    const payload = {
      name: form.name.trim(),
      description: form.description.trim(),
      endpoint: form.endpoint.trim(),
      config: form.config,
      credential,
    };
    const result = isEdit.value
      ? await UpdateIntegration(props.integration!.id, payload)
      : await CreateIntegration({
          template_key: selectedTemplateKey.value,
          ...payload,
          credential: credential!,
          capabilities: selectedCapabilityPayload(),
          validate_connection: true,
        });
    if (isEdit.value) await syncEditCapabilities();
    toast.success(isEdit.value ? "集成已更新" : "集成已创建");
    emit("saved", result);
    emit("update:open", false);
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "保存集成失败");
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      class="flex h-[calc(100vh-2rem)] max-h-[780px] flex-col gap-0 overflow-hidden p-0 sm:h-[88vh] sm:max-w-5xl"
      @open-auto-focus="handleOpenAutoFocus"
    >
      <DialogHeader class="shrink-0 px-5 pt-4 pb-3 text-left sm:px-6">
        <DialogTitle class="outline-none" :tabindex="isEdit ? undefined : -1">
          {{ isEdit ? "编辑集成" : "新建集成" }}
        </DialogTitle>
        <DialogDescription class="sr-only">
          {{ isEdit ? "更新集成连接与已启用服务" : "选择服务商并配置要启用的服务" }}
        </DialogDescription>

        <Stepper
          :model-value="formStep"
          class="mt-3 flex w-full items-start gap-2"
          @update:model-value="handleStepChange"
        >
          <StepperItem
            v-for="item in steps"
            :key="item.step"
            v-slot="{ state }"
            :step="item.step"
            :disabled="item.step > maxVisitedStep"
            class="relative flex min-w-0 flex-1 flex-col items-center"
          >
            <StepperSeparator
              v-if="item.step !== steps.length"
              class="absolute top-3.5 left-[calc(50%+18px)] right-[calc(-50%+18px)] h-px"
            />
            <StepperTrigger class="flex-col gap-1.5 p-0">
              <StepperIndicator class="size-7 text-xs">
                <Check v-if="state === 'completed'" class="size-3.5" />
                <span v-else>{{ item.step }}</span>
              </StepperIndicator>
              <StepperTitle
                :class="cn('text-xs font-medium', state !== 'active' && 'text-muted-foreground')"
              >
                {{ item.title }}
              </StepperTitle>
            </StepperTrigger>
          </StepperItem>
        </Stepper>
      </DialogHeader>

      <div class="min-h-0 flex-1">
        <ScrollArea class="h-full">
          <div v-if="formStep === 1 && templatesLoading && !selectedTemplate" class="p-4 sm:p-5">
            <div class="mb-4 flex items-end justify-between gap-4">
              <div class="space-y-2">
                <Skeleton class="h-4 w-32" />
                <Skeleton class="h-3 w-52" />
              </div>
              <Skeleton class="h-3 w-16" />
            </div>
            <Skeleton class="mb-3 h-9 w-full rounded-md" />
            <div class="mb-4 flex gap-2 overflow-hidden">
              <Skeleton v-for="index in 6" :key="index" class="h-8 w-20 shrink-0 rounded-full" />
            </div>
            <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              <Skeleton v-for="index in 9" :key="index" class="h-[118px] w-full rounded-xl" />
            </div>
          </div>

          <Empty
            v-else-if="formStep === 1 && templatesError && !selectedTemplate"
            class="min-h-72 border-0"
          >
            <EmptyHeader>
              <EmptyMedia variant="icon"><CloudOff /></EmptyMedia>
              <EmptyTitle>服务商加载失败</EmptyTitle>
              <EmptyDescription>{{ templatesError }}</EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
              <Button variant="outline" @click="emit('retry-templates')">重新加载</Button>
            </EmptyContent>
          </Empty>

          <div v-else-if="formStep === 1" class="p-4 sm:p-5">
            <div class="flex min-w-0 flex-col gap-4">
              <div v-if="!isEdit" class="flex flex-col gap-3">
                <div class="flex items-end justify-between gap-4">
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-foreground">选择要接入的平台</p>
                    <p class="mt-0.5 text-xs text-muted-foreground">
                      选择服务商后，再配置连接与可用服务
                    </p>
                  </div>
                  <span
                    class="shrink-0 text-xs text-muted-foreground tabular-nums"
                    aria-live="polite"
                  >
                    共 {{ visibleTemplates.length }} 个
                  </span>
                </div>

                <label class="relative block w-full">
                  <span class="sr-only">搜索服务商</span>
                  <Search
                    class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
                  />
                  <Input v-model="providerKeyword" class="pl-9" placeholder="搜索服务商或能力" />
                </label>

                <fieldset class="-mx-1 min-w-0 overflow-x-auto px-1 pb-1">
                  <legend class="sr-only">按能力筛选服务商</legend>
                  <div class="flex min-w-max items-center gap-1.5">
                    <label
                      v-for="filter in availableProviderFilters"
                      :key="filter.value"
                      class="cursor-pointer"
                    >
                      <input
                        v-model="providerFilter"
                        type="radio"
                        name="integration-provider-filter"
                        :value="filter.value"
                        class="peer sr-only"
                      />
                      <span
                        class="inline-flex h-8 items-center rounded-full border border-transparent bg-muted/60 px-3 text-xs font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground peer-checked:border-primary/20 peer-checked:bg-primary/10 peer-checked:text-primary peer-focus-visible:ring-2 peer-focus-visible:ring-ring peer-focus-visible:ring-offset-2"
                      >
                        {{ filter.label }}
                      </span>
                    </label>
                  </div>
                </fieldset>
              </div>

              <Empty v-if="!visibleTemplates.length" class="min-h-64 border-0">
                <EmptyHeader>
                  <EmptyMedia variant="icon"><PlugZap /></EmptyMedia>
                  <EmptyTitle>没有匹配的服务商</EmptyTitle>
                  <EmptyDescription>试试其他关键词或能力分类</EmptyDescription>
                </EmptyHeader>
              </Empty>

              <fieldset v-else class="min-w-0">
                <legend class="sr-only">选择服务商</legend>
                <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                  <label
                    v-for="template in visibleTemplates"
                    :key="template.key"
                    :class="cn('relative block min-w-0 cursor-pointer', isEdit && 'cursor-default')"
                  >
                    <input
                      v-model="selectedTemplateKey"
                      type="radio"
                      name="integration-provider"
                      :value="template.key"
                      :disabled="isEdit"
                      class="peer sr-only"
                      @change="selectTemplate(template)"
                    />
                    <span
                      :class="
                        cn(
                          'flex min-h-[118px] w-full flex-col overflow-hidden rounded-xl border bg-card p-3.5 text-left shadow-xs transition-[border-color,background-color,box-shadow] peer-focus-visible:ring-2 peer-focus-visible:ring-ring peer-focus-visible:ring-offset-2',
                          selectedTemplateKey === template.key
                            ? 'border-primary/50 bg-primary/[0.035] shadow-sm'
                            : 'border-border/80 hover:border-foreground/20 hover:bg-muted/20'
                        )
                      "
                    >
                      <span class="flex min-w-0 items-start gap-3">
                        <span
                          :class="
                            cn(
                              'flex size-10 shrink-0 items-center justify-center rounded-lg',
                              usesDarkProviderIconBackground(template.provider_key)
                                ? 'bg-slate-950'
                                : 'bg-muted/70'
                            )
                          "
                        >
                          <img
                            v-if="getProviderIcon(template.provider_key, template.icon)"
                            :src="getProviderIcon(template.provider_key, template.icon)"
                            alt=""
                            class="size-6 object-contain"
                          />
                          <Server v-else class="size-4 text-muted-foreground" />
                        </span>
                        <span class="min-w-0 flex-1 pt-0.5">
                          <span class="block truncate text-sm font-semibold text-foreground">
                            {{ template.name }}
                          </span>
                          <span
                            class="mt-0.5 block line-clamp-1 text-xs leading-5 text-muted-foreground"
                          >
                            {{ template.description || "模型与能力服务" }}
                          </span>
                        </span>
                        <span
                          v-if="selectedTemplateKey === template.key"
                          class="flex size-5 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground"
                        >
                          <Check class="size-3" />
                        </span>
                      </span>

                      <span
                        class="mt-auto flex min-w-0 items-center gap-1 overflow-hidden pt-3"
                        :title="templateServiceSummary(template)"
                      >
                        <Badge
                          v-for="service in previewTemplateServices(template)"
                          :key="service.type"
                          variant="secondary"
                          class="h-5 bg-muted/70 px-2 text-[11px] font-normal text-muted-foreground"
                        >
                          {{ serviceTypeLabel(service.type) }}
                        </Badge>
                        <Badge
                          v-if="hiddenTemplateServiceCount(template)"
                          variant="outline"
                          class="h-5 px-2 text-[11px] font-normal text-muted-foreground"
                        >
                          +{{ hiddenTemplateServiceCount(template) }}
                        </Badge>
                      </span>
                    </span>
                  </label>
                </div>
              </fieldset>
            </div>
          </div>

          <div
            v-else-if="selectedTemplate && formStep === 2"
            class="mx-auto flex w-full max-w-2xl flex-col gap-5 p-5 sm:p-6"
          >
            <FieldGroup class="gap-5">
              <Field>
                <FieldLabel for="integration-name">名称</FieldLabel>
                <Input id="integration-name" v-model="form.name" />
              </Field>
              <Field v-if="endpointModeField">
                <FieldLabel for="integration-endpoint-mode">接入方式</FieldLabel>
                <Select
                  :model-value="String(form.config.endpoint_mode ?? 'official')"
                  @update:model-value="setConfigField(endpointModeField!, $event)"
                >
                  <SelectTrigger id="integration-endpoint-mode">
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
              </Field>
              <Field v-if="hasCustomEndpoint">
                <FieldLabel for="integration-endpoint">{{ endpointLabel }}</FieldLabel>
                <Input
                  id="integration-endpoint"
                  v-model="form.endpoint"
                  :placeholder="endpointPlaceholder"
                  @input="invalidateVerification"
                />
              </Field>
            </FieldGroup>

            <template v-if="additionalConfigFields.length">
              <Separator />
              <FieldSet>
                <FieldLegend variant="label">连接参数</FieldLegend>
                <FieldGroup class="gap-5">
                  <Field v-for="field in additionalConfigFields" :key="field.name">
                    <FieldLabel :for="`integration-config-${field.name}`">
                      {{ field.label || field.name }}
                    </FieldLabel>
                    <Select
                      v-if="field.type === 'select'"
                      :model-value="String(form.config[field.name] ?? '')"
                      @update:model-value="setConfigField(field, $event)"
                    >
                      <SelectTrigger
                        ><SelectValue :placeholder="field.placeholder"
                      /></SelectTrigger>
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
                      :id="`integration-config-${field.name}`"
                      :type="field.type === 'number' ? 'number' : 'text'"
                      :model-value="String(form.config[field.name] ?? '')"
                      :placeholder="field.placeholder"
                      @update:model-value="setConfigField(field, $event)"
                    />
                  </Field>
                </FieldGroup>
              </FieldSet>
            </template>

            <template v-if="credentialFields.length">
              <Separator />
              <FieldGroup class="gap-5">
                <Field v-for="field in credentialFields" :key="field.name">
                  <FieldLabel :for="`integration-credential-${field.name}`">
                    {{ field.label || field.name }}
                    <span v-if="isEdit" class="font-normal text-muted-foreground"
                      >（留空保持不变）</span
                    >
                  </FieldLabel>
                  <Input
                    :id="`integration-credential-${field.name}`"
                    :type="field.secret || field.type === 'password' ? 'password' : 'text'"
                    :model-value="String(form.credential[field.name] ?? '')"
                    :placeholder="field.placeholder"
                    autocomplete="new-password"
                    @update:model-value="setCredentialField(field, $event)"
                  />
                </Field>
              </FieldGroup>
            </template>

            <Alert v-if="testMessage" :variant="testPassed ? 'default' : 'destructive'">
              <CheckCircle2 />
              <AlertTitle>{{ testPassed ? "连接正常" : "连接失败" }}</AlertTitle>
              <AlertDescription class="break-all">{{ testMessage }}</AlertDescription>
            </Alert>
          </div>

          <div v-else-if="formStep === 3" class="flex flex-col gap-3 p-5">
            <div class="flex items-center gap-3">
              <div class="relative min-w-0 flex-1">
                <Search
                  class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input v-model="capabilityKeyword" class="pl-9" placeholder="搜索" />
              </div>
              <Button variant="outline" @click="toggleFilteredCapabilities">
                {{ allFilteredSelected ? "取消全选" : "全选" }}
              </Button>
            </div>

            <FieldSet class="gap-2">
              <div class="flex flex-col gap-0.5 sm:flex-row sm:items-center sm:justify-between">
                <div class="text-sm font-medium">
                  {{ isModelIntegration ? "选择要启用的模型" : "选择要启用的服务" }}
                </div>
                <FieldDescription class="mt-0! text-xs">
                  <template v-if="discovering">
                    <Spinner data-icon="inline-start" />
                    正在加载服务目录
                  </template>
                  <template v-else>
                    已选择 {{ selectedCapabilities.length }} /
                    {{ discoveredCapabilities.length }} 项 · 价格以人民币显示
                  </template>
                </FieldDescription>
              </div>
              <FieldGroup class="grid gap-2 sm:grid-cols-2">
                <Field
                  v-for="item in filteredCapabilities"
                  :key="capabilityKey(item)"
                  orientation="horizontal"
                  :class="
                    cn(
                      'items-start rounded-lg border p-3 transition-colors',
                      isCapabilitySelected(item) && 'border-primary/50 bg-primary/[0.03]'
                    )
                  "
                >
                  <Checkbox
                    :id="`capability-${capabilityKey(item)}`"
                    class="mt-0.5"
                    :model-value="isCapabilitySelected(item)"
                    @update:model-value="setCapabilitySelected(item, $event)"
                  />
                  <span
                    :class="
                      cn(
                        'flex size-8 shrink-0 items-center justify-center rounded-md bg-muted/70',
                        usesDarkModelIconBackground(
                          item.external_id,
                          selectedTemplate?.provider_key
                        ) && 'bg-slate-950'
                      )
                    "
                  >
                    <img
                      v-if="getModelIcon(item.external_id, selectedTemplate?.provider_key)"
                      :src="getModelIcon(item.external_id, selectedTemplate?.provider_key)"
                      alt=""
                      aria-hidden="true"
                      class="size-5 object-contain"
                    />
                    <Box v-else class="size-4 text-muted-foreground" aria-hidden="true" />
                  </span>
                  <FieldContent class="min-w-0 gap-2">
                    <div class="flex min-w-0 items-center gap-2">
                      <FieldLabel
                        :for="`capability-${capabilityKey(item)}`"
                        class="min-w-0 flex-1 cursor-pointer"
                      >
                        <FieldTitle class="truncate text-sm">{{ item.name }}</FieldTitle>
                      </FieldLabel>
                      <Badge variant="secondary">{{
                        capabilityTypeLabel(item.capability_type)
                      }}</Badge>
                      <template v-if="item.capability_type === 'chat' && item.metadata_available">
                        <Badge variant="outline">{{
                          supportsVision(item) ? "视觉" : "纯文本"
                        }}</Badge>
                        <Badge variant="outline">{{
                          supportsFeature(item, "reasoning") ? "思考" : "非思考"
                        }}</Badge>
                      </template>
                    </div>
                    <div
                      v-if="hasCapabilityDetails(item)"
                      class="flex min-w-0 items-center gap-2 text-xs"
                    >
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
                      >
                        {{ inputLimitLabel(item) }}
                        <strong class="ml-1 font-medium text-foreground tabular-nums">{{
                          formatTokenLimit(item.context_window)
                        }}</strong>
                      </span>
                      <span
                        v-if="hasTokenLimit(item.max_output_tokens)"
                        class="shrink-0 text-muted-foreground"
                      >
                        {{ outputLimitLabel(item) }}
                        <strong class="ml-1 font-medium text-foreground tabular-nums">{{
                          formatTokenLimit(item.max_output_tokens)
                        }}</strong>
                      </span>
                      <span
                        v-if="hasBillingDeclaration(item)"
                        class="max-w-48 shrink-0 truncate text-muted-foreground"
                        :title="formatBillingDeclaration(item)"
                      >
                        <strong class="ml-1 font-medium text-foreground tabular-nums">{{
                          formatBillingDeclaration(item)
                        }}</strong>
                      </span>
                    </div>
                  </FieldContent>
                </Field>
              </FieldGroup>
            </FieldSet>

            <Alert v-if="discoveryError" variant="destructive">
              <CloudOff />
              <AlertTitle>服务目录加载失败</AlertTitle>
              <AlertDescription>{{ discoveryError }}</AlertDescription>
            </Alert>

            <Field>
              <FieldLabel for="integration-description">描述</FieldLabel>
              <Textarea
                id="integration-description"
                v-model="form.description"
                placeholder="可选"
              />
            </Field>
          </div>
        </ScrollArea>
      </div>

      <DialogFooter class="shrink-0 px-5 pt-2 pb-4 sm:justify-between sm:px-6">
        <Button v-if="formStep > 1" variant="outline" @click="previousStep">上一步</Button>
        <span v-else />

        <div class="flex flex-col-reverse gap-2 sm:flex-row">
          <Button variant="outline" @click="emit('update:open', false)">取消</Button>

          <Button v-if="formStep === 1" :disabled="!selectedTemplate" @click="visitStep(2)">
            下一步
          </Button>
          <Button
            v-else-if="formStep === 2"
            :disabled="verificationBusy"
            @click="enterCapabilitySelection"
          >
            <Spinner v-if="verificationBusy" data-icon="inline-start" />
            {{ verificationBusy ? "验证中" : "下一步" }}
          </Button>
          <Button v-else :disabled="saving || !selectedCapabilities.length" @click="save">
            <Spinner v-if="saving" data-icon="inline-start" />
            {{ isEdit ? "保存" : "创建" }}
          </Button>
        </div>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
