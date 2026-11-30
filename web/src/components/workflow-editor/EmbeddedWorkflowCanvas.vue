<script setup lang="ts">
import { computed, markRaw, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue';
import type { Connection } from '@vue-flow/core';
import { toast } from 'vue-sonner';
import {
  ChevronDown,
  LayoutGrid,
  Map,
  Maximize2,
  Minus,
  Mouse,
  Plus,
  Search,
  StickyNote,
  Touchpad,
  X,
} from 'lucide-vue-next';
import { Canvas } from '@/components/ai-elements/canvas';
import { Button } from '@/components/ui/button';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import {
  CreateWorkflow,
  GetWorkflow,
  SaveWorkflow,
} from '@/api/mindcore/v1/workflow';
import NodeInspector from '@/components/workflow-editor/components/node-inspector/NodeInspector.vue';
import WorkflowNode from '@/components/workflow-editor/WorkflowNode.vue';
import { NODE_REGISTRY } from '@/components/workflow-editor/registry';
import { useCanvasControls } from '@/components/workflow-editor/composables/useCanvasControls';
import { useWorkflowState } from '@/components/workflow-editor/composables/useWorkflowState';
import { useWorkflowStore } from '@/components/workflow-editor/stores/workflow';
import {
  createDefaultWorkflowDefinition,
  flowToDefinition,
  parseWorkflowDefinition,
  validateWorkflowDefinition,
} from '@/components/workflow-editor/definition';
import type {
  RuntimeNodeType,
  WorkflowCanvasEdge,
  WorkflowCanvasNode,
  WorkflowDefinition,
} from '@/components/workflow-editor/types';

const props = withDefaults(
  defineProps<{
    workflowId?: string;
    /** 无 workflowId 时用于自动创建工作流 */
    createName?: string;
    autoCreate?: boolean;
  }>(),
  {
    workflowId: '',
    createName: '多 Agent 编排',
    autoCreate: true,
  },
);

const emit = defineEmits<{
  'update:workflowId': [value: string];
}>();

const FLOW_ID = 'embedded-workflow-canvas';
const workflowState = useWorkflowState();
const workflowStore = useWorkflowStore();
const vueFlowInstance = ref<any>(null);
const { zoom, zoomIn, zoomOut, zoomReset, fitView } = useCanvasControls(vueFlowInstance);

const loading = shallowRef(false);
const saving = shallowRef(false);
const localWorkflowId = ref(props.workflowId);
const lastSavedDefinition = shallowRef('');
const zoomDropdownOpen = shallowRef(false);
const showPanModePopover = shallowRef(false);
const showNodePalette = shallowRef(false);
const nodeSearchKeyword = shallowRef('');
const draggingNodeType = shallowRef<RuntimeNodeType | null>(null);

const PAN_MODE_KEY = 'workflow-pan-mode';
const panMode = shallowRef<'mouse' | 'pad'>(
  (localStorage.getItem(PAN_MODE_KEY) as 'mouse' | 'pad') || 'mouse',
);
const isPanOnDrag = computed(() => panMode.value === 'mouse');
const isPanOnScroll = computed(() => panMode.value === 'pad');
const isZoomOnScroll = computed(() => panMode.value === 'mouse');

const MINIMAP_VISIBLE_KEY = 'workflow-minimap-visible';
const showMinimap = shallowRef(localStorage.getItem(MINIMAP_VISIBLE_KEY) !== 'false');

const nodeTypes = {
  workflowNode: markRaw(WorkflowNode),
};

const nodes = computed<WorkflowCanvasNode[]>({
  get: () => workflowStore.nodes as WorkflowCanvasNode[],
  set: (val) => {
    workflowStore.nodes = val as typeof workflowStore.nodes;
  },
});
const edges = computed({
  get: () => workflowStore.edges as WorkflowCanvasEdge[],
  set: (val) => {
    workflowStore.edges = val as typeof workflowStore.edges;
  },
});

const selectedNode = computed(() => workflowStore.selectedNode as WorkflowCanvasNode | null);
const definition = computed(() => flowToDefinition(nodes.value, edges.value));
const formattedDefinition = computed(() => JSON.stringify(definition.value, null, 2));
const validationErrors = computed(() => validateWorkflowDefinition(definition.value));
const isDirty = computed(() => lastSavedDefinition.value !== formattedDefinition.value);

const nodeCategories = computed(() => {
  const categoryMap: Record<string, { label: string; items: typeof NODE_REGISTRY }> = {
    basic: { label: '基础', items: [] },
    logic: { label: '逻辑', items: [] },
    data: { label: '数据', items: [] },
    integration: { label: '集成', items: [] },
    ai: { label: 'AI 能力', items: [] },
    database: { label: '数据库', items: [] },
    messaging: { label: '消息', items: [] },
    cloud: { label: '云服务', items: [] },
    developer: { label: '开发者', items: [] },
    utility: { label: '工具', items: [] },
    memory: { label: '记忆', items: [] },
  };
  NODE_REGISTRY.forEach((item) => {
    if (categoryMap[item.category]) categoryMap[item.category].items.push(item);
  });
  return Object.values(categoryMap).filter((c) => c.items.length > 0);
});

const filteredNodeCategories = computed(() => {
  const keyword = nodeSearchKeyword.value.trim().toLowerCase();
  if (!keyword) return nodeCategories.value;
  return nodeCategories.value
    .map((cat) => ({
      ...cat,
      items: cat.items.filter(
        (item) =>
          item.title.toLowerCase().includes(keyword) ||
          item.description.toLowerCase().includes(keyword),
      ),
    }))
    .filter((cat) => cat.items.length > 0);
});

function setDefinition(nextDefinition: WorkflowDefinition) {
  workflowState.loadDefinition(nextDefinition);
}

async function createWorkflowIfNeeded() {
  if (localWorkflowId.value) return;
  if (!props.autoCreate) return;
  setDefinition(createDefaultWorkflowDefinition());
  try {
    const res = await CreateWorkflow({
      name: props.createName,
      description: '多 Agent 模式编排画布',
      draft_definition: formattedDefinition.value,
    });
    if (res?.id) {
      localWorkflowId.value = String(res.id);
      lastSavedDefinition.value = formattedDefinition.value;
      emit('update:workflowId', localWorkflowId.value);
    }
  } catch {
    toast.error('创建编排工作流失败');
  }
}

async function loadWorkflow() {
  if (!localWorkflowId.value) {
    await createWorkflowIfNeeded();
    return;
  }
  loading.value = true;
  try {
    const res = await GetWorkflow(localWorkflowId.value);
    if (res) {
      setDefinition(parseWorkflowDefinition(res.draft_definition));
      lastSavedDefinition.value = formattedDefinition.value;
    }
  } catch {
    toast.error('加载工作流失败');
    setDefinition(createDefaultWorkflowDefinition());
  } finally {
    loading.value = false;
  }
}

async function saveWorkflow(silent = true) {
  if (!localWorkflowId.value || !isDirty.value) return;
  const errors = validationErrors.value;
  if (errors.length > 0) {
    if (!silent) toast.error(errors[0]);
    return;
  }
  saving.value = true;
  try {
    await SaveWorkflow(localWorkflowId.value, {
      draft_definition: formattedDefinition.value,
    });
    lastSavedDefinition.value = formattedDefinition.value;
    workflowStore.isDirty = false;
  } catch {
    if (!silent) toast.error('保存工作流失败');
  } finally {
    saving.value = false;
  }
}

function setPanMode(mode: 'mouse' | 'pad') {
  panMode.value = mode;
  localStorage.setItem(PAN_MODE_KEY, mode);
  showPanModePopover.value = false;
}

function toggleMinimap() {
  showMinimap.value = !showMinimap.value;
  localStorage.setItem(MINIMAP_VISIBLE_KEY, String(showMinimap.value));
}

function handleConnect(connection: Connection) {
  if (!connection.source || !connection.target) return;
  if (connection.source === connection.target) {
    toast.error('不能连接节点自身');
    return;
  }
  const source = nodes.value.find((node) => node.id === connection.source);
  const target = nodes.value.find((node) => node.id === connection.target);
  if (source?.data?.runtime_type === 'end') {
    toast.error('end 节点不能继续向外连接');
    return;
  }
  if (target?.data?.runtime_type === 'start') {
    toast.error('start 节点不能接收入边');
    return;
  }
  const exists = edges.value.some(
    (edge) => edge.source === connection.source && edge.target === connection.target,
  );
  if (exists) return;
  workflowState.addEdge({
    id: `edge_${connection.source}_${connection.target}_${Date.now()}`,
    source: connection.source,
    target: connection.target,
    sourceHandle: connection.sourceHandle || undefined,
    type: 'smoothstep',
    animated: true,
    ...(connection.sourceHandle ? { label: connection.sourceHandle } : {}),
  });
}

function handleNodeClick({ node }: { event: MouseEvent; node: WorkflowCanvasNode }) {
  workflowState.selectNode(node.id);
}

function handlePaneClick(event: MouseEvent) {
  const target = event.target as HTMLElement;
  if (
    target.closest('.vue-flow__node') ||
    target.closest('.workflow-node') ||
    target.closest('.workflow-comment-node')
  ) {
    return;
  }
  workflowState.selectNode(null);
}

function handleDrop(event: DragEvent) {
  event.preventDefault();
  if (!event.dataTransfer) return;
  const type = event.dataTransfer.getData('application/node-type') as RuntimeNodeType;
  if (!type) return;
  const position = vueFlowInstance.value?.screenToFlowCoordinate({
    x: event.clientX,
    y: event.clientY,
  }) || { x: event.clientX, y: event.clientY };
  workflowState.addNodeToCanvas(type, position);
}

function handleDragOver(event: DragEvent) {
  event.preventDefault();
}

function getCanvasCenterPosition(offset = { x: 0, y: 0 }) {
  const canvasEl = document.querySelector(`#${FLOW_ID} .vue-flow`) as HTMLElement | null;
  const cw = canvasEl?.clientWidth || window.innerWidth;
  const ch = canvasEl?.clientHeight || window.innerHeight;
  return vueFlowInstance.value?.screenToFlowCoordinate({
    x: cw / 2 + offset.x,
    y: ch / 2 + offset.y,
  }) || { x: 0, y: 0 };
}

function addNodeFromPalette(type: RuntimeNodeType) {
  const node = workflowState.addNodeToCanvas(type, getCanvasCenterPosition());
  showNodePalette.value = false;
  if (node) workflowState.selectNode(node.id);
}

function addCommentNode() {
  const commentCount = nodes.value.filter((node) => node.data?.runtime_type === 'comment').length;
  const offset = Math.min(commentCount, 5) * 36;
  const node = workflowState.addNodeToCanvas(
    'comment',
    getCanvasCenterPosition({ x: offset, y: offset }),
  );
  if (node) workflowState.selectNode(node.id);
}

function onNodeDragStart(event: DragEvent, type: RuntimeNodeType) {
  if (!event.dataTransfer) return;
  draggingNodeType.value = type;
  event.dataTransfer.effectAllowed = 'move';
  event.dataTransfer.setData('application/node-type', type);
}

function onNodeDragEnd() {
  draggingNodeType.value = null;
}

function autoLayout() {
  fitView();
  const layoutNodes = nodes.value.filter((node) => node.data?.runtime_type !== 'comment');
  if (layoutNodes.length === 0) return;
  const cols = Math.ceil(Math.sqrt(layoutNodes.length));
  const spacingX = 480;
  const spacingY = 180;
  const nextPositions = new Map<string, { x: number; y: number }>();
  layoutNodes.forEach((node, index) => {
    const col = index % cols;
    const row = Math.floor(index / cols);
    nextPositions.set(node.id, { x: 80 + col * spacingX, y: 80 + row * spacingY });
  });
  nodes.value = nodes.value.map((node) => {
    const position = nextPositions.get(node.id);
    if (!position) return node;
    return { ...node, position, data: { ...node.data, position } };
  });
  workflowStore.isDirty = true;
  setTimeout(() => fitView(), 150);
}

function updateNode(id: string, patch: Record<string, unknown>) {
  workflowState.updateNodeData(id, patch);
}

function deleteNode(id: string) {
  const node = nodes.value.find((n) => n.id === id);
  const title = node?.data?.title || '该节点';
  if (confirm(`确定要删除「${title}」吗？`)) {
    workflowState.deleteNode(id);
  }
}

function onInit(instance: any) {
  vueFlowInstance.value = instance;
  fitView();
}

function closeDropdowns() {
  zoomDropdownOpen.value = false;
  showPanModePopover.value = false;
  showNodePalette.value = false;
}

watch(
  () => props.workflowId,
  (id) => {
    if (id !== localWorkflowId.value) {
      localWorkflowId.value = id;
      void loadWorkflow();
    }
  },
);

let autoSaveTimer: ReturnType<typeof setTimeout> | undefined;
watch(formattedDefinition, () => {
  if (!localWorkflowId.value || loading.value) return;
  clearTimeout(autoSaveTimer);
  autoSaveTimer = setTimeout(() => {
    void saveWorkflow(true);
  }, 2000);
});

onMounted(() => {
  localWorkflowId.value = props.workflowId;
  void loadWorkflow();
});

onUnmounted(() => {
  clearTimeout(autoSaveTimer);
  workflowState.selectNode(null);
});
</script>

<template>
  <div class="relative h-full min-h-0 w-full overflow-hidden bg-[#f5f6f8]" @click="closeDropdowns">
    <div v-if="loading" class="flex h-full items-center justify-center">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-slate-200 border-t-indigo-600" />
    </div>

    <template v-else>
      <main
        class="relative h-full min-h-0"
        @drop="handleDrop"
        @dragover="handleDragOver"
      >
        <Canvas
          :id="FLOW_ID"
          v-model:nodes="nodes"
          v-model:edges="edges"
          class="embedded-workflow-canvas h-full"
          :node-types="nodeTypes"
          :pan-on-drag="isPanOnDrag"
          :pan-on-scroll="isPanOnScroll"
          pan-on-scroll-mode="free"
          :zoom-on-scroll="isZoomOnScroll"
          :zoom-on-pinch="true"
          :select-nodes-on-drag="false"
          :fit-view-on-init="false"
          @connect="handleConnect"
          @node-click="handleNodeClick"
          @pane-click="handlePaneClick"
          @init="onInit"
        />

        <div
          v-if="validationErrors.length"
          class="absolute left-1/2 top-4 z-10 -translate-x-1/2 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2 text-sm text-amber-700 shadow-sm"
        >
          {{ validationErrors[0] }}
        </div>

        <div
          v-if="selectedNode"
          class="absolute inset-y-0 right-0 z-30 w-[360px] border-l border-slate-200 bg-white shadow-xl"
        >
          <NodeInspector
            :node="selectedNode"
            @update-node="updateNode"
            @delete-node="deleteNode"
            @close="workflowState.selectNode(null)"
          />
        </div>

        <div class="pointer-events-none absolute bottom-4 left-0 z-20 flex w-full justify-center px-2">
          <div class="pointer-events-auto flex items-center gap-2" @click.stop>
            <div class="flex h-10 items-center gap-0.5 rounded-xl border border-slate-200 bg-white px-1 shadow-lg">
              <Popover v-model:open="showPanModePopover">
                <PopoverTrigger as-child>
                  <Button variant="ghost" size="sm" class="h-8 gap-1 rounded-lg px-2 text-slate-600">
                    <Mouse v-if="panMode === 'mouse'" class="h-4 w-4" />
                    <Touchpad v-else class="h-4 w-4" />
                    <ChevronDown class="h-3.5 w-3.5 text-slate-500" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent side="top" align="start" class="w-[min(460px,calc(100vw-32px))] p-3">
                  <div class="grid grid-cols-2 gap-2.5">
                    <button
                      type="button"
                      class="rounded-lg border px-3 py-3 text-center text-sm"
                      :class="panMode === 'mouse' ? 'border-indigo-500 bg-indigo-50 text-indigo-600' : 'border-slate-200'"
                      @click="setPanMode('mouse')"
                    >
                      鼠标友好模式
                    </button>
                    <button
                      type="button"
                      class="rounded-lg border px-3 py-3 text-center text-sm"
                      :class="panMode === 'pad' ? 'border-indigo-500 bg-indigo-50 text-indigo-600' : 'border-slate-200'"
                      @click="setPanMode('pad')"
                    >
                      触控板友好模式
                    </button>
                  </div>
                </PopoverContent>
              </Popover>

              <div class="relative">
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-8 w-16 gap-1 px-2 text-xs text-slate-600"
                  @click="zoomDropdownOpen = !zoomDropdownOpen"
                >
                  {{ Math.round(zoom * 100) }}%
                  <ChevronDown class="h-3 w-3" />
                </Button>
                <div
                  v-if="zoomDropdownOpen"
                  class="absolute bottom-full left-0 mb-1 w-32 rounded-lg border border-slate-200 bg-white py-1 shadow-lg"
                >
                  <button class="w-full px-3 py-1.5 text-left text-xs hover:bg-slate-50" @click="zoomReset(0.5); zoomDropdownOpen = false">50%</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs hover:bg-slate-50" @click="zoomReset(1); zoomDropdownOpen = false">100%</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs hover:bg-slate-50" @click="fitView(); zoomDropdownOpen = false">适应视图</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs hover:bg-slate-50" @click="zoomIn(); zoomDropdownOpen = false">放大</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs hover:bg-slate-50" @click="zoomOut(); zoomDropdownOpen = false">缩小</button>
                </div>
              </div>

              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-slate-500"
                    :class="{ 'bg-slate-100': showMinimap }"
                    @click="toggleMinimap"
                  >
                    <Map class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top">小地图</TooltipContent>
              </Tooltip>

              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-8 w-8 text-slate-500" @click="autoLayout">
                    <LayoutGrid class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top">优化布局</TooltipContent>
              </Tooltip>

              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-8 w-8 text-slate-500" @click="addCommentNode">
                    <StickyNote class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top">添加注释</TooltipContent>
              </Tooltip>

              <div class="mx-1 h-4 w-px bg-slate-200" />

              <Button
                variant="ghost"
                size="sm"
                class="h-8 gap-1 rounded-lg bg-indigo-50 px-3 text-xs text-indigo-600 hover:bg-indigo-100"
                @click="showNodePalette = !showNodePalette"
              >
                <Plus class="h-3.5 w-3.5" />
                添加节点
              </Button>
            </div>

            <div
              v-if="saving || isDirty"
              class="flex h-10 items-center rounded-xl border border-slate-200 bg-white px-3 text-xs text-slate-500 shadow-lg"
            >
              {{ saving ? '保存中…' : '未保存' }}
            </div>
          </div>
        </div>

        <div
          v-if="showNodePalette"
          class="pointer-events-auto absolute bottom-20 left-1/2 z-20 w-[440px] -translate-x-1/2 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-lg"
        >
          <div class="border-b border-slate-200 px-3 py-3">
            <div class="flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5">
              <Search class="h-4 w-4 text-slate-400" />
              <input
                v-model="nodeSearchKeyword"
                type="text"
                placeholder="搜索节点..."
                class="flex-1 bg-transparent text-sm outline-none"
              />
              <button v-if="nodeSearchKeyword" @click="nodeSearchKeyword = ''">
                <X class="h-3.5 w-3.5 text-slate-400" />
              </button>
            </div>
          </div>
          <div class="max-h-120 overflow-y-auto px-3 py-2">
            <div v-for="cat in filteredNodeCategories" :key="cat.label" class="mb-3">
              <div class="mb-1.5 pl-1 text-xs font-medium text-slate-500">{{ cat.label }}</div>
              <div class="grid grid-cols-2 gap-1.5">
                <div
                  v-for="item in cat.items"
                  :key="item.type"
                  draggable="true"
                  class="flex cursor-grab items-center gap-2 rounded-lg px-2.5 py-2 hover:bg-slate-50"
                  :class="{ 'opacity-60': !item.executable }"
                  @click="item.executable ? addNodeFromPalette(item.type) : toast.info('该节点暂不可执行')"
                  @dragstart="item.executable ? onNodeDragStart($event, item.type) : undefined"
                  @dragend="onNodeDragEnd"
                >
                  <component :is="item.icon" class="h-5 w-5 shrink-0 text-slate-600" />
                  <span class="truncate text-sm">{{ item.title }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </main>
    </template>
  </div>
</template>

<style scoped>
:deep(.embedded-workflow-canvas .vue-flow__node) {
  cursor: default;
}
</style>
