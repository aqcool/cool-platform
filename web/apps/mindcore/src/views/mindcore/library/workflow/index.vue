<script setup lang="ts">
import { computed, markRaw, onMounted, onUnmounted, reactive, ref, shallowRef, watch } from 'vue';
import type { Connection } from '@vue-flow/core';
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  ChevronDown,
  CircleCheck,
  CircleAlert,
  CircleHelp,
  Focus,
  LayoutGrid,
  Map as MapIcon,
  Maximize2,
  Minimize2,
  Mouse,
  Play,
  Plus,
  Redo2,
  StickyNote,
  Touchpad,
  Undo2,
} from 'lucide-vue-next';
import {
  CreateWorkflow,
  getRunnableWorkflowDefinition,
  GetWorkflow,
  SaveWorkflow,
  ValidateWorkflowDefinition,
} from '@cool/api/mindcore/v1/workflow';
import type { ValidationError } from '@cool/api/mindcore/v1/workflow';
import { Canvas } from '@/components/ai-elements/canvas';
import { Button } from '@cool/ui/components/ui/button';
import { Separator } from '@cool/ui/components/ui/separator';
import { Tooltip, TooltipContent, TooltipTrigger } from '@cool/ui/components/ui/tooltip';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import { ToggleGroup, ToggleGroupItem } from '@cool/ui/components/ui/toggle-group';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Kbd } from '@cool/ui/components/ui/kbd';
import WorkflowNode from '@/components/workflow-editor/WorkflowNode.vue';
import WorkflowEdge from '@/components/workflow-editor/WorkflowEdge.vue';
import WorkflowNodeCatalog from '@/components/workflow-editor/WorkflowNodeCatalog.vue';
import WorkflowRunPanel from '@/components/workflow-editor/WorkflowRunPanel.vue';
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
  WorkflowComponentView,
  WorkflowCanvasEdge,
  WorkflowCanvasData,
  WorkflowCanvasNode,
  WorkflowDefinition,
} from '@/components/workflow-editor/types';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';
import { useConfirm } from '@cool/shared/composables/useConfirm';

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const WORKFLOW_FLOW_ID = 'mindcore-workflow-editor';

// Composables
const workflowState = useWorkflowState();
const workflowStore = useWorkflowStore();
const workflowRuntimeContract = useWorkflowRuntimeContract();
const canUndo = computed(() => workflowStore.historyIndex > 0);
const canRedo = computed(
  () =>
    workflowStore.historyIndex >= 0 && workflowStore.historyIndex < workflowStore.historyLength - 1
);

// Vue Flow 实例
const vueFlowInstance = ref<any>(null);
const { zoom, zoomIn, zoomOut, zoomReset, fitView } = useCanvasControls(vueFlowInstance);

// 节点和边 — computed getter/setter 保持与 store 同步
const nodes = computed<WorkflowCanvasNode[]>({
  get: () => workflowStore.nodes as WorkflowCanvasNode[],
  set: (val) => {
    workflowStore.nodes = val as any;
  },
});
const edges = computed({
  get: () => workflowStore.edges as WorkflowCanvasEdge[],
  set: (val) => {
    workflowStore.edges = val as any;
  },
});

// 本地状态
const saving = shallowRef(false);
const workflowId = shallowRef('');

const {
  loading,
  data: workflowRes,
  send: fetchWorkflow,
} = useMindcoreRequest(() => GetWorkflow(workflowId.value), { immediate: false });

const lastSavedDefinition = shallowRef('');
const zoomDropdownOpen = shallowRef(false);
const showPanModePopover = shallowRef(false);
const showNodePalette = shallowRef(false);
const nodeSearchKeyword = shallowRef('');
const showShortcutHelp = shallowRef(false);
const showRunPanel = shallowRef(false);
const runtimeValidationErrors = shallowRef<ValidationError[]>([]);

// 小地图状态（持久化到 localStorage）
const MINIMAP_VISIBLE_KEY = 'workflow-minimap-visible';
const showMinimap = shallowRef(localStorage.getItem(MINIMAP_VISIBLE_KEY) === 'true');
function toggleMinimap() {
  showMinimap.value = !showMinimap.value;
  localStorage.setItem(MINIMAP_VISIBLE_KEY, String(showMinimap.value));
}

const collapsibleNodes = computed(() =>
  nodes.value.filter((node) => node.data?.runtime_type !== 'comment')
);
const allNodesCollapsed = computed(
  () =>
    collapsibleNodes.value.length > 0 &&
    collapsibleNodes.value.every((node) => node.data?.ui_collapsed)
);

function toggleAllNodesCollapsed() {
  const nextCollapsed = !allNodesCollapsed.value;
  workflowStore.replaceNodes(
    nodes.value.map((node) => {
      if (!node.data || node.data.runtime_type === 'comment') return node;
      return {
        ...node,
        data: {
          ...node.data,
          ui_collapsed: nextCollapsed,
        },
      };
    })
  );
  setTimeout(() => fitView(), 120);
}

// 鼠标/触控板模式（持久化）
const PAN_MODE_KEY = 'workflow-pan-mode';
const panMode = shallowRef<'mouse' | 'pad'>(
  (localStorage.getItem(PAN_MODE_KEY) as 'mouse' | 'pad') || 'mouse'
);
function setPanMode(mode: 'mouse' | 'pad') {
  panMode.value = mode;
  localStorage.setItem(PAN_MODE_KEY, mode);
  showPanModePopover.value = false;
}
const isPanOnDrag = computed(() => panMode.value === 'mouse');
const isPanOnScroll = computed(() => panMode.value === 'pad');
const isZoomOnScroll = computed(() => panMode.value === 'mouse');

