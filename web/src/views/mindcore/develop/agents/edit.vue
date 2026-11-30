<script setup lang="ts">
import { ref, reactive, computed, onMounted, provide, watch } from 'vue';
import { useRoute, useRouter, onBeforeRouteLeave } from 'vue-router';
import { toast } from 'vue-sonner';
import { type AgentFormModel, DEFAULT_PUBLISH_CONNECTOR_IDS } from '@/api/mindcore/v1/agent';
import {
  CheckDraftBotCommit,
  CreateDraftBot,
  DeleteDraftBot,
  DuplicateDraftBot,
  PublishDraftBot,
  mapDraftBotToForm,
  mapFormToDraftBot,
} from '@/api/mindcore/v1/draftbot';
import { GetDraftBotInfo, UpdateDraftBotInfo } from '@/api/mindcore/v1/playground';
import ChatPreviewPanel from './components/ChatPreviewPanel.vue';
import PublishDialog from './components/ide/PublishDialog.vue';
import {
  AgentIDELayout,
  AgentCozeHeader,
  PersonaColumn,
  OrchestrationColumn,
  MultiAgentCanvas,
} from './components/ide';
import {
  parseMultiAgentInfo,
  serializeMultiAgentInfo,
  type MultiAgentGraph,
} from './components/ide/multiAgent/types';
import { DEFAULT_PERSONA_TEMPLATE } from './components/ide/persona/personaDefaultTemplate';
import {
  type AgentIDEMode,
  agentModeToBotMode,
  getAgentModeFromForm,
  setAgentModeInForm,
} from './components/ide/agentMode';

const route = useRoute();
const router = useRouter();

const loading = ref(false);
const saving = ref(false);
const publishing = ref(false);
const publishDialogOpen = ref(false);
const agentId = ref('');
const hasUnsavedChanges = ref(false);
const lastAutoSaveAt = ref<Date | null>(null);
const form = reactive<AgentFormModel>({
  name: '',
  description: '',
  system_prompt: '',
  model: '',
  tools_config: '{}',
  plugin_config: '[]',
  database_config: '[]',
  knowledge_config: '{}',
  workflow_id: '',
  avatar_uri: '',
  opening_message: '',
  suggested_questions_json: '[]',
  status: 1,
  bot_mode: 'single_agent',
  multi_agent_info: '',
});

const agentMode = computed({
  get: () => getAgentModeFromForm(form),
  set: (mode: AgentIDEMode) => applyAgentMode(mode),
});

const isMultiAgentMode = computed(() => agentMode.value === 'multi_agent');

const multiAgentGraph = computed<MultiAgentGraph>({
  get: () => parseMultiAgentInfo(form.multi_agent_info, form.name, form.model),
  set: (graph) => {
    form.multi_agent_info = serializeMultiAgentInfo(graph);
    checkFormChanges();
  },
});

const originalForm = reactive({ ...form });

provide('agentForm', form);
provide('agentActions', {
  copy: () => handleCopy(),
  delete: () => handleDelete(),
  share: () => handleShare(),
  export: () => handleExport(),
});

const autoSaveLabel = computed(() => {
  if (saving.value) return '正在保存…';
  if (hasUnsavedChanges.value) return '有未保存的更改';
  if (lastAutoSaveAt.value) {
    const t = lastAutoSaveAt.value.toLocaleTimeString('zh-CN', {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false,
    });
    return `草稿自动保存于${t}`;
  }
  return '';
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
    form.knowledge_config !== originalForm.knowledge_config ||
    form.workflow_id !== originalForm.workflow_id ||
    form.tools_config !== originalForm.tools_config ||
    form.bot_mode !== originalForm.bot_mode ||
    form.multi_agent_info !== originalForm.multi_agent_info;
}

function applyAgentMode(mode: AgentIDEMode) {
  form.tools_config = setAgentModeInForm(form.tools_config, mode);
  form.bot_mode = agentModeToBotMode(mode);
  if (mode === 'single_chatflow' && !form.workflow_id) {
    toast.info('请在「编排」中绑定对话流工作流');
  } else if (mode === 'multi_agent') {
    if (!form.multi_agent_info?.trim()) {
      form.multi_agent_info = serializeMultiAgentInfo(
        parseMultiAgentInfo('', form.name, form.model),
      );
    }
  }
  checkFormChanges();
}

watch(form, checkFormChanges, { deep: true });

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
  { deep: true },
);

