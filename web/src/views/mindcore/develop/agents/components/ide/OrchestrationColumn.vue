<script setup lang="ts">
import { computed, ref, inject, onMounted, type ComputedRef, type Ref } from 'vue';
import { SlidersHorizontal } from 'lucide-vue-next';
import { Textarea } from '@/components/ui/textarea';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Switch } from '@/components/ui/switch';
import PluginSection from '../PluginSection.vue';
import WorkflowSection from '../WorkflowSection.vue';
import KnowledgeSection from '../KnowledgeSection.vue';
import DatabaseSection from '../DatabaseSection.vue';
import SuggestedQuestionsEditor from '../SuggestedQuestionsEditor.vue';
import PersonaPromptBlock from './persona/PersonaPromptBlock.vue';
import OrchestrationGroup from './OrchestrationGroup.vue';
import OrchestrationSettingRow from './OrchestrationSettingRow.vue';
import { useOrchestrationPrefs } from './orchestration/useOrchestrationPrefs';
import { ListSkills } from '@/api/mindcore/v1/skill';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';
import ModelSelector from '../ModelSelector.vue';
import AgentRuntimeSettings from './runtime/AgentRuntimeSettings.vue';
import type { AgentKnowledgeConfig } from '@/api/mindcore/v1/agent';

const props = defineProps<{
  form: {
    name: string;
    system_prompt: string;
    ide_config: string;
    plugin_config: string;
    database_config: string;
    knowledge_config: AgentKnowledgeConfig;
    workflow_bindings: string;
    opening_message: string;
    suggested_questions_json: string;
    model: string;
    bot_ext_info?: string;
  };
}>();

const agentId = inject<ComputedRef<string>>('agentId');
const injectedPrefs = inject<ReturnType<typeof useOrchestrationPrefs>>('orchestrationPrefs');

const agentIdRef: Ref<string> = computed(() => agentId?.value ?? '');
const fallbackPrefs = useOrchestrationPrefs(
  agentIdRef,
  computed(() => props.form.ide_config)
);
const { prefs: ideCfg, patch: patchIDERaw } = injectedPrefs ?? fallbackPrefs;

const emit = defineEmits<{
  'update:form': [value: typeof props.form];
}>();

const pluginOpen = ref(false);
const skillOpen = ref(false);
const workflowOpen = ref(false);
const textKnowledgeOpen = ref(false);
const databaseOpen = ref(false);
const openingOpen = ref(false);
const suggestOpen = ref(false);
const runtimeOpen = ref(true);

const pluginSectionRef = ref<InstanceType<typeof PluginSection> | null>(null);
const workflowSectionRef = ref<InstanceType<typeof WorkflowSection> | null>(null);
const databaseSectionRef = ref<InstanceType<typeof DatabaseSection> | null>(null);
const knowledgeSectionRef = ref<InstanceType<typeof KnowledgeSection> | null>(null);

const { data: skillRes, send: loadSkills } = useMindcoreRequest(
  () => ListSkills({ page_size: 100 }),
  { initialData: { items: [], total: 0 } }
);
function isActiveResource(item: { status?: number | string }) {
  return (
    item.status === 1 || item.status === '1' || item.status === 'ACTIVE' || item.status === 'active'
  );
}
const managedSkills = computed(() => (skillRes.value?.items ?? []).filter(isActiveResource));

const skillNamesText = computed({
  get: () => readSkillNames(props.form.bot_ext_info || '').join('\n'),
  set: (value: string) => updateSkillNames(value),
});

function toggleManagedSkill(name: string) {
  const selected = new Set(readSkillNames(props.form.bot_ext_info || ''));
  if (selected.has(name)) selected.delete(name);
  else selected.add(name);
  updateSkillNames(Array.from(selected).join('\n'));
}

onMounted(() => {
  void loadSkills();
});

