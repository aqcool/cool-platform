<script setup lang="ts">
import { computed } from 'vue';
import { Settings2, Trash2, X } from 'lucide-vue-next';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import type { WorkflowCanvasNode } from '../../types';
import StartConfig from './node-configs/StartConfig.vue';
import LLMConfig from './node-configs/LLMConfig.vue';
import KnowledgeConfig from './node-configs/KnowledgeConfig.vue';
import EndConfig from './node-configs/EndConfig.vue';
import ConditionConfig from './node-configs/ConditionConfig.vue';
import CodeConfig from './node-configs/CodeConfig.vue';
import HttpConfig from './node-configs/HttpConfig.vue';
import VariableAssignConfig from './node-configs/VariableAssignConfig.vue';
import LoopConfig from './node-configs/LoopConfig.vue';
import PluginConfig from './node-configs/PluginConfig.vue';
import KnowledgeIndexerConfig from './node-configs/KnowledgeIndexerConfig.vue';
import KnowledgeDeleterConfig from './node-configs/KnowledgeDeleterConfig.vue';
import BatchConfig from './node-configs/BatchConfig.vue';
import ConversationNodeConfig from './node-configs/ConversationNodeConfig.vue';
import SubWorkflowConfig from './node-configs/SubWorkflowConfig.vue';
import QuestionClassifierConfig from './node-configs/QuestionClassifierConfig.vue';
import QuestionConfig from './node-configs/QuestionConfig.vue';
import DatabaseConfig from './node-configs/DatabaseConfig.vue';
import TextProcessorConfig from './node-configs/TextProcessorConfig.vue';
import JsonNodeConfig from './node-configs/JsonNodeConfig.vue';
import VariableAggregatorConfig from './node-configs/VariableAggregatorConfig.vue';
import InputNodeConfig from './node-configs/InputNodeConfig.vue';
import OutputNodeConfig from './node-configs/OutputNodeConfig.vue';
import ControlFlowConfig from './node-configs/ControlFlowConfig.vue';
import CommentConfig from './node-configs/CommentConfig.vue';

const props = defineProps<{
  node: WorkflowCanvasNode | null;
}>();

const emit = defineEmits<{
  updateNode: [id: string, patch: Record<string, unknown>];
  deleteNode: [id: string];
  close: [];
}>();

const nodeType = computed(() => props.node?.data.runtime_type);
const nodeTitle = computed(() => props.node?.data.title || '');
const nodeDescription = computed(() => props.node?.data.description || '配置节点输入、输出与运行参数');
const outputVariable = computed(() => {
  const data = props.node?.data;
  if (!data) return '';
  if (data.runtime_type === 'start') return String(data.input_variable || 'query');
  if (data.runtime_type === 'knowledge_retrieval') return String(data.output_variable || 'knowledge_context');
  if (data.runtime_type === 'llm') return String(data.output_variable || 'answer');
  if (data.runtime_type === 'end') return String(data.output_variable || 'answer');
  if (data.runtime_type === 'http') return String(data.output_variable || 'response');
  if (data.runtime_type === 'condition') return 'branch';
  if (data.runtime_type === 'question_classifier') return String(data.output_variable || 'classification');
  if (data.runtime_type === 'database') return String(data.output_variable || 'database_result');
  if (data.runtime_type === 'output') return 'workflow_output';
  return String(data.output_variable || 'output');
});
const inputSummary = computed(() => {
  const data = props.node?.data;
  if (!data) return '未配置输入';
  if (data.runtime_type === 'start') return '用户输入';
  if (data.runtime_type === 'llm') return String(data.user_prompt_template || '未配置输入');
  if (data.runtime_type === 'knowledge_retrieval') return String(data.query_variable || 'query');
  if (data.runtime_type === 'http') return String(data.url || '未配置 URL');
  if (data.runtime_type === 'condition') return `${((data.conditions as unknown[]) || []).length} 个条件`;
  return '来自上游节点';
});

function updateField(key: string, value: string | number) {
  if (!props.node) return;
  emit('updateNode', props.node.id, { [key]: value });
}

function updateConfig(data: Record<string, unknown>) {
  if (!props.node) return;
  emit('updateNode', props.node.id, data);
}
</script>