async function loadAgent() {
  if (!agentId.value) return;
  loading.value = true;
  try {
    const res = await GetDraftBotInfo(agentId.value);
    if (res) {
      Object.assign(form, mapDraftBotToForm(res));
      Object.assign(originalForm, form);
      hasUnsavedChanges.value = false;
      if (getAgentModeFromForm(form) === 'multi_agent' && !form.multi_agent_info?.trim()) {
        form.multi_agent_info = serializeMultiAgentInfo(
          parseMultiAgentInfo('', form.name, form.model),
        );
      }
    }
  } catch {
    toast.error('加载智能体失败');
  } finally {
    loading.value = false;
  }
}

async function handleSave(silent = false) {
  if (!form.name.trim()) {
    if (!silent) toast.error('请输入智能体名称');
    return;
  }
  saving.value = true;
  try {
    const folderId = route.query.folder_id ? Number(route.query.folder_id) : undefined;

    if (agentId.value) {
      await UpdateDraftBotInfo(mapFormToDraftBot(agentId.value, form));
      if (!silent) toast.success('保存成功');
      hasUnsavedChanges.value = false;
      Object.assign(originalForm, form);
      lastAutoSaveAt.value = new Date();
    } else {
      const res = await CreateDraftBot({
        name: form.name,
        description: form.description,
        space_id: folderId,
      });
      if (res?.bot_id) {
        agentId.value = String(res.bot_id);
        await UpdateDraftBotInfo(mapFormToDraftBot(agentId.value, form));
        if (!silent) toast.success('创建成功');
        hasUnsavedChanges.value = false;
        Object.assign(originalForm, form);
        lastAutoSaveAt.value = new Date();
        await router.replace({ path: '/mindcore/agents/edit', query: { id: agentId.value } });
      }
    }
  } catch (error: unknown) {
    if (!silent) toast.error(error instanceof Error ? error.message : '保存失败');
  } finally {
    saving.value = false;
  }
}

function openPublishDialog() {
  if (!agentId.value) {
    toast.error('请先保存智能体');
    return;
  }
  publishDialogOpen.value = true;
}

async function handlePublish(connectorIds: number[] = DEFAULT_PUBLISH_CONNECTOR_IDS) {
  if (!agentId.value) {
    toast.error('请先保存智能体');
    return;
  }
  if (hasUnsavedChanges.value) {
    await handleSave(true);
    if (hasUnsavedChanges.value) return;
  }
  publishing.value = true;
  try {
    const check = await CheckDraftBotCommit(agentId.value);
    if (check?.check_not_pass) {
      const msg = check.not_pass_reason?.join('；') || '发布前检查未通过';
      toast.error(msg);
      return;
    }
    await PublishDraftBot(agentId.value, {
      connector_ids: connectorIds.map(String),
      change_log: '手动发布',
    });
    toast.success('发布成功');
    form.status = 2;
    publishDialogOpen.value = false;
    hasUnsavedChanges.value = false;
    Object.assign(originalForm, form);
    lastAutoSaveAt.value = new Date();
  } catch (error: unknown) {
    toast.error(error instanceof Error ? error.message : '发布失败');
  } finally {
    publishing.value = false;
  }
}

function handleShare() {
  if (!agentId.value) {
    toast.error('请先保存智能体');
    return;
  }
  const url = `${window.location.origin}/chat/index?agent_id=${agentId.value}`;
  navigator.clipboard.writeText(url).then(
    () => toast.success('运行链接已复制到剪贴板'),
    () => router.push({ path: '/chat/index', query: { agent_id: agentId.value } }),
  );
}

