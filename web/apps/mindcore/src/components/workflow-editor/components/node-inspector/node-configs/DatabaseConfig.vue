<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { AlertTriangle, ExternalLink } from "lucide-vue-next";
import { Button } from "@cool/ui/components/ui/button";
import { Input } from "@cool/ui/components/ui/input";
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
import {
  isDatabaseRuntimeAccessDisabled,
  isDatabaseRuntimeWritable,
  ListDatabases,
  type Database,
} from "@cool/api/mindcore/v1/database";

const props = defineProps<{
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}>();
const emit = defineEmits<{ (e: "update", data: Record<string, unknown>): void }>();
const router = useRouter();

const databases = ref<Database[]>([]);
const loading = ref(false);
const defaultValuesJSON = '{\n  "field": "value"\n}';
const mutationParametersPlaceholder =
  '{\n  "id": "{{.record_id}}",\n  "values_json": "{\\"status\\":\\"done\\"}"\n}';

const operation = computed(() => (props.data.operation as string) || "query");
const databaseId = computed(() => Number(props.data.database_id) || 0);
const selectedDatabase = computed(() =>
  databases.value.find((db) => String(db.id) === String(databaseId.value))
);
const runnableDatabases = computed(() =>
  databases.value.filter((db) => !isDatabaseRuntimeAccessDisabled(db))
);
const databaseMissing = computed(() =>
  Boolean(databaseId.value && !loading.value && !selectedDatabase.value)
);
const databaseRuntimeDisabled = computed(() =>
  Boolean(selectedDatabase.value && isDatabaseRuntimeAccessDisabled(selectedDatabase.value))
);
const isMutationOperation = computed(() => operation.value !== "query");
const databaseWriteDisabled = computed(() => {
  if (!selectedDatabase.value || !isMutationOperation.value) return false;
  return !isDatabaseRuntimeWritable(selectedDatabase.value);
});
const selectedDatabaseAllowsWrite = computed(() => {
  if (!selectedDatabase.value) return true;
  return isDatabaseRuntimeWritable(selectedDatabase.value);
});
const mutationOperationDisabled = computed(() =>
  Boolean(selectedDatabase.value && !selectedDatabaseAllowsWrite.value)
);
const databaseWriteDisabledReason = computed(() => {
  if (!selectedDatabase.value) return "";
  if (isDatabaseRuntimeAccessDisabled(selectedDatabase.value)) return "该数据库已关闭运行访问";
  if (selectedDatabase.value.rw_mode === 2) return "该数据库当前为只读";
  return "";
});
const runtimeStatus = computed(() => {
  if (databaseMissing.value || databaseRuntimeDisabled.value) return "不可运行";
  if (databaseWriteDisabled.value) return "只读限制";
  if (selectedDatabase.value) return isMutationOperation.value ? "可写入" : "可查询";
  return "待选择";
});
const runtimeStatusClass = computed(() => {
  if (databaseMissing.value || databaseRuntimeDisabled.value)
    return "bg-destructive/10 text-destructive";
  if (databaseWriteDisabled.value) return "bg-amber-50 text-amber-700";
  return "bg-emerald-50 text-emerald-700";
});
const runtimeContractRows = computed(() => [
  { label: "节点类型", value: "业务数据库" },
  {
    label: "数据操作",
    value:
      operation.value === "query"
        ? "查询"
        : operation.value === "insert"
        ? "插入记录"
        : operation.value === "update"
        ? "更新记录"
        : "删除记录",
  },
  {
    label: "访问边界",
    value: selectedDatabase.value
      ? isDatabaseRuntimeWritable(selectedDatabase.value)
        ? "读写"
        : "只读"
      : "选择数据库后生效",
  },
  { label: "输出变量", value: (props.data.output_variable as string) || "database_result" },
]);
const outputShapeHint = computed(() => {
  if (operation.value === "query") return "输出为匹配记录数组：[{ id, values }]。";
  if (operation.value === "insert")
    return "输出为新写入记录数组：[{ id, values }]，留空记录 ID 时后端自动生成。";
  if (operation.value === "update") return "输出为更新后的记录数组：[{ id, values }]。";
  return '输出为删除结果数组：[{ id, values: { id, deleted: "true" } }]。';
});
const mutationParams = computed<Record<string, string>>(() => {
  const raw = String(props.data.filter || "").trim();
  if (!raw.startsWith("{")) return {};
  try {
    const parsed = JSON.parse(raw);
    if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) {
      return Object.fromEntries(
        Object.entries(parsed).map(([key, value]) => [
          key,
          typeof value === "string" ? value : JSON.stringify(value),
        ])
      );
    }
  } catch {
    // keep empty params while editing invalid JSON-like filter
  }
  return {};
});
const mutationValuesParseError = computed(() => {
  if (operation.value === "query" || operation.value === "delete") return "";
  const raw = mutationParams.value.values_json || defaultValuesJSON;
  try {
    const parsed = JSON.parse(raw);
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return "字段值必须是 JSON 对象";
    }
    return "";
  } catch (error: any) {
    return error?.message || "字段值 JSON 格式错误";
  }
});

