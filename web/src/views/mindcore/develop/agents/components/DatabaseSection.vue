<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { X, Database, Search } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { ListDatabases } from '@/api/mindcore/v1/database';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = defineProps<{
  modelValue: string;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const showDialog = ref(false);
const searchQuery = ref('');

const { loading, data: databaseRes, send: loadDatabases } = useMindcoreRequest(
  () => ListDatabases({ page_size: 100 }),
  { initialData: { items: [], total: 0 } }
);

const availableDatabases = computed(() => databaseRes.value?.items ?? []);

interface BoundDatabase {
  id: string;
  name: string;
}

function parseIds(raw: string): string[] {
  try {
    const parsed = JSON.parse(raw || '[]');
    if (Array.isArray(parsed)) {
      return parsed
        .map((item) => {
          if (typeof item === 'number' || typeof item === 'string') return String(item);
          if (item && typeof item === 'object') {
            const id = item.database_id ?? item.id;
            if (id != null) return String(id);
          }
          return '';
        })
        .filter(Boolean);
    }
    if (parsed && typeof parsed === 'object') {
      const ids = parsed.database_ids || parsed.database_id;
      if (Array.isArray(ids)) return ids.map(String);
      if (ids != null) return [String(ids)];
    }
  } catch {
    // ignore
  }
  return [];
}

const boundDatabases = computed<BoundDatabase[]>(() => {
  return parseIds(props.modelValue).map((id) => ({
    id,
    name: availableDatabases.value.find((d) => String(d.id) === id)?.name || `数据库 #${id}`,
  }));
});

const pickerList = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  let list = availableDatabases.value;
  if (q) {
    list = list.filter((d) => (d.name || '').toLowerCase().includes(q));
  }
  const bound = new Set(parseIds(props.modelValue));
  return list.filter((d) => !bound.has(String(d.id)));
});

function emitIds(ids: string[]) {
  const unique = [...new Set(ids)];
  emit(
    'update:modelValue',
    JSON.stringify(unique.map((id) => ({ database_id: Number(id) }))),
  );
}

function addDatabase(row: { id: string | number; name?: string }) {
  const ids = parseIds(props.modelValue);
  const idStr = String(row.id);
  if (!ids.includes(idStr)) {
    emitIds([...ids, idStr]);
  }
  showDialog.value = false;
}

function removeDatabase(id: string) {
  emitIds(parseIds(props.modelValue).filter((x) => x !== id));
}

watch(showDialog, (v) => {
  if (v) loadDatabases();
});

defineExpose({
  openDialog: () => {
    showDialog.value = true;
  },
});
</script>

<template>
  <div>
    <div v-if="boundDatabases.length === 0" class="rounded-lg border border-dashed border-gray-200 py-6 text-center text-xs text-gray-400">
      未绑定数据库
    </div>
    <ul v-else class="space-y-2">
      <li
        v-for="db in boundDatabases"
        :key="db.id"
        class="flex items-center justify-between rounded-md border border-gray-100 bg-gray-50 px-3 py-2 text-sm"
      >
        <div class="flex min-w-0 items-center gap-2">
          <Database class="size-4 shrink-0 text-amber-600" />
          <span class="truncate text-gray-800">{{ db.name }}</span>
        </div>
        <button type="button" class="text-gray-400 hover:text-red-500" @click="removeDatabase(db.id)">
          <X class="size-4" />
        </button>
      </li>
    </ul>

    <Dialog v-model:open="showDialog">
      <DialogContent class="max-w-md">
        <DialogHeader>
          <DialogTitle>添加数据库</DialogTitle>
        </DialogHeader>
        <div class="relative mb-3">
          <Search class="absolute left-2.5 top-2.5 size-4 text-gray-400" />
          <Input v-model="searchQuery" placeholder="搜索数据库" class="pl-8" />
        </div>
        <div v-if="loading" class="py-8 text-center text-sm text-gray-400">加载中...</div>
        <div v-else-if="pickerList.length === 0" class="py-8 text-center text-sm text-gray-400">
          没有可添加的数据库
        </div>
        <ul v-else class="max-h-64 space-y-1 overflow-y-auto">
          <li
            v-for="db in pickerList"
            :key="db.id"
            class="flex cursor-pointer items-center justify-between rounded-md px-2 py-2 hover:bg-gray-50"
            @click="addDatabase(db)"
          >
            <span class="text-sm text-gray-800">{{ db.name }}</span>
            <Button variant="ghost" size="sm" class="h-7 text-xs">添加</Button>
          </li>
        </ul>
      </DialogContent>
    </Dialog>
  </div>
</template>