async function handleExport() {
  if (!agentId.value) {
    toast.error('请先保存智能体');
    return;
  }
  try {
    const data = await GetDraftBotInfo(agentId.value);
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' });
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = `agent-${agentId.value}.json`;
    a.click();
    URL.revokeObjectURL(a.href);
    toast.success('配置已导出');
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '导出失败');
  }
}

async function handleCopy() {
  if (!agentId.value) {
    toast.error('请先保存智能体');
    return;
  }
  try {
    const res = await DuplicateDraftBot(agentId.value, `${form.name} (副本)`);
    if (res?.bot_id) {
      toast.success('复制成功');
      router.push({ path: '/mindcore/agents/edit', query: { id: String(res.bot_id) } });
    }
  } catch (error: unknown) {
    toast.error(error instanceof Error ? error.message : '复制失败');
  }
}

async function handleDelete() {
  if (!agentId.value) return;
  if (!confirm(`确定要删除智能体「${form.name}」吗？此操作不可恢复。`)) return;
  try {
    await DeleteDraftBot(agentId.value);
    toast.success('删除成功');
    router.push('/mindcore/develop');
  } catch (error: unknown) {
    toast.error(error instanceof Error ? error.message : '删除失败');
  }
}

function handleBack() {
  if (hasUnsavedChanges.value && !confirm('有未保存的更改，确定要离开吗？')) {
    return;
  }
  router.push('/mindcore/develop');
}

function handleEditBotInfo(data: { name: string; avatarUri: string }) {
  form.name = data.name;
  form.avatar_uri = data.avatarUri;
  checkFormChanges();
}

onBeforeRouteLeave((to, from, next) => {
  if (hasUnsavedChanges.value) {
    if (confirm('有未保存的更改，确定要离开吗？')) {
      next();
    } else {
      next(false);
    }
  } else {
    next();
  }
});

onMounted(async () => {
  agentId.value = (route.query.id as string) || '';
  if (agentId.value) {
    await loadAgent();
    lastAutoSaveAt.value = new Date();
  } else if (!form.system_prompt.trim()) {
    form.name = form.name.trim() || '未命名智能体';
    form.system_prompt = DEFAULT_PERSONA_TEMPLATE;
    Object.assign(originalForm, form);
  }
});

watch(
  () => route.query.id,
  async (id) => {
    agentId.value = (id as string) || '';
    if (agentId.value) await loadAgent();
  },
);
</script>

<template>
  <div class="flex h-screen flex-col overflow-hidden bg-[#f5f6f8]">
    <AgentCozeHeader
      :name="form.name"
      :avatar-uri="form.avatar_uri"
      v-model:agent-mode="agentMode"
      :saving="saving"
      :publishing="publishing"
      :auto-save-label="autoSaveLabel"
      :agent-id="agentId"
      @back="handleBack"
      @publish="openPublishDialog"
      @edit="handleEditBotInfo"
      @version-rolled-back="loadAgent"
    />

    <div v-if="loading" class="flex flex-1 items-center justify-center">
      <span class="text-sm text-muted-foreground">加载中…</span>
    </div>

    <AgentIDELayout
      v-else
      :agent-id="agentId"
      :chatflow-mode="agentMode === 'single_chatflow'"
      :multi-agent-mode="isMultiAgentMode"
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
          :bot-name="form.name"
          :default-model="form.model"
          :current-bot-id="agentId"
          @update:graph="multiAgentGraph = $event"
        />
      </template>
      <template #preview>
        <ChatPreviewPanel :agent-id="agentId" />
      </template>
    </AgentIDELayout>

    <PublishDialog
      v-model:open="publishDialogOpen"
      :agent-id="agentId"
      :loading="publishing"
      @confirm="handlePublish"
    />
  </div>
</template>
