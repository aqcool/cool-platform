<script setup lang="ts">
import { computed, inject, provide, ref } from 'vue';
import {
  ChevronDown,
  Copy,
  Download,
  FilePlus,
  Share2,
  Trash2,
  Wrench,
} from 'lucide-vue-next';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import type { AgentFormModel } from '@/api/mindcore/v1/agent';
import OrchestrationToolMenu from './OrchestrationToolMenu.vue';
import MultiAgentSideSheet from './MultiAgentSideSheet.vue';
import { useOrchestrationPrefs } from './orchestration/useOrchestrationPrefs';
import { cozeAgentTheme as t } from './cozeAgentTheme';

const props = defineProps<{
  agentId: string;
  projectId?: string;
  /** 对话流模式：双栏（编排 + 预览），隐藏人设列 */
  chatflowMode?: boolean;
  /** 多 Agent：全屏画布 + 左右可折叠侧栏 */
  multiAgentMode?: boolean;
}>();

const form = inject<AgentFormModel>('agentForm');
const agentIdRef = computed(() => props.agentId);
const toolsConfigRef = computed(() => form?.tools_config ?? '{}');
const orchestrationPrefs = useOrchestrationPrefs(agentIdRef, toolsConfigRef);

provide('orchestrationPrefs', orchestrationPrefs);
provide('agentId', computed(() => props.agentId));
provide('projectId', computed(() => props.projectId));

type AgentActions = {
  copy?: () => void;
  delete?: () => void;
  share?: () => void;
  export?: () => void;
};

const actions = inject<AgentActions>('agentActions', {});
const previewMenuOpen = ref(false);
const leftSheetOpen = ref(true);
const rightSheetOpen = ref(true);

const gridCols = computed(() =>
  props.chatflowMode
    ? 'minmax(400px, 1fr) minmax(480px, 1fr)'
    : 'minmax(280px, 1fr) minmax(360px, 1.2fr) minmax(320px, 1fr)',
);

const hidePersonaColumn = computed(() => props.chatflowMode || props.multiAgentMode);

function runAction(fn?: () => void) {
  fn?.();
  previewMenuOpen.value = false;
}

const columnIconBtn =
  'inline-flex size-7 items-center justify-center rounded-md text-[#86909c] transition-colors hover:bg-[#f2f3f5] hover:text-[#4e5969]';
</script>

