<script setup lang="ts">
import { computed } from "vue";
import { Input } from "@cool/ui/components/ui/input";
import { Label } from "@cool/ui/components/ui/label";
import WorkflowVariableInput from "@/components/workflow-editor/WorkflowVariableInput.vue";
import type { WorkflowContextVariable } from "@/components/workflow-editor/context-variables";

interface Props {
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}

interface Emits {
  (e: "update", data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const template = computed(() => (props.data.template as string) || "");
const outputVariable = computed(() => (props.data.output_variable as string) || "prompt");

function updateField(field: string, value: unknown) {
  emit("update", { ...props.data, [field]: String(value ?? "") });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">模板</Label>
      <WorkflowVariableInput
        :model-value="template"
        :options="contextVariables || []"
        binding-key="template"
        mode="template"
        placeholder="输入内容，按 / 插入上游变量"
        @update:model-value="updateField('template', $event)"
      />
      <p class="text-xs text-muted-foreground">
        输入
        <kbd class="rounded border bg-muted px-1 font-mono">/</kbd> 选择当前节点可见的上游变量。
      </p>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <Input
        :model-value="outputVariable"
        placeholder="prompt"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
