<script setup lang="ts">
import { computed, inject, ref } from 'vue';
import { Handle, Position } from '@vue-flow/core';
import { MessageSquare, MoreHorizontal, Play, Settings, Workflow } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';
import ModelSelector from '../../ModelSelector.vue';
import OrchestrationSettingRow from '../OrchestrationSettingRow.vue';
import type { MultiAgentGraphNode } from './types';
import { DEFAULT_SUGGEST_PROMPT } from './types';

const props = defineProps<{
  id: string;
  data: {
    nodeType: 'start' | MultiAgentGraphNode['type'];
    graphNode?: MultiAgentGraphNode;
  };
  selected?: boolean;
}>();

const patchNode = inject<(id: string, patch: Partial<MultiAgentGraphNode>) => void>('patchMultiAgentNode');

const node = computed(() =>
  props.data.graphNode?.type === 'agent' ? props.data.graphNode : null,
);
const isStart = computed(() => props.data.nodeType === 'start');

const modelOpen = ref(false);
const sceneOpen = ref(false);
const promptOpen = ref(false);
const skillsOpen = ref(true);
const suggestOpen = ref(true);

function updateField(field: string, value: unknown) {
  if (!node.value || !patchNode) return;
  patchNode(node.value.id, { [field]: value } as Partial<MultiAgentGraphNode>);
}

function stubSkillSettings() {
  toast.info('技能设置陆续开放');
}

function stubAddSkill() {
  toast.info('添加技能陆续开放');
}
</script>