const RECENT_NODE_TYPES_KEY = 'workflow-recent-node-types';
const recentNodeTypes = shallowRef<RuntimeNodeType[]>(readRecentNodeTypes());

function readRecentNodeTypes(): RuntimeNodeType[] {
  try {
    const parsed = JSON.parse(localStorage.getItem(RECENT_NODE_TYPES_KEY) || '[]');
    return Array.isArray(parsed) ? parsed.slice(0, 6) : [];
  } catch {
    return [];
  }
}

function rememberNodeType(type: RuntimeNodeType) {
  recentNodeTypes.value = [type, ...recentNodeTypes.value.filter((item) => item !== type)].slice(
    0,
    6
  );
  localStorage.setItem(RECENT_NODE_TYPES_KEY, JSON.stringify(recentNodeTypes.value));
}

// 节点分类（MindCore 运行时能力）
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
      if (categoryMap[item.category]) {
        categoryMap[item.category].items.push(item);
      }
    });
  return Object.values(categoryMap).filter((c) => c.items.length > 0);
});

// 搜索过滤后的节点分类
const filteredNodeCategories = computed(() => {
  const keyword = nodeSearchKeyword.value.trim().toLowerCase();
  return nodeCategories.value
    .map((cat) => ({
      ...cat,
      items: cat.items.filter(
        (item) =>
          !keyword ||
          item.title.toLowerCase().includes(keyword) ||
          item.description.toLowerCase().includes(keyword)
      ),
    }))
    .filter((cat) => cat.items.length > 0);
});

const disabledCatalogNodeTypes = computed<RuntimeNodeType[]>(() =>
  (['start', 'end'] as RuntimeNodeType[]).filter((type) =>
    nodes.value.some((node) => node.data?.runtime_type === type)
  )
);

const catalogNodeCategories = computed(() => {
  const categories = filteredNodeCategories.value;
  if (nodeSearchKeyword.value.trim()) return categories;
  const visibleTypes = new Set(
    categories.flatMap((category) => category.items.map((item) => item.type))
  );
  const recentItems = recentNodeTypes.value
    .map((type) => workflowRuntimeContract.componentFor(type))
    .filter((item): item is WorkflowComponentView => Boolean(item && visibleTypes.has(item.type)));
  if (!recentItems.length) return categories;
  return [
    {
      label: '最近使用',
      description: '快速添加最近用过的节点',
      items: recentItems,
    },
    ...categories,
  ];
});

const formData = reactive({
  name: '',
  description: '',
});

const nodeTypes = {
  workflowNode: markRaw(WorkflowNode),
};
const edgeTypes = {
  default: markRaw(WorkflowEdge),
};

const viewportState = reactive({ x: 0, y: 0, zoom: 1 });
const canvasSize = reactive({ width: 0, height: 0 });
const MINIMAP_NODE_WIDTH = 430;
const MINIMAP_NODE_HEIGHT = 112;
const MINIMAP_COMMENT_NODE_WIDTH = 480;
const MINIMAP_COMMENT_NODE_HEIGHT = 304;
const MINIMAP_PADDING = 160;

function getMinimapNodeColor(runtimeType: RuntimeNodeType | undefined) {
  if (runtimeType === 'comment') return 'color-mix(in oklab, #f97316 12%, var(--background))';
  if (runtimeType === 'start') return 'color-mix(in oklab, var(--primary) 18%, var(--background))';
  if (runtimeType === 'end')
    return 'color-mix(in oklab, var(--muted-foreground) 22%, var(--background))';
  if (runtimeType === 'condition')
    return 'color-mix(in oklab, var(--primary) 13%, var(--background))';
  return 'color-mix(in oklab, var(--muted-foreground) 16%, var(--background))';
}

function getMinimapNodeStrokeColor(runtimeType: RuntimeNodeType | undefined) {
  if (runtimeType === 'comment') return 'color-mix(in oklab, #f97316 55%, var(--border))';
  if (runtimeType === 'start') return 'color-mix(in oklab, var(--primary) 34%, var(--border))';
  if (runtimeType === 'end')
    return 'color-mix(in oklab, var(--muted-foreground) 34%, var(--border))';
  return 'var(--border)';
}

function getMinimapNodeSize(runtimeType: RuntimeNodeType | undefined) {
  if (runtimeType === 'comment') {
    return {
      width: MINIMAP_COMMENT_NODE_WIDTH,
      height: MINIMAP_COMMENT_NODE_HEIGHT,
    };
  }
  return {
    width: MINIMAP_NODE_WIDTH,
    height: MINIMAP_NODE_HEIGHT,
  };
}

const minimapNodeRects = computed(() =>
  nodes.value.map((node) => {
    const runtimeType = node.data?.runtime_type as RuntimeNodeType | undefined;
    const size = getMinimapNodeSize(runtimeType);
    return {
      id: node.id,
      x: node.position.x,
      y: node.position.y,
      width: size.width,
      height: size.height,
      fill: getMinimapNodeColor(runtimeType),
      stroke: getMinimapNodeStrokeColor(runtimeType),
    };
  })
);

const minimapViewportRect = computed(() => {
  if (!canvasSize.width || !canvasSize.height || !viewportState.zoom) return null;
  return {
    x: -viewportState.x / viewportState.zoom,
    y: -viewportState.y / viewportState.zoom,
    width: canvasSize.width / viewportState.zoom,
    height: canvasSize.height / viewportState.zoom,
  };
});

