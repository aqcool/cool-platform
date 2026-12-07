<script setup lang="ts">
import { computed, onMounted, shallowRef } from "vue";
import { Plus, Trash2 } from "lucide-vue-next";
import { ListWorkflows, type Workflow } from "@cool/api/mindcore/v1/workflow";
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

const props = defineProps<{
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}>();

const emit = defineEmits<{
  update: [data: Record<string, unknown>];
}>();

interface VariableMapping {
  target: string;
  source: string;
}

const workflows = shallowRef<Workflow[]>([]);
const workflowId = computed(() => Number(props.data.workflow_id) || 0);
const selectedWorkflow = computed(() =>
  workflows.value.find((workflow) => String(workflow.id) === String(workflowId.value))
);
const inputMappings = computed(() => mappingEntries(props.data.input_variables));
const outputMappings = computed(() => mappingEntries(props.data.output_variables));
const childContract = computed(() => readWorkflowContract(selectedWorkflow.value?.definition));

function mappingEntries(value: unknown): VariableMapping[] {
  let mapping = value;
  if (typeof mapping === "string") {
    try {
      mapping = JSON.parse(mapping || "{}");
    } catch {
      return [];
    }
  }
  if (!mapping || typeof mapping !== "object" || Array.isArray(mapping)) return [];
  return Object.entries(mapping as Record<string, unknown>).map(([target, source]) => ({
    target,
    source: String(source ?? ""),
  }));
}

function readWorkflowContract(definition?: string) {
  const emptyContract = { inputs: [], outputs: [] };
  if (!definition) return emptyContract;
  try {
    const parsed = JSON.parse(definition) as {
      nodes?: Array<{ component?: string; template?: Record<string, unknown>; outputs?: Array<Record<string, unknown>> }>;
    };
    const nodes = Array.isArray(parsed.nodes) ? parsed.nodes : [];
    const inputs = nodes
      .filter((node) => node.component === "start")
      .flatMap((node) => (Array.isArray(node.template?.variables) ? node.template.variables : []))
      .map((variable) => {
        if (!variable || typeof variable !== "object") return "";
        return String((variable as Record<string, unknown>).name || "").trim();
      })
      .filter(Boolean);
    const outputs = nodes
      .filter((node) => node.component === "end")
      .map((node) => String(node.template?.output_variable || "").trim())
      .filter(Boolean);
    return {
      inputs: Array.from(new Set(inputs)),
      outputs: Array.from(new Set(outputs)),
    };
  } catch {
    return emptyContract;
  }
}

function commitMappings(field: "input_variables" | "output_variables", mappings: VariableMapping[]) {
  emit("update", {
    ...props.data,
    [field]: Object.fromEntries(
      mappings
        .map((mapping) => [mapping.target.trim(), mapping.source.trim()])
        .filter(([target]) => Boolean(target))
    ),
  });
}

function addInputMapping() {
  const usedTargets = new Set(inputMappings.value.map((mapping) => mapping.target));
  const target = childContract.value.inputs.find((name) => !usedTargets.has(name)) || childContract.value.inputs[0] || "";
  if (!target) return;
  commitMappings("input_variables", [...inputMappings.value, { target, source: "" }]);
}

function addOutputMapping() {
  const source = childContract.value.outputs[0] || "";
  if (!source) return;
  const usedTargets = new Set(outputMappings.value.map((mapping) => mapping.target));
  let target = source;
  let suffix = 2;
  while (usedTargets.has(target)) target = `${source}_${suffix++}`;
  commitMappings("output_variables", [...outputMappings.value, { target, source }]);
}

function updateMapping(
  field: "input_variables" | "output_variables",
  index: number,
  key: keyof VariableMapping,
  value: unknown
) {
  const mappings = (
    field === "input_variables" ? inputMappings.value : outputMappings.value
  ).slice();
  const current = mappings[index];
  if (!current) return;
  mappings[index] = { ...current, [key]: String(value ?? "") };
  commitMappings(field, mappings);
}

function removeMapping(field: "input_variables" | "output_variables", index: number) {
  const mappings = field === "input_variables" ? inputMappings.value : outputMappings.value;
  commitMappings(
    field,
    mappings.filter((_, mappingIndex) => mappingIndex !== index)
  );
}

onMounted(async () => {
  const response = await ListWorkflows({ page: 1, page_size: 100 });
  workflows.value = response.items || [];
});
</script>

<template>
  <div class="space-y-6">
    <section class="space-y-3">
      <div class="flex items-center justify-between gap-3">
        <Label>输入映射</Label>
        <Button variant="outline" size="sm" @click="addInputMapping">
          <Plus data-icon="inline-start" />
          添加
        </Button>
      </div>
      <div v-if="inputMappings.length" class="space-y-2">
        <div
          v-for="(mapping, index) in inputMappings"
          :key="`${mapping.target}:${index}`"
          class="grid grid-cols-[minmax(0,0.8fr)_minmax(0,1.2fr)_auto] items-center gap-2"
        >
          <Select
            :model-value="mapping.target"
            @update:model-value="updateMapping('input_variables', index, 'target', $event)"
          >
            <SelectTrigger aria-label="子工作流输入">
              <SelectValue placeholder="子工作流输入" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="name in childContract.inputs" :key="name" :value="name">
                {{ name }}
              </SelectItem>
            </SelectContent>
          </Select>
          <WorkflowVariableInput
            :model-value="mapping.source"
            :options="contextVariables || []"
            :binding-key="`input_variables.${mapping.target || index}`"
            placeholder="按 / 选择上游变量"
            @update:model-value="updateMapping('input_variables', index, 'source', $event)"
          />
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="删除输入映射"
            @click="removeMapping('input_variables', index)"
          >
            <Trash2 />
          </Button>
        </div>
      </div>
      <div v-else class="rounded-md border border-dashed px-3 py-5 text-center text-sm text-muted-foreground">
        未传入子工作流参数
      </div>
    </section>

    <section class="space-y-3 border-t border-border pt-5">
      <div class="flex items-center justify-between gap-3">
        <Label>输出映射</Label>
        <Button variant="outline" size="sm" @click="addOutputMapping">
          <Plus data-icon="inline-start" />
          添加
        </Button>
      </div>
      <div v-if="outputMappings.length" class="space-y-2">
        <div
          v-for="(mapping, index) in outputMappings"
          :key="`${mapping.target}:${index}`"
          class="grid grid-cols-[minmax(0,1.2fr)_minmax(0,0.8fr)_auto] items-center gap-2"
        >
          <Input
            :model-value="mapping.target"
            aria-label="当前工作流变量"
            placeholder="写入当前上下文"
            @update:model-value="updateMapping('output_variables', index, 'target', $event)"
          />
          <Select
            :model-value="mapping.source"
            @update:model-value="updateMapping('output_variables', index, 'source', $event)"
          >
            <SelectTrigger aria-label="子工作流输出">
              <SelectValue placeholder="子工作流输出" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="name in childContract.outputs" :key="name" :value="name">
                {{ name }}
              </SelectItem>
            </SelectContent>
          </Select>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="删除输出映射"
            @click="removeMapping('output_variables', index)"
          >
            <Trash2 />
          </Button>
        </div>
      </div>
      <div v-else class="rounded-md border border-dashed px-3 py-5 text-center text-sm text-muted-foreground">
        默认合并子工作流全部输出
      </div>
    </section>
  </div>
</template>
