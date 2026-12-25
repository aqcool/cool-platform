<script setup lang="ts">
import { computed, ref, inject, onMounted, type ComputedRef, type Ref } from 'vue';
import { Plus, SlidersHorizontal } from 'lucide-vue-next';
import { KubaiIcon } from '@cool/shared/components/kubai-icons';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Button } from '@cool/ui/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import { ScrollArea } from '@cool/ui/components/ui/scroll-area';
import { Switch } from '@cool/ui/components/ui/switch';
import PluginSection from '../PluginSection.vue';
import WorkflowSection from '../WorkflowSection.vue';
import KnowledgeSection from '../KnowledgeSection.vue';
import DatabaseSection from '../DatabaseSection.vue';
import SuggestedQuestionsEditor from '../SuggestedQuestionsEditor.vue';
import PromptEditor from '@/components/mindcore/PromptEditor.vue';
import PromptTemplatePicker from './persona/PromptTemplatePicker.vue';
import PersonaPromptBlock from './persona/PersonaPromptBlock.vue';
import OrchestrationGroup from './OrchestrationGroup.vue';
import OrchestrationSettingRow from './OrchestrationSettingRow.vue';
import { useOrchestrationPrefs } from './orchestration/useOrchestrationPrefs';
import { ListSkills } from '@cool/api/mindcore/v1/skill';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';
import ModelSelector from '../ModelSelector.vue';
import AgentRuntimeSettings from './runtime/AgentRuntimeSettings.vue';
import type { AgentKnowledgeConfig } from '@cool/api/mindcore/v1/agent';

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

const activeTab = ref<'prompt' | 'capabilities' | 'conversation'>('prompt');

function safeArrayLength(raw?: string): number {
  if (!raw?.trim()) return 0;
  try {
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.length : 0;
  } catch {
    return 0;
  }
}

const workflowCount = computed(() => safeArrayLength(props.form.workflow_bindings));
const pluginCount = computed(() => safeArrayLength(props.form.plugin_config));
const knowledgeCount = computed(() => props.form.knowledge_config?.bindings?.length ?? 0);
const databaseCount = computed(() => safeArrayLength(props.form.database_config));
const skillCount = computed(() => readSkillNames(props.form.bot_ext_info || '').length);
const totalCapabilityCount = computed(
  () =>
    workflowCount.value +
    pluginCount.value +
    knowledgeCount.value +
    databaseCount.value +
    skillCount.value
);

