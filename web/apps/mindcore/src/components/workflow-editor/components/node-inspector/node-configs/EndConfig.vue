<script setup lang="ts">
import { computed } from "vue";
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

const outputVariable = computed(() => (props.data.output_variable as string) || "");

function updateField(field: string, value: unknown) {
  emit("update", { ...props.data, [field]: String(value ?? "") });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <WorkflowVariableInput
        :model-value="outputVariable"
        :options="contextVariables || []"
        binding-key="output_variable"
        :multiline="false"
        placeholder="按 / 选择上游输出"
        @update:model-value="updateField('output_variable', $event)"
      />
      <p class="text-xs text-muted-foreground">选择要作为工作流结果返回的上游输出。</p>
    </div>
  </div>
</template>