<template>
  <!-- 多 Agent：全屏画布 + 左右可折叠侧栏（对齐 Coze MultipleSheet） -->
  <div v-if="multiAgentMode" class="relative h-full min-h-0 flex-1 overflow-hidden bg-[#f5f6f8]">
    <div class="absolute inset-0 z-0">
      <slot name="canvas" />
    </div>

    <MultiAgentSideSheet v-model:open="leftSheetOpen" placement="left" title="编排">
      <template #actions>
        <OrchestrationToolMenu />
      </template>
      <slot name="orchestration" />
    </MultiAgentSideSheet>

    <MultiAgentSideSheet v-model:open="rightSheetOpen" placement="right" title="预览与调试">
      <template #actions>
        <div class="flex items-center">
          <button
            type="button"
            class="inline-flex h-7 items-center gap-0.5 rounded-md px-1.5 text-[#86909c] hover:bg-[#f2f3f5]"
          >
            <FilePlus class="size-4" stroke-width="1.75" />
            <ChevronDown class="size-3" stroke-width="2" />
          </button>
          <Popover v-model:open="previewMenuOpen">
            <PopoverTrigger as-child>
              <button type="button" :class="columnIconBtn" title="更多">
                <Wrench class="size-4" stroke-width="1.75" />
              </button>
            </PopoverTrigger>
            <PopoverContent class="w-44 p-1" align="end">
              <button
                type="button"
                class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-[#4e5969] hover:bg-[#f2f3f5]"
                @click="runAction(actions.copy)"
              >
                <Copy class="size-3.5" />
                复制智能体
              </button>
              <button
                type="button"
                class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-[#4e5969] hover:bg-[#f2f3f5]"
                @click="runAction(actions.share)"
              >
                <Share2 class="size-3.5" />
                分享
              </button>
              <button
                type="button"
                class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-[#4e5969] hover:bg-[#f2f3f5]"
                @click="runAction(actions.export)"
              >
                <Download class="size-3.5" />
                导出
              </button>
              <button
                type="button"
                class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-[#f53f3f] hover:bg-[#fff1f0]"
                @click="runAction(actions.delete)"
              >
                <Trash2 class="size-3.5" />
                删除智能体
              </button>
            </PopoverContent>
          </Popover>
        </div>
      </template>
      <slot name="preview" />
    </MultiAgentSideSheet>
  </div>

  <!-- 自主规划 / 对话流：分栏布局 -->
  <div v-else class="flex h-full min-h-0 flex-1 flex-col bg-[#f7f8fa]">
    <div
      class="grid h-full min-h-0 flex-1"
      :style="{ gridTemplateColumns: gridCols }"
    >
      <div
        v-if="!hidePersonaColumn"
        class="flex h-full min-h-0 flex-col overflow-hidden bg-white"
        :style="{ borderRight: `1px solid ${t.columnBorder}` }"
      >
        <slot name="persona" />
      </div>

      <div
        class="setting-area flex h-full min-h-0 flex-col overflow-hidden border-l border-r border-[rgba(28,29,35,0.12)] bg-white"
      >
        <div
          class="flex h-11 shrink-0 items-center justify-between border-b border-[#e5e6eb] px-4"
        >
          <span class="text-sm font-semibold" :style="{ color: t.textPrimary }">编排</span>
          <OrchestrationToolMenu />
        </div>
        <div class="flex min-h-0 flex-1 flex-col overflow-hidden">
          <slot name="orchestration" />
        </div>
      </div>

      <div class="flex h-full min-h-0 flex-col overflow-hidden bg-white">
        <div class="flex h-11 shrink-0 items-center justify-between border-b border-gray-200/80 px-4">
          <span class="text-sm font-semibold" :style="{ color: t.textPrimary }">
            预览与调试
          </span>
          <div class="flex items-center">
            <button
              type="button"
              class="inline-flex h-7 items-center gap-0.5 rounded-md px-1.5 text-[#86909c] hover:bg-[#f2f3f5]"
            >
              <FilePlus class="size-4" stroke-width="1.75" />
              <ChevronDown class="size-3" stroke-width="2" />
            </button>
            <Popover v-model:open="previewMenuOpen">
              <PopoverTrigger as-child>
                <button type="button" :class="columnIconBtn" title="更多">
                  <Wrench class="size-4" stroke-width="1.75" />
                </button>
              </PopoverTrigger>
              <PopoverContent class="w-44 p-1" align="end">
                <button
                  type="button"
                  class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-[#4e5969] hover:bg-[#f2f3f5]"
                  @click="runAction(actions.copy)"
                >
                  <Copy class="size-3.5" />
                  复制智能体
                </button>
                <button
                  type="button"
                  class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-[#4e5969] hover:bg-[#f2f3f5]"
                  @click="runAction(actions.share)"
                >
                  <Share2 class="size-3.5" />
                  分享
                </button>
                <button
                  type="button"
                  class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-[#4e5969] hover:bg-[#f2f3f5]"
                  @click="runAction(actions.export)"
                >
                  <Download class="size-3.5" />
                  导出
                </button>
                <button
                  type="button"
                  class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-[#f53f3f] hover:bg-[#fff1f0]"
                  @click="runAction(actions.delete)"
                >
                  <Trash2 class="size-3.5" />
                  删除智能体
                </button>
              </PopoverContent>
            </Popover>
          </div>
        </div>
        <div class="min-h-0 flex-1 overflow-hidden">
          <slot name="preview" />
        </div>
      </div>
    </div>
  </div>
</template>
