<script setup lang="ts">
import { computed, nextTick, shallowRef, watch } from 'vue';
import { toast } from 'vue-sonner';
import { 
  Bot, 
  Database as DbIcon,
  Flag, 
  MoreHorizontal, 
  Play, 
  PlayCircle,
  GitBranch,
  Code2,
  Globe,
  Variable,
  Repeat,
  FileText,
  Filter,
  Layers,
  Type,
  Braces,
  Calendar,
  Calculator,
  Hash,
  Link,
  Mail,
  MessageSquare,
  Image,
  Music,
  Video,
  Timer,
  Dice1,
  ToggleLeft,
  BookOpen,
  Square,
  Puzzle,
  Workflow,
  SkipForward,
  CornerDownRight,
  MessageCircleQuestion,
  LogIn,
  LogOut,
  Combine,
  ListOrdered,
  MessagesSquare,
} from 'lucide-vue-next';
import { Handle, Position } from '@vue-flow/core';
import { Node, NodeContent, NodeHeader, NodeTitle } from '@/components/ai-elements/node';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import type { WorkflowCanvasData, WorkflowCanvasNode } from './types';
import { useWorkflowStore } from './stores/workflow';

const props = defineProps<{
  id: string;
  data: WorkflowCanvasData;
  selected?: boolean;
}>();

const store = useWorkflowStore();
const isEditingComment = shallowRef(false);
const commentTextareaRef = shallowRef<HTMLTextAreaElement | null>(null);
const commentContent = shallowRef(String(props.data.content || ''));
const showNodeMenu = shallowRef(false);

// 当 Vue Flow 选中/取消节点时，同步到 store
watch(() => props.selected, (isSelected) => {
  if (isSelected) {
    store.selectNode(props.id);
  } else if (store.selectedNode?.id === props.id) {
    store.selectNode(null);
  }
  if (!isSelected) {
    isEditingComment.value = false;
  }
});

watch(() => props.data.content, (content) => {
  commentContent.value = String(content || '');
});

const iconComponent = computed(() => {
  const typeMap: Record<string, any> = {
    start: PlayCircle,
    llm: Bot,
    knowledge_retrieval: BookOpen,
    end: Square,
    condition: GitBranch,
    code: Code2,
    http: Globe,
    variable_assign: Variable,
    loop: Repeat,
    template: FileText,
    question_classifier: Filter,
    iteration: Layers,
    text_processor: Type,
    json_processor: Braces,
    date_time: Calendar,
    calculator: Calculator,
    aggregator: Layers,
    database: DbIcon,
    webhook: Link,
    email: Mail,
    dingtalk: MessageSquare,
    feishu: MessageSquare,
    image_processor: Image,
    audio_processor: Music,
    video_processor: Video,
    timer: Timer,
    random: Dice1,
    counter: Hash,
    switch: ToggleLeft,
    plugin: Puzzle,
    sub_workflow: Workflow,
    batch: ListOrdered,
    break: SkipForward,
    continue: CornerDownRight,
    question: MessageCircleQuestion,
    input: LogIn,
    output: LogOut,
    variable_aggregator: Combine,
    json_stringify: Braces,
    json_parser: Braces,
    knowledge_indexer: BookOpen,
    knowledge_deleter: BookOpen,
    create_conversation: MessagesSquare,
    conversation_history: MessagesSquare,
    clear_conversation_history: MessagesSquare,
    create_message: MessagesSquare,
  };
  return typeMap[props.data.runtime_type] || Bot;
});

