<script setup lang="ts">
import { onMounted, ref, computed } from 'vue';
import { Plus, X, Pencil, Database } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import {
  ListMemoryVariables,
  CreateMemoryVariable,
  UpdateMemoryVariable,
  DeleteMemoryVariable,
} from '@/api/mindcore/v1/memory';
import { toast } from 'vue-sonner';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = defineProps<{
  agentId: string;
  folderId?: number;
}>();

interface MemoryVar {
  id: string;
  variable_name: string;
  variable_type: string;
  content_json: string;
}

const showDialog = ref(false);
const editingId = ref<string | null>(null);
const formName = ref('');
const formType = ref('string');
const formContent = ref('');

const {
  loading,
  data: variablesRes,
  send: loadVariables,
} = useMindcoreRequest(
  () => ListMemoryVariables({ agent_id: Number(props.agentId), page_size: 100 }),
  {
    immediate: false,
    initialData: { items: [] as any[] },
    watchingStates: [() => props.agentId],
  }
);

const variables = computed<MemoryVar[]>(() =>
  (variablesRes.value?.items || []).map((v: any) => ({
    id: String(v.id),
    variable_name: v.variable_name,
    variable_type: v.variable_type || 'string',
    content_json: v.content_json || '',
  }))
);

function openAdd() {
  editingId.value = null;
  formName.value = '';
  formType.value = 'string';
  formContent.value = '';
  showDialog.value = true;
}

function openEdit(v: MemoryVar) {
  editingId.value = v.id;
  formName.value = v.variable_name;
  formType.value = v.variable_type;
  formContent.value = v.content_json;
  showDialog.value = true;
}

async function saveVariable() {
  if (!formName.value.trim()) {
    toast.error('请输入变量名');
    return;
  }
  try {
    if (editingId.value) {
      await UpdateMemoryVariable(editingId.value, {
        variable_name: formName.value,
        variable_type: formType.value,
        content_json: formContent.value,
      });
    } else {
      await CreateMemoryVariable({
        agent_id: Number(props.agentId),
        folder_id: props.folderId || 0,
        variable_name: formName.value,
        variable_type: formType.value,
        content_json: formContent.value,
      });
    }
    toast.success('保存成功');
    showDialog.value = false;
    await loadVariables();
  } catch (e: any) {
    toast.error(e?.message || '保存失败');
  }
}

async function deleteVariable(id: string) {
  try {
    await DeleteMemoryVariable(id);
    toast.success('已删除');
    await loadVariables();
  } catch (e: any) {
    toast.error(e?.message || '删除失败');
  }
}

onMounted(() => {
  if (props.agentId) loadVariables();
});
</script>

<template>
  <div class="flex flex-col h-full">
    <div class="flex items-center justify-between px-3 py-2 border-b border-gray-100">
      <div class="flex items-center gap-1.5 text-xs font-medium text-gray-700">
        <Database class="size-3.5" />
        记忆变量
      </div>
      <Button variant="ghost" size="icon" class="size-6" @click="openAdd">
        <Plus class="size-3.5" />
      </Button>
    </div>

    <div v-if="loading" class="flex-1 flex items-center justify-center text-xs text-gray-400">
      加载中…
    </div>

    <div v-else-if="variables.length === 0" class="flex-1 flex items-center justify-center text-xs text-gray-400 px-4 text-center">
      暂无记忆变量，点击 + 添加
    </div>

    <div v-else class="flex-1 overflow-y-auto p-2 space-y-1">
      <div
        v-for="v in variables"
        :key="v.id"
        class="group flex items-start gap-2 rounded-md border border-gray-100 px-2 py-1.5 hover:bg-gray-50"
      >
        <div class="flex-1 min-w-0">
          <div class="text-xs font-medium text-gray-800 truncate">{{ v.variable_name }}</div>
          <div class="text-[10px] text-gray-400">{{ v.variable_type }}</div>
        </div>
        <div class="flex shrink-0 opacity-0 group-hover:opacity-100 transition-opacity">
          <Button variant="ghost" size="icon" class="size-6" @click="openEdit(v)">
            <Pencil class="size-3" />
          </Button>
          <Button variant="ghost" size="icon" class="size-6 text-red-500" @click="deleteVariable(v.id)">
            <X class="size-3" />
          </Button>
        </div>
      </div>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{{ editingId ? '编辑变量' : '添加变量' }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-3 py-2">
          <Input v-model="formName" placeholder="变量名" />
          <Input v-model="formType" placeholder="类型 (string/number/boolean)" />
          <Textarea v-model="formContent" placeholder="内容 (JSON)" rows="4" />
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showDialog = false">取消</Button>
          <Button @click="saveVariable">保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