const minimapBounds = computed(() => {
  const rects = [...minimapNodeRects.value];
  if (minimapViewportRect.value) {
    rects.push({
      id: '__viewport__',
      ...minimapViewportRect.value,
      fill: 'transparent',
      stroke: 'transparent',
    });
  }
  if (rects.length === 0) {
    return { x: 0, y: 0, width: 1, height: 1 };
  }
  const minX = Math.min(...rects.map((rect) => rect.x)) - MINIMAP_PADDING;
  const minY = Math.min(...rects.map((rect) => rect.y)) - MINIMAP_PADDING;
  const maxX = Math.max(...rects.map((rect) => rect.x + rect.width)) + MINIMAP_PADDING;
  const maxY = Math.max(...rects.map((rect) => rect.y + rect.height)) + MINIMAP_PADDING;
  return {
    x: minX,
    y: minY,
    width: Math.max(maxX - minX, 1),
    height: Math.max(maxY - minY, 1),
  };
});

const minimapViewBox = computed(() => {
  const bounds = minimapBounds.value;
  return `${bounds.x} ${bounds.y} ${bounds.width} ${bounds.height}`;
});

const definition = computed(() => flowToDefinition(nodes.value, edges.value));

const formattedDefinition = computed(() => JSON.stringify(definition.value, null, 2));
interface WorkflowValidationIssue {
  message: string;
  nodeId?: string;
  fieldPath?: string;
  source: 'local' | 'runtime';
}

function inferValidationNodeId(message: string) {
  const explicit = [...nodes.value]
    .toSorted((left, right) => right.id.length - left.id.length)
    .find(
      (node) =>
        message.includes(node.id) || (node.data?.title && message.includes(String(node.data.title)))
    );
  if (explicit) return explicit.id;
  if (message.includes('start') || message.includes('开始')) {
    return nodes.value.find((node) => node.data?.runtime_type === 'start')?.id;
  }
  if (message.includes('end') || message.includes('结束')) {
    return nodes.value.find((node) => node.data?.runtime_type === 'end')?.id;
  }
  return undefined;
}

const localValidationIssues = computed<WorkflowValidationIssue[]>(() =>
  validateWorkflowDefinition(definition.value).map((message) => ({
    message,
    nodeId: inferValidationNodeId(message),
    source: 'local',
  }))
);
const validationIssues = computed<WorkflowValidationIssue[]>(() => [
  ...localValidationIssues.value,
  ...runtimeValidationErrors.value.map((error) => ({
    message: error.message || '定义不完整',
    nodeId: error.node_id || undefined,
    fieldPath: error.field_path || undefined,
    source: 'runtime' as const,
  })),
]);
const isDirty = computed(
  () => workflowStore.isDirty || lastSavedDefinition.value !== formattedDefinition.value
);
watch(formattedDefinition, () => {
  runtimeValidationErrors.value = [];
});

watch(
  validationIssues,
  (issues) => {
    const messages: Record<string, string> = {};
    for (const issue of issues) {
      if (issue.nodeId && !messages[issue.nodeId]) {
        messages[issue.nodeId] = issue.fieldPath
          ? `${issue.message}（${issue.fieldPath}）`
          : issue.message;
      }
    }
    workflowStore.replaceValidationFeedback(messages);
  },
  { immediate: true }
);

function setDefinition(nextDefinition: WorkflowDefinition) {
  workflowState.loadDefinition(nextDefinition);
}

async function loadWorkflow() {
  if (!workflowId.value) {
    setDefinition(createDefaultWorkflowDefinition());
    formData.name = '新工作流';
    formData.description = '';
    lastSavedDefinition.value = '';
    return;
  }

  try {
    await fetchWorkflow();
    const res = workflowRes.value;
    if (res) {
      formData.name = res.name || '';
      formData.description = res.description || '';
      setDefinition(parseWorkflowDefinition(getRunnableWorkflowDefinition(res)));
      lastSavedDefinition.value = formattedDefinition.value;
    }
  } catch (error) {
    toast.error('加载工作流失败');
    setDefinition(createDefaultWorkflowDefinition());
  }
}

async function initializeWorkflow() {
  try {
    await workflowRuntimeContract.load();
    await loadWorkflow();
  } catch (error) {
    toast.error(extractErrorMessage(error, '加载工作流组件失败'));
  }
}

async function handleSave() {
  if (saving.value) return false;
  if (!formData.name.trim()) {
    toast.error('请输入工作流名称');
    return false;
  }

  const errors = validateWorkflowDefinition(definition.value);
  if (errors.length > 0) {
    toast.error(errors[0]);
    return false;
  }
  saving.value = true;
  try {
    if (!(await validateDefinitionWithRuntime())) {
      return false;
    }
    const workflowDefinition = formattedDefinition.value;
    if (workflowId.value) {
      await SaveWorkflow(workflowId.value, {
        name: formData.name,
        description: formData.description,
        definition: workflowDefinition,
      });
      lastSavedDefinition.value = formattedDefinition.value;
      workflowStore.markSaved();
      toast.success('保存成功');
      return true;
    }

    const res = await CreateWorkflow({
      name: formData.name,
      description: formData.description,
      definition: workflowDefinition,
    });
    if (res) {
      workflowId.value = String(res.id);
      lastSavedDefinition.value = formattedDefinition.value;
      workflowStore.markSaved();
      await router.replace({ path: '/mindcore/library/workflow', query: { id: String(res.id) } });
      toast.success('创建成功');
      return true;
    }
    return false;
  } catch (error) {
    toast.error(extractErrorMessage(error, '保存失败'));
    return false;
  } finally {
    saving.value = false;
  }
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
    source: connection.source,
    target: connection.target,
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
  workflowStore.commitHistory();
}

function handleNodeDragStop({ node }: { node: WorkflowCanvasNode }) {
  const current = nodes.value.find((item) => item.id === node.id);
  if (!current?.data) return;
  workflowStore.updateNode(node.id, {
    position: node.position,
    data: {
      ...current.data,
      position: node.position,
    },
  });
}

