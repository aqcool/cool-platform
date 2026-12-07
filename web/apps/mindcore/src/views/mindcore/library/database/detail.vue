<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, shallowRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { toast } from "vue-sonner";
import {
  ArrowLeft,
  Archive,
  Boxes,
  Database,
  Pencil,
  PlugZap,
  Plus,
  RefreshCw,
  Rows3,
  Save,
  TableProperties,
  Trash2,
  Upload,
  Trash,
} from "lucide-vue-next";
import { Button } from "@cool/ui/components/ui/button";
import { Badge } from "@cool/ui/components/ui/badge";
import { Input } from "@cool/ui/components/ui/input";
import { Textarea } from "@cool/ui/components/ui/textarea";
import { Spinner } from "@cool/ui/components/ui/spinner";
import {
  Dialog,
  DialogScrollContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@cool/ui/components/ui/dialog";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@cool/ui/components/ui/table";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Tabs, TabsList, TabsTrigger } from "@cool/ui/components/ui/tabs";
import { Checkbox } from "@cool/ui/components/ui/checkbox";
import { Switch } from "@cool/ui/components/ui/switch";
import {
  GetDatabase,
  TestDatabaseConnection,
  UpdateDatabase,
  ListDatabaseRecords,
  UpdateDatabaseRecords,
  ResetDatabaseRecords,
  isDatabaseRuntimeAccessDisabled,
  type DatabaseField,
  type DatabaseFieldType,
  type DatabaseRecord,
} from "@cool/api/mindcore/v1/database";
import DatabaseEditDialog from "../components/DatabaseEditDialog.vue";
import BatchImportModal from "./components/BatchImportModal.vue";
import { useMindcoreRequest, useMindcorePagination } from "@/views/mindcore/shared/composables";
import { useConfirm } from "@cool/shared/composables/useConfirm";
import { FIELD_TYPE_OPTIONS, RW_MODE_OPTIONS, SYSTEM_FIELDS } from "../constants/database-field";

const route = useRoute();
const router = useRouter();
const confirmDialog = useConfirm();

const databaseId = computed(() => String(route.query.id || route.params.id || ""));
const initialTab = String(route.query.tab || "");
const activeTab = shallowRef<"structure" | "records">(
  initialTab === "records" ? "records" : "structure"
);

const {
  loading,
  data: databaseInfo,
  send: fetchDatabase,
} = useMindcoreRequest(() => GetDatabase(databaseId.value), { immediate: false });

const {
  loading: recordsLoading,
  data: records,
  page: currentPage,
  pageSize,
  total: totalRecords,
  reload: reloadRecords,
} = useMindcorePagination(
  (page, size) =>
    ListDatabaseRecords(databaseId.value, {
      page,
      page_size: size,
    }),
  {
    immediate: false,
    initialPageSize: 20,
    data: (res) => res.items || [],
    watchingStates: [databaseId, activeTab],
  }
);

const rowDialogOpen = shallowRef(false);
const rowSaving = shallowRef(false);
const editingRowId = shallowRef("");
const rowForm = reactive<Record<string, string>>({});
const editDialogRef = shallowRef<InstanceType<typeof DatabaseEditDialog> | null>(null);
const selectedRowIds = shallowRef<Set<string>>(new Set());
const rwModeChanging = shallowRef(false);
const importModalOpen = shallowRef(false);
const runtimeChecking = shallowRef(false);
const schemaFields = shallowRef<DatabaseField[]>([]);
const schemaSaving = shallowRef(false);
const schemaErrors = shallowRef<Record<number, string>>({});

// ResizeObserver for table height auto-adaptation
const tableContainerRef = shallowRef<HTMLDivElement | null>(null);
const tableScrollHeight = shallowRef<number>(400);
let resizeObserver: ResizeObserver | null = null;

const isReadOnlyMode = computed(() => {
  return currentRwMode.value === 2;
});

const fieldTypeLabel: Record<number, string> = {
  1: "文本",
  2: "整数",
  3: "日期",
  4: "小数",
  5: "布尔",
};

const rwModeOptions = RW_MODE_OPTIONS;

