<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { AlertTriangle, ExternalLink } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { NumberField, NumberFieldInput } from '@cool/ui/components/ui/number-field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@cool/ui/components/ui/select';
import { isKnowledgeRuntimeEnabled, ListKnowledges, type Knowledge } from '@cool/api/mindcore/v1/knowledge';
import WorkflowVariableInput from '@/components/workflow-editor/WorkflowVariableInput.vue';
import type { WorkflowContextVariable } from '@/components/workflow-editor/context-variables';

interface Props {
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();
const router = useRouter();

const knowledges = ref<Knowledge[]>([]);
const loading = ref(false);

const knowledgeId = computed(() => Number(props.data.knowledge_id) || 0);
const selectedKnowledge = computed(() => knowledges.value.find((kb) => String(kb.id) === String(knowledgeId.value)));
const runnableKnowledges = computed(() => knowledges.value.filter(isKnowledgeRuntimeEnabled));
const knowledgeMissing = computed(() => Boolean(knowledgeId.value && !loading.value && !selectedKnowledge.value));
const knowledgeUnavailable = computed(() => Boolean(selectedKnowledge.value && !isKnowledgeRuntimeEnabled(selectedKnowledge.value)));
const queryVariable = computed(() => (props.data.query_variable as string) || '');
const outputVariable = computed(() => (props.data.output_variable as string) || 'knowledge_context');
const topK = computed(() => Number(props.data.top_k) || 5);
const bindingUnavailable = computed(() => knowledgeMissing.value || knowledgeUnavailable.value);
const runtimeContractRows = computed(() => [
  { label: '节点类型', value: '知识召回' },
  { label: '查询变量', value: queryVariable.value },
  { label: '输出变量', value: outputVariable.value },
  { label: '召回数量', value: `Top ${topK.value}` },
]);

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}

function openKnowledgeAsset() {
  if (!knowledgeId.value) return;
  router.push({ path: '/mindcore/library/knowledge', query: { id: String(knowledgeId.value) } });
}

function openKnowledgeLibrary() {
  router.push({ path: '/mindcore/library', query: { tab: 'knowledge' } });
}

function openRuntimeEvidence() {
  router.push({
    path: '/mindcore/runtime',
    query: {
      audit_source: 'knowledge',
      knowledge_id: knowledgeId.value ? String(knowledgeId.value) : undefined,
    },
  });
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
    <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-3">
      <div class="flex items-start justify-between gap-3">
        <div>
          <div class="text-sm font-medium text-slate-950">节点说明</div>
          <p class="mt-1 text-xs leading-5 text-slate-600">
            绑定知识库后，运行时会根据查询变量召回内容，并把召回上下文写入输出变量。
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
          <span
            class="rounded-full px-2 py-0.5 text-xs font-medium"
            :class="bindingUnavailable ? 'bg-destructive/10 text-destructive' : 'bg-emerald-50 text-emerald-700'"
          >
            {{ bindingUnavailable ? '不可运行' : selectedKnowledge ? '可运行' : '待选择' }}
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
      v-if="knowledgeMissing || knowledgeUnavailable"
      class="rounded-lg border border-destructive/25 bg-destructive/10 px-3 py-2 text-xs leading-5 text-destructive"
    >
      <div class="flex items-start gap-2">
        <AlertTriangle class="mt-0.5 size-3.5 shrink-0" />
        <div>
          <div class="font-medium">绑定知识库不可用</div>
          <p v-if="knowledgeMissing">
            知识库 #{{ knowledgeId }} 不存在或不属于当前租户，运行时无法召回内容。请重新选择知识库资产。
          </p>
          <p v-else>
            知识库「{{ selectedKnowledge?.name }}」未启用运行调用，工作流运行时无法召回内容。请启用知识库或重新选择。
          </p>
        </div>
      </div>
    </div>
    <div class="space-y-2">
      <div class="flex items-center justify-between gap-2">
        <Label class="text-sm font-medium">知识库资产</Label>
        <Button
          v-if="knowledgeId && !knowledgeMissing"
          variant="ghost"
          size="sm"
          class="h-7 gap-1 px-2 text-xs text-slate-500 hover:text-slate-950"
          @click="openKnowledgeAsset"
        >
          <ExternalLink class="size-3.5" />
          打开资产
        </Button>
        <Button
          v-else-if="knowledgeMissing"
          variant="ghost"
          size="sm"
          class="h-7 gap-1 px-2 text-xs text-slate-500 hover:text-slate-950"
          @click="openKnowledgeLibrary"
        >
          <ExternalLink class="size-3.5" />
          知识库
        </Button>
      </div>
      <Select :model-value="knowledgeId ? String(knowledgeId) : ''" @update:model-value="updateField('knowledge_id', Number($event))">
        <SelectTrigger class="w-full">
          <SelectValue :placeholder="loading ? '加载中...' : '选择知识库'" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-if="knowledgeId && !knowledges.some((kb) => String(kb.id) === String(knowledgeId))" :value="String(knowledgeId)">
            知识库 #{{ knowledgeId }}（已失效）
          </SelectItem>
          <SelectItem v-else-if="selectedKnowledge && !isKnowledgeRuntimeEnabled(selectedKnowledge)" :value="String(selectedKnowledge.id)">
            {{ selectedKnowledge.name }}（未启用）
          </SelectItem>
          <SelectItem v-for="kb in runnableKnowledges" :key="kb.id" :value="String(kb.id)">
            {{ kb.name }}
          </SelectItem>
          <SelectItem v-if="runnableKnowledges.length === 0 && !loading" value="__no_knowledges__" disabled>
            暂无可运行知识库
          </SelectItem>
        </SelectContent>
      </Select>
      <p v-if="knowledgeMissing || knowledgeUnavailable" class="text-xs leading-5 text-destructive">
        当前知识库不在可用资产列表中，请重新选择。
      </p>
      <p v-else-if="runnableKnowledges.length === 0 && !loading" class="text-xs leading-5 text-muted-foreground">
        先在知识库资产中创建并启用可召回内容，再回到这里绑定。
      </p>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">查询变量</Label>
      <WorkflowVariableInput
        :model-value="queryVariable"
        :options="contextVariables || []"
        binding-key="query_variable"
        placeholder="按 / 选择上游查询变量"
        @update:model-value="updateField('query_variable', $event)"
      />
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
