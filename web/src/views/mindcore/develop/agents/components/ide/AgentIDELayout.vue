<script setup lang="ts">
import { computed, inject, provide } from 'vue';
import type { AgentFormModel } from '@/api/mindcore/v1/agent';
import { useOrchestrationPrefs } from './orchestration/useOrchestrationPrefs';
import { ResizableHandle, ResizablePanel, ResizablePanelGroup } from '@/components/ui/resizable';
import { ScrollArea } from '@/components/ui/scroll-area';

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
  <div v-if="multiAgentMode" class="h-full min-h-0 flex-1 overflow-hidden bg-slate-100/70">
    <ResizablePanelGroup direction="horizontal" class="h-full min-h-0 flex-1">
      <ResizablePanel
        :default-size="28"
        :min-size="22"
        :max-size="38"
        class="min-h-0 overflow-hidden border-r border-slate-200 bg-white"
      >
        <div class="flex h-full min-h-0 flex-col">
          <header
            class="flex h-11 shrink-0 items-center gap-3 border-b border-slate-200 bg-white px-4"
          >
            <h2 class="truncate text-sm font-semibold tracking-normal text-slate-950">能力编排</h2>
          </header>
          <div class="min-h-0 flex-1 overflow-y-auto bg-white">
            <slot name="orchestration" />
          </div>
        </div>
      </ResizablePanel>

      <ResizableHandle with-handle class="bg-slate-200 transition-colors hover:bg-slate-300" />

      <ResizablePanel
        :default-size="38"
        :min-size="26"
        class="min-h-0 overflow-hidden bg-slate-100"
      >
        <div class="flex h-full min-h-0 flex-col">
          <header class="flex h-11 shrink-0 items-center border-b border-slate-200 bg-white px-4">
            <h2 class="truncate text-sm font-semibold tracking-normal text-slate-950">
              多 Agent 蓝图
            </h2>
          </header>
          <div class="min-h-0 flex-1 overflow-hidden">
            <slot name="canvas" />
          </div>
        </div>
      </ResizablePanel>

      <ResizableHandle with-handle class="bg-slate-200 transition-colors hover:bg-slate-300" />

      <ResizablePanel
        :default-size="34"
        :min-size="28"
        :max-size="46"
        class="min-h-0 overflow-hidden border-l border-slate-200 bg-white"
      >
        <div class="flex h-full min-h-0 flex-col overflow-hidden bg-slate-100/70">
          <slot name="preview" />
        </div>
      </ResizablePanel>
    </ResizablePanelGroup>
  </div>

  <div v-else class="flex h-full min-h-0 flex-1 flex-col bg-background">
    <ResizablePanelGroup direction="horizontal" class="h-full min-h-0 flex-1">
      <ResizablePanel
        :default-size="50"
        :min-size="36"
        :max-size="62"
        class="min-h-0 overflow-hidden bg-background"
      >
        <div class="flex h-full min-h-0 flex-col">
          <header class="flex h-11 shrink-0 items-center border-b bg-background px-5">
            <h2 class="text-sm font-semibold text-foreground">编排</h2>
          </header>

          <ScrollArea class="min-h-0 flex-1 bg-muted/20">
            <div class="mx-auto flex w-full max-w-3xl flex-col gap-5 px-5 py-4 pb-8">
              <section v-if="!hidePersonaColumn">
                <slot name="persona" />
              </section>

              <section>
                <slot name="orchestration" />
              </section>
            </div>
          </ScrollArea>
        </div>
      </ResizablePanel>

      <ResizableHandle class="bg-border transition-colors hover:bg-primary/30" />

      <ResizablePanel
        :default-size="50"
        :min-size="38"
        :max-size="64"
        class="min-h-0 overflow-hidden bg-background"
      >
        <div class="flex h-full min-h-0 flex-col overflow-hidden bg-background">
          <slot name="preview" />
        </div>
      </ResizablePanel>
    </ResizablePanelGroup>
  </div>
</template>