const fields = computed<DatabaseField[]>(() =>
  (databaseInfo.value?.field_list || []).map(cloneDatabaseField)
);
const editableFields = computed(() => fields.value.filter((field) => !field.is_system_field));
const schemaSystemFields = computed(() =>
  schemaFields.value.filter((field) => field.is_system_field)
);
const schemaUserFields = computed(() =>
  schemaFields.value.filter((field) => !field.is_system_field)
);
const requiredFields = computed(() => editableFields.value.filter((field) => field.must_required));
const dialogTitle = computed(() => (editingRowId.value ? "编辑记录" : "新增记录"));
const currentRwMode = computed(() => databaseInfo.value?.rw_mode || 3);
const selectedCount = computed(() => selectedRowIds.value.size);
const recordCount = computed(() => databaseInfo.value?.record_count || records.value.length);
const isRuntimeDisabled = computed(() => isDatabaseRuntimeAccessDisabled(databaseInfo.value));
const runtimeAccessLabel = computed(() => {
  if (isRuntimeDisabled.value) return "运行访问关闭";
  if (isReadOnlyMode.value) return "运行只读";
  return "运行可读写";
});
const runtimeAccessBadgeClass = computed(() => {
  if (isRuntimeDisabled.value) return "bg-red-50 text-red-700";
  if (isReadOnlyMode.value) return "bg-amber-50 text-amber-700";
  return "bg-emerald-50 text-emerald-700";
});
const databaseIcon = computed(() => {
  const icons: Record<string, any> = {
    database: Database,
    table: TableProperties,
    rows: Rows3,
    boxes: Boxes,
    archive: Archive,
  };
  return icons[databaseInfo.value?.icon_uri || "database"] || Database;
});
function normalizeDatabaseFieldType(type: unknown): DatabaseFieldType {
  const numeric = Number(type);
  if (numeric >= 1 && numeric <= 5) return numeric as DatabaseFieldType;

  const name = String(type || "").toUpperCase();
  if (name.endsWith("_NUMBER")) return 2;
  if (name.endsWith("_DATE")) return 3;
  if (name.endsWith("_FLOAT")) return 4;
  if (name.endsWith("_BOOLEAN")) return 5;
  return 1;
}

function cloneDatabaseField(field: DatabaseField): DatabaseField {
  return {
    id: field.id,
    name: field.name,
    desc: field.desc,
    type: normalizeDatabaseFieldType(field.type),
    must_required: field.must_required,
    is_system_field: field.is_system_field,
  };
}

watch(
  databaseInfo,
  (database) => {
    if (!database) return;
    schemaFields.value = (database.field_list?.length ? database.field_list : SYSTEM_FIELDS).map(
      cloneDatabaseField
    );
    schemaErrors.value = {};
  },
  { immediate: true }
);

// Watch tab changes to reload data
watch(activeTab, (newTab) => {
  if (newTab === "records") {
    loadRecords();
  }
});

function createSchemaField(): DatabaseField {
  return {
    id: Date.now() + schemaUserFields.value.length,
    name: "",
    desc: "",
    type: 1,
    must_required: false,
    is_system_field: false,
  };
}

function addSchemaField() {
  schemaFields.value = [...schemaFields.value, createSchemaField()];
}

function removeSchemaField(field: DatabaseField) {
  if (schemaUserFields.value.length <= 1) {
    toast.warning("至少保留一个自定义字段");
    return;
  }
  schemaFields.value = schemaFields.value.filter((item) => item !== field);
}

function validateSchema() {
  const nextErrors: Record<number, string> = {};
  const seen = new Set(SYSTEM_FIELDS.map((field) => field.name));
  schemaUserFields.value.forEach((field, index) => {
    const name = field.name.trim();
    if (!name) {
      nextErrors[index] = "请输入字段名";
    } else if (!/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(name)) {
      nextErrors[index] = "仅支持字母、数字和下划线";
    } else if (seen.has(name)) {
      nextErrors[index] = "字段名不能重复";
    }
    seen.add(name);
  });
  schemaErrors.value = nextErrors;
  if (schemaUserFields.value.length === 0) {
    toast.warning("至少添加一个自定义字段");
    return false;
  }
  return Object.keys(nextErrors).length === 0;
}

async function saveSchema() {
  if (!databaseInfo.value || schemaSaving.value || !validateSchema()) return;
  schemaSaving.value = true;
  try {
    await UpdateDatabase(databaseInfo.value.id, {
      field_list: schemaFields.value.map((field) => ({
        id: field.id,
        name: field.name.trim(),
        desc: field.desc?.trim() || "",
        type: (field.type || 1) as DatabaseFieldType,
        must_required: !!field.must_required,
        is_system_field: !!field.is_system_field,
      })),
    });
    await loadDatabase();
    toast.success("数据结构已保存");
  } catch (error: any) {
    toast.error(error?.message || "保存数据结构失败");
  } finally {
    schemaSaving.value = false;
  }
}

