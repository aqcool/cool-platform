<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { X, BookOpen, Search } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { ListKnowledges } from '@/api/mindcore/v1/knowledge';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = defineProps<{
  modelValue: string; // knowledge_config JSON
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const showDialog = ref(false);
const searchQuery = ref('');

const { loading, data: knowledgeRes, send: loadKnowledges } = useMindcoreRequest(
  () => ListKnowledges({ page_size: 100 }),
  { initialData: { items: [], total: 0 } }
);

const availableKnowledges = computed(() => knowledgeRes.value?.items ?? []);
const typeFilter = ref<'all' | 'document' | 'sheet'>('all');

interface BoundKnowledge {
  id: string;
  name: string;
  type: string;
}

const boundKnowledges = computed<BoundKnowledge[]>(() => {
  try {
    const parsed = JSON.parse(props.modelValue || '{}');
    const ids = parsed.knowledge_base_ids || [];
    return ids.map((id: string) => ({
      id: String(id),
      name: `知识库 #${id}`,
      type: 'document',
    }));
  } catch {
    return [];
  }
});

const filteredKnowledges = computed(() => {
  let list = boundKnowledges.value;
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase();
    list = list.filter((k) => k.name.toLowerCase().includes(q));
  }
  if (typeFilter.value !== 'all') {
    list = list.filter((k) => k.type === typeFilter.value);
  }
  return list;
});

function addKnowledge(knowledge: any) {
  try {
    const parsed = JSON.parse(props.modelValue || '{}');
    const ids: string[] = parsed.knowledge_base_ids || [];
    const idStr = String(knowledge.id);
    if (!ids.includes(idStr)) {
      ids.push(idStr);
      parsed.knowledge_base_ids = ids;
      emit('update:modelValue', JSON.stringify(parsed));
    }
  } catch {
    emit('update:modelValue', JSON.stringify({ knowledge_base_ids: [String(knowledge.id)] }));
  }
  showDialog.value = false;
}

function removeKnowledge(id: string) {
  try {
    const parsed = JSON.parse(props.modelValue || '{}');
    const ids: string[] = (parsed.knowledge_base_ids || []).filter((k: string) => k !== id);
    parsed.knowledge_base_ids = ids;
    emit('update:modelValue', JSON.stringify(parsed));
  } catch {
    // ignore
  }
}

watch(showDialog, (v) => {
  if (v) loadKnowledges();
});

defineExpose({ openDialog: () => { showDialog.value = true; } });
</script>

<template>
  <div class="space-y-3">
    <!-- Search + Filter -->
    <div v-if="boundKnowledges.length > 0" class="flex items-center gap-2">
      <div class="relative flex-1">
        <Search class="absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-gray-400" />
        <Input v-model="searchQuery" placeholder="搜索知识库名称" class="h-8 pl-8 text-xs" />
      </div>
      <label class="flex items-center gap-1.5 text-xs text-gray-500">
        <input type="radio" name="kb-type" value="all" class="size-3.5 rounded border-gray-300" :checked="typeFilter === 'all'" @change="typeFilter = 'all'" />
        全部
      </label>
      <label class="flex items-center gap-1.5 text-xs text-gray-500">
        <input type="radio" name="kb-type" value="document" class="size-3.5 rounded border-gray-300" :checked="typeFilter === 'document'" @change="typeFilter = 'document'" />
        文档
      </label>
      <label class="flex items-center gap-1.5 text-xs text-gray-500">
        <input type="radio" name="kb-type" value="sheet" class="size-3.5 rounded border-gray-300" :checked="typeFilter === 'sheet'" @change="typeFilter = 'sheet'" />
        表格
      </label>
    </div>

    <div v-if="boundKnowledges.length === 0" class="rounded-lg border border-dashed border-gray-200 py-6 text-center text-xs text-gray-400">
      暂未绑定知识库
    </div>

    <div v-else-if="filteredKnowledges.length === 0" class="py-4 text-center text-xs text-gray-400">
      无匹配结果
    </div>

    <div v-else class="space-y-2">
      <div
        v-for="kb in filteredKnowledges"
        :key="kb.id"
        class="group flex items-center justify-between rounded-lg border border-gray-100 bg-gray-50/50 px-3 py-2"
      >
        <div class="flex items-center gap-2">
          <BookOpen class="size-4 text-green-500" />
          <div class="text-sm font-medium text-gray-800">{{ kb.name }}</div>
        </div>
        <Button
          variant="ghost"
          size="icon"
          class="size-6 opacity-0 transition-opacity group-hover:opacity-100"
          @click="removeKnowledge(kb.id)"
        >
          <X class="size-3 text-gray-400" />
        </Button>
      </div>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="!w-[480px]">
        <DialogHeader>
          <DialogTitle>选择知识库</DialogTitle>
        </DialogHeader>
        <div class="max-h-[400px] space-y-2 overflow-y-auto">
          <div v-if="loading" class="py-8 text-center text-sm text-gray-400">加载中...</div>
          <div
            v-for="kb in availableKnowledges"
            :key="kb.id"
            class="flex cursor-pointer items-center justify-between rounded-lg border border-gray-100 px-3 py-2.5 transition-colors hover:border-green-200 hover:bg-green-50/30"
            @click="addKnowledge(kb)"
          >
            <div class="flex items-center gap-2">
              <BookOpen class="size-4 text-green-500" />
              <div>
                <div class="text-sm font-medium">{{ kb.name }}</div>
                <div class="text-xs text-gray-400">{{ kb.description || '无描述' }}</div>
              </div>
            </div>
            <span
              v-if="boundKnowledges.find((b) => b.id === String(kb.id))"
              class="text-xs text-green-600"
            >
              已添加
            </span>
          </div>
          <div v-if="!loading && availableKnowledges.length === 0" class="py-8 text-center text-sm text-gray-400">
            暂无可用知识库
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
