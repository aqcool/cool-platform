<script setup lang="ts">
import { computed, markRaw, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue';
import type { Connection } from '@vue-flow/core';
import { toast } from 'vue-sonner';
import { ChevronDown, LayoutGrid, Map as MapIcon, Mouse, Plus, Touchpad } from 'lucide-vue-next';
import { Canvas } from '@/components/ai-elements/canvas';
import { Button } from '@cool/ui/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Tooltip, TooltipContent, TooltipTrigger } from '@cool/ui/components/ui/tooltip';
import {
  CreateWorkflow,
  getRunnableWorkflowDefinition,
  GetWorkflow,
  SaveWorkflow,
  ValidateWorkflowDefinition,
} from '@cool/api/mindcore/v1/workflow';
import WorkflowNode from '@/components/workflow-editor/WorkflowNode.vue';
import WorkflowNodeCatalog from '@/components/workflow-editor/WorkflowNodeCatalog.vue';
import { useWorkflowRuntimeContract } from '@/components/workflow-editor/runtime-contract';
import { useCanvasControls } from '@/components/workflow-editor/composables/useCanvasControls';
import { useWorkflowState } from '@/components/workflow-editor/composables/useWorkflowState';
import { estimatedNodeSize, findOpenNodePosition } from '@/components/workflow-editor/positioning';
import {
  bindWorkflowConnection,
  resolveWorkflowPort,
  unbindWorkflowConnection,
  validateWorkflowConnection,
} from '@/components/workflow-editor/connections';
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
  WorkflowCanvasData,
  WorkflowCanvasNode,
  WorkflowDefinition,
  WorkflowComponentView,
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
  }
);

const emit = defineEmits<{
  'update:workflowId': [value: string];
}>();

const FLOW_ID = 'embedded-workflow-canvas';
const workflowState = useWorkflowState();
const workflowStore = useWorkflowStore();
const workflowRuntimeContract = useWorkflowRuntimeContract();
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
  (localStorage.getItem(PAN_MODE_KEY) as 'mouse' | 'pad') || 'mouse'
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

const definition = computed(() => flowToDefinition(nodes.value, edges.value));
const formattedDefinition = computed(() => JSON.stringify(definition.value, null, 2));
const validationErrors = computed(() => validateWorkflowDefinition(definition.value));
const isDirty = computed(() => lastSavedDefinition.value !== formattedDefinition.value);

const nodeCategories = computed(() => {
  const categoryMap: Record<
    string,
    { label: string; description: string; items: WorkflowComponentView[] }
  > = {
    basic: { label: '入口输出', description: '定义运行入参和最终返回', items: [] },
    ai: { label: '模型与提示词', description: '组织提示词并调用已配置模型', items: [] },
    knowledge: { label: '知识库', description: '检索、写入或删除知识资产', items: [] },
    integration: { label: '插件与服务', description: '调用插件、HTTP API 和代码执行', items: [] },
    database: { label: '数据库', description: '读写结构化业务数据并记录审计', items: [] },
    data: { label: '数据处理', description: '转换上下文变量和结构化数据', items: [] },
    logic: { label: '流程控制', description: '编排分支、循环和子工作流', items: [] },
    developer: { label: '代码执行', description: '运行受控代码片段', items: [] },
    utility: { label: '辅助工具', description: '补充画布辅助能力', items: [] },
  };
  workflowRuntimeContract.components.value
    .filter(workflowRuntimeContract.isAuthoringNode)
    .forEach((item) => {
    if (categoryMap[item.category]) categoryMap[item.category].items.push(item);
    });
  return Object.values(categoryMap).filter((c) => c.items.length > 0);
});

const filteredNodeCategories = computed(() => {
  const keyword = nodeSearchKeyword.value.trim().toLowerCase();
  return nodeCategories.value
    .map((cat) => ({
      ...cat,
      items: cat.items.filter(
        (item) =>
          (!keyword ||
            item.title.toLowerCase().includes(keyword) ||
            item.description.toLowerCase().includes(keyword))
      ),
    }))
    .filter((cat) => cat.items.length > 0);
});

const disabledCatalogNodeTypes = computed<RuntimeNodeType[]>(() =>
  (['start', 'end'] as RuntimeNodeType[]).filter((type) =>
    nodes.value.some((node) => node.data?.runtime_type === type)
  )
);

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
      definition: formattedDefinition.value,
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
      setDefinition(parseWorkflowDefinition(getRunnableWorkflowDefinition(res)));
      lastSavedDefinition.value = formattedDefinition.value;
    }
  } catch {
    toast.error('加载工作流失败');
    setDefinition(createDefaultWorkflowDefinition());
  } finally {
    loading.value = false;
  }
}

async function initializeWorkflow() {
  try {
    await workflowRuntimeContract.load();
    await loadWorkflow();
  } catch (error) {
    toast.error(error instanceof Error ? error.message : '加载工作流组件失败');
  }
}

