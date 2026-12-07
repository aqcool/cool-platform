<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { AlertTriangle, ExternalLink, X, Database, Search } from "lucide-vue-next";
import { Button } from "@cool/ui/components/ui/button";
import { Input } from "@cool/ui/components/ui/input";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@cool/ui/components/ui/dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import {
  isDatabaseRuntimeAccessDisabled,
  isDatabaseRuntimeWritable,
  ListDatabases,
  type Database as DatabaseAsset,
} from "@cool/api/mindcore/v1/database";
import { useMindcoreRequest } from "@/views/mindcore/shared/composables";

const props = defineProps<{
  modelValue: string;
}>();

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

const showDialog = ref(false);
const searchQuery = ref("");
const boundSearchQuery = ref("");
const router = useRouter();

const {
  loading,
  data: databaseRes,
  send: loadDatabases,
} = useMindcoreRequest(() => ListDatabases({ page_size: 100 }), {
  initialData: { items: [], total: 0 },
});

const allDatabases = computed(() => databaseRes.value?.items ?? []);
const availableDatabases = computed(() =>
  allDatabases.value.filter((db) => !isDatabaseRuntimeAccessDisabled(db))
);

interface BoundDatabase {
  id: string;
  name: string;
  accessMode: string;
  writeDisabled: boolean;
  runtimeDisabled: boolean;
}

interface DatabaseBinding {
  id: string;
  tableId?: string;
  accessMode: string;
}

type DatabaseAccessMode = "read" | "write";

function parseBindings(raw: string): DatabaseBinding[] {
  try {
    const parsed = JSON.parse(raw || "[]");
    if (Array.isArray(parsed)) {
      return parsed
        .map((item) => {
          if (item && typeof item === "object") {
            const id = item.source_id;
            if (id != null) {
              return {
                id: String(id),
                tableId: item.table_id != null ? String(item.table_id) : undefined,
                accessMode: String(item.access_mode || "read"),
              };
            }
          }
          return null;
        })
        .filter(Boolean) as DatabaseBinding[];
    }
  } catch {
    // ignore
  }
  return [];
}

function parseIds(raw: string): string[] {
  return parseBindings(raw).map((item) => item.id);
}

function normalizeAccessMode(mode: unknown): DatabaseAccessMode {
  return String(mode) === "write" ? "write" : "read";
}

function isDatabaseWriteDisabled(db?: DatabaseAsset) {
  return !isDatabaseRuntimeWritable(db);
}

const boundDatabases = computed<BoundDatabase[]>(() => {
  return parseBindings(props.modelValue).map((binding) => {
    const db = allDatabases.value.find((d) => String(d.id) === binding.id);
    const runtimeDisabled = Boolean(!db || isDatabaseRuntimeAccessDisabled(db));
    const writeDisabled = isDatabaseWriteDisabled(db);
    return {
      id: binding.id,
      name: db?.name || `数据库 #${binding.id}`,
      accessMode: writeDisabled ? "read" : normalizeAccessMode(binding.accessMode),
      writeDisabled,
      runtimeDisabled,
    };
  });
});

const filteredBoundDatabases = computed(() => {
  const q = boundSearchQuery.value.trim().toLowerCase();
  if (!q) return boundDatabases.value;
  return boundDatabases.value.filter((db) => db.name.toLowerCase().includes(q));
});

const pickerList = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  let list = availableDatabases.value;
  if (q) {
    list = list.filter((d) => (d.name || "").toLowerCase().includes(q));
  }
  const bound = new Set(parseIds(props.modelValue));
  return list.filter((d) => !bound.has(String(d.id)));
});

function databaseRuntimeLabel(db: DatabaseAsset) {
  if (isDatabaseRuntimeAccessDisabled(db)) return "运行访问关闭";
  if (db.rw_mode === 2) return "只读";
  return "可读写";
}

function emitBindings(bindings: DatabaseBinding[]) {
  const seen = new Set<string>();
  const unique = bindings.filter((binding) => {
    if (!binding.id || seen.has(binding.id)) return false;
    seen.add(binding.id);
    return true;
  });
  emit(
    "update:modelValue",
    JSON.stringify(
      unique.map((binding) => (Object.assign({source_id:Number(binding.id)}, binding.tableId?{table_id:Number(binding.tableId)}:{}, {access_mode:normalizeAccessMode(binding.accessMode)})))
    )
  );
}

function addDatabase(row: { id: string | number; name?: string }) {
  const bindings = parseBindings(props.modelValue);
  const ids = bindings.map((item) => item.id);
  const idStr = String(row.id);
  if (!ids.includes(idStr)) {
    emitBindings([...bindings, { id: idStr, accessMode: "read" }]);
  }
  showDialog.value = false;
}

