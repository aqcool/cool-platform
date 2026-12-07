<script setup lang="ts">
import { computed, inject, ref } from 'vue';
import { Handle, Position } from '@vue-flow/core';
import { MessageSquare, MoreHorizontal, Play, Workflow } from 'lucide-vue-next';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import ModelSelector from '../../ModelSelector.vue';
import OrchestrationSettingRow from '../OrchestrationSettingRow.vue';
import type { MultiAgentGraphNode } from './types';

const props = defineProps<{
  id: string;
  data: {
    nodeType: 'start' | MultiAgentGraphNode['type'];
    graphNode?: MultiAgentGraphNode;
  };
  selected?: boolean;
}>();

const patchNode =
  inject<(id: string, patch: Partial<MultiAgentGraphNode>) => void>('patchMultiAgentNode');

const node = computed(() => (props.data.graphNode?.type === 'agent' ? props.data.graphNode : null));
const isStart = computed(() => props.data.nodeType === 'start');

const modelOpen = ref(false);
const sceneOpen = ref(false);
const promptOpen = ref(false);
const skillsOpen = ref(true);

function updateField(field: string, value: unknown) {
  if (!node.value || !patchNode) return;
  patchNode(node.value.id, { [field]: value } as Partial<MultiAgentGraphNode>);
}
</script>