async function loadDatabase() {
  if (!databaseId.value) {
    toast.error("缺少数据库 ID");
    router.push("/mindcore/library?tab=database");
    return;
  }
  try {
    await fetchDatabase();
  } catch (error: any) {
    toast.error(`加载数据资产失败: ${error.message || "未知错误"}`);
  }
}

async function loadRecords() {
  if (!databaseId.value) return;
  if (activeTab.value !== "records") return;
  try {
    await reloadRecords();
  } catch (error: any) {
    toast.error(`加载记录失败: ${error.message || "未知错误"}`);
  }
}

async function runRuntimeAssetCheck() {
  if (!databaseId.value || runtimeChecking.value) return;
  runtimeChecking.value = true;
  try {
    const result = await TestDatabaseConnection(databaseId.value);
    if (result.success) {
      const latency = result.latency_ms ? ` · ${result.latency_ms}ms` : "";
      toast.success(`连接可用${latency}`);
    } else {
      toast.error(result.message || "连接不可用");
    }
  } catch (error: any) {
    toast.error(error?.message || "数据库连接检查失败");
  } finally {
    runtimeChecking.value = false;
  }
}

function getCell(record: DatabaseRecord, field: DatabaseField) {
  return record.values?.[field.name] || "";
}

function getFieldDisplayDesc(field: DatabaseField) {
  if (field.name === "uuid") return "主体 ID";
  return field.desc || field.name;
}

function resetRowForm() {
  Object.keys(rowForm).forEach((key) => delete rowForm[key]);
  editableFields.value.forEach((field) => {
    rowForm[field.name] = "";
  });
}

function openCreateRow() {
  editingRowId.value = "";
  resetRowForm();
  rowDialogOpen.value = true;
}

function openImportModal() {
  importModalOpen.value = true;
}

function openEditRow(record: DatabaseRecord) {
  editingRowId.value = record.id || "";
  resetRowForm();
  editableFields.value.forEach((field) => {
    rowForm[field.name] = record.values?.[field.name] || "";
  });
  rowDialogOpen.value = true;
}

function validateRow() {
  const missing = requiredFields.value.find((field) => !rowForm[field.name]?.trim());
  if (missing) {
    toast.warning(`请填写必填字段：${missing.desc || missing.name}`);
    return false;
  }
  return true;
}

async function saveRow() {
  if (!validateRow()) return;
  rowSaving.value = true;
  try {
    const payload = {
      id: editingRowId.value || undefined,
      values: Object.fromEntries(
        editableFields.value.map((field) => [field.name, rowForm[field.name] || ""])
      ),
    };
    if (editingRowId.value) {
      await UpdateDatabaseRecords(databaseId.value, { record_data_alter: [payload] });
      toast.success("记录已更新");
    } else {
      await UpdateDatabaseRecords(databaseId.value, { record_data_add: [payload] });
      toast.success("记录已新增");
    }
    rowDialogOpen.value = false;
    await reloadAll();
  } catch (error: any) {
    toast.error(`保存失败: ${error.message || "未知错误"}`);
  } finally {
    rowSaving.value = false;
  }
}

async function deleteRow(record: DatabaseRecord) {
  if (!record.id) return;
  const confirmed = await confirmDialog.show({
    title: "删除记录",
    content: "确定要删除此条记录吗？此操作无法撤销。",
    confirmText: "删除",
    confirmVariant: "destructive",
  });
  if (!confirmed) return;
  try {
    await UpdateDatabaseRecords(databaseId.value, {
      record_data_delete: [{ id: record.id, values: {} }],
    });
    toast.success("记录已删除");
    await reloadAll();
  } catch (error: any) {
    toast.error(`删除失败: ${error.message || "未知错误"}`);
  }
}

function handleEditBasicInfo() {
  if (!databaseInfo.value) return;
  editDialogRef.value?.openModal({
    id: databaseInfo.value.id,
    refId: databaseInfo.value.id,
    ref_id: databaseInfo.value.id,
  });
}