function removeDatabase(id: string) {
  emitBindings(parseBindings(props.modelValue).filter((binding) => binding.id !== id));
}

function updateAccessMode(id: string, mode: string) {
  const db = availableDatabases.value.find((item) => String(item.id) === id);
  const accessMode = isDatabaseWriteDisabled(db) ? "read" : normalizeAccessMode(mode);
  emitBindings(
    parseBindings(props.modelValue).map((binding) =>
      binding.id === id ? { ...binding, accessMode } : binding
    )
  );
}

function openDatabase(id: string) {
  router.push({ path: "/mindcore/library/database", query: { id } });
}

watch(showDialog, (v) => {
  if (v) loadDatabases();
});

onMounted(() => {
  loadDatabases();
});

defineExpose({
  openDialog: () => {
    showDialog.value = true;
  },
});
</script>

<template>
  <div>
    <div
      v-if="boundDatabases.length === 0"
      class="rounded-xl border border-dashed border-[var(--hairline)] bg-canvas/45 px-4 py-5 text-center text-xs text-muted-foreground"
    >
      未绑定数据库
    </div>
    <div v-else class="space-y-2">
      <div class="relative">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input v-model="boundSearchQuery" placeholder="搜索已绑定数据库" class="h-8 border-[var(--hairline)] bg-canvas/55 pl-8 text-xs shadow-none focus-visible:bg-surface" />
      </div>
      <ul class="space-y-2">
        <li
          v-for="db in filteredBoundDatabases"
          :key="db.id"
          class="flex items-center justify-between rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2 text-sm"
        >
          <div class="flex min-w-0 items-center gap-2.5">
            <div
              class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-pill-active-icon"
            >
              <Database class="size-4" />
            </div>
            <div class="min-w-0">
              <div class="flex min-w-0 items-center gap-1.5">
                <div class="max-w-[220px] truncate text-sm font-medium text-foreground">
                  {{ db.name }}
                </div>
                <AlertTriangle v-if="db.runtimeDisabled" class="size-3.5 shrink-0 text-amber-500" />
              </div>
              <div class="text-xs text-muted-foreground">
                {{
                  db.runtimeDisabled
                    ? "数据库不可访问"
                    : db.writeDisabled
                    ? "数据库只读"
                    : "数据库可读写"
                }}
              </div>
            </div>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <Select
              :model-value="db.accessMode"
              :disabled="db.writeDisabled"
              @update:model-value="updateAccessMode(db.id, String($event ?? 'read'))"
            >
              <SelectTrigger class="h-7 w-[88px] rounded-lg border-[var(--hairline)] bg-canvas/55 px-2 text-xs shadow-none">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="read">只读</SelectItem>
                <SelectItem value="write">读写</SelectItem>
              </SelectContent>
            </Select>
            <Button
              variant="ghost"
              size="icon-sm"
              class="size-7 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
              title="打开数据库资产"
              @click="openDatabase(db.id)"
            >
              <ExternalLink class="size-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              class="size-7 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
              title="移除绑定"
              @click="removeDatabase(db.id)"
            >
              <X class="size-4" />
            </Button>
          </div>
        </li>
        <li
          v-if="filteredBoundDatabases.length === 0"
          class="py-4 text-center text-xs text-muted-foreground"
        >
          无匹配结果
        </li>
      </ul>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="max-w-md">
        <DialogHeader>
          <DialogTitle>绑定数据库</DialogTitle>
        </DialogHeader>
        <div class="relative">
          <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input v-model="searchQuery" placeholder="搜索数据库" class="border-[var(--hairline)] bg-canvas/55 pl-9 shadow-none focus-visible:bg-surface" />
        </div>
        <div v-if="loading" class="py-8 text-center text-sm text-muted-foreground">加载中...</div>
        <div v-else-if="pickerList.length === 0" class="py-8 text-center text-sm text-muted-foreground">
          没有可添加的数据库
        </div>
        <ul v-else class="max-h-64 space-y-1 overflow-y-auto">
          <li
            v-for="db in pickerList"
            :key="db.id"
            class="flex cursor-pointer items-center justify-between rounded-xl px-3 py-2 transition-colors hover:bg-surface-hover"
            @click="addDatabase(db)"
          >
            <div class="min-w-0">
              <div class="truncate text-sm font-medium text-foreground">{{ db.name }}</div>
              <div class="text-xs text-muted-foreground">{{ databaseRuntimeLabel(db) }}</div>
            </div>
            <Button variant="ghost" size="sm" class="h-7 rounded-lg text-xs text-pill-active-icon">添加</Button>
          </li>
        </ul>
      </DialogContent>
    </Dialog>
  </div>
</template>
