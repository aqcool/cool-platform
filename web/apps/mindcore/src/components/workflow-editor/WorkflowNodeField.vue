<script setup lang="ts">
import { computed } from "vue";
import { Handle, Position } from "@vue-flow/core";
import { CircleHelp, Settings2 } from "lucide-vue-next";
import { Button } from "@cool/ui/components/ui/button";
import { Input } from "@cool/ui/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Switch } from "@cool/ui/components/ui/switch";
import { Tooltip, TooltipContent, TooltipTrigger } from "@cool/ui/components/ui/tooltip";
import ModelSelector from "@/views/mindcore/develop/agents/components/ModelSelector.vue";
import { parseRuntimeModelReference } from "@/views/mindcore/shared/model-options";
import WorkflowAssetSelector from "./WorkflowAssetSelector.vue";
import WorkflowNodeCollectionField from "./WorkflowNodeCollectionField.vue";
import WorkflowVariableInput from "./WorkflowVariableInput.vue";
import type { WorkflowContextVariable } from "./context-variables";
import type { WorkflowFieldPresentation, WorkflowPortPresentation } from "./presentation";
import type { WorkflowCanvasData } from "./types";

const props = defineProps<{
  field: WorkflowFieldPresentation;
  data: WorkflowCanvasData;
  contextVariables: WorkflowContextVariable[];
  loopConditionVariables?: WorkflowContextVariable[];
  inputPorts: WorkflowPortPresentation[];
  connectedPortIds: ReadonlySet<string>;
}>();

const emit = defineEmits<{
  update: [data: Record<string, unknown>];
  "open-config": [];
}>();

const filteredContextVariables = computed(() => {
  const sourceVariables =
    props.field.inputPort?.bindingField === "loop_condition_variable" &&
    props.loopConditionVariables
      ? props.loopConditionVariables
      : props.contextVariables;
  const expectedType = props.field.inputPort?.dataType;
  if (!expectedType || expectedType === "any" || expectedType === "control") {
    return sourceVariables;
  }
  return sourceVariables.filter(
    (option) => option.dataType === "any" || option.dataType === expectedType
  );
});
const hasStableBinding = computed(() => {
  const key = props.field.inputPort?.bindingField;
  if (!key) return false;
  const bindings = props.data.input_bindings as Record<string, unknown[]> | undefined;
  const segments = props.data.input_segments as Record<string, unknown[]> | undefined;
  return Boolean(bindings?.[key]?.length || segments?.[key]?.length);
});
const isMissingRequiredValue = computed(
  () => props.field.required && !String(props.field.value || "").trim() && !hasStableBinding.value
);

function normalizeValue(rawValue: string | number | boolean) {
  const field = props.field;
  if (field.valueType === "boolean") {
    return rawValue === true || rawValue === "true";
  }
  if (field.multiple) {
    return String(rawValue || "")
      .split(/[,，\n]/)
      .map((item) => item.trim())
      .filter(Boolean);
  }
  if (field.control === "number" || field.valueType === "number") return Number(rawValue);
  return String(rawValue);
}

function updateField(rawValue: string | number | boolean) {
  const field = props.field.field;
  if (!field) return;
  const nextData: WorkflowCanvasData = { ...props.data };
  if (field === "parent_id" && (!rawValue || rawValue === "__none__")) {
    delete nextData.parent_id;
  } else {
    nextData[field] = normalizeValue(rawValue);
  }
  emit("update", nextData);
}

function updateAsset(rawValue: string) {
  const field = props.field.field;
  if (!field) return;
  const nextData: WorkflowCanvasData = {
    ...props.data,
    [field]: props.field.valueType === "number" ? Number(rawValue) : rawValue,
  };
  if (field === "plugin_id") nextData.tool_id = 0;
  emit("update", nextData);
}

function updateModel(rawValue: string) {
  const normalized = rawValue.trim();
  const reference = parseRuntimeModelReference(normalized);
  const field = props.field.field || "model_ref";
  emit("update", {
    ...props.data,
    [field]: reference ? normalized : "",
  });
}

function selectedModelReference(value: string) {
  return parseRuntimeModelReference(value) ? value : "";
}

function portTitle(port: WorkflowPortPresentation) {
  return `输入：${port.label} · ${port.variable} · ${port.dataType}`;
}
</script>

