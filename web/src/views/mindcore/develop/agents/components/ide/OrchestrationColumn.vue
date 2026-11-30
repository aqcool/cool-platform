<script setup lang="ts">
import { computed, ref, inject, type ComputedRef, type Ref } from 'vue';
import { toast } from 'vue-sonner';
import { Textarea } from '@/components/ui/textarea';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import PluginSection from '../PluginSection.vue';
import WorkflowSection from '../WorkflowSection.vue';
import KnowledgeSection from '../KnowledgeSection.vue';
import DatabaseSection from '../DatabaseSection.vue';
import SuggestedQuestionsEditor from '../SuggestedQuestionsEditor.vue';
import MemoryPanel from '../MemoryPanel.vue';
import ModelSettingsPanel from './ModelSettingsPanel.vue';
import ChatflowConfigSection from './ChatflowConfigSection.vue';
import PersonaPromptBlock from './persona/PersonaPromptBlock.vue';
import KnowledgeSourceSelect from './KnowledgeSourceSelect.vue';
import KnowledgeSettingsPanel from './KnowledgeSettingsPanel.vue';
import OrchestrationGroup from './OrchestrationGroup.vue';
import OrchestrationSettingRow from './OrchestrationSettingRow.vue';
import { useOrchestrationPrefs } from './orchestration/useOrchestrationPrefs';
import {
  groupHasVisibleTool,
  isToolVisible,
} from './orchestration/orchestrationToolMenu';
import {
  resolveKnowledgeSource,
  type KnowledgeSourceType,
} from './orchestration/knowledgeSource';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';

const props = defineProps<{
  form: {
    name: string;
    system_prompt: string;
    tools_config: string;
    plugin_config: string;
    database_config: string;
    knowledge_config: string;
    workflow_id: string;
    opening_message: string;
    suggested_questions_json: string;
    model: string;
  };
}>();

const agentId = inject<ComputedRef<string>>('agentId');
const injectedPrefs = inject<ReturnType<typeof useOrchestrationPrefs>>('orchestrationPrefs');

const agentIdRef: Ref<string> = computed(() => agentId?.value ?? '');
const fallbackPrefs = useOrchestrationPrefs(agentIdRef, computed(() => props.form.tools_config));
const { prefs: toolsCfg, patch: patchToolsRaw } = injectedPrefs ?? fallbackPrefs;

const emit = defineEmits<{
  'update:form': [value: typeof props.form];
}>();

const pluginOpen = ref(true);
const workflowOpen = ref(true);
const textKnowledgeOpen = ref(true);
const tableKnowledgeOpen = ref(true);
const photoKnowledgeOpen = ref(true);
const databaseOpen = ref(false);
const variableOpen = ref(false);
const longTermOpen = ref(false);
const openingOpen = ref(false);
const suggestOpen = ref(true);
const shortcutOpen = ref(false);
const backgroundOpen = ref(false);
const voiceOpen = ref(false);
const userInputOpen = ref(false);
const triggerOpen = ref(false);

const pluginSectionRef = ref<InstanceType<typeof PluginSection> | null>(null);
const workflowSectionRef = ref<InstanceType<typeof WorkflowSection> | null>(null);
const databaseSectionRef = ref<InstanceType<typeof DatabaseSection> | null>(null);
const knowledgeSectionRef = ref<InstanceType<typeof KnowledgeSection> | null>(null);
const memoryPanelRef = ref<InstanceType<typeof MemoryPanel> | null>(null);

const pluginCount = computed(() => {
  try {
    const arr = JSON.parse(props.form.plugin_config || '[]');
    return Array.isArray(arr) ? arr.length : 0;
  } catch {
    return 0;
  }
});

const workflowBound = computed(() => !!props.form.workflow_id);

const textKnowledgeCount = computed(() => {
  try {
    const parsed = JSON.parse(props.form.knowledge_config || '{}');
    const ids = parsed.knowledge_base_ids ?? parsed.knowledge_ids ?? parsed.ids;
    return Array.isArray(ids) ? ids.length : 0;
  } catch {
    return 0;
  }
});

const knowledgeSource = computed(() =>
  resolveKnowledgeSource(toolsCfg.value.knowledge_source),
);

const knowledgeSwitchConfirmOpen = ref(false);
const pendingKnowledgeSource = ref<KnowledgeSourceType>('coze');

function onKnowledgeSourceSelect(next: KnowledgeSourceType) {
  if (next === knowledgeSource.value) return;
  if (textKnowledgeCount.value > 0) {
    pendingKnowledgeSource.value = next;
    knowledgeSwitchConfirmOpen.value = true;
    return;
  }
  patchTools({ knowledge_source: next });
}