const toneClass = computed(() => {
  const toneMap: Record<string, string> = {
    start: 'bg-emerald-500 text-white',
    llm: 'bg-blue-500 text-white',
    knowledge_retrieval: 'bg-amber-500 text-white',
    end: 'bg-slate-500 text-white',
    condition: 'bg-purple-500 text-white',
    code: 'bg-orange-500 text-white',
    http: 'bg-cyan-500 text-white',
    variable_assign: 'bg-indigo-500 text-white',
    loop: 'bg-pink-500 text-white',
    template: 'bg-teal-500 text-white',
    question_classifier: 'bg-violet-500 text-white',
    iteration: 'bg-fuchsia-500 text-white',
    text_processor: 'bg-cyan-500 text-white',
    json_processor: 'bg-sky-500 text-white',
    date_time: 'bg-blue-500 text-white',
    calculator: 'bg-emerald-500 text-white',
    aggregator: 'bg-lime-500 text-white',
    database: 'bg-yellow-500 text-white',
    webhook: 'bg-rose-500 text-white',
    email: 'bg-indigo-500 text-white',
    dingtalk: 'bg-blue-500 text-white',
    feishu: 'bg-cyan-500 text-white',
    image_processor: 'bg-pink-500 text-white',
    audio_processor: 'bg-purple-500 text-white',
    video_processor: 'bg-violet-500 text-white',
    timer: 'bg-amber-500 text-white',
    random: 'bg-green-500 text-white',
    counter: 'bg-teal-500 text-white',
    switch: 'bg-slate-500 text-white',
  };
  return toneMap[props.data.runtime_type] || 'bg-indigo-500 text-white';
});

const outputVariable = computed(() => {
  const data = props.data;
  if (data.runtime_type === 'start') return String(data.input_variable || 'query');
  if (data.runtime_type === 'knowledge_retrieval') return String(data.output_variable || 'knowledge_context');
  if (data.runtime_type === 'llm') return String(data.output_variable || 'answer');
  if (data.runtime_type === 'end') return String(data.output_variable || 'answer');
  if (data.runtime_type === 'code') return 'result';
  if (data.runtime_type === 'http') return String(data.output_variable || 'response');
  if (data.runtime_type === 'condition') return 'branch';
  if (data.runtime_type === 'database') return String(data.output_variable || 'result');
  if (data.runtime_type === 'email' || data.runtime_type === 'dingtalk' || data.runtime_type === 'feishu') return 'sent';
  return String(data.output_variable || 'output');
});

const outputType = computed(() => {
  const typeMap: Record<string, string> = {
    start: 'string',
    llm: 'string',
    knowledge_retrieval: 'array',
    end: 'any',
    condition: 'boolean',
    code: 'any',
    http: 'object',
    variable_assign: 'any',
    loop: 'array',
    template: 'string',
    question_classifier: 'string',
    iteration: 'array',
    text_processor: 'string',
    json_processor: 'object',
    date_time: 'string',
    calculator: 'number',
    aggregator: 'object',
    database: 'array',
    webhook: 'object',
    email: 'boolean',
    dingtalk: 'boolean',
    feishu: 'boolean',
    image_processor: 'string',
    audio_processor: 'string',
    video_processor: 'string',
    timer: 'null',
    random: 'number',
    counter: 'number',
    switch: 'boolean',
  };
  return typeMap[props.data.runtime_type] || 'any';
});