const suggestEnabled = computed({
  get: () => ideCfg.value.suggest_questions_enabled !== false,
  set: (on: boolean) => patchIDE({ suggest_questions_enabled: on }),
});

const isMultiAgentMode = computed(() => ideCfg.value.agent_mode === 'multi_agent');

function updatePluginConfig(v: string) {
  emit('update:form', { ...props.form, plugin_config: v });
}
function updateDatabaseConfig(v: string) {
  emit('update:form', { ...props.form, database_config: v });
}
function updateKnowledgeConfig(v: AgentKnowledgeConfig) {
  emit('update:form', { ...props.form, knowledge_config: v });
}

function updateRuntimeConfig(v: string) {
  emit('update:form', { ...props.form, bot_ext_info: v });
}

function readSkillNames(raw: string): string[] {
  if (!raw?.trim()) return [];
  try {
    const parsed = JSON.parse(raw);
    const value = parsed?.skills ?? parsed?.skill_names ?? parsed?.skill_list;
    if (Array.isArray(value)) {
      return value
        .map((item) => {
          if (typeof item === 'string') return item;
          return item?.name ?? item?.skill ?? item?.skill_name ?? item?.id ?? '';
        })
        .map((item) => String(item).trim())
        .filter(Boolean);
    }
  } catch {
    return raw
      .split(/[\n,]/)
      .map((item) => item.trim())
      .filter(Boolean);
  }
  return [];
}

function readExtInfo(raw: string): Record<string, unknown> {
  if (!raw?.trim()) return {};
  try {
    const parsed = JSON.parse(raw);
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return parsed as Record<string, unknown>;
    }
  } catch {
    return {};
  }
  return {};
}

function updateSkillNames(value: string) {
  const skills = value
    .split(/[\n,]/)
    .map((item) => item.trim())
    .filter(Boolean);
  const ext = readExtInfo(props.form.bot_ext_info || '');
  if (skills.length > 0) {
    ext.skills = skills;
  } else {
    delete ext.skills;
  }
  emit('update:form', {
    ...props.form,
    bot_ext_info: Object.keys(ext).length > 0 ? JSON.stringify(ext) : '',
  });
}

function patchIDE(patch: Parameters<typeof patchIDERaw>[0]) {
  patchIDERaw(patch);
  emit('update:form', { ...props.form, ide_config: JSON.stringify(ideCfg.value) });
}
</script>