function confirmKnowledgeSourceSwitch() {
  patchTools({ knowledge_source: pendingKnowledgeSource.value });
  updateKnowledgeConfig(JSON.stringify({ knowledge_base_ids: [] }));
  knowledgeSwitchConfirmOpen.value = false;
}

const longTermMemory = computed({
  get: () => !!toolsCfg.value.long_term_memory_enabled,
  set: (on: boolean) => patchTools({ long_term_memory_enabled: on }),
});

const fileBoxEnabled = computed({
  get: () => !!toolsCfg.value.file_box_enabled,
  set: (on: boolean) => patchTools({ file_box_enabled: on }),
});

const suggestEnabled = computed({
  get: () => toolsCfg.value.suggest_questions_enabled !== false,
  set: (on: boolean) => patchTools({ suggest_questions_enabled: on }),
});

const isChatflowMode = computed(() => toolsCfg.value.agent_mode === 'single_chatflow');

const isMultiAgentMode = computed(() => toolsCfg.value.agent_mode === 'multi_agent');

const userInputMode = computed({
  get: () => toolsCfg.value.user_input_mode ?? 'text',
  set: (v: 'text' | 'voice') => patchTools({ user_input_mode: v }),
});

function updatePluginConfig(v: string) {
  emit('update:form', { ...props.form, plugin_config: v });
}
function updateDatabaseConfig(v: string) {
  emit('update:form', { ...props.form, database_config: v });
}
function updateKnowledgeConfig(v: string) {
  emit('update:form', { ...props.form, knowledge_config: v });
}

function stubFeature(name: string) {
  toast.info(`${name}功能陆续开放`);
}

function patchTools(patch: Parameters<typeof patchToolsRaw>[0]) {
  patchToolsRaw(patch);
  emit('update:form', { ...props.form, tools_config: JSON.stringify(toolsCfg.value) });
}

function toolVisible(key: Parameters<typeof isToolVisible>[1]) {
  return isToolVisible(toolsCfg.value, key);
}

function groupVisible(group: Parameters<typeof groupHasVisibleTool>[1]) {
  return groupHasVisibleTool(toolsCfg.value, group);
}
</script>

