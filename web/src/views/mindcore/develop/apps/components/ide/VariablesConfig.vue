<script setup lang="ts">
import { ref, onMounted, watch, inject, type ComputedRef } from 'vue';
import { Plus, MoreHorizontal, Pencil, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { toast } from 'vue-sonner';
import {
  ListVariablesMeta,
  CreateVariablesMeta,
  UpdateVariablesMeta,
} from '@/api/mindcore/v1/memory';

const appId = inject<ComputedRef<string>>('appId');
const BIZ_TYPE_APP = 2;

interface Variable {
  id: string;
  name: string;
  type: 'string' | 'number' | 'boolean' | 'object';
  default_value: string;
  description: string;
}

const variables = ref<Variable[]>([]);
const metaId = ref<string | null>(null);
const loading = ref(false);
const editingId = ref<string | null>(null);

const editForm = ref({
  name: '',
  type: 'string' as Variable['type'],
  default_value: '',
  description: '',
});

function parseVariableList(raw: string): Variable[] {
  if (!raw?.trim()) return [];
  try {
    const list = JSON.parse(raw);
    if (!Array.isArray(list)) return [];
    return list.map((item: Record<string, string>, i: number) => ({
      id: String(item.id ?? i),
      name: item.name || '',
      type: (item.type as Variable['type']) || 'string',
      default_value: item.default_value ?? '',
      description: item.description ?? '',
    }));
  } catch {
    return [];
  }
}

function serializeVariableList(list: Variable[]): string {
  return JSON.stringify(
    list.map(({ name, type, default_value, description }) => ({
      name,
      type,
      default_value,
      description,
    })),
  );
}

async function loadVariables() {
  const id = appId?.value;
  if (!id) {
    variables.value = [];
    metaId.value = null;
    return;
  }
  loading.value = true;
  try {
    const res = await ListVariablesMeta({
      biz_type: BIZ_TYPE_APP,
      biz_id: id,
      page: 1,
      page_size: 1,
    });
    const meta = res?.items?.[0];
    if (meta) {
      metaId.value = String(meta.id);
      variables.value = parseVariableList(meta.variable_list || '[]');
    } else {
      metaId.value = null;
      variables.value = [];
    }
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '加载变量失败');
  } finally {
    loading.value = false;
  }
}

async function persistVariables() {
  const id = appId?.value;
  if (!id) {
    toast.error('请先保存应用');
    return;
  }
  const payload = serializeVariableList(variables.value);
  if (metaId.value) {
    await UpdateVariablesMeta(metaId.value, { variable_list: payload });
  } else {
    const created = await CreateVariablesMeta({
      biz_type: BIZ_TYPE_APP,
      biz_id: id,
      variable_list: payload,
    });
    metaId.value = String(created.id);
  }
}

function handleCreate() {
  editingId.value = 'new';
  editForm.value = {
    name: '',
    type: 'string',
    default_value: '',
    description: '',
  };
}

function handleEdit(variable: Variable) {
  editingId.value = variable.id;
  editForm.value = {
    name: variable.name,
    type: variable.type,
    default_value: variable.default_value,
    description: variable.description,
  };
}

async function handleSave() {
  if (!editForm.value.name.trim()) {
    toast.error('请输入变量名');
    return;
  }
  if (editingId.value === 'new') {
    variables.value.push({
      id: Date.now().toString(),
      ...editForm.value,
    });
  } else {
    const index = variables.value.findIndex((v) => v.id === editingId.value);
    if (index > -1) {
      variables.value[index] = {
        id: editingId.value!,
        ...editForm.value,
      };
    }
  }
  try {
    await persistVariables();
    toast.success('保存成功');
    editingId.value = null;
    await loadVariables();
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '保存失败');
  }
}

function handleCancel() {
  editingId.value = null;
}

async function handleDelete(id: string) {
  variables.value = variables.value.filter((v) => v.id !== id);
  try {
    await persistVariables();
    toast.success('删除成功');
    await loadVariables();
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '删除失败');
    await loadVariables();
  }
}

onMounted(loadVariables);
watch(() => appId?.value, loadVariables);
</script>

<template>
  <div class="p-4">
    <div class="mb-3 flex items-center justify-between">
      <span class="text-xs font-medium text-gray-600">应用变量</span>
      <Button
        variant="ghost"
        size="sm"
        class="h-7 gap-1 text-xs"
        :disabled="!appId?.value || loading"
        @click="handleCreate"
      >
        <Plus class="size-3" />
        添加
      </Button>
    </div>

    <div v-if="!appId?.value" class="text-xs text-gray-400">请先保存应用</div>
    <div v-else-if="loading" class="text-xs text-gray-400">加载中…</div>
    <div v-else-if="variables.length === 0 && !editingId" class="text-xs text-gray-400">
      暂无变量，点击添加
    </div>

    <div v-else class="space-y-2">
      <div
        v-for="variable in variables"
        :key="variable.id"
        class="group flex items-center justify-between rounded-md border border-gray-100 px-2 py-1.5"
      >
        <div class="min-w-0 flex-1">
          <div class="truncate text-xs font-medium text-gray-700">{{ variable.name }}</div>
          <div class="truncate text-xs text-gray-400">{{ variable.type }} · {{ variable.default_value || '无默认值' }}</div>
        </div>
        <Popover>
          <PopoverTrigger as-child>
            <Button variant="ghost" size="icon" class="size-6 opacity-0 group-hover:opacity-100">
              <MoreHorizontal class="size-3" />
            </Button>
          </PopoverTrigger>
          <PopoverContent class="w-32 p-1" align="end">
            <button
              class="flex w-full items-center gap-2 rounded px-2 py-1 text-xs hover:bg-gray-50"
              @click="handleEdit(variable)"
            >
              <Pencil class="size-3" />
              编辑
            </button>
            <button
              class="flex w-full items-center gap-2 rounded px-2 py-1 text-xs text-red-600 hover:bg-red-50"
              @click="handleDelete(variable.id)"
            >
              <Trash2 class="size-3" />
              删除
            </button>
          </PopoverContent>
        </Popover>
      </div>
    </div>

    <div v-if="editingId" class="mt-4 space-y-3 rounded-lg border border-gray-200 p-3">
      <div class="space-y-1">
        <Label class="text-xs">变量名</Label>
        <Input v-model="editForm.name" placeholder="变量名" class="h-8 text-xs" />
      </div>
      <div class="space-y-1">
        <Label class="text-xs">类型</Label>
        <select
          v-model="editForm.type"
          class="flex h-8 w-full rounded-md border border-gray-200 px-2 text-xs"
        >
          <option value="string">string</option>
          <option value="number">number</option>
          <option value="boolean">boolean</option>
          <option value="object">object</option>
        </select>
      </div>
      <div class="space-y-1">
        <Label class="text-xs">默认值</Label>
        <Input v-model="editForm.default_value" placeholder="默认值" class="h-8 text-xs" />
      </div>
      <div class="space-y-1">
        <Label class="text-xs">描述</Label>
        <Input v-model="editForm.description" placeholder="描述" class="h-8 text-xs" />
      </div>
      <div class="flex gap-2">
        <Button size="sm" class="flex-1 h-8 text-xs" @click="handleSave">保存</Button>
        <Button size="sm" variant="outline" class="flex-1 h-8 text-xs" @click="handleCancel">取消</Button>
      </div>
    </div>
  </div>
</template>
