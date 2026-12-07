<script setup lang="ts">
import { defineAsyncComponent, ref, reactive, computed, onMounted, provide, watch } from "vue";
import { useRoute, useRouter, onBeforeRouteLeave } from "vue-router";
import { toast } from "vue-sonner";
import {
  CreateAgent,
  GetAgent,
  PublishAgent,
  UnpublishAgent,
  UpdateAgent,
  mapAgentToForm,
  type AgentFormModel,
} from "@cool/api/mindcore/v1/agent";
import { useMindcoreRequest } from "@/views/mindcore/shared/composables";
import { useConfirm } from "@cool/shared/composables/useConfirm";
import {
  parseMultiAgentInfo,
  serializeMultiAgentInfo,
  type MultiAgentGraph,
} from "./components/ide/multiAgent/types";
import { DEFAULT_PERSONA_TEMPLATE } from "./components/ide/persona/personaDefaultTemplate";
import {
  type AgentIDEMode,
  agentModeToBotMode,
  getAgentModeFromForm,
  setAgentModeInForm,
} from "./components/ide/agentMode";
import { useOrchestrationPrefs } from "./components/ide/orchestration/useOrchestrationPrefs";
import ChatPreviewPanel from "./components/ChatPreviewPanel.vue";
import AgentIDELayout from "./components/ide/AgentIDELayout.vue";

const route = useRoute();
const router = useRouter();
const confirmDialog = useConfirm();
const AgentRuntimeHeader = defineAsyncComponent(
  () => import("./components/ide/AgentRuntimeHeader.vue")
);
const PersonaColumn = defineAsyncComponent(() => import("./components/ide/PersonaColumn.vue"));
const OrchestrationColumn = defineAsyncComponent(
  () => import("./components/ide/OrchestrationColumn.vue")
);
const MultiAgentCanvas = defineAsyncComponent(
  () => import("./components/ide/MultiAgentCanvas.vue")
);

const saving = ref(false);
const publishing = ref(false);
const published = ref(false);
const isDefault = ref(false);
const agentId = ref("");
const hasUnsavedChanges = ref(false);
const lastAutoSaveAt = ref<Date | null>(null);
const lastSaveError = ref("");
const form = reactive<AgentFormModel>({
  name: "",
  description: "",
  system_prompt: "",
  model: "",
  ide_config: "{}",
  plugin_config: "[]",
  database_config: "[]",
  knowledge_config: { bindings: [] },
  workflow_bindings: "[]",
  avatar_uri: "",
  opening_message: "",
  suggested_questions_json: "[]",
  status: 1,
  bot_ext_info: "",
  bot_mode: "single_agent",
  multi_agent_info: "",
});

const agentMode = computed({
  get: () => getAgentModeFromForm(form),
  set: (mode: AgentIDEMode) => applyAgentMode(mode),
});

const isMultiAgentMode = computed(() => agentMode.value === "multi_agent");

const multiAgentGraph = computed<MultiAgentGraph>({
  get: () => parseMultiAgentInfo(form.multi_agent_info || "", form.name, form.model),
  set: (graph) => {
    form.multi_agent_info = serializeMultiAgentInfo(graph);
    checkFormChanges();
  },
});

const originalForm = reactive({ ...form });
const agentIdRef = computed(() => agentId.value);
const ideConfigRef = computed(() => form.ide_config);
const orchestrationPrefs = useOrchestrationPrefs(agentIdRef, ideConfigRef);

provide("agentForm", form);
provide("agentId", agentIdRef);
provide("orchestrationPrefs", orchestrationPrefs);
const autoSaveLabel = computed(() => {
  if (saving.value) return "正在保存…";
  if (hasUnsavedChanges.value) return "有未保存的更改";
  if (lastAutoSaveAt.value) {
    const t = lastAutoSaveAt.value.toLocaleTimeString("zh-CN", {
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
      hour12: false,
    });
    return `已自动保存于 ${t}`;
  }
  return "";
});