<template>
  <!-- 开始节点 -->
  <div
    v-if="isStart"
    class="flex h-12 w-[88px] items-center justify-center gap-1.5 rounded-xl border border-[#00b42a]/30 bg-white shadow-sm"
    @click.stop
  >
    <Play class="size-4 fill-[#00b42a] text-[#00b42a]" />
    <span class="text-sm font-medium text-[#1d2129]">开始</span>
    <Handle type="source" :position="Position.Right" class="!h-2 !w-2 !border-[#00b42a] !bg-[#00b42a]" />
  </div>

  <!-- Agent 节点（Coze agentflow-node） -->
  <div
    v-else-if="node"
    class="w-[364px] overflow-hidden rounded-xl border bg-white shadow-sm transition-shadow"
    :class="
      selected
        ? 'border-[#3370ff] shadow-[0_0_0_1px_#3370ff]'
        : 'border-[#e5e6eb]'
    "
    @click.stop
  >
    <Handle
      type="target"
      :position="Position.Left"
      class="!-left-1 !h-2.5 !w-2.5 !border-[#6b5cff] !bg-[#6b5cff]"
    />
    <Handle
      type="source"
      :position="Position.Right"
      class="!-right-1 !h-2.5 !w-2.5 !border-[#6b5cff] !bg-[#6b5cff]"
    />

    <!-- 头部 -->
    <div class="flex items-center gap-2 border-b border-[#f2f3f5] px-3 py-2.5">
      <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-[rgba(107,92,255,0.12)]">
        <MessageSquare class="size-4 text-[#6b5cff]" />
      </div>
      <input
        :value="node.name"
        class="min-w-0 flex-1 bg-transparent text-sm font-semibold text-[#1d2129] outline-none"
        @click.stop
        @input="updateField('name', ($event.target as HTMLInputElement).value)"
      />
      <span
        v-if="selected"
        class="shrink-0 rounded-full bg-[#e8ffea] px-2 py-0.5 text-xs font-medium text-[#00b42a]"
      >
        正在对话
      </span>
      <button
        type="button"
        class="inline-flex size-7 shrink-0 items-center justify-center rounded-md text-[#86909c] hover:bg-[rgba(46,46,56,0.06)]"
        @click.stop
      >
        <MoreHorizontal class="size-4" />
      </button>
    </div>

    <!-- 可折叠配置区 -->
    <div class="nodrag nowheel px-1 pb-1">
      <OrchestrationSettingRow v-model:open="modelOpen" title="模型设置" variant="grouped">
        <template #trailing>
          <div v-if="!modelOpen" class="mr-1 max-w-[140px] truncate" @click.stop>
            <ModelSelector
              :model-value="node.model || ''"
              variant="header"
              @update:model-value="updateField('model', $event)"
            />
          </div>
        </template>
        <div class="px-1" @click.stop>
          <ModelSelector
            :model-value="node.model || ''"
            variant="header"
            @update:model-value="updateField('model', $event)"
          />
        </div>
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-model:open="sceneOpen"
        title="适用场景*"
        variant="grouped"
        show-info
      >
        <div class="px-1" @click.stop>
          <Textarea
            :model-value="node.description || ''"
            placeholder="描述该 Agent 的适用场景，便于在多 Agent 协作时正确路由"
            class="min-h-[80px] resize-y border-[#e5e6eb] bg-white text-sm"
            @update:model-value="updateField('description', $event)"
          />
        </div>
      </OrchestrationSettingRow>

      <OrchestrationSettingRow v-model:open="promptOpen" title="Agent 提示词" variant="grouped">
        <div class="px-1" @click.stop>
          <Textarea
            :model-value="node.prompt || ''"
            placeholder="定义该 Agent 的角色、目标与行为边界"
            class="min-h-[120px] resize-y border-[#e5e6eb] bg-white text-sm"
            @update:model-value="updateField('prompt', $event)"
          />
        </div>
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-model:open="skillsOpen"
        title="技能"
        variant="grouped"
        show-add
        @add="stubAddSkill"
      >
        <template #trailing>
          <button
            type="button"
            class="inline-flex size-7 shrink-0 items-center justify-center rounded-md text-[#86909c] hover:bg-[rgba(46,46,56,0.06)]"
            @click.stop="stubSkillSettings"
          >
            <Settings class="size-3.5" />
          </button>
        </template>
        <div class="space-y-1 px-1" @click.stop>
          <div
            v-for="skill in node.skills || []"
            :key="skill.id"
            class="flex items-center gap-2 rounded-lg bg-[#f7f8fa] px-2.5 py-2"
          >
            <span class="inline-flex size-5 items-center justify-center rounded bg-[#ffe8f0] text-[10px] text-[#f5319d]">
              ◆
            </span>
            <span class="truncate text-sm text-[#1d2129]">{{ skill.name }}</span>
          </div>
          <p
            v-if="!(node.skills?.length)"
            class="py-2 text-center text-xs text-[#86909c]"
          >
            需要添加到 Agent 中的技能
          </p>
        </div>
      </OrchestrationSettingRow>

      <OrchestrationSettingRow
        v-model:open="suggestOpen"
        title="用户问题建议"
        variant="grouped"
      >
        <template #trailing>
          <Select
            :model-value="node.suggest_enabled !== false ? 'on' : 'off'"
            @update:model-value="updateField('suggest_enabled', $event === 'on')"
          >
            <SelectTrigger
              class="h-7 w-[72px] border-0 bg-transparent text-xs shadow-none"
              @click.stop
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="on">开启</SelectItem>
              <SelectItem value="off">关闭</SelectItem>
            </SelectContent>
          </Select>
        </template>
        <div class="space-y-3 px-1" @click.stop>
          <p class="text-xs leading-relaxed text-[rgba(28,29,35,0.6)]">
            在智能体回复后，根据 Prompt 提供最多 3 条用户提问建议
          </p>
          <label class="flex cursor-pointer items-center gap-2">
            <Checkbox
              :checked="node.suggest_custom_prompt !== false"
              @update:checked="updateField('suggest_custom_prompt', $event)"
            />
            <span class="text-sm text-[#1d2129]">用户自定义 Prompt</span>
          </label>
          <Textarea
            v-if="node.suggest_custom_prompt !== false"
            :model-value="node.suggest_prompt || DEFAULT_SUGGEST_PROMPT"
            class="min-h-[88px] resize-y border-[#e5e6eb] bg-[#f7f8fa] text-sm"
            @update:model-value="updateField('suggest_prompt', $event)"
          />
        </div>
      </OrchestrationSettingRow>
    </div>
  </div>

  <!-- 工作空间智能体 -->
  <div
    v-else-if="data.graphNode?.type === 'bot_ref'"
    class="w-[280px] rounded-xl border bg-white shadow-sm transition-shadow"
    :class="selected ? 'border-[#3370ff] shadow-md ring-2 ring-[#3370ff]/20' : 'border-[#e5e6eb]'"
    @click.stop
  >
    <Handle type="target" :position="Position.Left" class="!h-2 !w-2 !border-[#3370ff] !bg-[#3370ff]" />
    <Handle type="source" :position="Position.Right" class="!h-2 !w-2 !border-[#3370ff] !bg-[#3370ff]" />
    <div class="flex items-center gap-3 px-4 py-4">
      <div class="flex size-10 items-center justify-center rounded-xl bg-[rgba(51,112,255,0.12)]">
        <Workflow class="size-5 text-[#3370ff]" />
      </div>
      <div class="min-w-0">
        <div class="text-xs text-[#86909c]">工作空间智能体</div>
        <div class="truncate text-sm font-medium text-[#1d2129]">
          {{ data.graphNode.ref_bot_name || data.graphNode.name }}
        </div>
      </div>
    </div>
  </div>

  <!-- 全局跳转条件 -->
  <div
    v-else-if="data.graphNode?.type === 'global_jump'"
    class="w-[280px] rounded-xl border bg-white shadow-sm transition-shadow"
    :class="selected ? 'border-[#ff7d00] shadow-md ring-2 ring-[#ff7d00]/20' : 'border-[#e5e6eb]'"
    @click.stop
  >
    <Handle type="target" :position="Position.Left" class="!h-2 !w-2 !border-[#ff7d00] !bg-[#ff7d00]" />
    <Handle type="source" :position="Position.Right" class="!h-2 !w-2 !border-[#ff7d00] !bg-[#ff7d00]" />
    <div class="flex items-center gap-3 border-b border-[#f2f3f5] px-4 py-3">
      <div class="flex size-8 items-center justify-center rounded-lg bg-[rgba(255,125,0,0.12)] text-sm font-bold text-[#ff7d00]">
        If
      </div>
      <div class="min-w-0">
        <div class="text-sm font-medium text-[#1d2129]">全局跳转条件</div>
        <div class="text-xs text-[#86909c]">对所有 Agent 生效</div>
      </div>
    </div>
    <div class="px-4 py-3" @click.stop>
      <Textarea
        :model-value="data.graphNode.prompt || ''"
        placeholder="示例：当用户想要「重新开始」时执行"
        class="min-h-[64px] resize-none border-[#e5e6eb] text-sm"
        @update:model-value="patchNode?.(data.graphNode!.id, { prompt: $event })"
      />
    </div>
  </div>
</template>

<style scoped>
:deep(.collapse-panel) {
  background: transparent;
}
</style>