async function handleRwModeChange(mode: number | string) {
  if (!databaseInfo.value || rwModeChanging.value) return;
  const nextMode = Number(mode);
  if (!Number.isFinite(nextMode)) return;
  rwModeChanging.value = true;
  try {
    await UpdateDatabase(databaseInfo.value.id, { rw_mode: nextMode });
    await loadDatabase();
    toast.success("读写模式已更新");
  } catch (error: any) {
    toast.error(`更新失败: ${error.message || "未知错误"}`);
  } finally {
    rwModeChanging.value = false;
  }
}

function toggleRowSelect(id: string) {
  const next = new Set(selectedRowIds.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  selectedRowIds.value = next;
}

function toggleAllSelect() {
  if (selectedRowIds.value.size === records.value.length) {
    selectedRowIds.value = new Set();
  } else {
    selectedRowIds.value = new Set(records.value.map((r) => r.id).filter(Boolean) as string[]);
  }
}

async function batchDeleteRows() {
  if (selectedRowIds.value.size === 0) return;
  const confirmed = await confirmDialog.show({
    title: "批量删除记录",
    content: `确定要删除选中的 ${selectedRowIds.value.size} 条记录吗？此操作无法撤销。`,
    confirmText: "全部删除",
    confirmVariant: "destructive",
  });
  if (!confirmed) return;
  try {
    const deletes = Array.from(selectedRowIds.value).map((id) => ({ id, values: {} }));
    await UpdateDatabaseRecords(databaseId.value, { record_data_delete: deletes });
    toast.success(`已删除 ${deletes.length} 条记录`);
    selectedRowIds.value = new Set();
    await reloadAll();
  } catch (error: any) {
    toast.error(`批量删除失败: ${error.message || "未知错误"}`);
  }
}

async function clearAllRecords() {
  const confirmed = await confirmDialog.show({
    title: "清空全部记录",
    content: "确定要清空所有记录吗？此操作无法撤销。",
    confirmText: "确认清空",
    confirmVariant: "destructive",
  });
  if (!confirmed) return;
  try {
    await ResetDatabaseRecords(databaseId.value);
    toast.success("已清空所有记录");
    await reloadAll();
  } catch (error: any) {
    toast.error(`清空失败: ${error.message || "未知错误"}`);
  }
}

function handleEditDialogReload() {
  reloadAll();
}

async function reloadAll() {
  selectedRowIds.value = new Set();
  currentPage.value = 1;
  await Promise.all([loadDatabase(), loadRecords()]);
}

function handleBack() {
  router.push("/mindcore/library?tab=database");
}

function handlePageChange(page: number) {
  currentPage.value = page;
}

function handlePageSizeChange(size: number | string) {
  const nextSize = Number(size);
  if (!Number.isFinite(nextSize)) return;
  pageSize.value = nextSize;
  currentPage.value = 1;
}

// Initialize ResizeObserver for dynamic table height
function initResizeObserver() {
  if (!tableContainerRef.value) return;

  resizeObserver = new ResizeObserver((entries) => {
    for (const entry of entries) {
      const height = entry.contentRect.height;
      // Calculate scroll height: container height - header (40px) - pagination (48px) - padding
      tableScrollHeight.value = Math.max(200, height - 40 - 48 - 16);
    }
  });

  resizeObserver.observe(tableContainerRef.value);
}

onMounted(() => {
  reloadAll();
  // Initialize ResizeObserver after DOM is ready
  setTimeout(initResizeObserver, 100);
});

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect();
    resizeObserver = null;
  }
});
</script>