function updateField(field: string, value: unknown) {
  emit("update", { ...props.data, [field]: value });
}

function updateOperation(value: string) {
  if (value !== "query" && mutationOperationDisabled.value) {
    return;
  }
  const next: Record<string, unknown> = { ...props.data, operation: value };
  if (value === "query") {
    next.filter = "";
    next.limit = Number(props.data.limit) || 50;
  } else {
    next.filter = JSON.stringify(
      {
        id: mutationParams.value.id || "",
        ...(value !== "delete"
          ? { values_json: mutationParams.value.values_json || '{\n  "field": "value"\n}' }
          : {}),
      },
      null,
      2
    );
  }
  emit("update", next);
}

function openDatabaseAsset() {
  if (!databaseId.value) return;
  router.push({
    path: "/mindcore/library/database",
    query: { id: String(databaseId.value) },
  });
}

function openDatabaseLibrary() {
  router.push({ path: "/mindcore/library", query: { tab: "database" } });
}

function openRuntimeEvidence() {
  router.push({
    path: "/mindcore/runtime",
    query: {
      audit_source: "database_query_log",
      database_id: databaseId.value ? String(databaseId.value) : undefined,
    },
  });
}

onMounted(async () => {
  loading.value = true;
  try {
    const res = await ListDatabases({ page: 1, page_size: 100 });
    databases.value = res.items || [];
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="space-y-4">
    <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-3">
      <div class="flex items-start justify-between gap-3">
        <div>
          <div class="text-sm font-medium text-slate-950">节点说明</div>
          <p class="mt-1 text-xs leading-5 text-slate-600">
            工作流按数据库资产的访问边界查询或写入结构化业务数据，并记录查询条件、结果和耗时。
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            class="h-7 gap-1 bg-white px-2 text-xs"
            @click="openRuntimeEvidence"
          >
            <ExternalLink class="size-3.5" />
            运行记录
          </Button>
          <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="runtimeStatusClass">
            {{ runtimeStatus }}
          </span>
        </div>
      </div>
      <div class="mt-3 grid gap-2 text-xs">
        <div
          v-for="row in runtimeContractRows"
          :key="row.label"
          class="flex items-center justify-between gap-3 rounded-md bg-white px-2.5 py-2 text-slate-600"
        >
          <span class="shrink-0 text-slate-500">{{ row.label }}</span>
          <span class="truncate text-right font-medium text-slate-800">{{ row.value }}</span>
        </div>
      </div>
    </div>
    <div
      v-if="databaseMissing || databaseRuntimeDisabled || databaseWriteDisabled"
      class="rounded-lg px-3 py-2 text-xs leading-5"
      :class="
        databaseMissing || databaseRuntimeDisabled
          ? 'border border-destructive/25 bg-destructive/10 text-destructive'
          : 'border border-amber-200 bg-amber-50 text-amber-700'
      "
    >
      <div class="flex items-start gap-2">
        <AlertTriangle class="mt-0.5 size-3.5 shrink-0" />
        <div>
          <div class="font-medium">
            {{
              databaseMissing || databaseRuntimeDisabled
                ? "绑定数据库不可用"
                : "当前数据库不允许写入"
            }}
          </div>
          <p v-if="databaseMissing">
            数据库 #{{ databaseId }} 不存在或不属于当前租户，运行时无法访问。请重新选择数据库资产。
          </p>
          <p v-else-if="databaseRuntimeDisabled">
            数据库「{{
              selectedDatabase?.name
            }}」已关闭运行访问，工作流无法查询或写入。请启用运行访问或重新选择。
          </p>
          <p v-else>
            {{ databaseWriteDisabledReason }}。请切换为查询操作，或到数据库资产中调整运行访问边界。
          </p>
          <Button
            v-if="databaseWriteDisabled"
            variant="outline"
            size="sm"
            class="mt-2 h-7 border-amber-200 bg-white px-2 text-xs text-amber-700 hover:bg-amber-50"
            @click="updateOperation('query')"
          >
            切换为查询
          </Button>
        </div>
      </div>
    </div>
    <div class="space-y-2">
      <div class="flex items-center justify-between gap-2">
        <Label>数据库资产</Label>
        <Button
          v-if="databaseId && !databaseMissing"
          variant="ghost"
          size="sm"
          class="h-7 gap-1 px-2 text-xs text-slate-500 hover:text-slate-950"
          @click="openDatabaseAsset"
        >
          <ExternalLink class="size-3.5" />
          打开资产
        </Button>
        <Button
          v-else-if="databaseMissing"
          variant="ghost"
          size="sm"
          class="h-7 gap-1 px-2 text-xs text-slate-500 hover:text-slate-950"
          @click="openDatabaseLibrary"
        >
          <ExternalLink class="size-3.5" />
          数据库
        </Button>
      </div>
      <Select
        :model-value="String(props.data.database_id || '')"
        @update:model-value="updateField('database_id', Number($event) || 0)"
      >
        <SelectTrigger class="w-full">
          <SelectValue :placeholder="loading ? '加载中...' : '选择数据库'" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem
            v-if="databaseId && !databases.some((db) => String(db.id) === String(databaseId))"
            :value="String(databaseId)"
          >
            数据库 #{{ databaseId }}（已失效）
          </SelectItem>
          <SelectItem
            v-else-if="selectedDatabase && isDatabaseRuntimeAccessDisabled(selectedDatabase)"
            :value="String(selectedDatabase.id)"
          >
            {{ selectedDatabase.name }}（运行访问关闭）
          </SelectItem>
          <SelectItem v-for="db in runnableDatabases" :key="db.id" :value="String(db.id)">
            {{ db.name }}
          </SelectItem>
          <SelectItem
            v-if="runnableDatabases.length === 0 && !loading"
            value="__no_databases__"
            disabled
          >
            暂无可运行数据库
          </SelectItem>
        </SelectContent>
      </Select>
      <p v-if="selectedDatabase?.table_desc" class="text-xs leading-5 text-muted-foreground">
        {{ selectedDatabase.table_desc }}
      </p>
      <p v-else-if="databaseMissing" class="text-xs leading-5 text-destructive">
        当前数据库不在可用资产列表中，请重新选择。
      </p>
      <p
        v-else-if="runnableDatabases.length === 0 && !loading"
        class="text-xs leading-5 text-muted-foreground"
      >
        先在数据库资产中创建并开启运行访问，再回到这里绑定。
      </p>
    </div>
    <div class="space-y-2">
      <Label>数据操作</Label>
      <Select
        :model-value="operation"
        @update:model-value="updateOperation(String($event ?? 'query'))"
      >
        <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
        <SelectContent>
          <SelectItem value="query">查询</SelectItem>
          <SelectItem value="insert" :disabled="mutationOperationDisabled">插入记录</SelectItem>
          <SelectItem value="update" :disabled="mutationOperationDisabled">更新记录</SelectItem>
          <SelectItem value="delete" :disabled="mutationOperationDisabled">删除记录</SelectItem>
        </SelectContent>
      </Select>
      <p v-if="mutationOperationDisabled" class="text-xs leading-5 text-amber-700">
        当前数据库只允许运行时查询，写入类操作已关闭。需要写入时请先到数据库资产中打开运行写入边界。
      </p>
    </div>

    <div v-if="operation === 'query'" class="space-y-2">
      <Label>过滤关键词（可选）</Label>
      <WorkflowVariableInput
        :model-value="(props.data.filter as string) || ''"
        :options="contextVariables || []"
        binding-key="filter"
        mode="template"
        :multiline="false"
        placeholder="匹配记录字段内容；输入 / 插入变量"
        @update:model-value="updateField('filter', String($event ?? ''))"
      />
    </div>

    <template v-else>
      <div
        class="rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 text-xs leading-5 text-slate-600"
      >
        写入操作会将记录 ID 与字段值封装为运行参数，后端按所选数据库资产保存并记录访问审计。
      </div>
      <div class="space-y-2">
        <Label>运行参数 JSON</Label>
        <WorkflowVariableInput
          :model-value="(props.data.filter as string) || ''"
          :options="contextVariables || []"
          binding-key="filter"
          mode="template"
          :placeholder="mutationParametersPlaceholder"
          @update:model-value="updateField('filter', String($event ?? ''))"
        />
        <p
          v-if="operation !== 'delete' && mutationValuesParseError"
          class="rounded-md border border-amber-200 bg-amber-50 px-2.5 py-2 text-xs leading-5 text-amber-700"
        >
          {{ mutationValuesParseError }}
        </p>
        <p v-else class="text-xs leading-5 text-muted-foreground">
          在 JSON 中输入 / 选择上游变量；绑定记录在 filter 字段的结构化片段中，由运行时直接渲染。
        </p>
      </div>
    </template>

    <div v-if="operation === 'query'" class="space-y-2">
      <Label>最大条数</Label>
      <NumberField
        :model-value="Number(props.data.limit) || 50"
        :min="1"
        :max="500"
        @update:model-value="updateField('limit', $event)"
      >
        <NumberFieldInput />
      </NumberField>
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input
        :model-value="(props.data.output_variable as string) || 'database_result'"
        @update:model-value="updateField('output_variable', String($event ?? 'database_result'))"
      />
      <p class="text-xs leading-5 text-muted-foreground">
        {{ outputShapeHint }}
      </p>
    </div>
  </div>
</template>