function isValidConnection(connection: Connection) {
  // Vue Flow 在导入已持久化连线时也会调用该钩子。此处只做结构与类型预校验，
  // 重复连线仍由 handleConnect 在用户提交时拒绝。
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
  )
    return;
  workflowState.selectNode(null);
}

// 拖拽添加节点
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

  // 使用 Vue Flow 实例的 screenToFlowCoordinate 转换坐标
  const requestedPosition = vueFlowInstance.value?.screenToFlowCoordinate({
    x: event.clientX,
    y: event.clientY,
  }) || { x: event.clientX, y: event.clientY };

  const position = findOpenNodePosition(nodes.value, requestedPosition, type);
  const node = workflowState.addNodeToCanvas(type, position);
  if (node) {
    rememberNodeType(type);
    workflowState.selectNode(node.id);
    focusNewNode(position, type);
  }
}

function handleDragOver(event: DragEvent) {
  event.preventDefault();
}

function getCanvasCenterPosition(offset = { x: 0, y: 0 }) {
  const canvasEl = document.querySelector(`#${WORKFLOW_FLOW_ID} .vue-flow`) as HTMLElement | null;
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

// 从面板添加节点（在画布可视区域中心）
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
  // 选中新添加的节点
  if (node) {
    rememberNodeType(type);
    workflowState.selectNode(node.id);
    focusNewNode(position, type);
  }
}

function addCommentNode() {
  const position = findOpenNodePosition(nodes.value, getCanvasCenterPosition(), 'comment');
  const node = workflowState.addNodeToCanvas('comment', position);
  if (!node) return;
  workflowState.selectNode(node.id);
  focusNewNode(position, 'comment');
}

function duplicateSelectedNode() {
  const currentNode = workflowStore.selectedNode;
  if (!currentNode?.data || ['start', 'end', 'comment'].includes(currentNode.data.runtime_type)) {
    return;
  }
  const nextId = `node-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`;
  const position = findOpenNodePosition(
    nodes.value,
    { x: currentNode.position.x + 48, y: currentNode.position.y + 32 },
    currentNode.data.runtime_type
  );
  workflowStore.addNode({
    ...currentNode,
    id: nextId,
    position,
    data: structuredClone(currentNode.data),
  });
  workflowState.selectNode(nextId);
  focusNewNode(position, currentNode.data.runtime_type);
}

function deleteSelectedNode() {
  const currentNode = workflowStore.selectedNode;
  const selectedEdges = edges.value.filter((edge) =>
    Boolean((edge as WorkflowCanvasEdge & { selected?: boolean }).selected)
  );
  if (currentNode?.data && ['start', 'end'].includes(currentNode.data.runtime_type)) {
    toast.info('开始和结束节点不能删除');
    return;
  }
  if (currentNode) workflowStore.removeNode(currentNode.id);
  for (const edge of selectedEdges) workflowStore.removeEdge(edge.id);
}

// 节点拖拽到画布
const draggingNodeType = shallowRef<RuntimeNodeType | null>(null);

function onNodeDragStart(event: DragEvent, type: RuntimeNodeType) {
  if (!event.dataTransfer) return;
  draggingNodeType.value = type;
  event.dataTransfer.effectAllowed = 'move';
  event.dataTransfer.setData('application/node-type', type);
}

function onNodeDragEnd() {
  draggingNodeType.value = null;
}

// 按连接关系分层布局：主链路从左到右，同一分支在同列纵向排列。
function autoLayout() {
  const layoutNodes = nodes.value.filter((node) => node.data?.runtime_type !== 'comment');
  if (layoutNodes.length === 0) return;

  const nodeIDs = new Set(layoutNodes.map((node) => node.id));
  const incoming = new Map(layoutNodes.map((node) => [node.id, 0]));
  const outgoing = new Map(layoutNodes.map((node) => [node.id, [] as string[]]));
  for (const edge of edges.value) {
    const source = String(edge.source);
    const target = String(edge.target);
    if (!nodeIDs.has(source) || !nodeIDs.has(target)) continue;
    outgoing.get(source)?.push(target);
    incoming.set(target, (incoming.get(target) || 0) + 1);
  }

  const nodeOrder = new Map(layoutNodes.map((node, index) => [node.id, index]));
  const queue = layoutNodes
    .filter((node) => (incoming.get(node.id) || 0) === 0)
    .toSorted((left, right) => {
      if (left.data?.runtime_type === 'start') return -1;
      if (right.data?.runtime_type === 'start') return 1;
      return (nodeOrder.get(left.id) || 0) - (nodeOrder.get(right.id) || 0);
    })
    .map((node) => node.id);
  const rank = new Map(queue.map((id) => [id, 0]));
  const visited = new Set<string>();

  while (queue.length) {
    const source = queue.shift()!;
    visited.add(source);
    for (const target of outgoing.get(source) || []) {
      rank.set(target, Math.max(rank.get(target) || 0, (rank.get(source) || 0) + 1));
      incoming.set(target, (incoming.get(target) || 0) - 1);
      if ((incoming.get(target) || 0) === 0) queue.push(target);
    }
  }

  let fallbackRank = Math.max(0, ...rank.values());
  for (const node of layoutNodes) {
    if (visited.has(node.id)) continue;
    fallbackRank += 1;
    rank.set(node.id, fallbackRank);
  }

  const layers = new Map<number, WorkflowCanvasNode[]>();
  for (const node of layoutNodes) {
    const layer = rank.get(node.id) || 0;
    layers.set(layer, [...(layers.get(layer) || []), node]);
  }

  const nextPositions = new Map<string, { x: number; y: number }>();
  for (const [layer, layerNodes] of [...layers.entries()].toSorted(([left], [right]) => left - right)) {
    let y = 80;
    for (const node of layerNodes.toSorted((left, right) => left.position.y - right.position.y)) {
      nextPositions.set(node.id, { x: 80 + layer * 440, y });
      y += estimatedNodeSize(node.data?.runtime_type).height + 56;
    }
  }

  workflowStore.replaceNodes(
    nodes.value.map((node): WorkflowCanvasNode => {
      const position = nextPositions.get(node.id);
      if (!position) return node;
      const data = node.data as WorkflowCanvasData;
      return {
        ...node,
        position,
        data: {
          ...data,
          position,
        },
      };
    })
  );
  setTimeout(() => fitView(), 150);
}

