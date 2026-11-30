<script setup lang="ts">
import { ref, onMounted, watch, inject, computed } from 'vue';
import { useRouter } from 'vue-router';
import { Plus, MoreHorizontal, Database, FileText, Variable, Pencil, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { toast } from 'vue-sonner';
import { ListDatabases, DeleteDatabase } from '@/api/mindcore/v1/database';
import { ListKnowledges, DeleteKnowledge } from '@/api/mindcore/v1/knowledge';
import {
  ListVariablesMeta,
  DeleteVariablesMeta,
  CreateVariablesMeta,
} from '@/api/mindcore/v1/memory';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = defineProps<{
  appId: string;
}>();

const appResourceTick = inject<{ value: number } | undefined>('appResourceTick');

const router = useRouter();

interface DataItem {
  id: string;
  name: string;
  type: 'database' | 'knowledge' | 'variable';
  description: string;
}

const {
  loading: dbLoading,
  data: dbRes,
  send: fetchDatabases,
} = useMindcoreRequest(
  () => ListDatabases({ page: 1, page_size: 50 }),
  { initialData: { items: [], total: 0 } }
);

const {
  loading: knLoading,
  data: knRes,
  send: fetchKnowledges,
} = useMindcoreRequest(
  () => ListKnowledges({ page: 1, page_size: 50 }),
  { initialData: { items: [], total: 0 } }
);

const {
  loading: varLoading,
  data: varRes,
  send: fetchVariables,
} = useMindcoreRequest(
  () =>
    ListVariablesMeta({
      biz_type: 2,
      biz_id: props.appId,
      page: 1,
      page_size: 50,
    }),
  { initialData: { items: [], total: 0 } }
);

const dataItems = computed<DataItem[]>(() => {
  const items: DataItem[] = [];
  for (const d of dbRes.value?.items ?? []) {
    items.push({
      id: String(d.id),
      name: d.name,
      type: 'database',
      description: d.table_desc || d.type || '',
    });
  }
  for (const k of knRes.value?.items ?? []) {
    items.push({
      id: String(k.id),
      name: k.name,
      type: 'knowledge',
      description: k.description || '',
    });
  }
  for (const v of varRes.value?.items ?? []) {
    items.push({
      id: String(v.id),
      name: `变量集 #${v.id}`,
      type: 'variable',
      description: v.version ? `版本 ${v.version}` : '草稿',
    });
  }
  return items;
});

const loading = computed(() => dbLoading.value || knLoading.value || varLoading.value);

async function loadDataItems() {
  try {
    await Promise.all([
      fetchDatabases(),
      fetchKnowledges(),
      props.appId ? fetchVariables() : Promise.resolve(),
    ]);
  } catch (error) {
    console.error('加载数据失败', error);
    toast.error('加载数据资源失败');
  }
}

async function handleCreate(type: 'database' | 'knowledge' | 'variable') {
  if (type === 'database') {
    router.push({ path: '/mindcore/library/database/detail' });
    return;
  }
  if (type === 'knowledge') {
    router.push({ path: '/mindcore/library/knowledge' });
    return;
  }
  if (!props.appId) {
    toast.error('缺少应用 ID，无法创建变量');
    return;
  }
  try {
    const created = await CreateVariablesMeta({
      biz_type: 2,
      biz_id: props.appId,
      variable_list: '[]',
    });
    toast.success('已创建变量集');
    if (created?.id) {
      router.push({ path: '/mindcore/library', query: { tab: 'memory' } });
    }
    await loadDataItems();
  } catch (error: unknown) {
    toast.error(error instanceof Error ? error.message : '创建失败');
  }
}

function handleEdit(item: DataItem) {
  if (item.type === 'database') {
    router.push({ path: '/mindcore/library/database/detail', query: { id: item.id } });
  } else if (item.type === 'knowledge') {
    router.push({ path: '/mindcore/library/knowledge/detail', query: { id: item.id } });
  } else {
    router.push({ path: '/mindcore/library', query: { tab: 'memory' } });
  }
}

async function handleDelete(item: DataItem) {
  if (!confirm(`确定删除「${item.name}」？`)) return;
  try {
    if (item.type === 'database') {
      await DeleteDatabase(item.id);
    } else if (item.type === 'knowledge') {
      await DeleteKnowledge(item.id);
    } else {
      await DeleteVariablesMeta(item.id);
    }
    toast.success('已删除');
    await loadDataItems();
  } catch (error: unknown) {
    toast.error(error instanceof Error ? error.message : '删除失败');
  }
}

const typeIconMap = {
  database: Database,
  knowledge: FileText,
  variable: Variable,
};

const typeColorMap = {
  database: 'text-green-500',
  knowledge: 'text-orange-500',
  variable: 'text-blue-500',
};

watch(() => props.appId, loadDataItems);
watch(() => appResourceTick?.value, loadDataItems);
onMounted(loadDataItems);
</script>

<template>
  <div class="px-2">
    <div class="mb-1 space-y-0.5 px-1 pt-1">
      <Button
        variant="ghost"
        size="sm"
        class="h-7 w-full justify-start gap-1.5 text-xs text-gray-600"
        :disabled="loading"
        @click="handleCreate('database')"
      >
        <Plus class="size-3" />
        新建数据库
      </Button>
      <Button
        variant="ghost"
        size="sm"
        class="h-7 w-full justify-start gap-1.5 text-xs text-gray-600"
        :disabled="loading"
        @click="handleCreate('knowledge')"
      >
        <Plus class="size-3" />
        新建知识库
      </Button>
      <Button
        variant="ghost"
        size="sm"
        class="h-7 w-full justify-start gap-1.5 text-xs text-gray-600"
        :disabled="loading"
        @click="handleCreate('variable')"
      >
        <Plus class="size-3" />
        新建变量
      </Button>
    </div>

    <div v-if="loading" class="px-2 py-4 text-center text-xs text-gray-400">加载中…</div>

    <div v-else-if="dataItems.length > 0" class="space-y-0.5">
      <div
        v-for="item in dataItems"
        :key="`${item.type}-${item.id}`"
        class="group flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 hover:bg-gray-100"
        @click="handleEdit(item)"
      >
        <component :is="typeIconMap[item.type]" :class="['size-3 shrink-0', typeColorMap[item.type]]" />
        <span class="flex-1 truncate text-xs text-gray-700">{{ item.name }}</span>

        <Popover>
          <PopoverTrigger as-child @click.stop>
            <Button variant="ghost" size="icon" class="size-6 opacity-0 group-hover:opacity-100">
              <MoreHorizontal class="size-3" />
            </Button>
          </PopoverTrigger>
          <PopoverContent class="w-40 p-1" align="end" @click.stop>
            <div
              class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-xs hover:bg-gray-50"
              @click="handleEdit(item)"
            >
              <Pencil class="size-3" />
              编辑
            </div>
            <div
              class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-xs text-red-600 hover:bg-red-50"
              @click="handleDelete(item)"
            >
              <Trash2 class="size-3" />
              删除
            </div>
          </PopoverContent>
        </Popover>
      </div>
    </div>

    <div v-else class="px-2 py-4 text-center text-xs text-gray-400">暂无数据资源</div>
  </div>
</template>
