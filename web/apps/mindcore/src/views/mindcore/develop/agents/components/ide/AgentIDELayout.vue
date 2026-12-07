<script setup lang="ts">
import { computed, inject, provide } from 'vue';
import type { AgentFormModel } from '@cool/api/mindcore/v1/agent';
import { useOrchestrationPrefs } from './orchestration/useOrchestrationPrefs';
import { ResizableHandle, ResizablePanel, ResizablePanelGroup } from '@cool/ui/components/ui/resizable';
import { ScrollArea } from '@cool/ui/components/ui/scroll-area';

const props = defineProps<{
  agentId: string;
  /** 工作流模式：入口由 Workflow 承接，Agent 指令仍作为运行上下文注入 */
  workflowMode?: boolean;
  /** 多 Agent：全屏画布 + 左右可折叠侧栏 */
  multiAgentMode?: boolean;
  orchestrationPrefs?: ReturnType<typeof useOrchestrationPrefs>;
}>();

const form = inject<AgentFormModel>('agentForm');
const agentIdRef = computed(() => props.agentId);
const ideConfigRef = computed(() => form?.ide_config ?? '{}');
const localOrchestrationPrefs = useOrchestrationPrefs(agentIdRef, ideConfigRef);
const orchestrationPrefs = props.orchestrationPrefs ?? localOrchestrationPrefs;

provide('orchestrationPrefs', orchestrationPrefs);
provide(
  'agentId',
  computed(() => props.agentId)
);

const hidePersonaColumn = computed(() => props.multiAgentMode);
</script>

<template>
  <div v-if="multiAgentMode" class="flex h-full min-h-0 flex-1 overflow-hidden">
    <ResizablePanelGroup direction="horizontal" class="h-full min-h-0 flex-1">
      <ResizablePanel
        :default-size="28"
        :min-size="22"
        :max-size="38"
        class="min-h-0 overflow-hidden bg-transparent"
      >
        <ScrollArea class="h-full min-h-0">
          <div class="flex w-full flex-col gap-4 pl-1 pr-3.5 pt-1 pb-2">
            <slot name="orchestration" />
          </div>
        </ScrollArea>
      </ResizablePanel>

      <ResizableHandle
        class="relative flex w-3 items-center justify-center bg-transparent transition-colors after:hidden before:h-10 before:w-1 before:rounded-full before:bg-transparent hover:before:bg-ring/30 data-[resize-handle-active]:before:bg-ring/50"
      />

      <ResizablePanel
        :default-size="38"
        :min-size="26"
        class="min-h-0 bg-transparent px-0.5 py-1"
      >
        <div
          class="flex h-full min-h-0 flex-col overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
        >
          <header class="flex h-[52px] shrink-0 items-center border-b border-[var(--hairline)] bg-surface px-5">
            <h2 class="truncate text-sm font-semibold tracking-tight text-foreground">
              多 Agent 蓝图
            </h2>
          </header>
          <div class="min-h-0 flex-1 overflow-hidden bg-canvas/45">
            <slot name="canvas" />
          </div>
        </div>
      </ResizablePanel>

      <ResizableHandle
        class="relative flex w-3 items-center justify-center bg-transparent transition-colors after:hidden before:h-10 before:w-1 before:rounded-full before:bg-transparent hover:before:bg-ring/30 data-[resize-handle-active]:before:bg-ring/50"
      />

      <ResizablePanel
        :default-size="34"
        :min-size="28"
        :max-size="46"
        class="min-h-0 bg-transparent py-1 pl-0.5 pr-1"
      >
        <div
          class="flex h-full min-h-0 flex-col overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
        >
          <slot name="preview" />
        </div>
      </ResizablePanel>
    </ResizablePanelGroup>
  </div>

  <div v-else class="flex h-full min-h-0 flex-1 flex-col overflow-hidden">
    <ResizablePanelGroup direction="horizontal" class="h-full min-h-0 flex-1">
      <ResizablePanel
        :default-size="46"
        :min-size="36"
        :max-size="60"
        class="min-h-0 overflow-hidden bg-transparent"
      >
        <ScrollArea class="h-full min-h-0">
          <div class="flex w-full flex-col gap-4 pl-1 pr-3.5 pt-1 pb-2">
            <section v-if="!hidePersonaColumn">
              <slot name="persona" />
            </section>

            <section>
              <slot name="orchestration" />
            </section>
          </div>
        </ScrollArea>
      </ResizablePanel>

      <ResizableHandle
        class="relative flex w-3 items-center justify-center bg-transparent transition-colors after:hidden before:h-10 before:w-1 before:rounded-full before:bg-transparent hover:before:bg-ring/30 data-[resize-handle-active]:before:bg-ring/50"
      />

      <ResizablePanel
        :default-size="54"
        :min-size="38"
        :max-size="64"
        class="min-h-0 bg-transparent py-1 pl-0.5 pr-1"
      >
        <div
          class="flex h-full min-h-0 flex-col overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
        >
          <slot name="preview" />
        </div>
      </ResizablePanel>
    </ResizablePanelGroup>
  </div>
</template>
