<script setup lang="ts">
import { computed, markRaw, ref, watch } from "vue";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@cool/ui/components/ui/dialog";
import type { WorkflowCanvasData } from "./types";
import type { WorkflowContextVariable } from "./context-variables";
import { cn } from "@cool/ui/lib/utils";
import CodeConfig from "./components/node-inspector/node-configs/CodeConfig.vue";
import HttpConfig from "./components/node-inspector/node-configs/HttpConfig.vue";
import SubWorkflowConfig from "./components/node-inspector/node-configs/SubWorkflowConfig.vue";

const props = defineProps<{
  open: boolean;
  data: WorkflowCanvasData;
  contextVariables: WorkflowContextVariable[];
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  update: [data: Record<string, unknown>];
}>();

const expanded = ref(false);

const componentMap = {
  code: markRaw(CodeConfig),
  http: markRaw(HttpConfig),
  sub_workflow: markRaw(SubWorkflowConfig),
} as const;

const activeComponent = computed(() => {
  return componentMap[props.data.runtime_type as keyof typeof componentMap];
});

const componentProps = computed(() => {
  const variableAwareTypes = new Set([
    "code",
    "http",
    "sub_workflow",
  ]);
  const result: Record<string, unknown> = {};
  if (variableAwareTypes.has(props.data.runtime_type)) {
    result.contextVariables = props.contextVariables;
  }
  if (props.data.runtime_type === "code") result.expanded = expanded.value;
  return result;
});

watch(
  [() => props.open, () => props.data.runtime_type],
  ([open]) => {
    if (!open || props.data.runtime_type !== "code") expanded.value = false;
  },
);
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      :class="cn(
        'flex flex-col gap-0 overflow-hidden p-0 transition-[width,height,max-width,max-height]',
        expanded
          ? 'h-[calc(100vh-2rem)] w-[calc(100vw-2rem)] max-h-[calc(100vh-2rem)] sm:max-w-[calc(100vw-2rem)]'
          : 'max-h-[min(82vh,760px)] sm:max-w-3xl',
      )"
    >
      <DialogHeader class="shrink-0 border-b border-border px-6 py-4">
        <DialogTitle>{{ data.title }}</DialogTitle>
        <DialogDescription class="sr-only">
          {{ data.description || `配置${data.title}节点` }}
        </DialogDescription>
      </DialogHeader>
      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
        <component
          :is="activeComponent"
          v-if="activeComponent"
          v-bind="componentProps"
          :data="data"
          @update="emit('update', $event)"
          @update:expanded="expanded = $event"
        />
      </div>
    </DialogContent>
  </Dialog>
</template>