const metaRows = computed(() => {
  const data = props.data;
  
  switch (data.runtime_type) {
    case 'knowledge_retrieval':
      return [
        ['知识库', data.knowledge_id ? String(data.knowledge_id) : '未配置'],
        ['Top K', String(data.top_k || 5)],
      ];
    case 'llm':
      return [
        ['模型', String(data.model || '默认模型')],
        ['温度', String(data.temperature || 0.7)],
      ];
    case 'end':
      return [
        ['输出', String(data.output_variable || 'answer')],
      ];
    case 'condition':
      const conditions = (data.conditions as any[]) || [];
      return [
        ['条件数', String(conditions.length)],
        ['默认', String(data.default_branch || 'else')],
      ];
    case 'code':
      return [
        ['语言', String(data.language || 'javascript')],
        ['输出', ((data.output_variables as string[]) || []).join(', ') || 'result'],
      ];
    case 'http':
      return [
        ['方法', String(data.method || 'GET')],
        ['URL', String(data.url || '未配置')],
      ];
    case 'loop':
      return [
        ['类型', String(data.loop_type || 'for')],
        ['次数', String(data.iterations || 0)],
      ];
    case 'variable_assign':
      const assignments = (data.assignments as any[]) || [];
      return [
        ['赋值数', String(assignments.length)],
      ];
    case 'template':
      return [
        ['输入', String(data.input_variable || '')],
        ['输出', String(data.output_variable || '')],
      ];
    case 'question_classifier':
      const classes = (data.classes as any[]) || [];
      return [
        ['分类数', String(classes.length)],
        ['默认', String(data.default_class || 'else')],
      ];
    case 'iteration':
      return [
        ['列表', String(data.items_variable || '未配置')],
        ['变量', String(data.iterator_variable || 'item')],
      ];
    case 'text_processor':
      return [
        ['操作', String(data.operation || 'concat')],
        ['输出', String(data.output_variable || '')],
      ];
    case 'json_processor':
      return [
        ['操作', String(data.operation || 'parse')],
        ['输出', String(data.output_variable || '')],
      ];
    case 'date_time':
      return [
        ['操作', String(data.operation || 'format')],
        ['格式', String(data.format || 'YYYY-MM-DD')],
      ];
    case 'calculator':
      return [
        ['表达式', String(data.expression || '未配置')],
        ['输出', String(data.output_variable || '')],
      ];
    case 'aggregator':
      const vars = (data.variables as any[]) || [];
      return [
        ['变量数', String(vars.length)],
        ['输出', String(data.output_variable || '')],
      ];
    case 'database':
      return [
        ['操作', String(data.operation || 'query')],
        ['输出', String(data.output_variable || '')],
      ];
    case 'webhook':
      return [
        ['路径', String(data.path || '未配置')],
        ['方法', String(data.method || 'POST')],
      ];
    case 'email':
      return [
        ['收件人', String(data.to || '未配置')],
        ['主题', String(data.subject || '')],
      ];
    case 'dingtalk':
    case 'feishu':
      return [
        ['Webhook', data.webhook_url ? '已配置' : '未配置'],
      ];
    case 'image_processor':
    case 'audio_processor':
    case 'video_processor':
      return [
        ['操作', String(data.operation || '')],
        ['输出', String(data.output_variable || '')],
      ];
    case 'timer':
      return [
        ['延迟', `${data.delay || 0} ${data.unit || 'seconds'}`],
      ];
    case 'random':
      return [
        ['范围', `${data.min ?? 0} - ${data.max ?? 100}`],
        ['输出', String(data.output_variable || '')],
      ];
    case 'counter':
      return [
        ['初始值', String(data.initial_value ?? 0)],
        ['步长', String(data.step ?? 1)],
      ];
    case 'switch':
      return [
        ['初始状态', data.initial_state ? '开' : '关'],
      ];
    default:
      return [
        ['类型', outputType.value],
      ];
  }
});

const isCommentNode = computed(() => props.data.runtime_type === 'comment');
const isNodeSelected = computed(() => Boolean(props.selected || store.selectedNodeId === props.id));
const showNodeActions = computed(() => !['start', 'end', 'comment'].includes(props.data.runtime_type));
const hasTargetHandle = computed(() => props.data.runtime_type !== 'start' && !isCommentNode.value);
const hasSourceHandle = computed(() => props.data.runtime_type !== 'end' && !isCommentNode.value);

// Condition 分支列表（每个分支对应一个 source handle）
const conditionBranches = computed(() => {
  if (props.data.runtime_type !== 'condition') return [];
  const conditions = (props.data.conditions as Array<{ id: string; name: string }>) || [];
  const defaultBranch = String(props.data.default_branch || 'else');
  const branches = conditions.map((c) => ({ id: c.name, label: c.name }));
  branches.push({ id: defaultBranch, label: defaultBranch });
  return branches;
});