function formatBackendValidationError(
  errors: Array<{ node_id?: string; node_type?: string; message?: string; field_path?: string }>
) {
  const first = errors[0];
  if (!first) return '工作流定义未通过运行时校验';
  const node = first.node_id || first.node_type || '工作流';
  const field = first.field_path ? `（${first.field_path}）` : '';
  return `${node}${field}: ${first.message || '定义不完整'}`;
}

async function validateDefinitionWithRuntime(silent: boolean) {
  const res = await ValidateWorkflowDefinition({
    workflow_id: localWorkflowId.value || undefined,
    definition: formattedDefinition.value,
  });
  if (!res?.is_valid) {
    if (!silent) toast.error(formatBackendValidationError(res?.errors || []));
    return false;
  }
  return true;
}

async function saveWorkflow(silent = true) {
  if (!localWorkflowId.value || !isDirty.value) return;
  const errors = validationErrors.value;
  if (errors.length > 0) {
    if (!silent) toast.error(errors[0]);
    return;
  }
  if (!(await validateDefinitionWithRuntime(silent))) {
    return;
  }
  saving.value = true;
  try {
    await SaveWorkflow(localWorkflowId.value, {
      definition: formattedDefinition.value,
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
  const validation = validateWorkflowConnection(nodes.value, edges.value, connection);
  if (!validation.valid) {
    toast.error(validation.message);
    return;
  }
  const source = nodes.value.find((node) => node.id === connection.source);
  const sourcePort = source
    ? resolveWorkflowPort(source, 'source', connection.sourceHandle)
    : undefined;
  const label =
    sourcePort?.dataType === 'control' ? connection.sourceHandle || undefined : undefined;
  const bindingUpdate = bindWorkflowConnection(nodes.value, connection);
  if (bindingUpdate) {
    workflowState.updateNodeData(bindingUpdate.nodeId, bindingUpdate.data);
  }
  workflowState.addEdge({
    id: `edge_${connection.source}_${connection.target}_${Date.now()}`,
    source: connection.source!,
    target: connection.target!,
    sourceHandle: connection.sourceHandle || undefined,
    targetHandle: connection.targetHandle || undefined,
    type: 'default',
    animated: false,
    ...(label ? { label } : {}),
  });
}

function handleEdgesDelete(deletedEdges: WorkflowCanvasEdge[]) {
  for (const edge of deletedEdges) {
    const bindingUpdate = unbindWorkflowConnection(nodes.value, edge);
    if (bindingUpdate) {
      workflowState.updateNodeData(bindingUpdate.nodeId, bindingUpdate.data);
    }
  }
}

function isValidConnection(connection: Connection) {
  return validateWorkflowConnection(nodes.value, edges.value, connection, {
    allowExisting: true,
  }).valid;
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
  if (
    (type === 'start' || type === 'end') &&
    nodes.value.some((node) => node.data?.runtime_type === type)
  ) {
    toast.error(type === 'start' ? '工作流只能有一个开始节点' : '工作流只能有一个结束节点');
    return;
  }
  const requestedPosition = vueFlowInstance.value?.screenToFlowCoordinate({
    x: event.clientX,
    y: event.clientY,
  }) || { x: event.clientX, y: event.clientY };
  const position = findOpenNodePosition(nodes.value, requestedPosition, type);
  const node = workflowState.addNodeToCanvas(type, position);
  if (node) {
    workflowState.selectNode(node.id);
    focusNewNode(position, type);
  }
}

function handleDragOver(event: DragEvent) {
  event.preventDefault();
}

function getCanvasCenterPosition(offset = { x: 0, y: 0 }) {
  const canvasEl = document.querySelector(`#${FLOW_ID} .vue-flow`) as HTMLElement | null;
  const bounds = canvasEl?.getBoundingClientRect();
  return (
    vueFlowInstance.value?.screenToFlowCoordinate({
      x: (bounds?.left || 0) + (bounds?.width || window.innerWidth) / 2 + offset.x,
      y: (bounds?.top || 0) + (bounds?.height || window.innerHeight) / 2 + offset.y,
    }) || { x: 0, y: 0 }
  );
}

function focusNewNode(position: { x: number; y: number }, type: RuntimeNodeType) {
  const size = estimatedNodeSize(type);
  setTimeout(() => {
    vueFlowInstance.value?.setCenter(position.x + size.width / 2, position.y + size.height / 2, {
      zoom: zoom.value,
      duration: 180,
    });
  });
}

function addNodeFromPalette(type: RuntimeNodeType) {
  if (
    (type === 'start' || type === 'end') &&
    nodes.value.some((node) => node.data?.runtime_type === type)
  ) {
    toast.error(type === 'start' ? '工作流只能有一个开始节点' : '工作流只能有一个结束节点');
    return;
  }
  const position = findOpenNodePosition(nodes.value, getCanvasCenterPosition(), type);
  const node = workflowState.addNodeToCanvas(type, position);
  showNodePalette.value = false;
  if (node) {
    workflowState.selectNode(node.id);
    focusNewNode(position, type);
  }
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
  nodes.value = nodes.value.map((node): WorkflowCanvasNode => {
    const position = nextPositions.get(node.id);
    if (!position) return node;
    const data = node.data as WorkflowCanvasData;
    return { ...node, position, data: { ...data, position } };
  });
  workflowStore.isDirty = true;
  setTimeout(() => fitView(), 150);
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
      void initializeWorkflow();
    }
  }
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
  void initializeWorkflow();
});

