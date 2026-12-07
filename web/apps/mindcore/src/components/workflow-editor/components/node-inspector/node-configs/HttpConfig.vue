<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { AlertCircle } from "lucide-vue-next";
import WorkflowVariableInput from "@/components/workflow-editor/WorkflowVariableInput.vue";
import type { WorkflowContextVariable } from "@/components/workflow-editor/context-variables";

const props = defineProps<{
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}>();

const emit = defineEmits<{
  update: [data: Record<string, unknown>];
}>();

const headersDraft = shallowRef("{}");

watch(
  () => props.data.headers,
  (headers) => {
    if (!headers || typeof headers !== "object" || Array.isArray(headers)) {
      headersDraft.value = "{}";
      return;
    }
    headersDraft.value = JSON.stringify(headers, null, 2);
  },
  { immediate: true, deep: true }
);

const parseError = computed(() => {
  try {
    const value = JSON.parse(headersDraft.value || "{}");
    return value && typeof value === "object" && !Array.isArray(value)
      ? ""
      : "请求头必须是 JSON 对象";
  } catch {
    return "JSON 格式不正确";
  }
});

function updateHeaders(value: string) {
  headersDraft.value = value;
  try {
    const parsed = JSON.parse(value || "{}");
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) return;
    emit("update", { ...props.data, headers: parsed });
  } catch {
    // 输入过程中保留当前文本，合法后再提交结构化值。
  }
}
</script>

<template>
  <div class="space-y-3">
    <div>
      <div class="text-sm font-medium">请求头</div>
      <p class="mt-1 text-xs leading-5 text-muted-foreground">
        使用 JSON 对象配置请求头；在值中按 / 插入上游变量。
      </p>
    </div>
    <WorkflowVariableInput
      :model-value="headersDraft"
      :options="contextVariables || []"
      binding-key="headers"
      mode="template"
      placeholder='{ "Authorization": "Bearer ..." }'
      @update:model-value="updateHeaders"
    />
    <div v-if="parseError" class="flex items-center gap-1.5 text-xs text-destructive">
      <AlertCircle class="size-3.5" />
      {{ parseError }}
    </div>
  </div>
</template>