const subgraphBranches = computed(() => {
  if (props.data.runtime_type === 'loop' || props.data.runtime_type === 'batch') {
    return [
      { id: 'body', label: props.data.runtime_type === 'batch' ? '批处理体' : '循环体' },
      { id: 'done', label: '完成' },
    ];
  }
  return [];
});

const questionClassifierBranches = computed(() => {
  if (props.data.runtime_type !== 'question_classifier') return [];
  const classes = (props.data.classes as Array<{ name: string }>) || [];
  const defaultClass = String(props.data.default_class || 'else');
  const branches = classes
    .map((c) => c.name)
    .filter(Boolean)
    .map((name) => ({ id: name, label: name }));
  if (!branches.some((b) => b.id === defaultClass)) {
    branches.push({ id: defaultClass, label: defaultClass });
  }
  return branches;
});

const branchHandles = computed(() => {
  if (props.data.runtime_type === 'condition') return conditionBranches.value;
  if (props.data.runtime_type === 'question_classifier') return questionClassifierBranches.value;
  return subgraphBranches.value;
});

// condition / loop 多出口
const useCustomHandles = computed(() => branchHandles.value.length > 0);

async function startCommentEditing() {
  isEditingComment.value = true;
  await nextTick();
  commentTextareaRef.value?.focus();
}

function stopCommentEditing() {
  isEditingComment.value = false;
}

function updateCommentContent(event: Event) {
  const target = event.target as HTMLTextAreaElement | null;
  commentContent.value = target?.value || '';
  store.updateNode(props.id, {
    data: {
      ...props.data,
      content: commentContent.value,
    },
  });
}

function selectCurrentNode() {
  store.selectNode(props.id);
}

function handleTestNode() {
  selectCurrentNode();
  window.dispatchEvent(new CustomEvent('workflow:test-node', {
    detail: { nodeId: props.id },
  }));
  toast.info(`已打开「${props.data.title || props.id}」试运行`);
}

function handleRenameNode() {
  selectCurrentNode();
  showNodeMenu.value = false;
  const nextTitle = window.prompt('重命名节点', props.data.title || '');
  if (!nextTitle?.trim()) return;
  store.updateNode(props.id, {
    data: {
      ...props.data,
      title: nextTitle.trim(),
    },
  });
}

function handleDuplicateNode() {
  selectCurrentNode();
  showNodeMenu.value = false;
  const source = store.nodes.find((node) => node.id === props.id);
  if (!source) return;
  const nodeId = `node-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`;
  const duplicatedNode: WorkflowCanvasNode = {
    ...source,
    id: nodeId,
    selected: false,
    position: {
      x: source.position.x + 56,
      y: source.position.y + 56,
    },
    data: {
      ...source.data,
      title: `${source.data.title || '节点'} 副本`,
      position: {
        x: source.position.x + 56,
        y: source.position.y + 56,
      },
    },
  };
  store.addNode(duplicatedNode);
  store.selectNode(nodeId);
}

function handleDeleteNode() {
  selectCurrentNode();
  showNodeMenu.value = false;
  const title = props.data.title || '该节点';
  if (!window.confirm(`确定要删除「${title}」吗？`)) return;
  store.removeNode(props.id);
}
</script>