onUnmounted(() => {
  clearTimeout(autoSaveTimer);
  workflowState.selectNode(null);
});
</script>

<template>
  <div class="relative h-full min-h-0 w-full overflow-hidden bg-[#f5f6f8]" @click="closeDropdowns">
    <div v-if="loading" class="flex h-full items-center justify-center">
      <div
        class="h-8 w-8 animate-spin rounded-full border-4 border-slate-200 border-t-indigo-600"
      />
    </div>

    <template v-else>
      <main class="relative h-full min-h-0" @drop="handleDrop" @dragover="handleDragOver">
        <Canvas
          :id="FLOW_ID"
          v-model:nodes="nodes"
          v-model:edges="edges"
          class="embedded-workflow-canvas h-full"
          :node-types="nodeTypes"
          :pan-on-drag="isPanOnDrag"
          :pan-on-scroll="isPanOnScroll"
          :pan-on-scroll-mode="'free' as any"
          :zoom-on-scroll="isZoomOnScroll"
          :zoom-on-pinch="true"
          :select-nodes-on-drag="false"
          :fit-view-on-init="false"
          :is-valid-connection="isValidConnection"
          @connect="handleConnect"
          @edges-delete="handleEdgesDelete"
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
          class="pointer-events-none absolute bottom-4 left-0 z-20 flex w-full justify-center px-2"
        >
          <div class="pointer-events-auto flex items-center gap-2" @click.stop>
            <div
              class="flex h-10 items-center gap-0.5 rounded-xl border border-slate-200 bg-white px-1 shadow-lg"
            >
              <Popover v-model:open="showPanModePopover">
                <PopoverTrigger as-child>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="h-8 gap-1 rounded-lg px-2 text-slate-600"
                  >
                    <Mouse v-if="panMode === 'mouse'" class="h-4 w-4" />
                    <Touchpad v-else class="h-4 w-4" />
                    <ChevronDown class="h-3.5 w-3.5 text-slate-500" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent
                  side="top"
                  align="start"
                  class="w-[min(460px,calc(100vw-32px))] p-3"
                >
                  <div class="grid grid-cols-2 gap-2.5">
                    <Button
                      variant="outline"
                      class="h-auto whitespace-normal px-3 py-3 text-center"
                      :class="
                        panMode === 'mouse'
                          ? 'border-indigo-500 bg-indigo-50 text-indigo-600'
                          : 'border-slate-200'
                      "
                      @click="setPanMode('mouse')"
                    >
                      鼠标友好模式
                    </Button>
                    <Button
                      variant="outline"
                      class="h-auto whitespace-normal px-3 py-3 text-center"
                      :class="
                        panMode === 'pad'
                          ? 'border-indigo-500 bg-indigo-50 text-indigo-600'
                          : 'border-slate-200'
                      "
                      @click="setPanMode('pad')"
                    >
                      触控板友好模式
                    </Button>
                  </div>
                </PopoverContent>
              </Popover>

              <DropdownMenu v-model:open="zoomDropdownOpen">
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="h-8 w-16 gap-1 px-2 text-xs text-slate-600"
                  >
                    {{ Math.round(zoom * 100) }}%
                    <ChevronDown />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent side="top" align="start" class="w-32">
                  <DropdownMenuGroup>
                    <DropdownMenuItem @select="zoomReset(0.5)">50%</DropdownMenuItem>
                    <DropdownMenuItem @select="zoomReset(1)">100%</DropdownMenuItem>
                    <DropdownMenuItem @select="fitView">适应视图</DropdownMenuItem>
                    <DropdownMenuItem @select="zoomIn">放大</DropdownMenuItem>
                    <DropdownMenuItem @select="zoomOut">缩小</DropdownMenuItem>
                  </DropdownMenuGroup>
                </DropdownMenuContent>
              </DropdownMenu>

              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-slate-500"
                    :class="{ 'bg-slate-100': showMinimap }"
                    @click="toggleMinimap"
                  >
                    <MapIcon class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top">小地图</TooltipContent>
              </Tooltip>

              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-slate-500"
                    @click="autoLayout"
                  >
                    <LayoutGrid class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top">优化布局</TooltipContent>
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

        <WorkflowNodeCatalog
          v-if="showNodePalette"
          :categories="filteredNodeCategories"
          :search-term="nodeSearchKeyword"
          :dragging-node-type="draggingNodeType"
          :disabled-node-types="disabledCatalogNodeTypes"
          class="pointer-events-auto absolute bottom-20 left-1/2 z-20 w-[480px] -translate-x-1/2"
          @update:search-term="nodeSearchKeyword = $event"
          @select="addNodeFromPalette"
          @drag-start="onNodeDragStart"
          @drag-end="onNodeDragEnd"
        />
      </main>
    </template>
  </div>
</template>

<style scoped>
:deep(.embedded-workflow-canvas .vue-flow__node) {
  cursor: default;
}
</style>
