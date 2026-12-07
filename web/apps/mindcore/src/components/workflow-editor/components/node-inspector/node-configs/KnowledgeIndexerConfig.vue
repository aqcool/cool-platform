<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { AlertTriangle, ExternalLink } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@cool/ui/components/ui/select';
import { isKnowledgeRuntimeEnabled, ListKnowledges, type Knowledge } from '@cool/api/mindcore/v1/knowledge';
import WorkflowVariableInput from '@/components/workflow-editor/WorkflowVariableInput.vue';
import type { WorkflowContextVariable } from '@/components/workflow-editor/context-variables';

const props = defineProps<{ data: Record<string, unknown>; contextVariables?: WorkflowContextVariable[] }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();
const router = useRouter();

const knowledges = ref<Knowledge[]>([]);
const loading = ref(false);
const knowledgeId = computed(() => Number(props.data.knowledge_id) || 0);
const selectedKnowledge = computed(() => knowledges.value.find((kb) => String(kb.id) === String(knowledgeId.value)));
const runnableKnowledges = computed(() => knowledges.value.filter(isKnowledgeRuntimeEnabled));
const knowledgeMissing = computed(() => Boolean(knowledgeId.value && !loading.value && !selectedKnowledge.value));
const knowledgeUnavailable = computed(() => Boolean(selectedKnowledge.value && !isKnowledgeRuntimeEnabled(selectedKnowledge.value)));
const contentVar = computed(() => (props.data.content_variable as string) || '');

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
            将上游变量写入知识库后，内容会进入后续可召回资产；写入结果会作为节点输出继续传递。
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <Button variant="outline" size="sm" class="h-7 gap-1 bg-white px-2 text-xs" @click="openRuntimeEvidence">
            <ExternalLink class="size-3.5" />
            运行记录
          </Button>
          <span
            class="rounded-full px-2 py-0.5 text-xs font-medium"
            :class="knowledgeMissing || knowledgeUnavailable ? 'bg-destructive/10 text-destructive' : selectedKnowledge ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'"
          >
            {{ knowledgeMissing || knowledgeUnavailable ? '不可运行' : selectedKnowledge ? '可写入' : '待选择' }}
          </span>
        </div>
      </div>
      <div class="mt-3 grid gap-2 text-xs">
        <div class="flex items-center justify-between gap-3 rounded-md bg-white px-2.5 py-2 text-slate-600">
          <span class="shrink-0 text-slate-500">输入变量</span>
          <span class="truncate text-right font-medium text-slate-800">{{ contentVar }}</span>
        </div>
        <div class="flex items-center justify-between gap-3 rounded-md bg-white px-2.5 py-2 text-slate-600">
          <span class="shrink-0 text-slate-500">输出变量</span>
          <span class="truncate text-right font-medium text-slate-800">{{ (props.data.output_variable as string) || 'index_result' }}</span>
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
            知识库 #{{ knowledgeId }} 不存在或不属于当前租户，运行时无法写入内容。请重新选择知识库资产。
          </p>
          <p v-else>
            知识库「{{ selectedKnowledge?.name }}」未启用运行调用，工作流无法写入内容。请启用知识库或重新选择。
          </p>
        </div>
      </div>
    </div>
    <div class="space-y-2">
      <div class="flex items-center justify-between gap-2">
        <Label>知识库资产</Label>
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
      <Select :model-value="knowledgeId ? String(knowledgeId) : ''" @update:model-value="updateField('knowledge_id', Number($event) || 0)">
        <SelectTrigger class="w-full">
          <SelectValue :placeholder="loading ? '加载知识库...' : '选择知识库'" />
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
        先创建并启用知识库资产，工作流才能把内容写入长期可召回上下文。
      </p>
    </div>
    <div class="space-y-2">
      <Label>内容变量</Label>
      <WorkflowVariableInput
        :model-value="contentVar"
        :options="contextVariables || []"
        binding-key="content_variable"
        placeholder="按 / 选择上游内容变量"
        @update:model-value="updateField('content_variable', $event)"
      />
      <p class="text-xs leading-5 text-muted-foreground">读取该变量的文本内容并写入所选知识库。</p>
    </div>
    <div class="space-y-2">
      <Label>内容标题（可选）</Label>
      <WorkflowVariableInput
        :model-value="(props.data.item_title as string) || ''"
        :options="contextVariables || []"
        binding-key="item_title"
        mode="template"
        :multiline="false"
        placeholder="输入名称，或按 / 插入上游变量"
        @update:model-value="updateField('item_title', $event)"
      />
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input :model-value="(props.data.output_variable as string) || 'index_result'" @update:model-value="updateField('output_variable', $event)" />
      <p class="text-xs leading-5 text-muted-foreground">
        写入成功后输出 { item_id, chunk_count, knowledge_id, item_title }，同时把 item_id 写入运行上下文。
      </p>
    </div>
  </div>
</template>
