<script setup lang="ts">
import { computed } from "vue";
import { Plus, Trash2 } from "lucide-vue-next";
import { Handle, Position } from "@vue-flow/core";
import { Button } from "@cool/ui/components/ui/button";
import { Input } from "@cool/ui/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { createWorkflowPortIdentity } from "./port-identity";
import WorkflowVariableInput from "./WorkflowVariableInput.vue";
import type { WorkflowContextVariable } from "./context-variables";
import type {
  WorkflowCollectionColumn,
  WorkflowFieldPresentation,
  WorkflowPortPresentation,
} from "./presentation";
import type { WorkflowCanvasData } from "./types";

const props = defineProps<{
  field: WorkflowFieldPresentation;
  data: WorkflowCanvasData;
  contextVariables: WorkflowContextVariable[];
  inputPorts: WorkflowPortPresentation[];
  connectedPortIds: ReadonlySet<string>;
}>();

const emit = defineEmits<{
  update: [data: Record<string, unknown>];
}>();

const collection = computed(() => props.field.collection);
const rows = computed<Record<string, unknown>[]>(() => {
  const field = collection.value?.field;
  if (!field) return [];
  const value = props.data[field];
  if (!Array.isArray(value)) return [];
  return value
    .filter((item): item is Record<string, unknown> => Boolean(item && typeof item === "object"))
    .map((item) => Object.assign({}, item));
});

function interpolate(value: unknown, index: number) {
  return typeof value === "string" ? value.replaceAll("{index}", String(index + 1)) : value;
}

function commit(nextRows: Record<string, unknown>[]) {
  const field = collection.value?.field;
  if (!field) return;
  emit("update", {
    ...props.data,
    [field]: nextRows,
  });
}

function addRow() {
  const spec = collection.value;
  if (!spec) return;
  const next = rows.value.map((row) => Object.assign({}, row));
  const identityField = spec.identityField || "id";
  const identity = createWorkflowPortIdentity(
    spec.identityPrefix,
    next.map((row) => String(row[identityField] || ""))
  );
  const row = Object.fromEntries(
    Object.entries(spec.defaultItem).map(([key, value]) => [key, interpolate(value, next.length)])
  );
  row[identityField] = identity;
  for (const field of spec.identityMirrorFields || []) row[field] = identity;
  next.push(row);
  commit(next);
}

function removeRow(index: number) {
  commit(rows.value.filter((_, itemIndex) => itemIndex !== index));
}

function updateRow(index: number, column: WorkflowCollectionColumn, value: unknown) {
  const next = rows.value.map((row) => Object.assign({}, row));
  const current = next[index];
  if (!current) return;
  const normalized = column.valueType === "number" ? Number(value) : String(value ?? "");
  const previousValue = current[column.field];
  current[column.field] = normalized;
  for (const mirrorField of column.mirrorIfEmpty || []) {
    if (!String(current[mirrorField] || "").trim() || current[mirrorField] === previousValue) {
      current[mirrorField] = normalized;
    }
  }
  commit(next);
}

function bindingKey(column: WorkflowCollectionColumn, row: Record<string, unknown>, index: number) {
  const identityField = collection.value?.identityField || "id";
  return String(column.bindingKey || "")
    .replaceAll("{index}", String(index))
    .replaceAll("{id}", String(row[identityField] || index));
}

function inputPort(column: WorkflowCollectionColumn, row: Record<string, unknown>, index: number) {
  if (!column.bindingKey) return undefined;
  const key = bindingKey(column, row, index);
  return props.inputPorts.find((port) => port.bindingField === key);
}
</script>

<template>
  <div class="nodrag nowheel space-y-2" @click.stop @pointerdown.stop @wheel.stop>
    <div
      v-for="(row, rowIndex) in rows"
      :key="String(row[collection?.identityField || 'id'] || rowIndex)"
      class="rounded-lg border border-border/80 bg-muted/20 p-2.5"
    >
      <div class="mb-2 flex items-center justify-between gap-2">
        <span class="text-[11px] font-medium text-muted-foreground">
          {{ collection?.itemLabel || field.label }} {{ rowIndex + 1 }}
        </span>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="size-6 text-muted-foreground hover:text-destructive"
          :aria-label="`删除${collection?.itemLabel || field.label} ${rowIndex + 1}`"
          @click="removeRow(rowIndex)"
        >
          <Trash2 class="size-3.5" />
        </Button>
      </div>

      <div class="space-y-2">
        <div
          v-for="column in collection?.columns || []"
          :key="column.field"
          class="relative space-y-1"
        >
          <Handle
            v-if="inputPort(column, row, rowIndex)"
            :id="inputPort(column, row, rowIndex)?.id"
            type="target"
            :position="Position.Left"
            class="workflow-port-handle workflow-collection-handle"
            :data-port-type="inputPort(column, row, rowIndex)?.dataType"
            :data-connected="
              connectedPortIds.has(String(inputPort(column, row, rowIndex)?.id)) || undefined
            "
          />
          <div class="text-[11px] text-muted-foreground">{{ column.label }}</div>
          <WorkflowVariableInput
            v-if="column.control === 'variable' || column.control === 'template'"
            :model-value="String(row[column.field] || '')"
            :options="contextVariables"
            :binding-key="bindingKey(column, row, rowIndex)"
            :mode="column.control === 'template' ? 'template' : 'reference'"
            :multiline="column.multiline"
            :placeholder="column.placeholder"
            @update:model-value="updateRow(rowIndex, column, $event)"
          />
          <Select
            v-else-if="column.control === 'select'"
            :model-value="String(row[column.field] ?? '')"
            @update:model-value="updateRow(rowIndex, column, $event)"
          >
            <SelectTrigger class="h-8 w-full text-xs">
              <SelectValue :placeholder="column.placeholder" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="option in column.options || []"
                :key="option.value"
                :value="option.value"
              >
                {{ option.label }}
              </SelectItem>
            </SelectContent>
          </Select>
          <Input
            v-else
            :model-value="String(row[column.field] ?? '')"
            :type="column.valueType === 'number' ? 'number' : 'text'"
            :placeholder="column.placeholder"
            class="h-8 text-xs"
            :class="column.mono ? 'font-mono' : ''"
            @update:model-value="updateRow(rowIndex, column, $event)"
          />
        </div>
      </div>
    </div>

    <div
      v-if="!rows.length"
      class="rounded-lg border border-dashed border-border px-3 py-2.5 text-center text-xs text-muted-foreground"
    >
      {{ collection?.emptyText || `还没有${collection?.itemLabel || field.label}` }}
    </div>

    <Button type="button" variant="outline" size="sm" class="h-8 w-full" @click="addRow">
      <Plus class="size-3.5" />
      {{ collection?.addLabel || `添加${collection?.itemLabel || field.label}` }}
    </Button>
  </div>
</template>

<style scoped>
.workflow-collection-handle {
  left: -30px !important;
  top: 23px;
}
</style>