function isEditableTarget(target: EventTarget | null) {
  const element = target instanceof HTMLElement ? target : null;
  return Boolean(element?.closest('input, textarea, select, [contenteditable="true"], .noflow'));
}

function handleEditorKeydown(event: KeyboardEvent) {
  if (isEditableTarget(event.target)) return;

  const modifier = event.metaKey || event.ctrlKey;
  if (modifier && event.code === 'KeyZ') {
    event.preventDefault();
    event.stopImmediatePropagation();
    if (event.shiftKey) workflowStore.redo();
    else workflowStore.undo();
    return;
  }
  if (modifier && event.code === 'KeyY') {
    event.preventDefault();
    event.stopImmediatePropagation();
    workflowStore.redo();
    return;
  }
  if (modifier && event.code === 'KeyD') {
    event.preventDefault();
    duplicateSelectedNode();
    return;
  }
  if (modifier && event.code === 'KeyS') {
    event.preventDefault();
    void handleSave();
    return;
  }
  if (modifier && event.code === 'Equal') {
    event.preventDefault();
    zoomIn();
    return;
  }
  if (modifier && event.code === 'Minus') {
    event.preventDefault();
    zoomOut();
    return;
  }
  if (modifier && event.code === 'Digit0') {
    event.preventDefault();
    zoomReset(1);
    return;
  }
  if (modifier && event.code === 'Digit1') {
    event.preventDefault();
    fitView();
    return;
  }
  if (!modifier && event.code === 'KeyF' && workflowStore.selectedNode) {
    event.preventDefault();
    focusNodeOnCanvas(workflowStore.selectedNode.id);
    return;
  }
  if (!modifier && event.key === '?') {
    event.preventDefault();
    showShortcutHelp.value = !showShortcutHelp.value;
    return;
  }
  if (event.key === 'Delete' || event.key === 'Backspace') {
    if (
      !workflowStore.selectedNode &&
      !edges.value.some((edge) =>
        Boolean((edge as WorkflowCanvasEdge & { selected?: boolean }).selected)
      )
    )
      return;
    event.preventDefault();
    event.stopImmediatePropagation();
    deleteSelectedNode();
    return;
  }
  if (event.key === 'Escape') {
    if (showRunPanel.value) {
      showRunPanel.value = false;
      return;
    }
    workflowState.selectNode(null);
    showNodePalette.value = false;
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

async function validateDefinitionWithRuntime() {
  const res = await ValidateWorkflowDefinition({
    workflow_id: workflowId.value || undefined,
    definition: formattedDefinition.value,
  });
  if (!res?.is_valid) {
    runtimeValidationErrors.value = res?.errors || [];
    const firstNodeId = runtimeValidationErrors.value.find((error) => error.node_id)?.node_id;
    if (firstNodeId) focusNodeOnCanvas(firstNodeId);
    toast.error(formatBackendValidationError(res?.errors || []));
    return false;
  }
  runtimeValidationErrors.value = [];
  return true;
}

async function openRunPanel() {
  const firstIssue = localValidationIssues.value[0];
  if (firstIssue) {
    focusValidationIssue(firstIssue);
    toast.error(firstIssue.message);
    return;
  }

  if (!workflowId.value || isDirty.value) {
    if (!(await handleSave())) return;
  } else {
    try {
      if (!(await validateDefinitionWithRuntime())) return;
    } catch (error) {
      toast.error(extractErrorMessage(error, '运行校验失败'));
      return;
    }
  }

  showRunPanel.value = true;
}

function extractErrorMessage(error: unknown, fallback: string): string {
  if (error instanceof Error) {
    return error.message || fallback;
  }
  if (typeof error === 'string') {
    return error || fallback;
  }
  // Kratos HTTP error: { code, reason, message, metadata }
  const err = error as Record<string, unknown>;
  if (err?.message && typeof err.message === 'string') {
    return err.message;
  }
  return fallback;
}

function focusNodeOnCanvas(nodeId: string) {
  const node = nodes.value.find((item) => item.id === nodeId);
  if (!node) return;
  workflowState.selectNode(nodeId);
  vueFlowInstance.value?.fitView?.({
    nodes: [node],
    duration: 280,
    padding: 0.8,
    maxZoom: 1.05,
  });
}

function focusValidationIssue(issue: WorkflowValidationIssue) {
  if (issue.nodeId) focusNodeOnCanvas(issue.nodeId);
}

function syncCanvasViewport() {
  const instance = vueFlowInstance.value;
  if (!instance) return;

  const viewport = instance.getViewport();
  viewportState.x = viewport.x;
  viewportState.y = viewport.y;
  viewportState.zoom = viewport.zoom;

  const canvasEl = document.querySelector('.workflow-canvas') as HTMLElement | null;
  canvasSize.width = canvasEl?.clientWidth || 0;
  canvasSize.height = canvasEl?.clientHeight || 0;
}

function onInit(instance: any) {
  vueFlowInstance.value = instance;
  syncCanvasViewport();
  instance.onViewportChange((viewport: { x: number; y: number; zoom: number }) => {
    viewportState.x = viewport.x;
    viewportState.y = viewport.y;
    viewportState.zoom = viewport.zoom;
    const canvasEl = document.querySelector('.workflow-canvas') as HTMLElement | null;
    canvasSize.width = canvasEl?.clientWidth || canvasSize.width;
    canvasSize.height = canvasEl?.clientHeight || canvasSize.height;
  });
}

// 点击画布空白区域关闭下拉菜单和面板
function closeDropdowns() {
  zoomDropdownOpen.value = false;
  showPanModePopover.value = false;
  showNodePalette.value = false;
  showShortcutHelp.value = false;
}

function handleBeforeUnload(event: BeforeUnloadEvent) {
  if (!isDirty.value) return;
  event.preventDefault();
  event.returnValue = '';
}

onBeforeRouteLeave(async () => {
  if (!isDirty.value) return true;
  return confirm.show({
    title: '还有未保存的更改',
    content: '离开后，本次修改将丢失。',
    confirmText: '仍然离开',
    cancelText: '继续编辑',
    confirmVariant: 'destructive',
  });
});

onMounted(async () => {
  workflowId.value = (route.query.id as string) || '';
  await initializeWorkflow();
  if (route.query.run === '1') await openRunPanel();
  window.addEventListener('resize', syncCanvasViewport);
  window.addEventListener('keydown', handleEditorKeydown);
  window.addEventListener('beforeunload', handleBeforeUnload);
});

onUnmounted(() => {
  window.removeEventListener('resize', syncCanvasViewport);
  window.removeEventListener('keydown', handleEditorKeydown);
  window.removeEventListener('beforeunload', handleBeforeUnload);
});
</script>

<template>
  <div class="workflow-editor-shell flex h-full min-h-0 flex-col overflow-hidden bg-canvas">
    <!-- 主内容区 -->
    <div v-if="loading" class="flex flex-1 items-center justify-center">
      <div
        class="h-8 w-8 animate-spin rounded-full border-4 border-[var(--hairline)] border-t-primary"
      />
    </div>

    <div v-else class="relative flex min-h-0 flex-1 overflow-hidden" @click="closeDropdowns">
      <WorkflowNodeCatalog
        v-if="showNodePalette"
        docked
        :categories="catalogNodeCategories"
        :search-term="nodeSearchKeyword"
        :dragging-node-type="draggingNodeType"
        :disabled-node-types="disabledCatalogNodeTypes"
        class="pointer-events-auto relative z-30 h-full w-80 shrink-0"
        @update:search-term="nodeSearchKeyword = $event"
        @select="addNodeFromPalette"
        @drag-start="onNodeDragStart"
        @drag-end="onNodeDragEnd"
      />

      <!-- 中间画布区域 -->
      <main class="relative min-w-0 flex-1" @drop="handleDrop" @dragover="handleDragOver">
        <Canvas
          :id="WORKFLOW_FLOW_ID"
          v-model:nodes="nodes"
          v-model:edges="edges"
          class="workflow-canvas h-full bg-canvas"
          :node-types="nodeTypes"
          :edge-types="edgeTypes"
          :snap-to-grid="true"
          :snap-grid="[16, 16]"
          :pan-on-drag="isPanOnDrag"
          :pan-on-scroll="isPanOnScroll"
          :pan-on-scroll-mode="'free' as any"
          :zoom-on-scroll="isZoomOnScroll"
          :zoom-on-pinch="true"
          :is-valid-connection="isValidConnection"
          :select-nodes-on-drag="false"
          :delete-key-code="null"
          @connect="handleConnect"
          @edges-delete="handleEdgesDelete"
          @node-drag-stop="handleNodeDragStop"
          @node-click="handleNodeClick"
          @pane-click="handlePaneClick"
          @init="onInit"
        />

        <!-- 验证错误提示 -->
        <div
          v-if="validationIssues.length"
          class="absolute left-4 top-4 z-10 w-[min(420px,calc(100%-32px))] overflow-hidden rounded-lg border border-destructive/25 bg-background shadow-lg"
          role="alert"
          @click.stop
        >
          <div
            class="flex items-center gap-2 border-b border-destructive/15 px-3 py-2 text-sm font-medium text-destructive"
          >
            <CircleAlert class="size-4 shrink-0" />
            <span>需要处理 {{ validationIssues.length }} 个问题</span>
          </div>
          <div class="flex flex-col p-1.5">
            <Button
              v-for="issue in validationIssues.slice(0, 3)"
              :key="`${issue.source}-${issue.nodeId || 'workflow'}-${issue.message}`"
              type="button"
              variant="ghost"
              size="sm"
              class="h-auto min-h-8 justify-start whitespace-normal px-2 py-1.5 text-left text-xs font-normal text-muted-foreground hover:text-foreground"
              @click="focusValidationIssue(issue)"
            >
              <span class="line-clamp-2">{{ issue.message }}</span>
              <Focus v-if="issue.nodeId" class="ml-auto size-3.5 shrink-0" />
            </Button>
            <div
              v-if="validationIssues.length > 3"
              class="px-2 py-1 text-[11px] text-muted-foreground"
            >
              还有 {{ validationIssues.length - 3 }} 个问题
            </div>
          </div>
        </div>

        <!-- 底部浮动工具栏 -->
        <div
          class="pointer-events-none absolute bottom-4 left-0 z-20 flex w-full justify-center px-2"
        >
          <div class="pointer-events-auto flex items-center gap-2" @click.stop>
            <!-- 左侧工具组 -->
            <div
              class="flex h-10 items-center gap-0.5 rounded-2xl border border-[var(--hairline)] bg-surface/95 px-1.5 shadow-[var(--popover-shadow)] backdrop-blur"
            >
              <!-- 鼠标/触控板切换 -->
              <Popover v-model:open="showPanModePopover">
                <PopoverTrigger as-child>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="h-8 gap-1 rounded-lg px-2 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                  >
                    <Mouse v-if="panMode === 'mouse'" class="h-4 w-4" />
                    <Touchpad v-else class="h-4 w-4" />
                    <ChevronDown class="h-3.5 w-3.5 text-muted-foreground" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent
                  side="top"
                  align="start"
                  :side-offset="8"
                  class="w-[min(320px,calc(100vw-24px))] origin-bottom-left rounded-xl p-2 shadow-lg"
                >
                  <div class="flex flex-col gap-1">
                    <div class="flex flex-col gap-0.5 px-2 pb-1.5 pt-0.5">
                      <h2 class="text-sm font-semibold leading-none text-foreground">交互模式</h2>
                      <p class="text-[11px] leading-4 text-muted-foreground">
                        选择与你当前设备匹配的画布操作方式
                      </p>
                    </div>
                    <ToggleGroup
                      type="single"
                      :model-value="panMode"
                      :spacing="1"
                      class="flex w-full flex-col items-stretch gap-1"
                      @update:model-value="
                        (value) => {
                          if (value === 'mouse' || value === 'pad') setPanMode(value);
                        }
                      "
                    >
                      <ToggleGroupItem
                        value="mouse"
                        aria-label="使用鼠标模式"
                        class="group/mode h-auto min-h-14 w-full shrink justify-start gap-2.5 whitespace-normal rounded-lg px-2.5 py-2 text-left hover:bg-muted/70 data-[state=on]:bg-accent data-[state=on]:text-accent-foreground"
                      >
                        <span
                          class="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground transition-colors group-data-[state=on]/mode:bg-primary/10 group-data-[state=on]/mode:text-primary"
                        >
                          <Mouse class="size-4" />
                        </span>
                        <span class="flex min-w-0 flex-1 flex-col gap-0.5">
                          <span class="text-sm font-medium leading-5">鼠标模式</span>
                          <span class="truncate text-[11px] font-normal text-muted-foreground">
                            左键拖动画布 · 滚轮缩放
                          </span>
                        </span>
                        <CircleCheck
                          class="size-4 shrink-0 text-primary opacity-0 transition-opacity group-data-[state=on]/mode:opacity-100"
                        />
                      </ToggleGroupItem>
                      <ToggleGroupItem
                        value="pad"
                        aria-label="使用触控板模式"
                        class="group/mode h-auto min-h-14 w-full shrink justify-start gap-2.5 whitespace-normal rounded-lg px-2.5 py-2 text-left hover:bg-muted/70 data-[state=on]:bg-accent data-[state=on]:text-accent-foreground"
                      >
                        <span
                          class="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground transition-colors group-data-[state=on]/mode:bg-primary/10 group-data-[state=on]/mode:text-primary"
                        >
                          <Touchpad class="size-4" />
                        </span>
                        <span class="flex min-w-0 flex-1 flex-col gap-0.5">
                          <span class="text-sm font-medium leading-5">触控板模式</span>
                          <span class="truncate text-[11px] font-normal text-muted-foreground">
                            双指移动画布 · 捏合缩放
                          </span>
                        </span>
                        <CircleCheck
                          class="size-4 shrink-0 text-primary opacity-0 transition-opacity group-data-[state=on]/mode:opacity-100"
                        />
                      </ToggleGroupItem>
                    </ToggleGroup>
                  </div>
                </PopoverContent>
              </Popover>
              <Separator orientation="vertical" class="mx-1 h-4" />
              <!-- 历史记录 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                    aria-label="撤销"
                    data-testid="workflow-undo"
                    :data-history-index="workflowStore.historyIndex"
                    :data-history-length="workflowStore.historyLength"
                    :disabled="!canUndo"
                    @click="workflowStore.undo()"
                  >
                    <Undo2 class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">撤销 · ⌘Z</TooltipContent>
              </Tooltip>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                    aria-label="重做"
                    data-testid="workflow-redo"
                    :disabled="!canRedo"
                    @click="workflowStore.redo()"
                  >
                    <Redo2 class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">重做 · ⇧⌘Z</TooltipContent>
              </Tooltip>
              <Separator orientation="vertical" class="mx-1 h-4" />
              <!-- 缩放 -->
              <DropdownMenu v-model:open="zoomDropdownOpen">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <DropdownMenuTrigger as-child>
                      <Button
                        variant="ghost"
                        size="sm"
                        class="h-8 w-16 gap-1 px-2 text-xs text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                      >
                        {{ Math.round(zoom * 100) }}%
                        <ChevronDown />
                      </Button>
                    </DropdownMenuTrigger>
                  </TooltipTrigger>
                  <TooltipContent side="top" class="rounded-lg">缩放控制</TooltipContent>
                </Tooltip>
                <DropdownMenuContent side="top" align="start" class="w-32">
                  <DropdownMenuGroup>
                    <DropdownMenuItem @select="zoomReset(0.5)">50%</DropdownMenuItem>
                    <DropdownMenuItem @select="zoomReset(1)">
                      100%
                      <DropdownMenuShortcut>⌘0</DropdownMenuShortcut>
                    </DropdownMenuItem>
                    <DropdownMenuItem @select="zoomReset(1.5)">150%</DropdownMenuItem>
                    <DropdownMenuItem @select="zoomReset(2)">200%</DropdownMenuItem>
                  </DropdownMenuGroup>
                  <DropdownMenuSeparator />
                  <DropdownMenuGroup>
                    <DropdownMenuItem @select="zoomIn">
                      放大
                      <DropdownMenuShortcut>⌘+</DropdownMenuShortcut>
                    </DropdownMenuItem>
                    <DropdownMenuItem @select="zoomOut">
                      缩小
                      <DropdownMenuShortcut>⌘−</DropdownMenuShortcut>
                    </DropdownMenuItem>
                    <DropdownMenuItem @select="fitView">
                      适应视图
                      <DropdownMenuShortcut>⌘1</DropdownMenuShortcut>
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                </DropdownMenuContent>
              </DropdownMenu>
              <!-- 适应视图 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                    aria-label="适应视图"
                    @click="fitView"
                  >
                    <Focus class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">适应视图 · ⌘1</TooltipContent>
              </Tooltip>
              <!-- 小地图 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                    :class="{ 'bg-pill-active text-foreground': showMinimap }"
                    aria-label="切换小地图"
                    @click="toggleMinimap"
                  >
                    <MapIcon class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">小地图</TooltipContent>
              </Tooltip>
              <!-- 收起或展开全部节点 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                    :disabled="collapsibleNodes.length === 0"
                    :aria-label="allNodesCollapsed ? '展开全部节点' : '收起全部节点'"
                    @click="toggleAllNodesCollapsed"
                  >
                    <Maximize2 v-if="allNodesCollapsed" class="h-4 w-4" />
                    <Minimize2 v-else class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">
                  {{ allNodesCollapsed ? '展开全部节点' : '收起全部节点' }}
                </TooltipContent>
              </Tooltip>
              <!-- 快速添加注释 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                    aria-label="添加注释"
                    @click="addCommentNode"
                  >
                    <StickyNote class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">添加注释</TooltipContent>
              </Tooltip>
              <!-- 优化布局 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-8 w-8 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                    aria-label="优化节点布局"
                    @click="autoLayout"
                  >
                    <LayoutGrid class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">优化布局</TooltipContent>
              </Tooltip>
              <Separator orientation="vertical" class="mx-1 h-4" />
              <!-- 添加节点 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="h-8 gap-1 rounded-lg bg-accent-soft px-3 text-xs text-pill-active-icon hover:bg-pill-active"
                    :aria-pressed="showNodePalette"
                    @click="showNodePalette = !showNodePalette"
                  >
                    <Plus class="h-3.5 w-3.5" />
                    添加节点
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">添加节点</TooltipContent>
              </Tooltip>
              <Separator orientation="vertical" class="mx-1 h-4" />
              <Button
                type="button"
                size="sm"
                class="h-8 gap-1 rounded-lg px-3 text-xs"
                :disabled="saving"
                @click="openRunPanel"
              >
                <Play data-icon="inline-start" />
                运行
              </Button>
              <Separator orientation="vertical" class="mx-1 h-4" />
              <Popover v-model:open="showShortcutHelp">
                <PopoverTrigger as-child>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    class="size-8 text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                    aria-label="查看快捷键"
                  >
                    <CircleHelp class="size-4" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent side="top" align="end" :side-offset="10" class="w-72 p-3">
                  <div class="mb-3 text-sm font-semibold">画布快捷键</div>
                  <div class="grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-2 text-xs">
                    <span class="text-muted-foreground">保存</span><Kbd>⌘ S</Kbd>
                    <span class="text-muted-foreground">撤销 / 重做</span><Kbd>⌘ Z / ⇧⌘ Z</Kbd>
                    <span class="text-muted-foreground">复制节点</span><Kbd>⌘ D</Kbd>
                    <span class="text-muted-foreground">删除节点或连线</span><Kbd>⌫</Kbd>
                    <span class="text-muted-foreground">定位选中节点</span><Kbd>F</Kbd>
                    <span class="text-muted-foreground">适应视图</span><Kbd>⌘ 1</Kbd>
                  </div>
                </PopoverContent>
              </Popover>
            </div>
          </div>
        </div>

        <WorkflowRunPanel
          v-model:open="showRunPanel"
          :workflow-id="workflowId"
          @focus-node="focusNodeOnCanvas"
        />

        <!-- 小地图 -->
        <div
          v-if="showMinimap"
          class="pointer-events-auto absolute bottom-20 right-4 z-20 h-[142px] w-[210px] overflow-hidden rounded-lg border border-border bg-background shadow-sm"
        >
          <svg
            class="h-full w-full"
            :viewBox="minimapViewBox"
            role="img"
            aria-label="工作流小地图"
            preserveAspectRatio="xMidYMid meet"
          >
            <rect
              :x="minimapBounds.x"
              :y="minimapBounds.y"
              :width="minimapBounds.width"
              :height="minimapBounds.height"
              fill="var(--background)"
              rx="24"
            />
            <rect
              v-for="rect in minimapNodeRects"
              :key="rect.id"
              :x="rect.x"
              :y="rect.y"
              :width="rect.width"
              :height="rect.height"
              rx="14"
              :fill="rect.fill"
              :stroke="rect.stroke"
              opacity="0.92"
              stroke-width="2"
              vector-effect="non-scaling-stroke"
            />
            <rect
              v-if="minimapViewportRect"
              :x="minimapViewportRect.x"
              :y="minimapViewportRect.y"
              :width="minimapViewportRect.width"
              :height="minimapViewportRect.height"
              fill="color-mix(in oklab, var(--ring) 10%, transparent)"
              stroke="var(--ring)"
              stroke-width="2"
              vector-effect="non-scaling-stroke"
              rx="18"
            />
          </svg>
        </div>
      </main>
    </div>
  </div>
</template>

<style scoped>
:deep(.vue-flow__background) {
  fill: #94a3b8;
  fill-opacity: 0.5;
}

:deep(.vue-flow__edge-path) {
  stroke: color-mix(in oklab, var(--muted-foreground) 56%, transparent);
  stroke-width: 1.75;
  stroke-linecap: round;
}

:deep(.vue-flow__connection-path) {
  stroke: var(--primary);
  stroke-width: 2;
  stroke-linecap: round;
}

:deep(.vue-flow__node) {
  cursor: default;
}
</style>