<template>
  <div class="workflow-parameter-row">
    <Handle
      v-if="field.inputPort"
      :id="field.inputPort.id"
      type="target"
      :position="Position.Left"
      class="workflow-port-handle"
      :data-port-type="field.inputPort.dataType"
      :data-connected="connectedPortIds.has(String(field.inputPort.id)) || undefined"
      :title="portTitle(field.inputPort)"
    />
    <div class="workflow-field-label flex items-center justify-between gap-2">
      <span class="flex min-w-0 items-center gap-1.5 text-sm font-medium text-foreground">
        <span class="truncate">{{ field.label }}</span>
        <span
          v-if="isMissingRequiredValue"
          class="size-1.5 shrink-0 rounded-full bg-destructive"
          :aria-label="`${field.label}未配置`"
        />
        <Tooltip v-if="field.info">
          <TooltipTrigger as-child>
            <button
              type="button"
              class="nodrag nowheel inline-flex size-4 shrink-0 items-center justify-center rounded-sm text-muted-foreground hover:text-foreground"
              :aria-label="`${field.label}说明`"
              @click.stop
              @pointerdown.stop
            >
              <CircleHelp class="size-3.5" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="top" class="max-w-64">{{ field.info }}</TooltipContent>
        </Tooltip>
      </span>
      <span
        v-if="field.inputPort"
        class="workflow-port-type"
        :data-port-type="field.inputPort.dataType"
      >
        {{ field.inputPort.dataType }}
      </span>
    </div>

    <div class="workflow-field-control min-w-0">
      <WorkflowVariableInput
        v-if="field.control === 'variable'"
        :model-value="field.value"
        :options="filteredContextVariables"
        :binding-key="field.field"
        :multiple="field.multiple"
        :placeholder="field.placeholder || '输入 / 选择变量'"
        @update:model-value="updateField($event)"
      />
      <WorkflowVariableInput
        v-else-if="field.control === 'textarea'"
        :model-value="field.value"
        :options="contextVariables"
        :binding-key="field.field"
        mode="template"
        :multiline="field.multiline !== false"
        :placeholder="field.placeholder"
        @update:model-value="updateField($event)"
      />
      <ModelSelector
        v-else-if="field.control === 'model'"
        :model-value="selectedModelReference(field.value)"
        variant="node"
        @update:model-value="updateModel"
      />
      <WorkflowAssetSelector
        v-else-if="field.control === 'asset' && field.assetKind"
        :model-value="field.value"
        :kind="field.assetKind"
        :parent-id="field.parentField ? (data[field.parentField] as string | number) : undefined"
        @update:model-value="updateAsset"
      />
      <WorkflowNodeCollectionField
        v-else-if="field.control === 'collection'"
        :field="field"
        :data="data"
        :context-variables="contextVariables"
        :input-ports="inputPorts"
        :connected-port-ids="connectedPortIds"
        @update="emit('update', $event)"
      />
      <div
        v-else-if="field.control === 'switch'"
        class="nodrag nowheel flex h-8 items-center justify-between rounded-md border border-input px-2.5"
        @click.stop
        @pointerdown.stop
      >
        <span class="text-xs text-muted-foreground">
          {{ field.value === "true" ? "开启" : "关闭" }}
        </span>
        <Switch
          :model-value="field.value === 'true'"
          @update:model-value="updateField($event ? 'true' : '')"
        />
      </div>
      <Button
        v-else-if="field.control === 'config'"
        variant="outline"
        size="sm"
        class="nodrag nowheel h-8 w-full justify-start gap-2 px-2.5 text-xs font-normal"
        @click.stop="emit('open-config')"
        @pointerdown.stop
      >
        <Settings2 class="size-3.5 text-muted-foreground" />
        {{ field.value }}
      </Button>
      <Select
        v-else-if="field.control === 'select'"
        :model-value="field.value"
        @update:model-value="updateField(String($event ?? ''))"
      >
        <SelectTrigger class="nodrag nowheel h-8 w-full text-xs" @click.stop @pointerdown.stop>
          <SelectValue :placeholder="field.placeholder" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem
            v-for="option in field.options || []"
            :key="option.value"
            :value="option.value"
          >
            {{ option.label }}
          </SelectItem>
        </SelectContent>
      </Select>
      <Input
        v-else-if="field.control === 'text' || field.control === 'number'"
        :model-value="field.value"
        :type="field.control === 'number' ? 'number' : 'text'"
        :placeholder="field.placeholder"
        :min="field.min"
        :max="field.max"
        :step="field.step"
        :class="['nodrag nowheel h-8 text-xs', field.mono ? 'font-mono' : '']"
        @click.stop
        @pointerdown.stop
        @wheel.stop
        @update:model-value="updateField($event)"
      />
      <div v-else :class="['workflow-parameter-value', field.mono ? 'font-mono' : '']">
        {{ field.value }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.workflow-parameter-row {
  position: relative;
  display: flex;
  min-height: 40px;
  flex-direction: column;
  gap: 7px;
  padding: 10px 16px;
}

.workflow-parameter-value {
  min-height: 32px;
  overflow: hidden;
  border: 1px solid var(--input);
  border-radius: calc(var(--radius) - 2px);
  background: color-mix(in oklab, var(--muted) 22%, var(--background));
  padding: 7px 10px;
  color: var(--muted-foreground);
  font-size: 12px;
  line-height: 16px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.workflow-port-type {
  flex: none;
  color: var(--muted-foreground);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 10px;
  line-height: 16px;
}

.workflow-port-type[data-port-type="string"] {
  color: var(--workflow-port-string);
}
.workflow-port-type[data-port-type="number"] {
  color: var(--workflow-port-number);
}
.workflow-port-type[data-port-type="boolean"] {
  color: var(--workflow-port-boolean);
}
.workflow-port-type[data-port-type="object"] {
  color: var(--workflow-port-object);
}
.workflow-port-type[data-port-type="array"] {
  color: var(--workflow-port-array);
}
.workflow-port-type[data-port-type="model"] {
  color: var(--workflow-port-model);
}
.workflow-port-type[data-port-type="tool"] {
  color: var(--workflow-port-tool);
}
.workflow-port-type[data-port-type="control"] {
  color: var(--workflow-port-control);
}
</style>