<template>
  <div class="flex h-full flex-col bg-background">
    <!-- 头部 -->
    <div class="border-b border-border px-4 py-3">
      <div class="flex items-start justify-between gap-3">
        <div class="flex min-w-0 items-start gap-2">
          <div class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border bg-muted/40">
            <Settings2 class="h-4 w-4 text-muted-foreground" />
          </div>
          <div class="min-w-0">
            <h2 class="truncate text-sm font-semibold text-foreground">{{ nodeTitle }}</h2>
            <p class="mt-1 line-clamp-2 text-xs leading-5 text-muted-foreground">{{ nodeDescription }}</p>
          </div>
        </div>
        <div class="flex items-center gap-1">
          <Button 
            variant="ghost" 
            size="icon" 
            class="h-7 w-7 text-destructive hover:bg-destructive/10 hover:text-destructive"
            @click="emit('deleteNode', node?.id || '')"
          >
            <Trash2 class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" class="h-7 w-7 text-muted-foreground hover:text-foreground" @click="emit('close')">
            <X class="h-4 w-4" />
          </Button>
        </div>
      </div>
      <div v-if="node" class="mt-3 flex flex-wrap items-center gap-2">
        <Badge variant="outline" class="rounded-md font-mono text-[11px]">{{ nodeType }}</Badge>
        <Badge variant="secondary" class="rounded-md text-[11px]">id: {{ node.id }}</Badge>
      </div>
    </div>

    <!-- 内容区 -->
    <div v-if="!node" class="flex flex-1 items-center justify-center px-6 text-center text-sm text-slate-500">
      选择一个节点后在这里编辑配置
    </div>

    <div v-else class="flex-1 overflow-y-auto p-4">
      <div class="mb-4 grid grid-cols-2 gap-2">
        <div class="rounded-lg border border-border bg-card px-3 py-2">
          <div class="text-[11px] font-medium text-muted-foreground">输入</div>
          <div class="mt-1 truncate text-xs text-foreground">{{ inputSummary }}</div>
        </div>
        <div class="rounded-lg border border-border bg-card px-3 py-2">
          <div class="text-[11px] font-medium text-muted-foreground">输出</div>
          <div class="mt-1 truncate font-mono text-xs text-foreground">{{ outputVariable }}</div>
        </div>
      </div>
      <!-- 通用字段 -->
      <section class="mb-4 rounded-xl border border-border bg-card p-3">
        <div class="mb-3 text-xs font-semibold text-foreground">基础信息</div>
        <div class="space-y-3">
        <div class="space-y-2">
          <label class="text-xs font-medium text-muted-foreground">标题</label>
          <Input :model-value="node.data.title" @update:model-value="updateField('title', $event)" />
        </div>

        <div class="space-y-2">
          <label class="text-xs font-medium text-muted-foreground">描述</label>
          <Textarea 
            :model-value="node.data.description || ''" 
            placeholder="节点描述..."
            class="min-h-[60px]"
            @update:model-value="updateField('description', $event)" 
          />
        </div>
        </div>
      </section>

      <!-- 节点类型特定配置 -->
      <section class="rounded-xl border border-border bg-card p-3">
        <div class="mb-3 text-xs font-semibold text-foreground">节点配置</div>
        <div class="space-y-4">
        <StartConfig v-if="nodeType === 'start'" :data="node.data" @update="updateConfig" />
        <LLMConfig v-else-if="nodeType === 'llm'" :data="node.data" @update="updateConfig" />
        <KnowledgeConfig v-else-if="nodeType === 'knowledge_retrieval'" :data="node.data" @update="updateConfig" />
        <EndConfig v-else-if="nodeType === 'end'" :data="node.data" @update="updateConfig" />
        <ConditionConfig v-else-if="nodeType === 'condition'" :data="node.data" @update="updateConfig" />
        <CodeConfig v-else-if="nodeType === 'code'" :data="node.data" @update="updateConfig" />
        <HttpConfig v-else-if="nodeType === 'http'" :data="node.data" @update="updateConfig" />
        <VariableAssignConfig v-else-if="nodeType === 'variable_assign'" :data="node.data" @update="updateConfig" />
        <LoopConfig v-else-if="nodeType === 'loop'" :data="node.data" @update="updateConfig" />
        <PluginConfig v-else-if="nodeType === 'plugin'" :data="node.data" @update="updateConfig" />
        <KnowledgeIndexerConfig v-else-if="nodeType === 'knowledge_indexer'" :data="node.data" @update="updateConfig" />
        <KnowledgeDeleterConfig v-else-if="nodeType === 'knowledge_deleter'" :data="node.data" @update="updateConfig" />
        <BatchConfig v-else-if="nodeType === 'batch'" :data="node.data" @update="updateConfig" />
        <SubWorkflowConfig v-else-if="nodeType === 'sub_workflow'" :data="node.data" @update="updateConfig" />
        <ConversationNodeConfig v-else-if="nodeType === 'create_conversation'" mode="create" :data="node.data" @update="updateConfig" />
        <ConversationNodeConfig v-else-if="nodeType === 'conversation_history'" mode="history" :data="node.data" @update="updateConfig" />
        <ConversationNodeConfig v-else-if="nodeType === 'clear_conversation_history'" mode="clear" :data="node.data" @update="updateConfig" />
        <ConversationNodeConfig v-else-if="nodeType === 'create_message'" mode="message" :data="node.data" @update="updateConfig" />
        <QuestionClassifierConfig v-else-if="nodeType === 'question_classifier'" :data="node.data" @update="updateConfig" />
        <QuestionConfig v-else-if="nodeType === 'question'" :data="node.data" @update="updateConfig" />
        <InputNodeConfig v-else-if="nodeType === 'input'" :data="node.data" @update="updateConfig" />
        <OutputNodeConfig v-else-if="nodeType === 'output'" :data="node.data" @update="updateConfig" />
        <TextProcessorConfig v-else-if="nodeType === 'text_processor'" :data="node.data" @update="updateConfig" />
        <JsonNodeConfig v-else-if="nodeType === 'json_stringify'" mode="stringify" :data="node.data" @update="updateConfig" />
        <JsonNodeConfig v-else-if="nodeType === 'json_parser'" mode="parse" :data="node.data" @update="updateConfig" />
        <VariableAggregatorConfig v-else-if="nodeType === 'variable_aggregator'" :data="node.data" @update="updateConfig" />
        <DatabaseConfig v-else-if="nodeType === 'database'" :data="node.data" @update="updateConfig" />
        <ControlFlowConfig v-else-if="nodeType === 'break'" kind="break" :data="node.data" @update="updateConfig" />
        <ControlFlowConfig v-else-if="nodeType === 'continue'" kind="continue" :data="node.data" @update="updateConfig" />
        <CommentConfig v-else-if="nodeType === 'comment'" :data="node.data" @update="updateConfig" />
        <div v-else-if="nodeType === 'variable' || nodeType === 'set_variable'" class="rounded-lg border border-border bg-muted/40 p-4 text-sm text-muted-foreground">
          该类型为画布占位节点，不会参与执行。请改用「变量赋值」或「开始」节点。
        </div>

        <div v-else class="rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm text-amber-700">
          该节点类型的配置表单尚未实现
        </div>
        </div>
      </section>
    </div>
  </div>
</template>