function checkFormChanges() {
  hasUnsavedChanges.value =
    form.name !== originalForm.name ||
    form.description !== originalForm.description ||
    form.system_prompt !== originalForm.system_prompt ||
    form.model !== originalForm.model ||
    form.avatar_uri !== originalForm.avatar_uri ||
    form.opening_message !== originalForm.opening_message ||
    form.suggested_questions_json !== originalForm.suggested_questions_json ||
    form.plugin_config !== originalForm.plugin_config ||
    form.database_config !== originalForm.database_config ||
    JSON.stringify(form.knowledge_config) !== JSON.stringify(originalForm.knowledge_config) ||
    form.workflow_bindings !== originalForm.workflow_bindings ||
    form.ide_config !== originalForm.ide_config ||
    form.bot_ext_info !== originalForm.bot_ext_info ||
    form.bot_mode !== originalForm.bot_mode ||
    form.multi_agent_info !== originalForm.multi_agent_info;
}

function applyAgentMode(mode: AgentIDEMode) {
  form.ide_config = setAgentModeInForm(form.ide_config, mode);
  form.bot_mode = agentModeToBotMode(mode);
  if (mode === "workflow_agent" && !hasEntryWorkflow(form.workflow_bindings)) {
    toast.info("请在「能力编排」中绑定入口工作流");
  } else if (mode === "multi_agent") {
    if (!form.multi_agent_info?.trim()) {
      form.multi_agent_info = serializeMultiAgentInfo(
        parseMultiAgentInfo("", form.name, form.model)
      );
    }
  }
  checkFormChanges();
}

watch(form, checkFormChanges, { deep: true });

const {
  loading,
  data: agentInfo,
  send: fetchAgent,
} = useMindcoreRequest(() => GetAgent(agentId.value), { immediate: false });

let autoSaveTimer: ReturnType<typeof setTimeout> | undefined;
watch(
  () => ({ ...form }),
  () => {
    if (!agentId.value || loading.value) return;
    clearTimeout(autoSaveTimer);
    autoSaveTimer = setTimeout(() => {
      if (hasUnsavedChanges.value && form.name.trim()) {
        void handleSave(true);
      }
    }, 3000);
  },
  { deep: true }
);

async function loadAgent() {
  if (!agentId.value) return;
  try {
    await fetchAgent();
    const res = agentInfo.value;
    if (res) {
      Object.assign(form, mapAgentToForm(res));
      published.value = Boolean(res.published);
      isDefault.value = Boolean(res.is_default);
      Object.assign(originalForm, form);
      hasUnsavedChanges.value = false;
      if (getAgentModeFromForm(form) === "multi_agent" && !form.multi_agent_info?.trim()) {
        form.multi_agent_info = serializeMultiAgentInfo(
          parseMultiAgentInfo("", form.name, form.model)
        );
      }
    }
  } catch {
    toast.error("加载智能体失败");
  }
}

function getErrorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : String((error as any)?.message || fallback);
}

async function handleSave(silent = false): Promise<boolean> {
  lastSaveError.value = "";
  if (!form.name.trim()) {
    lastSaveError.value = "请输入智能体名称";
    if (!silent) toast.error("请输入智能体名称");
    return false;
  }
  saving.value = true;
  try {
    if (agentId.value) {
      await UpdateAgent(agentId.value, form);
      if (!silent) toast.success("保存成功");
      hasUnsavedChanges.value = false;
      Object.assign(originalForm, form);
      lastAutoSaveAt.value = new Date();
      return true;
    } else {
      const res = await CreateAgent({
        name: form.name,
        description: form.description,
        system_prompt: form.system_prompt,
        model: form.model,
        ide_config: form.ide_config,
        plugin_config: form.plugin_config,
        database_config: form.database_config,
        knowledge_config: form.knowledge_config,
        workflow_bindings: form.workflow_bindings,
        avatar_uri: form.avatar_uri,
        opening_message: form.opening_message,
        suggested_questions_json: form.suggested_questions_json,
        bot_ext_info: form.bot_ext_info,
        bot_mode: form.bot_mode,
        multi_agent_info: form.multi_agent_info,
      });
      if (res?.id) {
        agentId.value = String(res.id);
        if (!silent) toast.success("创建成功");
        hasUnsavedChanges.value = false;
        Object.assign(originalForm, form);
        lastAutoSaveAt.value = new Date();
        await router.replace({ path: "/mindcore/agents/edit", query: { id: agentId.value } });
        return true;
      }
      lastSaveError.value = "创建智能体失败：服务没有返回智能体 ID";
      if (!silent) toast.error(lastSaveError.value);
      return false;
    }
  } catch (error: unknown) {
    lastSaveError.value = getErrorMessage(error, "保存失败");
    if (!silent) toast.error(lastSaveError.value);
    return false;
  } finally {
    saving.value = false;
  }
}