const pluginOpen = ref(true);
const skillOpen = ref(true);
const workflowOpen = ref(true);
const textKnowledgeOpen = ref(true);
const databaseOpen = ref(true);
const openingOpen = ref(false);
const suggestOpen = ref(false);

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
  <!-- Multi-Agent Sidebar Layout -->
  <div v-if="isMultiAgentMode" id="setting_area_scroll" class="setting-area-scroll flex flex-col gap-4">
    <PersonaPromptBlock
      :model-value="form.system_prompt"
      :agent-name="form.name"
      @update:model-value="emit('update:form', { ...form, system_prompt: $event })"
    />

    <OrchestrationGroup title="模型">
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
              class="size-10 shrink-0 rounded-xl border-[var(--hairline)] bg-canvas/55 text-muted-foreground shadow-none hover:bg-surface-hover hover:text-foreground"
              aria-label="模型参数"
              title="模型参数"
            >
              <SlidersHorizontal data-icon="inline-start" />
            </Button>
          </PopoverTrigger>
          <PopoverContent
            side="bottom"
            align="end"
            :side-offset="8"
            class="w-80 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-popover p-0 shadow-[var(--popover-shadow)]"
          >
            <div class="flex h-11 items-center border-b border-[var(--hairline)] px-4">
              <h4 class="text-sm font-semibold">模型参数</h4>
            </div>
            <ScrollArea class="max-h-[min(70vh,560px)]">
              <div class="p-4">
                <AgentRuntimeSettings
                  :bot-ext-info="form.bot_ext_info"
                  @update:bot-ext-info="updateRuntimeConfig"
                />
              </div>
            </ScrollArea>
          </PopoverContent>
        </Popover>
      </div>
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
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="skill in managedSkills"
              :key="skill.id"
              type="button"
              class="rounded-lg border px-2.5 py-1 text-xs transition-colors"
              :class="
                readSkillNames(form.bot_ext_info || '').includes(skill.name)
                  ? 'border-transparent bg-accent-soft font-medium text-pill-active-icon'
                  : 'border-[var(--hairline)] text-muted-foreground hover:bg-surface-hover hover:text-foreground'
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

    <OrchestrationGroup title="对话" grouped>
      <OrchestrationSettingRow v-model:open="openingOpen" variant="grouped" title="开场白">
        <Textarea
          :model-value="form.opening_message"
          placeholder="输入开场白"
          class="min-h-20 resize-y rounded-xl border-[var(--hairline)] bg-canvas/55 text-xs focus-visible:bg-surface"
          @update:model-value="emit('update:form', { ...form, opening_message: String($event) })"
        />
      </OrchestrationSettingRow>

      <OrchestrationSettingRow v-model:open="suggestOpen" variant="grouped" title="推荐问题">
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

  <!-- Plan A: Canvas-level Tabs + Clean Borderless Surface Cards -->
  <div v-else id="setting_area_scroll" class="flex h-full min-h-0 flex-col gap-3.5 overflow-hidden">
    <div class="shrink-0 border-b border-[var(--hairline)]">
      <div class="flex h-10 items-center gap-6" role="tablist" aria-label="智能体配置">
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'prompt'"
          class="relative flex h-full items-center text-sm font-medium transition-colors"
          :class="
            activeTab === 'prompt'
              ? 'text-pill-active-icon'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="activeTab = 'prompt'"
        >
          指令与模型
          <span
            v-if="activeTab === 'prompt'"
            class="absolute inset-x-0 bottom-0 h-0.5 rounded-full bg-pill-active-icon"
          />
        </button>

        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'capabilities'"
          class="relative flex h-full items-center gap-1.5 text-sm font-medium transition-colors"
          :class="
            activeTab === 'capabilities'
              ? 'text-pill-active-icon'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="activeTab = 'capabilities'"
        >
          <span>能力</span>
          <span
            v-if="totalCapabilityCount > 0"
            class="text-xs tabular-nums opacity-75"
          >
            {{ totalCapabilityCount }}
          </span>
          <span
            v-if="activeTab === 'capabilities'"
            class="absolute inset-x-0 bottom-0 h-0.5 rounded-full bg-pill-active-icon"
          />
        </button>

        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'conversation'"
          class="relative flex h-full items-center text-sm font-medium transition-colors"
          :class="
            activeTab === 'conversation'
              ? 'text-pill-active-icon'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="activeTab = 'conversation'"
        >
          对话体验
          <span
            v-if="activeTab === 'conversation'"
            class="absolute inset-x-0 bottom-0 h-0.5 rounded-full bg-pill-active-icon"
          />
        </button>
      </div>
    </div>

    <!-- Tab 1: Prompt & Model -->
    <div
      v-show="activeTab === 'prompt'"
      class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
    >
      <div
        class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-[var(--hairline)] px-4 py-2.5"
      >
        <div class="flex min-w-0 flex-1 items-center gap-2">
          <div class="min-w-0 max-w-64 flex-1">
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
                variant="ghost"
                size="icon-sm"
                class="size-8 shrink-0 rounded-xl text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                aria-label="模型参数"
                title="模型参数"
              >
                <SlidersHorizontal class="size-3.5" />
              </Button>
            </PopoverTrigger>
            <PopoverContent
              side="bottom"
              align="start"
              :side-offset="8"
              class="w-80 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-popover p-0 shadow-[var(--popover-shadow)]"
            >
              <div class="flex h-11 items-center border-b border-[var(--hairline)] px-4">
                <h4 class="text-sm font-semibold">模型参数</h4>
              </div>
              <ScrollArea class="max-h-[min(70vh,560px)]">
                <div class="p-4">
                  <AgentRuntimeSettings
                    :bot-ext-info="form.bot_ext_info"
                    @update:bot-ext-info="updateRuntimeConfig"
                  />
                </div>
              </ScrollArea>
            </PopoverContent>
          </Popover>
        </div>

        <PromptTemplatePicker
          @select="emit('update:form', { ...form, system_prompt: $event.content })"
        />
      </div>

      <div class="flex min-h-0 flex-1 flex-col px-2 py-1">
        <PromptEditor
          class="min-h-0 flex-1 rounded-none border-0 bg-transparent shadow-none"
          :model-value="form.system_prompt"
          aria-label="Agent 指令"
          placeholder="定义 Agent 的角色、目标和行为边界"
          @update:model-value="emit('update:form', { ...form, system_prompt: $event })"
        />
      </div>

      <div
        class="flex shrink-0 items-center justify-between border-t border-[var(--hairline)] px-4 py-2 text-[11px] text-muted-foreground"
      >
        <span>支持 Markdown 与 <code v-pre class="font-mono text-pill-active-icon">{{变量}}</code></span>
        <span class="tabular-nums">{{ (form.system_prompt || '').length }} 字</span>
      </div>
    </div>

    <!-- Tab 2: Capabilities -->
    <div v-show="activeTab === 'capabilities'" class="min-h-0 flex-1 overflow-y-auto pb-2">
      <div class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]">
        <!-- 工作流 -->
        <section class="px-5 py-3.5">
          <div class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <KubaiIcon name="workflow" :size="18" surface="surface" />
              <span class="text-sm font-medium text-foreground">工作流</span>
              <span
                v-if="workflowCount > 0"
                class="text-xs tabular-nums text-muted-foreground"
              >
                {{ workflowCount }}
              </span>
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <Button
                type="button"
                variant="ghost"
                size="sm"
                class="h-7 rounded-lg px-2 text-xs text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                @click="workflowSectionRef?.openDialog('entry')"
              >
                入口
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                class="size-7 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                aria-label="添加工作流"
                @click="workflowSectionRef?.openDialog('tool')"
              >
                <Plus class="size-4" />
              </Button>
            </div>
          </div>
          <div :class="workflowCount > 0 ? 'mt-3' : 'hidden'">
            <WorkflowSection
              ref="workflowSectionRef"
              :workflow-bindings="form.workflow_bindings"
              @update:workflow-bindings="
                (value) => emit('update:form', { ...form, workflow_bindings: value })
              "
            />
          </div>
        </section>

        <!-- 插件工具 -->
        <section class="px-5 py-3.5">
          <div class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <KubaiIcon name="plug" :size="18" surface="surface" />
              <span class="text-sm font-medium text-foreground">插件工具</span>
              <span
                v-if="pluginCount > 0"
                class="text-xs tabular-nums text-muted-foreground"
              >
                {{ pluginCount }}
              </span>
            </div>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="size-7 shrink-0 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
              aria-label="添加插件工具"
              @click="pluginSectionRef?.openDialog()"
            >
              <Plus class="size-4" />
            </Button>
          </div>
          <div :class="pluginCount > 0 ? 'mt-3' : 'hidden'">
            <PluginSection
              ref="pluginSectionRef"
              :model-value="form.plugin_config"
              @update:model-value="updatePluginConfig"
            />
          </div>
        </section>

        <!-- 知识库 -->
        <section class="px-5 py-3.5">
          <div class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <KubaiIcon name="book-open" :size="18" surface="surface" />
              <span class="text-sm font-medium text-foreground">知识库</span>
              <span
                v-if="knowledgeCount > 0"
                class="text-xs tabular-nums text-muted-foreground"
              >
                {{ knowledgeCount }}
              </span>
            </div>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="size-7 shrink-0 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
              aria-label="添加知识库"
              @click="knowledgeSectionRef?.openDialog()"
            >
              <Plus class="size-4" />
            </Button>
          </div>
          <div :class="knowledgeCount > 0 ? 'mt-3' : 'hidden'">
            <KnowledgeSection
              ref="knowledgeSectionRef"
              :model-value="form.knowledge_config"
              @update:model-value="updateKnowledgeConfig"
            />
          </div>
        </section>

        <!-- 数据库 -->
        <section class="px-5 py-3.5">
          <div class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <KubaiIcon name="database" :size="18" surface="surface" />
              <span class="text-sm font-medium text-foreground">数据库</span>
              <span
                v-if="databaseCount > 0"
                class="text-xs tabular-nums text-muted-foreground"
              >
                {{ databaseCount }}
              </span>
            </div>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="size-7 shrink-0 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
              aria-label="添加数据库"
              @click="databaseSectionRef?.openDialog()"
            >
              <Plus class="size-4" />
            </Button>
          </div>
          <div :class="databaseCount > 0 ? 'mt-3' : 'hidden'">
            <DatabaseSection
              ref="databaseSectionRef"
              :model-value="form.database_config"
              @update:model-value="updateDatabaseConfig"
            />
          </div>
        </section>

        <!-- 技能 -->
        <section class="px-5 py-3.5">
          <div class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <KubaiIcon name="sparkles" :size="18" surface="surface" />
              <span class="text-sm font-medium text-foreground">技能</span>
              <span
                v-if="skillCount > 0"
                class="text-xs tabular-nums text-muted-foreground"
              >
                {{ skillCount }}
              </span>
            </div>
            <span v-if="managedSkills.length === 0" class="shrink-0 text-xs text-muted-foreground">
              暂无技能
            </span>
          </div>
          <div v-if="managedSkills.length > 0" class="mt-3 flex flex-wrap gap-1.5">
            <button
              v-for="skill in managedSkills"
              :key="skill.id"
              type="button"
              class="rounded-lg border px-2.5 py-1 text-xs transition-colors"
              :class="
                readSkillNames(form.bot_ext_info || '').includes(skill.name)
                  ? 'border-transparent bg-accent-soft font-medium text-pill-active-icon'
                  : 'border-[var(--hairline)] bg-canvas/55 text-muted-foreground hover:bg-surface-hover hover:text-foreground'
              "
              @click="toggleManagedSkill(skill.name)"
            >
              {{ skill.name }}
            </button>
          </div>
        </section>
      </div>
    </div>

    <!-- Tab 3: Conversation -->
    <div v-show="activeTab === 'conversation'" class="min-h-0 flex-1 space-y-3.5 overflow-y-auto pb-2">
      <section class="space-y-3 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
        <span class="block text-sm font-semibold text-foreground">开场白</span>
        <Textarea
          :model-value="form.opening_message"
          placeholder="输入开场白"
          class="min-h-24 resize-y rounded-xl border-[var(--hairline)] bg-canvas/55 text-xs leading-5 shadow-none focus-visible:bg-surface"
          @update:model-value="emit('update:form', { ...form, opening_message: String($event) })"
        />
      </section>

      <section class="space-y-3 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
        <div class="flex items-center justify-between gap-3">
          <span class="text-sm font-semibold text-foreground">推荐问题</span>
          <Switch
            :model-value="suggestEnabled"
            aria-label="推荐问题"
            @update:model-value="suggestEnabled = $event"
          />
        </div>
        <SuggestedQuestionsEditor
          v-if="suggestEnabled"
          :model-value="form.suggested_questions_json"
          @update:model-value="(v) => emit('update:form', { ...form, suggested_questions_json: v })"
        />
      </section>
    </div>
  </div>
</template>