<template>
  <main class="flex h-full min-h-0 w-full flex-col gap-5 overflow-hidden">
    <header class="flex shrink-0 flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-3">
        <Button
          variant="ghost"
          size="icon"
          class="size-8 shrink-0 rounded-xl text-muted-foreground"
          aria-label="返回资源管理"
          @click="handleBack"
        >
          <ArrowLeft class="size-4" />
        </Button>

        <div
          class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon"
        >
          <component :is="databaseIcon" class="size-5" />
        </div>

        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <h1 class="truncate text-2xl font-semibold tracking-tight text-foreground">
              {{ databaseInfo?.name || "数据资产" }}
            </h1>
            <Badge :class="runtimeAccessBadgeClass" class="h-5 rounded-md px-1.5 text-[11px]">
              {{ runtimeAccessLabel }}
            </Badge>
            <Button
              variant="ghost"
              size="icon"
              class="size-7 rounded-lg text-muted-foreground"
              aria-label="编辑数据库信息"
              @click="handleEditBasicInfo"
            >
              <Pencil class="size-3.5" />
            </Button>
          </div>
          <p v-if="databaseInfo?.table_desc" class="mt-0.5 truncate text-xs text-muted-foreground">
            {{ databaseInfo.table_desc }}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <Select
          :model-value="currentRwMode"
          :disabled="rwModeChanging"
          @update:model-value="handleRwModeChange"
        >
          <SelectTrigger class="h-8 w-32 rounded-xl border-border/50 bg-surface">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="item in rwModeOptions" :key="item.value" :value="item.value">
              {{ item.label }}
            </SelectItem>
          </SelectContent>
        </Select>

        <Button
          variant="ghost"
          size="icon-sm"
          class="rounded-xl"
          aria-label="刷新数据库"
          title="刷新"
          @click="reloadAll"
        >
          <RefreshCw class="size-4" />
        </Button>
      </div>
    </header>

    <!-- Loading -->
    <div v-if="loading" class="flex flex-1 items-center justify-center">
      <Spinner class="size-8" />
    </div>

    <section v-else class="flex min-h-0 flex-1 flex-col overflow-hidden">
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl bg-surface px-2.5 py-1.5 shadow-[var(--card-shadow)]">
        <Tabs v-model="activeTab" class="w-fit">
          <TabsList class="bg-transparent">
            <TabsTrigger value="structure"> 数据结构 </TabsTrigger>
            <TabsTrigger value="records"> 运行数据 </TabsTrigger>
          </TabsList>
        </Tabs>

        <div class="flex flex-wrap items-center gap-1.5 pr-1">
          <Button
            variant="ghost"
            size="icon-sm"
            class="rounded-lg"
            :disabled="runtimeChecking"
            aria-label="检查数据库连接"
            title="检查连接"
            @click="runRuntimeAssetCheck"
          >
            <RefreshCw v-if="runtimeChecking" class="size-4 animate-spin" />
            <PlugZap v-else class="size-4" />
          </Button>
          <Button
            v-if="activeTab === 'structure'"
            size="sm"
            class="h-8 rounded-xl"
            :disabled="schemaSaving || isReadOnlyMode"
            @click="saveSchema"
          >
            {{ schemaSaving ? "保存中" : "保存" }}
          </Button>
          <template v-else>
            <span class="px-2 text-xs text-muted-foreground">{{ recordCount }} 条</span>
            <Button
              variant="ghost"
              size="icon-sm"
              class="rounded-lg"
              :disabled="isReadOnlyMode"
              aria-label="批量写入"
              title="批量写入"
              @click="openImportModal"
            >
              <Upload class="size-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              class="rounded-lg text-muted-foreground hover:text-destructive"
              :disabled="isReadOnlyMode"
              title="清空数据"
              @click="clearAllRecords"
            >
              <Trash class="size-4" />
            </Button>
            <Button size="sm" class="h-8 rounded-xl" :disabled="isReadOnlyMode" @click="openCreateRow">
              <Plus class="size-3.5" />
              新增记录
            </Button>
          </template>
        </div>
      </div>

      <div v-if="activeTab === 'structure'" class="min-h-0 flex-1 overflow-auto pt-4">
        <div class="mx-auto flex flex-col gap-4 pb-4">
          <section class="rounded-2xl bg-surface/80 px-4 py-3 shadow-[var(--card-shadow)]">
            <div class="flex flex-wrap items-center gap-x-6 gap-y-2">
              <div class="mr-1 flex items-center gap-2">
                <h2 class="text-sm font-medium">内置字段</h2>
                <span class="text-xs text-muted-foreground">系统管理</span>
              </div>
              <div
                v-for="field in schemaSystemFields"
                :key="field.id || field.name"
                class="flex min-w-0 items-baseline gap-2 text-xs"
              >
                <span class="font-mono font-medium">{{ field.name }}</span>
                <span class="text-muted-foreground">
                  {{ fieldTypeLabel[field.type] || "文本" }} · {{ getFieldDisplayDesc(field) }}
                </span>
              </div>
            </div>
          </section>

          <section class="overflow-x-auto rounded-2xl bg-surface shadow-[var(--card-shadow)]">
            <div class="min-w-[720px]">
              <div
                class="grid grid-cols-[minmax(180px,1fr)_120px_minmax(180px,1fr)_72px_36px] gap-3 bg-surface-hover/60 px-4 py-2.5 text-xs font-medium text-muted-foreground"
              >
                <span>字段名</span>
                <span>类型</span>
                <span>说明</span>
                <span class="text-center">必填</span>
                <span class="sr-only">操作</span>
              </div>

              <div
                v-for="(field, index) in schemaUserFields"
                :key="field.id || index"
                class="grid grid-cols-[minmax(180px,1fr)_120px_minmax(180px,1fr)_72px_36px] items-start gap-3 border-t border-[var(--hairline)] px-4 py-3 first:border-t-0"
              >
                <div>
                  <Input
                    v-model="field.name"
                    class="rounded-xl font-mono"
                    placeholder="field_name"
                    :aria-invalid="!!schemaErrors[index]"
                  />
                  <p v-if="schemaErrors[index]" class="mt-1 text-xs text-destructive">
                    {{ schemaErrors[index] }}
                  </p>
                </div>
                <Select v-model="field.type">
                  <SelectTrigger class="rounded-xl"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem
                      v-for="option in FIELD_TYPE_OPTIONS"
                      :key="option.value"
                      :value="option.value"
                    >
                      {{ option.label }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <Input v-model="field.desc" class="rounded-xl" placeholder="字段说明" />
                <div class="flex h-9 items-center justify-center">
                  <Switch
                    :model-value="field.must_required"
                    :aria-label="`${field.name || '字段'}是否必填`"
                    @update:model-value="field.must_required = $event"
                  />
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  aria-label="删除字段"
                  @click="removeSchemaField(field)"
                >
                  <Trash2 class="size-4" />
                </Button>
              </div>

              <button
                type="button"
                class="flex w-full items-center justify-center gap-2 border-t border-[var(--hairline)] px-4 py-2.5 text-sm text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
                @click="addSchemaField"
              >
                <Plus class="size-4" />
                添加字段
              </button>
            </div>
          </section>
        </div>
      </div>

      <div v-else class="flex min-h-0 flex-1 flex-col pt-4">
        <div
          v-if="selectedCount > 0"
          class="mb-3 flex items-center gap-3 rounded-xl bg-surface px-4 py-2.5 text-sm shadow-[var(--card-shadow)]"
        >
          <span class="font-medium text-foreground">已选 {{ selectedCount }} 条</span>
          <Button
            variant="destructive"
            size="sm"
            class="h-7 gap-1 rounded-lg"
            :disabled="isReadOnlyMode"
            @click="batchDeleteRows"
          >
            <Trash2 class="size-3.5" />
            批量删除
          </Button>
          <Button
            variant="ghost"
            size="sm"
            class="h-7 rounded-lg text-muted-foreground hover:bg-surface-hover"
            @click="selectedRowIds = new Set()"
          >
            取消选择
          </Button>
        </div>

        <div ref="tableContainerRef" class="flex-1 overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]">
          <div class="overflow-auto" :style="{ maxHeight: `${tableScrollHeight}px` }">
            <Table>
              <TableHeader class="sticky top-0 z-10 bg-surface-hover/60">
                <TableRow>
                  <TableHead class="w-10">
                    <Checkbox
                      :model-value="selectedCount === records.length && records.length > 0"
                      aria-label="选择全部记录"
                      @update:model-value="toggleAllSelect"
                    />
                  </TableHead>
                  <TableHead
                    v-for="field in fields"
                    :key="field.id || field.name"
                    class="min-w-36 font-medium text-muted-foreground"
                  >
                    {{ getFieldDisplayDesc(field) }}
                  </TableHead>
                  <TableHead
                    class="sticky right-0 w-28 bg-surface-hover/80 text-right font-medium text-muted-foreground"
                  >
                    操作
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="recordsLoading">
                  <TableCell :colspan="fields.length + 2" class="h-32 text-center text-muted-foreground">
                    正在加载...
                  </TableCell>
                </TableRow>
                <TableRow v-else-if="records.length === 0">
                  <TableCell :colspan="fields.length + 2" class="h-32 text-center text-muted-foreground">
                    暂无记录，点击上方「新增记录」添加数据
                  </TableCell>
                </TableRow>
                <TableRow
                  v-for="record in records"
                  v-else
                  :key="record.id"
                  class="hover:bg-surface-hover/50"
                >
                  <TableCell>
                    <Checkbox
                      :model-value="selectedRowIds.has(record.id!)"
                      aria-label="选择记录"
                      @update:model-value="toggleRowSelect(record.id!)"
                    />
                  </TableCell>
                  <TableCell
                    v-for="field in fields"
                    :key="field.id || field.name"
                    class="max-w-56 truncate text-foreground"
                  >
                    {{ getCell(record, field) || "-" }}
                  </TableCell>
                  <TableCell class="sticky right-0 bg-surface text-right">
                    <Button
                      variant="ghost"
                      size="icon"
                      class="size-7 rounded-lg hover:bg-surface-hover"
                      :disabled="isReadOnlyMode"
                      @click="openEditRow(record)"
                    >
                      <Pencil class="size-3.5 text-muted-foreground" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="size-7 rounded-lg hover:bg-destructive/10 hover:text-destructive"
                      :disabled="isReadOnlyMode"
                      @click="deleteRow(record)"
                    >
                      <Trash2 class="size-3.5 text-destructive" />
                    </Button>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </div>

        <div
          v-if="totalRecords > 0"
          class="mt-2 flex shrink-0 items-center justify-between px-1 pb-1 text-sm text-muted-foreground"
        >
          <div class="flex items-center gap-2">
            <span>每页</span>
            <Select :model-value="pageSize" @update:model-value="handlePageSizeChange">
              <SelectTrigger size="sm" class="w-20 rounded-xl border-border/50 bg-surface" aria-label="每页条数">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem :value="20">20</SelectItem>
                <SelectItem :value="50">50</SelectItem>
                <SelectItem :value="100">100</SelectItem>
              </SelectContent>
            </Select>
            <span>条</span>
          </div>
          <div class="flex items-center gap-1">
            <Button
              variant="outline"
              size="sm"
              class="h-7 w-7 rounded-lg border-border/50 bg-surface p-0"
              :disabled="currentPage <= 1"
              @click="handlePageChange(currentPage - 1)"
            >
              ‹
            </Button>
            <span class="px-2"
              >{{ currentPage }} / {{ Math.ceil(totalRecords / pageSize) || 1 }}</span
            >
            <Button
              variant="outline"
              size="sm"
              class="h-7 w-7 rounded-lg border-border/50 bg-surface p-0"
              :disabled="currentPage >= Math.ceil(totalRecords / pageSize)"
              @click="handlePageChange(currentPage + 1)"
            >
              ›
            </Button>
          </div>
        </div>
      </div>
    </section>

    <!-- Row Edit Dialog -->
    <Dialog :open="rowDialogOpen" @update:open="rowDialogOpen = $event">
      <DialogScrollContent class="w-140 max-w-140">
        <DialogHeader>
          <DialogTitle class="text-lg">{{ dialogTitle }}</DialogTitle>
        </DialogHeader>

        <div class="max-h-[50vh] space-y-4 overflow-y-auto py-2">
          <div v-for="field in editableFields" :key="field.id || field.name" class="space-y-1.5">
            <label class="text-sm font-medium text-foreground">
              {{ field.desc || field.name }}
              <span v-if="field.must_required" class="text-destructive">*</span>
            </label>
            <Textarea
              v-if="field.type === 1"
              :value="rowForm[field.name]"
              rows="2"
              :placeholder="`请输入${field.desc || field.name}`"
              class="resize-none"
              @input="rowForm[field.name] = ($event.target as HTMLTextAreaElement).value"
            />
            <Input
              v-else
              :value="rowForm[field.name]"
              :type="
                field.type === 2 || field.type === 4 ? 'number' : field.type === 3 ? 'date' : 'text'
              "
              :placeholder="`请输入${field.desc || field.name}`"
              @input="rowForm[field.name] = ($event.target as HTMLInputElement).value"
            />
          </div>
        </div>

        <DialogFooter class="gap-2">
          <Button type="button" variant="outline" size="sm" @click="rowDialogOpen = false">
            取消
          </Button>
          <Button type="button" size="sm" class="gap-1.5" :disabled="rowSaving" @click="saveRow">
            <Save class="size-4" />
            保存
          </Button>
        </DialogFooter>
      </DialogScrollContent>
    </Dialog>

    <!-- Edit Basic Info Dialog -->
    <DatabaseEditDialog ref="editDialogRef" @reload-table="handleEditDialogReload" />

    <!-- Batch Import Modal -->
    <BatchImportModal
      v-model:open="importModalOpen"
      :database-id="databaseId"
      :table-fields="fields"
      @complete="reloadAll"
    />
  </main>
</template>