<template>
  <div
    v-if="isCommentNode"
    :class="[
      'workflow-comment-node',
      isNodeSelected ? 'workflow-comment-node-selected' : '',
    ]"
    @click.stop="selectCurrentNode"
    @dblclick.stop="startCommentEditing"
  >
    <textarea
      v-if="isEditingComment"
      ref="commentTextareaRef"
      class="workflow-comment-textarea nodrag nowheel"
      :value="commentContent"
      placeholder="输入要添加的注释..."
      aria-label="注释内容"
      @input="updateCommentContent"
      @blur="stopCommentEditing"
      @keydown.esc.stop.prevent="stopCommentEditing"
      @pointerdown.stop
      @wheel.stop
    />
    <div
      v-else
      class="workflow-comment-preview"
      :class="{ 'workflow-comment-preview-empty': !commentContent }"
    >
      {{ commentContent || '输入要添加的注释...' }}
    </div>
  </div>
  <div
    v-else
    class="workflow-node-shell"
    @click.stop="selectCurrentNode"
  >
    <Node
      :handles="useCustomHandles ? { target: hasTargetHandle, source: false } : { target: hasTargetHandle, source: hasSourceHandle }"
      :class="[
        'workflow-node w-[430px] overflow-hidden rounded-xl border bg-white transition-all',
        isNodeSelected ? 'border-indigo-400 shadow-[0_18px_45px_rgba(79,70,229,0.18)] ring-2 ring-indigo-300/30' : 'border-slate-200 shadow-[0_12px_34px_rgba(15,23,42,0.08)]',
      ]"
    >
      <!-- Condition / Loop 多分支 source handles -->
      <template v-if="useCustomHandles">
        <Handle
          v-for="(branch, index) in branchHandles"
          :key="branch.id"
          :id="branch.id"
          type="source"
          :position="Position.Right"
          :style="{ top: `${60 + index * 28}px` }"
        />
      </template>
      <NodeHeader class="flex flex-row items-center justify-between gap-3 border-b-0 bg-gradient-to-b from-slate-50 to-white px-4 py-4">
        <div class="flex items-center gap-2 min-w-0">
          <div :class="['flex h-8 w-8 shrink-0 items-center justify-center rounded-lg shadow-sm', toneClass]">
            <component :is="iconComponent" class="h-4 w-4" />
          </div>
          <NodeTitle class="truncate text-lg font-semibold text-slate-800">{{ data.title }}</NodeTitle>
        </div>
        <div v-if="showNodeActions" class="nodrag nowheel flex items-center gap-1 text-slate-500" @click.stop @pointerdown.stop>
          <Tooltip>
            <TooltipTrigger as-child>
              <button
                type="button"
                class="workflow-node-action"
                aria-label="测试该节点"
                @click.stop="handleTestNode"
              >
                <Play class="h-4 w-4 fill-current" />
              </button>
            </TooltipTrigger>
            <TooltipContent side="top">测试该节点</TooltipContent>
          </Tooltip>
          <DropdownMenu v-model:open="showNodeMenu">
            <DropdownMenuTrigger as-child>
              <button
                type="button"
                class="workflow-node-action workflow-node-menu-trigger"
                title="更多操作"
                aria-label="更多操作"
                @click.stop
              >
                <MoreHorizontal class="h-5 w-5" />
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent
              align="end"
              side="bottom"
              :side-offset="8"
              class="w-48 rounded-xl border-border bg-background p-1 shadow-lg"
              @click.stop
            >
              <DropdownMenuItem class="workflow-node-menu-item" @click="handleRenameNode">
                重命名
              </DropdownMenuItem>
              <DropdownMenuItem class="workflow-node-menu-item" @click="handleDuplicateNode">
                创建副本
              </DropdownMenuItem>
              <DropdownMenuItem class="workflow-node-menu-item text-destructive focus:text-destructive" @click="handleDeleteNode">
                删除
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </NodeHeader>
      <NodeContent class="space-y-3 px-4 pb-4 pt-0">
        <div class="flex items-center gap-2 text-sm">
          <span class="w-14 shrink-0 text-slate-400">{{ data.runtime_type === 'start' ? '输入' : '输出' }}</span>
          <span class="rounded-md bg-slate-100 px-2 py-1 font-mono text-xs text-slate-500">{{ outputType }}</span>
          <span
            :class="[
              'rounded-md px-2 py-1 font-mono text-xs',
              data.runtime_type === 'end' ? 'bg-orange-50 text-orange-600' : 'bg-slate-100 text-slate-600',
            ]"
          >
            {{ outputVariable }}
          </span>
        </div>
        <div
          v-for="row in metaRows"
          :key="row[0]"
          class="flex min-w-0 items-center gap-2 text-sm"
        >
          <span class="w-14 shrink-0 text-slate-400">{{ row[0] }}</span>
          <span class="truncate text-slate-500">{{ row[1] }}</span>
        </div>
        <!-- 多分支出口说明 -->
        <div v-if="useCustomHandles && branchHandles.length > 0" class="mt-2 space-y-1">
          <div
            v-for="branch in branchHandles"
            :key="branch.id"
            class="flex items-center justify-end gap-2 text-xs"
          >
            <span
              :class="[
                'rounded px-1.5 py-0.5',
                ['loop', 'batch'].includes(String(data.runtime_type))
                  ? 'bg-pink-50 text-pink-600'
                  : 'bg-purple-50 text-purple-600',
              ]"
            >{{ branch.label }}</span>
            <span class="text-slate-300">→</span>
          </div>
        </div>
      </NodeContent>
    </Node>
  </div>