function hasEntryWorkflow(raw: string) {
  try {
    const bindings = JSON.parse(raw || "[]");
    return Array.isArray(bindings) && bindings.some((item) => item?.role === "entry");
  } catch {
    return false;
  }
}

async function handlePreviewBeforeRun() {
  if (!hasUnsavedChanges.value) return true;
  const ok = await handleSave(true);
  if (!ok) {
    toast.error(lastSaveError.value || "保存当前 Agent 配置失败，运行已取消");
    return false;
  }
  return !hasUnsavedChanges.value;
}

function handleBack() {
  void router.push("/mindcore/develop");
}

function handleEditAgentInfo(data: { name: string; avatarUri: string }) {
  form.name = data.name;
  form.avatar_uri = data.avatarUri;
  checkFormChanges();
}

async function handlePublishToggle() {
  if (publishing.value) return;
  if (hasUnsavedChanges.value || !agentId.value) {
    const saved = await handleSave(true);
    if (!saved) {
      toast.error(lastSaveError.value || "保存当前 Agent 配置失败，发布已取消");
      return;
    }
  }
  publishing.value = true;
  try {
    const response = published.value
      ? await UnpublishAgent(agentId.value)
      : await PublishAgent(agentId.value);
    published.value = Boolean(response.published);
    isDefault.value = Boolean(response.is_default);
    toast.success(published.value ? "已发布到应用中心" : "已从应用中心下架");
  } catch (error: unknown) {
    toast.error(getErrorMessage(error, published.value ? "下架失败" : "发布失败"));
  } finally {
    publishing.value = false;
  }
}

onBeforeRouteLeave(async () => {
  if (!hasUnsavedChanges.value) return true;
  return confirmDialog.show({
    title: "离开 Agent 开发台",
    content: "当前有未保存的更改，离开后这些更改将丢失。",
    confirmText: "离开",
    confirmVariant: "destructive",
  });
});

onMounted(async () => {
  agentId.value = (route.query.id as string) || "";
  if (agentId.value) {
    await loadAgent();
    lastAutoSaveAt.value = new Date();
  } else if (!form.system_prompt.trim()) {
    form.name = form.name.trim() || "未命名智能体";
    form.system_prompt = DEFAULT_PERSONA_TEMPLATE;
    Object.assign(originalForm, form);
  }
});

watch(
  () => route.query.id,
  async (id) => {
    agentId.value = (id as string) || "";
    if (agentId.value) await loadAgent();
  }
);
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <AgentRuntimeHeader
      :name="form.name"
      :avatar-uri="form.avatar_uri"
      v-model:agent-mode="agentMode"
      :saving="saving"
      :published="published"
      :is-default="isDefault"
      :publishing="publishing"
      :auto-save-label="autoSaveLabel"
      @back="handleBack"
      @edit="handleEditAgentInfo"
      @publish-toggle="handlePublishToggle"
    />

    <div
      v-if="loading"
      class="flex min-h-0 flex-1 items-center justify-center rounded-2xl bg-surface shadow-[var(--card-shadow)]"
    >
      <span class="text-sm text-muted-foreground">加载中…</span>
    </div>

    <AgentIDELayout
      v-else
      :agent-id="agentId"
      :workflow-mode="agentMode === 'workflow_agent'"
      :multi-agent-mode="isMultiAgentMode"
      :orchestration-prefs="orchestrationPrefs"
    >
      <template v-if="!isMultiAgentMode" #persona>
        <PersonaColumn :form="form" @update:form="Object.assign(form, $event)" />
      </template>
      <template #orchestration>
        <OrchestrationColumn :form="form" @update:form="Object.assign(form, $event)" />
      </template>
      <template v-if="isMultiAgentMode" #canvas>
        <MultiAgentCanvas
          :graph="multiAgentGraph"
          :agent-name="form.name"
          :default-model="form.model"
          :current-agent-id="agentId"
          @update:graph="multiAgentGraph = $event"
        />
      </template>
      <template #preview>
        <ChatPreviewPanel
          :agent-id="agentId"
          :runtime-mode="agentMode"
          :before-run="handlePreviewBeforeRun"
          :saving="saving"
        />
      </template>
    </AgentIDELayout>
  </div>
</template>