<template>
  <div
    id="setting_area_scroll"
    class="setting-area-scroll flex flex-col gap-5"
    :class="isMultiAgentMode ? 'px-5 py-4' : ''"
  >
    <template v-if="isMultiAgentMode">
      <PersonaPromptBlock
        :model-value="form.system_prompt"
        :agent-name="form.name"
        @update:model-value="emit('update:form', { ...form, system_prompt: $event })"
      />
    </template>

    <OrchestrationGroup title="模型" grouped>
      <OrchestrationSettingRow v-model:open="runtimeOpen" variant="grouped" title="模型与策略">
        <div class="flex flex-col gap-1.5">
          <p class="text-xs font-medium text-muted-foreground">模型</p>
          <div class="flex items-center gap-2">
            <div class="min-w-0 flex-1">
              <ModelSelector
                :model-value="form.model"
                variant="input"
                @update:model-value="emit('update:form', { ...form, model: $event })"
              />
            </div>

            <Popover>
              <PopoverTrigger as-child>
                <Button
                  type="button"
                  variant="outline"
                  size="icon-lg"
                  aria-label="模型参数"
                  title="模型参数"
                >
                  <SlidersHorizontal data-icon="inline-start" />
                </Button>
              </PopoverTrigger>
              <PopoverContent
                side="right"
                align="start"
                :side-offset="12"
                class="w-96 overflow-hidden p-0"
              >
                <div class="flex h-10 items-center border-b px-3.5">
                  <h4 class="text-sm font-semibold">模型参数</h4>
                </div>
                <ScrollArea class="max-h-[min(70vh,560px)]">
                  <div class="p-2.5">
                    <AgentRuntimeSettings
                      :bot-ext-info="form.bot_ext_info"
                      @update:bot-ext-info="updateRuntimeConfig"
                    />
                  </div>
                </ScrollArea>
              </PopoverContent>
            </Popover>
          </div>
        </div>
      </OrchestrationSettingRow>
    </OrchestrationGroup>

    <OrchestrationGroup title="能力" grouped>
      <OrchestrationSettingRow v-model:open="workflowOpen" variant="grouped" title="工作流">
        <WorkflowSection
          ref="workflowSectionRef"
          :workflow-bindings="form.workflow_bindings"
          @update:workflow-bindings="
            (value) => emit('update:form', { ...form, workflow_bindings: value })
          "
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-model:open="pluginOpen"
        variant="grouped"
        title="插件工具"
        show-add
        @add="pluginSectionRef?.openDialog()"
      >
        <PluginSection
          ref="pluginSectionRef"
          :model-value="form.plugin_config"
          @update:model-value="updatePluginConfig"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-model:open="textKnowledgeOpen"
        variant="grouped"
        title="知识库"
        show-add
        @add="knowledgeSectionRef?.openDialog()"
      >
        <KnowledgeSection
          ref="knowledgeSectionRef"
          :model-value="form.knowledge_config"
          @update:model-value="updateKnowledgeConfig"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-model:open="databaseOpen"
        variant="grouped"
        title="数据库"
        show-add
        @add="databaseSectionRef?.openDialog()"
      >
        <DatabaseSection
          ref="databaseSectionRef"
          :model-value="form.database_config"
          @update:model-value="updateDatabaseConfig"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow v-model:open="skillOpen" variant="grouped" title="技能">
        <div class="flex flex-col gap-3">
          <div class="flex flex-wrap gap-2">
            <button
              v-for="skill in managedSkills"
              :key="skill.id"
              type="button"
              class="rounded-md border px-3 py-1.5 text-xs transition-colors"
              :class="
                readSkillNames(form.bot_ext_info || '').includes(skill.name)
                  ? 'border-primary bg-primary/10 text-primary'
                  : 'border-border text-muted-foreground hover:bg-muted'
              "
              @click="toggleManagedSkill(skill.name)"
            >
              {{ skill.name }}
            </button>
            <span v-if="managedSkills.length === 0" class="text-xs text-muted-foreground"
              >暂无技能</span
            >
          </div>
          <p v-if="skillNamesText" class="text-xs text-muted-foreground">{{ skillNamesText }}</p>
        </div>
      </OrchestrationSettingRow>
    </OrchestrationGroup>

    <OrchestrationGroup title="对话">
      <OrchestrationSettingRow v-model:open="openingOpen" title="开场白">
        <Textarea
          :model-value="form.opening_message"
          placeholder="输入开场白"
          class="min-h-20 resize-y bg-background text-sm"
          @update:model-value="emit('update:form', { ...form, opening_message: String($event) })"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow v-model:open="suggestOpen" title="推荐问题">
        <template #trailing>
          <div class="flex shrink-0 items-center gap-2 px-1">
            <span class="min-w-6 text-right text-xs text-muted-foreground">
              {{ suggestEnabled ? '开启' : '关闭' }}
            </span>
            <Switch
              :model-value="suggestEnabled"
              aria-label="推荐问题"
              @update:model-value="suggestEnabled = $event"
            />
          </div>
        </template>
        <SuggestedQuestionsEditor
          v-if="suggestEnabled"
          :model-value="form.suggested_questions_json"
          @update:model-value="(v) => emit('update:form', { ...form, suggested_questions_json: v })"
        />
        <p v-else class="text-xs text-muted-foreground">已关闭</p>
      </OrchestrationSettingRow>
    </OrchestrationGroup>
  </div>
</template>