</template>

<style scoped>
:deep(.vue-flow__handle) {
  width: 10px;
  height: 10px;
  border: 2px solid #fff;
  background: #6366f1;
  box-shadow: 0 0 0 1px rgba(99, 102, 241, 0.35);
  transition: box-shadow 0.2s;
}

:deep(.vue-flow__handle:hover) {
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.2);
}

:deep(.vue-flow__edge-path) {
  transition: stroke 0.2s, stroke-width 0.2s;
}

:deep(.vue-flow__edge.selected .vue-flow__edge-path),
:deep(.vue-flow__edge:focus .vue-flow__edge-path) {
  stroke: #4f46e5;
  stroke-width: 3;
}

.workflow-node-action {
  display: inline-flex;
  width: 34px;
  height: 34px;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: #334155;
  transition: background-color 0.16s ease, color 0.16s ease, box-shadow 0.16s ease;
}

.workflow-node-action:hover {
  background: #eef0ff;
  color: #4f46e5;
}

.workflow-node-action:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.18);
}

.workflow-node-menu-trigger[data-state='open'] {
  background: #eef0ff;
  color: #4f46e5;
}

.workflow-node-menu-item {
  min-height: 40px;
  border-radius: 9px;
  padding: 8px 12px;
  font-size: 14px;
  color: var(--foreground);
}

.workflow-comment-node {
  width: 480px;
  height: 304px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--card);
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.05);
  transition: border-color 0.16s ease, box-shadow 0.16s ease, background-color 0.16s ease;
}

.workflow-comment-node:hover {
  border-color: color-mix(in oklab, var(--muted-foreground) 32%, var(--border));
  background: color-mix(in oklab, var(--muted) 36%, var(--card));
}

.workflow-comment-node-selected {
  border-color: #f97316;
  background: #fff7ed;
  box-shadow: 0 0 0 3px rgba(249, 115, 22, 0.16), 0 12px 30px rgba(15, 23, 42, 0.08);
}

.workflow-comment-preview {
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  color: var(--foreground);
  font-size: 22px;
  font-weight: 500;
  line-height: 1.55;
  letter-spacing: 0;
  white-space: pre-wrap;
  word-break: break-word;
}

.workflow-comment-preview-empty {
  color: color-mix(in oklab, var(--muted-foreground) 58%, transparent);
}

.workflow-comment-textarea {
  width: 100%;
  height: 100%;
  resize: none;
  border: 0;
  outline: none;
  background: transparent;
  padding: 18px 20px;
  color: var(--foreground);
  font-size: 22px;
  font-weight: 500;
  line-height: 1.55;
  letter-spacing: 0;
}

.workflow-comment-textarea::placeholder {
  color: color-mix(in oklab, var(--muted-foreground) 58%, transparent);
}
</style>