<template>
  <div
    id="setting_area_scroll"
    class="setting-area-scroll h-full flex-1 overflow-auto p-3"
    :class="isChatflowMode || isMultiAgentMode ? 'px-7 py-4' : ''"
  >
    <!-- 对话流模式 -->
    <template v-if="isChatflowMode">
      <ChatflowConfigSection
        :workflow-id="form.workflow_id"
        @select="(id) => emit('update:form', { ...form, workflow_id: id })"
        @clear="() => emit('update:form', { ...form, workflow_id: '' })"
      />

      <div class="my-4 border-b border-[#e5e6eb]" />

      <OrchestrationGroup v-if="groupVisible('memory')" title="记忆">
        <OrchestrationSettingRow
          v-if="toolVisible('variable')"
          v-model:open="variableOpen"
          title="变量"
          show-add
          @add="memoryPanelRef?.openAdd?.()"
        >
          <MemoryPanel ref="memoryPanelRef" :agent-id="agentId?.value || ''" />
        </OrchestrationSettingRow>

        <OrchestrationSettingRow
          v-if="toolVisible('database')"
          v-model:open="databaseOpen"
          title="数据库"
          show-add
          show-info
          hint="以表格结构组织数据，可实现类似书签和图书管理等功能。"
          @add="databaseSectionRef?.openDialog()"
        >
          <DatabaseSection
            ref="databaseSectionRef"
            :model-value="form.database_config"
            @update:model-value="updateDatabaseConfig"
          />
        </OrchestrationSettingRow>
      </OrchestrationGroup>

      <OrchestrationGroup v-if="groupVisible('dialog')" title="对话体验">
        <OrchestrationSettingRow
          v-if="toolVisible('onboarding')"
          v-model:open="openingOpen"
          title="开场白"
          show-auto
        >
          <Textarea
            :model-value="form.opening_message"
            placeholder="智能体与用户开始对话时的第一条消息"
            class="min-h-20 resize-y border-[#e5e6eb] bg-white text-sm"
            @update:model-value="emit('update:form', { ...form, opening_message: String($event) })"
          />
        </OrchestrationSettingRow>

        <OrchestrationSettingRow
          v-if="toolVisible('background')"
          v-model:open="backgroundOpen"
          title="背景图片"
          show-add
          @add="stubFeature('背景图片')"
        />

        <OrchestrationSettingRow
          v-if="toolVisible('voice')"
          v-model:open="voiceOpen"
          title="音视频"
          show-info
          show-add
          @add="stubFeature('音视频')"
        />

        <OrchestrationSettingRow
          v-if="toolVisible('userInput')"
          v-model:open="userInputOpen"
          title="用户输入方式"
          show-info
        >
          <div class="space-y-2">
            <p class="text-xs text-[#86909c]">默认用户输入方式</p>
            <Select
              :model-value="userInputMode"
              @update:model-value="userInputMode = $event as 'text' | 'voice'"
            >
              <SelectTrigger class="h-8 w-full border-[#e5e6eb] bg-white text-sm">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="text">文字输入</SelectItem>
                <SelectItem value="voice">语音输入</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </OrchestrationSettingRow>
      </OrchestrationGroup>
    </template>

    <!-- 多 Agent 模式：左侧编排侧栏（画布在中间层） -->
    <template v-else-if="isMultiAgentMode">
      <div class="mb-4">
        <p class="mb-2 text-sm font-semibold text-[#1d2129]">人设与回复逻辑</p>
        <PersonaPromptBlock
          class="min-h-[200px]"
          :model-value="form.system_prompt"
          :agent-name="form.name"
          @update:model-value="emit('update:form', { ...form, system_prompt: $event })"
        />
      </div>

      <OrchestrationGroup v-if="groupVisible('skill')" title="技能">
        <OrchestrationSettingRow
          v-model:open="triggerOpen"
          title="触发器"
          show-add
          @add="stubFeature('触发器')"
        />
      </OrchestrationGroup>

      <OrchestrationGroup v-if="groupVisible('memory')" title="记忆">
        <OrchestrationSettingRow
          v-if="toolVisible('variable')"
          v-model:open="variableOpen"
          title="变量"
          show-add
          @add="memoryPanelRef?.openAdd?.()"
        >
          <MemoryPanel ref="memoryPanelRef" :agent-id="agentId?.value || ''" />
        </OrchestrationSettingRow>

        <OrchestrationSettingRow
          v-if="toolVisible('database')"
          v-model:open="databaseOpen"
          title="数据库"
          show-add
          show-info
          hint="以表格结构组织数据，可实现类似书签和图书管理等功能。"
          @add="databaseSectionRef?.openDialog()"
        >
          <DatabaseSection
            ref="databaseSectionRef"
            :model-value="form.database_config"
            @update:model-value="updateDatabaseConfig"
          />
        </OrchestrationSettingRow>

        <OrchestrationSettingRow
          v-if="toolVisible('longTermMemory')"
          v-model:open="longTermOpen"
          title="长期记忆"
          show-info
          hint="开启后可总结聊天对话的内容，并用于更好的响应用户的消息。"
        >
          <template #trailing>
            <Select
              :model-value="longTermMemory ? 'on' : 'off'"
              @update:model-value="longTermMemory = $event === 'on'"
            >
              <SelectTrigger class="h-7 w-16 border-0 bg-transparent text-xs shadow-none">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="on">开启</SelectItem>
                <SelectItem value="off">关闭</SelectItem>
              </SelectContent>
            </Select>
          </template>
        </OrchestrationSettingRow>
      </OrchestrationGroup>

      <OrchestrationGroup v-if="groupVisible('dialog')" title="对话体验">
        <OrchestrationSettingRow
          v-if="toolVisible('onboarding')"
          v-model:open="openingOpen"
          title="开场白"
          show-auto
        >
          <Textarea
            :model-value="form.opening_message"
            placeholder="智能体与用户开始对话时的第一条消息"
            class="min-h-20 resize-y border-[#e5e6eb] bg-white text-sm"
            @update:model-value="emit('update:form', { ...form, opening_message: String($event) })"
          />
        </OrchestrationSettingRow>

        <OrchestrationSettingRow
          v-if="toolVisible('shortcut')"
          v-model:open="shortcutOpen"
          title="快捷指令"
          show-info
          show-add
          @add="stubFeature('快捷指令')"
        />

        <OrchestrationSettingRow
          v-if="toolVisible('background')"
          v-model:open="backgroundOpen"
          title="背景图片"
          show-add
          @add="stubFeature('背景图片')"
        />
      </OrchestrationGroup>
    </template>

    <!-- 自主规划模式 -->
    <template v-else>
    <!-- 模型设置 -->
    <OrchestrationGroup title="模型设置">
      <ModelSettingsPanel
        :model="form.model"
        :tools="toolsCfg"
        @update:model="emit('update:form', { ...form, model: $event })"
        @update:tools="patchTools"
      />
    </OrchestrationGroup>

    <!-- 技能 -->
    <OrchestrationGroup v-if="groupVisible('skill')" title="技能" grouped>
      <OrchestrationSettingRow
        v-if="toolVisible('plugin')"
        v-model:open="pluginOpen"
        variant="grouped"
        title="插件"
        show-add
        show-auto
        :empty-content="pluginCount === 0"
        hint="插件能够让智能体调用外部 API，例如搜索信息、浏览网页、生成图片等，扩展智能体的能力和使用场景。"
        @add="pluginSectionRef?.openDialog()"
      >
        <p v-if="pluginCount > 0" class="mb-2 text-xs text-[#86909c]">
          已绑定 {{ pluginCount }} 个插件
        </p>
        <PluginSection
          ref="pluginSectionRef"
          :class="pluginCount === 0 ? 'hidden' : ''"
          :model-value="form.plugin_config"
          @update:model-value="updatePluginConfig"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-if="toolVisible('workflow')"
        v-model:open="workflowOpen"
        variant="grouped"
        title="工作流"
        show-add
        :empty-content="!workflowBound"
        hint="工作流支持通过可视化的方式，对插件、大语言模型、代码块等功能进行组合，从而实现复杂、稳定的业务流程编排，例如旅行规划、报告分析等。"
        @add="workflowSectionRef?.openDialog()"
      >
        <p v-if="workflowBound" class="mb-2 text-xs text-[#86909c]">
          已绑定工作流 #{{ form.workflow_id }}
        </p>
        <WorkflowSection
          ref="workflowSectionRef"
          :class="!workflowBound ? 'hidden' : ''"
          :workflow-id="form.workflow_id"
          @select="(id) => emit('update:form', { ...form, workflow_id: id })"
          @clear="() => emit('update:form', { ...form, workflow_id: '' })"
        />
      </OrchestrationSettingRow>
    </OrchestrationGroup>

    <!-- 知识 -->
    <OrchestrationGroup v-if="groupVisible('knowledge')" title="知识" grouped>
      <template #actions>
        <div class="flex items-center gap-1">
          <KnowledgeSourceSelect
            :model-value="knowledgeSource"
            @select="onKnowledgeSourceSelect"
          />

          <KnowledgeSettingsPanel
            :tools="toolsCfg"
            :knowledge-source="knowledgeSource"
            @update:tools="patchTools"
          />
        </div>
      </template>

      <OrchestrationSettingRow
        v-if="toolVisible('document')"
        v-model:open="textKnowledgeOpen"
        variant="grouped"
        title="文本"
        show-add
        :empty-content="textKnowledgeCount === 0"
        hint="将文档、URL、三方数据源上传为文本知识库后，用户发送消息时，智能体能够引用文本知识中的内容回答用户问题。"
        @add="knowledgeSectionRef?.openDialog()"
      >
        <KnowledgeSection
          ref="knowledgeSectionRef"
          :class="textKnowledgeCount === 0 ? 'hidden' : ''"
          :model-value="form.knowledge_config"
          @update:model-value="updateKnowledgeConfig"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-if="toolVisible('table')"
        v-model:open="tableKnowledgeOpen"
        variant="grouped"
        title="表格"
        show-add
        empty-content
        hint="用户上传表格后，支持按照表格的某列来匹配合适的行给智能体引用，同时也支持基于自然语言对数据库进行查询和计算。"
        @add="stubFeature('表格知识库')"
      />

      <OrchestrationSettingRow
        v-if="toolVisible('photo')"
        v-model:open="photoKnowledgeOpen"
        variant="grouped"
        title="照片"
        show-add
        empty-content
        hint="照片上传到知识库后自动/手动添加语义描述，智能体可以基于照片的描述匹配到最合适的照片"
        @add="stubFeature('照片知识库')"
      />
    </OrchestrationGroup>

    <!-- 记忆 -->
    <OrchestrationGroup v-if="groupVisible('memory')" title="记忆">
      <OrchestrationSettingRow
        v-if="toolVisible('variable')"
        v-model:open="variableOpen"
        title="变量"
        show-add
        @add="memoryPanelRef?.openAdd?.()"
      >
        <MemoryPanel ref="memoryPanelRef" :agent-id="agentId?.value || ''" />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-if="toolVisible('database')"
        v-model:open="databaseOpen"
        title="数据库"
        show-add
        show-info
        hint="以表格结构组织数据，可实现类似书签和图书管理等功能。"
        @add="databaseSectionRef?.openDialog()"
      >
        <DatabaseSection
          ref="databaseSectionRef"
          :model-value="form.database_config"
          @update:model-value="updateDatabaseConfig"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-if="toolVisible('longTermMemory')"
        v-model:open="longTermOpen"
        title="长期记忆"
        show-info
        hint="开启后可总结聊天对话的内容，并用于更好的响应用户的消息。"
      >
        <template #trailing>
          <Select
            :model-value="longTermMemory ? 'on' : 'off'"
            @update:model-value="longTermMemory = $event === 'on'"
          >
            <SelectTrigger class="h-7 w-16 border-0 bg-transparent text-xs shadow-none">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="on">开启</SelectItem>
              <SelectItem value="off">关闭</SelectItem>
            </SelectContent>
          </Select>
        </template>
        <p v-if="longTermMemory" class="text-xs text-[#86909c]">
          长期记忆已开启，将在对话中自动召回相关摘要（需后端记忆服务支持）。
        </p>
      </OrchestrationSettingRow>

      <OrchestrationSettingRow v-if="toolVisible('fileBox')" title="文件盒子" show-info>
        <template #trailing>
          <Select
            :model-value="fileBoxEnabled ? 'on' : 'off'"
            @update:model-value="fileBoxEnabled = $event === 'on'"
          >
            <SelectTrigger class="h-7 w-16 border-0 bg-transparent text-xs shadow-none">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="off">关闭</SelectItem>
              <SelectItem value="on">开启</SelectItem>
            </SelectContent>
          </Select>
        </template>
      </OrchestrationSettingRow>
    </OrchestrationGroup>

    <!-- 对话体验 -->
    <OrchestrationGroup v-if="groupVisible('dialog')" title="对话体验">
      <OrchestrationSettingRow
        v-if="toolVisible('onboarding')"
        v-model:open="openingOpen" title="开场白" show-auto>
        <Textarea
          :model-value="form.opening_message"
          placeholder="智能体与用户开始对话时的第一条消息"
          class="min-h-20 resize-y border-[#e5e6eb] bg-white text-sm"
          @update:model-value="emit('update:form', { ...form, opening_message: String($event) })"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-if="toolVisible('suggest')"
        v-model:open="suggestOpen" title="用户问题建议" show-auto>
        <template #trailing>
          <Select
            :model-value="suggestEnabled ? 'on' : 'off'"
            @update:model-value="suggestEnabled = $event === 'on'"
          >
            <SelectTrigger class="h-7 w-16 border-0 bg-transparent text-xs shadow-none">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="on">开启</SelectItem>
              <SelectItem value="off">关闭</SelectItem>
            </SelectContent>
          </Select>
        </template>
        <SuggestedQuestionsEditor
          v-if="suggestEnabled"
          :model-value="form.suggested_questions_json"
          @update:model-value="(v) => emit('update:form', { ...form, suggested_questions_json: v })"
        />
        <p v-else class="text-xs text-[#86909c]">已关闭用户问题建议</p>
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-if="toolVisible('shortcut')"
        v-model:open="shortcutOpen"
        title="快捷指令"
        show-info
        show-add
        @add="stubFeature('快捷指令')"
      />

      <OrchestrationSettingRow
        v-if="toolVisible('background')"
        v-model:open="backgroundOpen"
        title="背景图片"
        show-add
        @add="stubFeature('背景图片')"
      />

      <OrchestrationSettingRow
        v-if="toolVisible('voice')"
        v-model:open="voiceOpen"
        title="音视频"
        show-info
        show-add
        @add="stubFeature('音视频')"
      />

      <OrchestrationSettingRow
        v-if="toolVisible('userInput')"
        v-model:open="userInputOpen"
        title="用户输入方式"
        show-info
        @add="stubFeature('用户输入方式')"
      />
    </OrchestrationGroup>
    </template>

    <AlertDialog v-model:open="knowledgeSwitchConfirmOpen">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>确认切换知识库吗？</AlertDialogTitle>
          <AlertDialogDescription>
            仅支持添加相同来源的知识库。切换后已添加的知识库将被移除。
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>取消</AlertDialogCancel>
          <AlertDialogAction @click="confirmKnowledgeSourceSwitch">确认</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>

<style scoped>
.setting-area-scroll {
  background-color: var(--coz-bg-plus, #fff);
}
</style>
