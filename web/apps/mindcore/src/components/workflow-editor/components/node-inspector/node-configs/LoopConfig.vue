<script setup lang="ts">
import { computed } from "vue";
import { Braces } from "lucide-vue-next";
import { Badge } from "@cool/ui/components/ui/badge";
import { Label } from "@cool/ui/components/ui/label";
import { NumberField, NumberFieldInput } from "@cool/ui/components/ui/number-field";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import WorkflowVariableInput from "@/components/workflow-editor/WorkflowVariableInput.vue";
import type { WorkflowContextVariable } from "@/components/workflow-editor/context-variables";

interface Props {
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
  loopConditionVariables?: WorkflowContextVariable[];
}

interface Emits {
  (e: "update", data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const loopType = computed(() => (props.data.loop_type as string) || "for");
const iterations = computed(() => Number(props.data.iterations) || 0);
const itemsVariable = computed(() => (props.data.items_variable as string) || "");
const currentItemVariable = computed(
  () => (props.data.current_item_variable as string) || "loop_item"
);

function updateField(field: string, value: unknown) {
  emit("update", { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">循环类型</Label>
      <Select
        :model-value="loopType"
        @update:model-value="updateField('loop_type', String($event ?? 'for'))"
      >
        <SelectTrigger>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="for">固定次数 (For)</SelectItem>
          <SelectItem value="forEach">遍历列表 (ForEach)</SelectItem>
          <SelectItem value="while">条件循环 (While)</SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div v-if="loopType === 'for'" class="space-y-2">
      <Label class="text-sm font-medium">循环次数</Label>
      <NumberField
        :model-value="iterations"
        :min="1"
        @update:model-value="updateField('iterations', $event)"
      >
        <NumberFieldInput placeholder="10" />
      </NumberField>
    </div>

    <div v-if="loopType === 'while'" class="space-y-2">
      <Label class="text-sm font-medium">初始条件</Label>
      <WorkflowVariableInput
        :model-value="(props.data.initial_condition_variable as string) || (props.data.condition_variable as string) || ''"
        :options="contextVariables || []"
        binding-key="initial_condition_variable"
        placeholder="按 / 选择循环开始条件"
        @update:model-value="updateField('initial_condition_variable', String($event ?? ''))"
      />
      <Label class="text-sm font-medium">循环体条件</Label>
      <WorkflowVariableInput
        :model-value="(props.data.loop_condition_variable as string) || ''"
        :options="loopConditionVariables || []"
        binding-key="loop_condition_variable"
        placeholder="按 / 选择循环体最后节点的布尔输出"
        @update:model-value="updateField('loop_condition_variable', String($event ?? ''))"
      />
    </div>

    <div v-if="loopType === 'forEach'" class="space-y-2">
      <Label class="text-sm font-medium">列表变量</Label>
      <WorkflowVariableInput
        :model-value="itemsVariable"
        :options="contextVariables || []"
        binding-key="items_variable"
        placeholder="按 / 选择上游列表变量"
        @update:model-value="updateField('items_variable', String($event ?? ''))"
      />
    </div>

    <div class="rounded-lg border border-border bg-muted/30 p-3">
      <div class="flex items-center gap-2 text-sm font-medium">
        <Braces class="size-4 text-muted-foreground" />
        循环上下文
      </div>
      <p class="mt-1 text-xs leading-5 text-muted-foreground">
        循环体内的节点输入 / 后，可直接选择当前项与索引。
      </p>
      <div class="mt-3 flex flex-wrap gap-2">
        <Badge variant="outline" class="gap-1.5 bg-background font-mono font-normal">
          {{ currentItemVariable }}
          <span class="text-muted-foreground">any</span>
        </Badge>
        <Badge variant="outline" class="gap-1.5 bg-background font-mono font-normal">
          loop_index
          <span class="text-muted-foreground">number</span>
        </Badge>
      </div>
    </div>
  </div>
</template>