<template>
  <!-- 开始节点 -->
  <div
    v-if="isStart"
    class="flex h-12 w-[88px] items-center justify-center gap-1.5 rounded-xl border border-emerald-500/30 bg-surface shadow-[var(--card-shadow)]"
    @click.stop
  >
    <Play class="size-4 fill-emerald-600 text-emerald-600" />
    <span class="text-sm font-medium text-foreground">开始</span>
    <Handle
      type="source"
      :position="Position.Right"
      class="!h-2 !w-2 !border-emerald-600 !bg-emerald-600"
    />
  </div>

  <!-- Agent 节点 -->
  <div
    v-else-if="node"
    class="w-[364px] overflow-hidden rounded-2xl border bg-surface shadow-[var(--card-shadow)] transition-shadow"
    :class="selected ? 'border-pill-active-icon ring-2 ring-ring/20' : 'border-[var(--hairline)]'"
    @click.stop
  >
    <Handle
      type="target"
      :position="Position.Left"
      class="!-left-1 !h-2.5 !w-2.5 !border-ring !bg-ring"
    />
    <Handle
      type="source"
      :position="Position.Right"
      class="!-right-1 !h-2.5 !w-2.5 !border-ring !bg-ring"
    />

    <!-- 头部 -->
    <div class="flex items-center gap-2 border-b border-[var(--hairline)] px-3 py-2.5">
      <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-pill-active-icon">
        <MessageSquare class="size-4" />
      </div>
      <Input
        :model-value="node.name"
        class="h-auto min-w-0 flex-1 border-0 bg-transparent px-0 py-0 font-semibold text-foreground shadow-none focus-visible:ring-0"
        @click.stop
        @update:model-value="updateField('name', String($event))"
      />
      <Button
        variant="ghost"
        size="icon-sm"
        class="size-7 shrink-0 text-muted-foreground"
        aria-label="更多节点操作"
        @click.stop
      >
        <MoreHorizontal />
      </Button>
    </div>

    <!-- 可折叠配置区 -->
    <div class="nodrag nowheel px-1 pb-1">
      <OrchestrationSettingRow v-model:open="modelOpen" title="模型设置" variant="grouped" compact>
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
        compact
        show-info
      >
        <div class="px-1" @click.stop>
          <Textarea
            :model-value="node.description || ''"
            placeholder="描述适用场景"
            class="min-h-[80px] resize-y border-[var(--hairline)] bg-canvas/55 text-sm shadow-none focus-visible:bg-surface"
            @update:model-value="updateField('description', $event)"
          />
        </div>
      </OrchestrationSettingRow>

      <OrchestrationSettingRow v-model:open="promptOpen" title="节点指令" variant="grouped" compact>
        <div class="px-1" @click.stop>
          <Textarea
            :model-value="node.prompt || ''"
            placeholder="编写节点指令"
            class="min-h-[120px] resize-y border-[var(--hairline)] bg-canvas/55 text-sm shadow-none focus-visible:bg-surface"
            @update:model-value="updateField('prompt', $event)"
          />
        </div>
      </OrchestrationSettingRow>

      <OrchestrationSettingRow v-model:open="skillsOpen" title="技能" variant="grouped" compact>
        <div class="space-y-1 px-1" @click.stop>
          <div
            v-for="skill in node.skills || []"
            :key="skill.id"
            class="flex items-center gap-2 rounded-lg bg-canvas/60 px-2.5 py-2"
          >
            <span
              class="inline-flex size-5 items-center justify-center rounded bg-accent-soft text-[10px] text-pill-active-icon"
            >
              ◆
            </span>
            <span class="truncate text-sm text-foreground">{{ skill.name }}</span>
          </div>
          <p v-if="!node.skills?.length" class="py-2 text-center text-xs text-muted-foreground">
            需要添加到 Agent 中的技能
          </p>
        </div>
      </OrchestrationSettingRow>
    </div>
  </div>

  <!-- 复用 Agent 资产 -->
  <div
    v-else-if="data.graphNode?.type === 'agent_ref'"
    class="w-[280px] rounded-2xl border bg-surface shadow-[var(--card-shadow)] transition-shadow"
    :class="selected ? 'border-pill-active-icon ring-2 ring-ring/20' : 'border-[var(--hairline)]'"
    @click.stop
  >
    <Handle
      type="target"
      :position="Position.Left"
      class="!h-2 !w-2 !border-ring !bg-ring"
    />
    <Handle
      type="source"
      :position="Position.Right"
      class="!h-2 !w-2 !border-ring !bg-ring"
    />
    <div class="flex items-center gap-3 px-4 py-4">
      <div class="flex size-10 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon">
        <Workflow class="size-5" />
      </div>
      <div class="min-w-0">
        <div class="text-xs text-muted-foreground">复用 Agent</div>
        <div class="truncate text-sm font-medium text-foreground">
          {{ data.graphNode.ref_agent_name || data.graphNode.name }}
        </div>
      </div>
    </div>
  </div>

  <!-- 全局路由条件 -->
  <div
    v-else-if="data.graphNode?.type === 'global_jump'"
    class="w-[280px] rounded-2xl border bg-surface shadow-[var(--card-shadow)] transition-shadow"
    :class="selected ? 'border-amber-500 ring-2 ring-amber-500/20' : 'border-[var(--hairline)]'"
    @click.stop
  >
    <Handle
      type="target"
      :position="Position.Left"
      class="!h-2 !w-2 !border-amber-600 !bg-amber-600"
    />
    <Handle
      type="source"
      :position="Position.Right"
      class="!h-2 !w-2 !border-amber-600 !bg-amber-600"
    />
    <div class="flex items-center gap-3 border-b border-[var(--hairline)] px-4 py-3">
      <div
        class="flex size-8 items-center justify-center rounded-lg bg-amber-500/15 text-sm font-bold text-amber-600 dark:text-amber-400"
      >
        If
      </div>
      <div class="min-w-0">
        <div class="text-sm font-medium text-foreground">全局路由条件</div>
        <div class="text-xs text-muted-foreground">命中后切换执行分支</div>
      </div>
    </div>
    <div class="px-4 py-3" @click.stop>
      <Textarea
        :model-value="data.graphNode.prompt || ''"
        placeholder="例如：用户要求重新开始时切换到初始化处理分支"
        class="min-h-[64px] resize-none border-[var(--hairline)] bg-canvas/55 text-sm shadow-none focus-visible:bg-surface"
        @update:model-value="patchNode?.(data.graphNode!.id, { prompt: String($event) })"
      />
    </div>
  </div>
</template>

<style scoped>
:deep(.collapse-panel) {
  background: transparent;
}
</style>
