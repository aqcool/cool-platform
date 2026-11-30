<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { ListKnowledges, type Knowledge } from '@/api/mindcore/v1/knowledge';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const knowledges = ref<Knowledge[]>([]);
const loading = ref(false);

const knowledgeId = computed(() => Number(props.data.knowledge_id) || 0);
const queryVariable = computed(() => (props.data.query_variable as string) || 'query');
const outputVariable = computed(() => (props.data.output_variable as string) || 'knowledge_context');
const topK = computed(() => Number(props.data.top_k) || 5);

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}

onMounted(async () => {
  loading.value = true;
  try {
    const result = await ListKnowledges({ page: 1, page_size: 100 });
    knowledges.value = result.items || [];
  } catch {
    // Silently fail — knowledge list is best-effort
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">知识库</Label>
      <Select :model-value="String(knowledgeId)" @update:model-value="updateField('knowledge_id', Number($event))">
        <SelectTrigger>
          <SelectValue :placeholder="loading ? '加载中...' : '选择知识库'" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-for="kb in knowledges" :key="kb.id" :value="String(kb.id)">
            {{ kb.name }}
          </SelectItem>
          <SelectItem v-if="knowledges.length === 0 && !loading" value="" disabled>
            暂无知识库
          </SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">查询变量</Label>
      <Input :model-value="queryVariable" placeholder="query" @update:model-value="updateField('query_variable', $event)" />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <Input :model-value="outputVariable" placeholder="knowledge_context" @update:model-value="updateField('output_variable', $event)" />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">Top K</Label>
      <NumberField
        :model-value="topK"
        :min="1"
        :max="20"
        @update:model-value="updateField('top_k', $event)"
      >
        <NumberFieldInput />
      </NumberField>
    </div>
  </div>
</template>
