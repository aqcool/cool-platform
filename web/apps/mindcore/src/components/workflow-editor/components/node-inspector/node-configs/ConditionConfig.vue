<script setup lang="ts">
import { computed } from "vue";
import { Plus, Trash2 } from "lucide-vue-next";
import { Button } from "@cool/ui/components/ui/button";
import { Input } from "@cool/ui/components/ui/input";
import { Label } from "@cool/ui/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import WorkflowVariableInput from "@/components/workflow-editor/WorkflowVariableInput.vue";
import type { WorkflowContextVariable } from "@/components/workflow-editor/context-variables";
import { createWorkflowPortIdentity } from "@/components/workflow-editor/port-identity";

interface Props {
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}

interface Emits {
  (e: "update", data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const conditions = computed(
  () =>
    (props.data.conditions as Array<{
      id: string;
      name: string;
      variable: string;
      operator: string;
      value: string;
      branch?: string;
    }>) || []
);

const defaultBranch = computed(() => (props.data.default_branch as string) || "else");

function addCondition() {
  const name = `条件 ${conditions.value.length + 1}`;
  const branchID = createWorkflowPortIdentity(
    "condition-branch",
    conditions.value.map((condition) => condition.branch || condition.id)
  );
  const newConditions = [
    ...conditions.value,
    {
      id: branchID,
      name,
      branch: branchID,
      variable: "",
      operator: "equals",
      value: "",
    },
  ];
  emit("update", { ...props.data, conditions: newConditions });
}

function removeCondition(index: number) {
  const newConditions = conditions.value.filter((_, i) => i !== index);
  emit("update", { ...props.data, conditions: newConditions });
}

function updateCondition(index: number, field: string, value: unknown) {
  const newConditions = [...conditions.value];
  newConditions[index] = { ...newConditions[index], [field]: String(value ?? "") };
  emit("update", { ...props.data, conditions: newConditions });
}
</script>

<template>
  <div class="space-y-4">
    <div>
      <h4 class="mb-2 text-sm font-medium text-slate-700">条件列表</h4>
      <div class="space-y-3">
        <div
          v-for="(condition, index) in conditions"
          :key="condition.id"
          class="rounded-lg border border-slate-200 p-3"
        >
          <div class="mb-2 flex items-center justify-between">
            <Input
              :model-value="condition.name"
              class="h-7 text-sm font-medium"
              @update:model-value="updateCondition(index, 'name', $event)"
            />
            <Button
              variant="ghost"
              size="icon"
              class="h-6 w-6 text-red-500"
              @click="removeCondition(index)"
            >
              <Trash2 class="h-3.5 w-3.5" />
            </Button>
          </div>

          <div class="space-y-2">
            <div>
              <Label class="text-xs">变量</Label>
              <WorkflowVariableInput
                :model-value="condition.variable"
                :options="contextVariables || []"
                :binding-key="`conditions.${condition.id}.variable`"
                placeholder="按 / 选择上游变量"
                class="mt-1"
                @update:model-value="updateCondition(index, 'variable', $event)"
              />
            </div>

            <div>
              <Label class="text-xs">运算符</Label>
              <Select
                :model-value="condition.operator"
                @update:model-value="updateCondition(index, 'operator', $event)"
              >
                <SelectTrigger class="mt-1">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="equals">等于</SelectItem>
                  <SelectItem value="ne">不等于</SelectItem>
                  <SelectItem value="contains">包含</SelectItem>
                  <SelectItem value="not_contains">不包含</SelectItem>
                  <SelectItem value="gt">大于</SelectItem>
                  <SelectItem value="gte">大于等于</SelectItem>
                  <SelectItem value="lt">小于</SelectItem>
                  <SelectItem value="lte">小于等于</SelectItem>
                  <SelectItem value="empty">为空</SelectItem>
                  <SelectItem value="not_empty">不为空</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div>
              <Label class="text-xs">值</Label>
              <WorkflowVariableInput
                :model-value="condition.value"
                :options="contextVariables || []"
                :binding-key="`conditions.${condition.id}.value`"
                mode="template"
                :multiline="false"
                placeholder="输入值，按 / 插入上游变量"
                class="mt-1"
                @update:model-value="updateCondition(index, 'value', $event)"
              />
            </div>
          </div>
        </div>
      </div>

      <Button variant="outline" size="sm" class="mt-2 w-full" @click="addCondition">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        添加条件
      </Button>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">默认分支</Label>
      <Input
        :model-value="defaultBranch"
        placeholder="else"
        @update:model-value="
          emit('update', { ...props.data, default_branch: String($event ?? '') })
        "
      />
    </div>
  </div>
</template>
