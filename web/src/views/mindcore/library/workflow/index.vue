<script setup lang="ts">
import { computed, markRaw, onMounted, onUnmounted, reactive, ref, shallowRef, watch } from 'vue';
import type { Connection } from '@vue-flow/core';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  ArrowLeft,
  ChevronDown,
  Clock,
  Copy,
  Download,
  Edit3,
  LayoutGrid,
  Map,
  MessageSquare,
  MoreHorizontal,
  Mouse,
  Play,
  Plus,
  Search,
  Share2,
  StickyNote,
  Touchpad,
  X,
  Users,
  Workflow,
} from 'lucide-vue-next';
import {
  CreateWorkflow,
  GetWorkflow,
  PublishWorkflow,
  RunWorkflow,
  SaveWorkflow,
  UpdateWorkflowMeta,
} from '@/api/mindcore/v1/workflow';
import { GetChatFlowRole, CreateChatFlowRole, UpdateChatFlowRole } from '@/api/mindcore/v1/folder';
import { Canvas } from '@/components/ai-elements/canvas';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { AlertCircle } from 'lucide-vue-next';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import {
  Card,
  CardContent,
} from '@/components/ui/card';
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Stepper,
  StepperItem,
  StepperSeparator,
} from '@/components/ui/stepper';
import IconPicker from '@/components/icon-picker/index.vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { getLucideIconComponent } from '@/utils/icons';
import NodeInspector from '@/components/workflow-editor/components/node-inspector/NodeInspector.vue';
import RunPanel from '@/components/workflow-editor/RunPanel.vue';
import ChatflowPanel from './ChatflowPanel.vue';
import WorkflowNode from '@/components/workflow-editor/WorkflowNode.vue';
import { NODE_REGISTRY } from '@/components/workflow-editor/registry';
import { useCanvasControls } from '@/components/workflow-editor/composables/useCanvasControls';
import { useWorkflowState } from '@/components/workflow-editor/composables/useWorkflowState';
import { useWorkflowStore } from '@/components/workflow-editor/stores/workflow';
import {
  collectInputVariables,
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

const route = useRoute();
const router = useRouter();
const WORKFLOW_FLOW_ID = 'mindcore-workflow-editor';

// Composables
const workflowState = useWorkflowState();
const workflowStore = useWorkflowStore();

// Vue Flow 实例
const vueFlowInstance = ref<any>(null);
const { zoom, zoomIn, zoomOut, zoomReset, fitView } = useCanvasControls(vueFlowInstance);

// 节点和边 — computed getter/setter 保持与 store 同步
const nodes = computed<WorkflowCanvasNode[]>({
  get: () => workflowStore.nodes as WorkflowCanvasNode[],
  set: (val) => { workflowStore.nodes = val as any; }
});
const edges = computed({
  get: () => workflowStore.edges as WorkflowCanvasEdge[],
  set: (val) => { workflowStore.edges = val as any; }
});

// 本地状态
const loading = shallowRef(false);
const publishing = shallowRef(false);
const running = shallowRef(false);
const workflowId = shallowRef('');

const runInputJson = shallowRef('{\n  "query": "你好"\n}');
const runId = shallowRef('');
const runStatus = shallowRef(0);
const runOutputJson = shallowRef('');
const runError = shallowRef('');
const lastSavedDefinition = shallowRef('');
const lastSavedTimestamp = shallowRef(0);
const runInputTouched = shallowRef(false);
const showRunPanel = shallowRef(false);
const runPanelMode = shallowRef<'workflow' | 'node'>('workflow');
const runTargetNodeId = shallowRef<string>('');
const zoomDropdownOpen = shallowRef(false);
const showPanModePopover = shallowRef(false);
const showNodePalette = shallowRef(false);
const nodeSearchKeyword = shallowRef('');
const showEditDialog = shallowRef(false);
const editFormData = reactive({
  name: '',
  description: '',
  icon_uri: '',
});
const updatedAt = shallowRef('');

// Chatflow 模式检测
const isChatflow = computed(() => route.query.mode === 'chatflow');
const chatflowRole = ref<any>(null);
const showChatflowPanel = shallowRef(false);
const showChatflowRolePanel = shallowRef(false);
const chatflowRoleForm = reactive({
  avatar_uri: '',
  opening_message: '',
  suggested_questions_json: '',
  background_image_uri: '',
  audio_config_json: '',
  user_input_config_json: '',
});

// 当 chatflowRole 加载后填充表单
watch(chatflowRole, (role) => {
  if (role) {
    chatflowRoleForm.avatar_uri = role.avatar_uri || '';
    chatflowRoleForm.opening_message = role.opening_message || '';
    chatflowRoleForm.suggested_questions_json = role.suggested_questions_json || '';
    chatflowRoleForm.background_image_uri = role.background_image_uri || '';
    chatflowRoleForm.audio_config_json = role.audio_config_json || '';
    chatflowRoleForm.user_input_config_json = role.user_input_config_json || '';
  }
}, { immediate: true });

async function handleSaveChatflowRole() {
  await saveChatflowRole({ ...chatflowRoleForm });
}

// 发布确认弹窗状态
const showPublishPopover = shallowRef(false);
const publishFormData = reactive({
  version_number: '',
  change_log: '',
});
const hasRunBeforePublish = shallowRef(false); // 标记是否在发布前试运行过

// 历史记录 Sheet 状态
const showHistorySheet = shallowRef(false);

// 小地图状态（持久化到 localStorage）
const MINIMAP_VISIBLE_KEY = 'workflow-minimap-visible';
const showMinimap = shallowRef(localStorage.getItem(MINIMAP_VISIBLE_KEY) !== 'false');
function toggleMinimap() {
  showMinimap.value = !showMinimap.value;
  localStorage.setItem(MINIMAP_VISIBLE_KEY, String(showMinimap.value));
}

// 鼠标/触控板模式（持久化）
const PAN_MODE_KEY = 'workflow-pan-mode';
const panMode = shallowRef<'mouse' | 'pad'>((localStorage.getItem(PAN_MODE_KEY) as 'mouse' | 'pad') || 'mouse');
function setPanMode(mode: 'mouse' | 'pad') {
  panMode.value = mode;
  localStorage.setItem(PAN_MODE_KEY, mode);
  showPanModePopover.value = false;
}
const isPanOnDrag = computed(() => panMode.value === 'mouse');
const isPanOnScroll = computed(() => panMode.value === 'pad');
const isZoomOnScroll = computed(() => panMode.value === 'mouse');

// 节点分类（对齐 Coze）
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
    if (categoryMap[item.category]) {
      categoryMap[item.category].items.push(item);
    }
  });
  return Object.values(categoryMap).filter((c) => c.items.length > 0);
});

// 搜索过滤后的节点分类
const filteredNodeCategories = computed(() => {
  const keyword = nodeSearchKeyword.value.trim().toLowerCase();
  if (!keyword) return nodeCategories.value;
  return nodeCategories.value
    .map((cat) => ({
      ...cat,
      items: cat.items.filter(
        (item) =>
          item.title.toLowerCase().includes(keyword) ||
          item.description.toLowerCase().includes(keyword)
      ),
    }))
    .filter((cat) => cat.items.length > 0);
});
const formData = reactive({
  name: '',
  description: '',
  icon_uri: '',
  current_version: 0,
});

const nodeTypes = {
  workflowNode: markRaw(WorkflowNode),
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
  if (runtimeType === 'end') return 'color-mix(in oklab, var(--muted-foreground) 22%, var(--background))';
  if (runtimeType === 'condition') return 'color-mix(in oklab, var(--primary) 13%, var(--background))';
  return 'color-mix(in oklab, var(--muted-foreground) 16%, var(--background))';
}

function getMinimapNodeStrokeColor(runtimeType: RuntimeNodeType | undefined) {
  if (runtimeType === 'comment') return 'color-mix(in oklab, #f97316 55%, var(--border))';
  if (runtimeType === 'start') return 'color-mix(in oklab, var(--primary) 34%, var(--border))';
  if (runtimeType === 'end') return 'color-mix(in oklab, var(--muted-foreground) 34%, var(--border))';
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

const minimapNodeRects = computed(() => nodes.value.map((node) => {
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
}));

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
  if (minimapViewportRect.value) rects.push(minimapViewportRect.value);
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

const selectedNode = computed(() => {
  const selectedId = workflowStore.selectedNodeId;
  if (!selectedId) return null;
  return nodes.value.find((node) => node.id === selectedId) || null;
});

const definition = computed(() => flowToDefinition(nodes.value, edges.value));

const formattedDefinition = computed(() => JSON.stringify(definition.value, null, 2));
const validationErrors = computed(() => validateWorkflowDefinition(definition.value));
const isDirty = computed(() => lastSavedDefinition.value !== formattedDefinition.value);
const canRun = computed(() => Boolean(workflowId.value) && formData.current_version > 0 && validationErrors.value.length === 0);

// 格式化最后保存时间
const lastSavedTime = computed(() => {
  if (!lastSavedTimestamp.value) return '--:--:--';
  const d = new Date(lastSavedTimestamp.value);
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`;
});
const runInputVariables = computed(() => collectInputVariables(definition.value));
const runTargetNode = computed(() => {
  if (runPanelMode.value !== 'node' || !runTargetNodeId.value) return null;
  return nodes.value.find((node) => node.id === runTargetNodeId.value) || null;
});
const runPanelInputVariables = computed(() => {
  if (runPanelMode.value !== 'node' || !runTargetNode.value) {
    return runInputVariables.value;
  }
  return collectNodeTestVariables(runTargetNode.value);
});

watch(
  runPanelInputVariables,
  (variables) => {
    if (runInputTouched.value) return;
    runInputJson.value = JSON.stringify(Object.fromEntries(variables.map((name) => [name, name === 'query' ? '你好' : ''])), null, 2);
  },
  { immediate: true }
);

function collectTemplateVariables(value: unknown) {
  if (typeof value !== 'string') return [];
  const variables = new Set<string>();
  const pattern = /\{\{\s*\.?([a-zA-Z_][\w.]*)\s*\}\}/g;
  for (const match of value.matchAll(pattern)) {
    const name = match[1]?.split('.')[0];
    if (name) variables.add(name);
  }
  return Array.from(variables);
}

function collectNodeTestVariables(node: WorkflowCanvasNode) {
  const data = node.data || {};
  const variables = new Set<string>();
  const add = (value: unknown) => {
    if (typeof value === 'string' && value.trim()) variables.add(value.trim().replace(/^{{\s*\.?/, '').replace(/\s*}}$/, ''));
  };
  const addTemplates = (...values: unknown[]) => {
    for (const value of values) {
      for (const variable of collectTemplateVariables(value)) variables.add(variable);
    }
  };

  switch (data.runtime_type) {
    case 'start':
      return runInputVariables.value;
    case 'llm':
      addTemplates(data.system_prompt, data.user_prompt_template);
      break;
    case 'knowledge_retrieval':
      add(data.query_variable || 'query');
      break;
    case 'condition':
      for (const condition of ((data.conditions as Array<Record<string, unknown>>) || [])) {
        add(condition.variable);
      }
      break;
    case 'http':
      addTemplates(data.url, data.body, JSON.stringify(data.headers || {}));
      break;
    case 'variable_assign':
      for (const assignment of ((data.assignments as Array<Record<string, unknown>>) || [])) {
        add(assignment.source_variable);
        addTemplates(assignment.expression);
      }
      break;
    case 'end':
      add(data.output_variable || 'answer');
      break;
    case 'question':
      addTemplates(data.question);
      break;
    case 'question_classifier':
      add(data.question_variable || 'query');
      break;
    case 'text_processor':
      addTemplates(data.template);
      if (Array.isArray(data.input_variables)) {
        for (const v of data.input_variables) add(v);
      }
      break;
    case 'database':
    case 'plugin':
    case 'sub_workflow':
      break;
    default:
      break;
  }

  return Array.from(variables).filter((name) => name && !name.includes(' '));
}

function setDefinition(nextDefinition: WorkflowDefinition) {
  workflowState.loadDefinition(nextDefinition);
}

async function loadWorkflow() {
  if (!workflowId.value) {
    // 自动创建并持久化，避免刷新丢失
    setDefinition(createDefaultWorkflowDefinition());
    formData.name = '新工作流';
    formData.description = '';
    formData.icon_uri = '';
    formData.current_version = 0;
    try {
      const draftDefinition = formattedDefinition.value;
      const appIdFromRoute = route.query.app_id ? Number(route.query.app_id) : 0;
      const res = await CreateWorkflow({
        name: formData.name,
        description: formData.description,
        draft_definition: draftDefinition,
        app_id: appIdFromRoute > 0 ? appIdFromRoute : undefined,
      });
      if (res) {
        workflowId.value = String(res.id);
        formData.current_version = res.current_version || 0;
        formData.icon_uri = res.icon_uri || '';
        lastSavedDefinition.value = formattedDefinition.value;
        lastSavedTimestamp.value = Date.now();
        updatedAt.value = res.updated_at || '';
        const query: Record<string, string> = { id: String(res.id) };
        if (appIdFromRoute > 0) query.app_id = String(appIdFromRoute);
        await router.replace({ path: '/mindcore/library/workflow', query });
      }
    } catch (error) {
      console.error('自动创建工作流失败', error);
      toast.error('创建工作流失败，数据仅保存在内存中');
    }
    return;
  }

  loading.value = true;
  try {
    const res = await GetWorkflow(workflowId.value);
    if (res) {
      formData.name = res.name || '';
      formData.description = res.description || '';
      formData.icon_uri = res.icon_uri || '';
      formData.current_version = res.current_version || 0;
      updatedAt.value = res.updated_at || '';
      setDefinition(parseWorkflowDefinition(res.draft_definition));
      lastSavedDefinition.value = formattedDefinition.value;
      lastSavedTimestamp.value = Date.now();
    }
  } catch (error) {
    console.error('加载工作流失败', error);
    toast.error('加载工作流失败');
    setDefinition(createDefaultWorkflowDefinition());
  } finally {
    loading.value = false;
  }
}

async function handleSave() {
  if (!formData.name.trim()) {
    toast.error('请输入工作流名称');
    return false;
  }

  const errors = validateWorkflowDefinition(definition.value);
  if (errors.length > 0) {
    toast.error(errors[0]);
    return false;
  }

  try {
    const draftDefinition = formattedDefinition.value;
    if (workflowId.value) {
      await SaveWorkflow(workflowId.value, {
        name: formData.name,
        description: formData.description,
        draft_definition: draftDefinition,
      });
      lastSavedDefinition.value = formattedDefinition.value;
      lastSavedTimestamp.value = Date.now();
      toast.success('保存成功');
      return true;
    }

    const appIdFromRoute = route.query.app_id ? Number(route.query.app_id) : 0;
    const res = await CreateWorkflow({
      name: formData.name,
      description: formData.description,
      draft_definition: draftDefinition,
      app_id: appIdFromRoute > 0 ? appIdFromRoute : undefined,
    });
    if (res) {
      workflowId.value = String(res.id);
      formData.current_version = res.current_version || 0;
      lastSavedDefinition.value = formattedDefinition.value;
      lastSavedTimestamp.value = Date.now();
      const query: Record<string, string> = { id: String(res.id) };
      if (appIdFromRoute > 0) query.app_id = String(appIdFromRoute);
      await router.replace({ path: '/mindcore/library/workflow', query });
      toast.success('创建成功');
      return true;
    }
    return false;
  } catch (error) {
    console.error('保存失败', error);
    toast.error(extractErrorMessage(error, '保存失败'));
    return false;
  }
}

// 打开发布确认弹窗
function openPublishPopover() {
  // 生成默认版本号
  const nextVersion = formData.current_version + 1;
  publishFormData.version_number = `v0.0.${nextVersion}`;
  publishFormData.change_log = '';
  showPublishPopover.value = true;
}

// 确认发布
async function confirmPublish() {
  if (!publishFormData.version_number.trim()) {
    toast.error('请输入版本号');
    return;
  }
  if (!publishFormData.change_log.trim()) {
    toast.error('请输入版本描述');
    return;
  }

  publishing.value = true;
  try {
    const saved = await handleSave();
    if (!saved) {
      throw new Error('保存失败');
    }
    const res = await PublishWorkflow(workflowId.value, {
      version_number: publishFormData.version_number,
      change_log: publishFormData.change_log,
    });
    formData.current_version = Number(res?.version?.version || formData.current_version + 1);
    showPublishPopover.value = false;
    toast.success('发布成功');
  } catch (error) {
    console.error('发布失败', error);
    toast.error(extractErrorMessage(error, '发布失败'));
  } finally {
    publishing.value = false;
  }
}

// 试运行后自动填充版本号
async function handleRunAndPublish() {
  showPublishPopover.value = false;
  await handleRun();
  hasRunBeforePublish.value = true;
  // 试运行完成后重新打开发布弹窗
  openPublishPopover();
}

async function handlePublish() {
  publishing.value = true;
  try {
    const saved = await handleSave();
    if (!saved) {
      throw new Error('保存失败');
    }
    const res = await PublishWorkflow(workflowId.value, {
      version_number: `v${formData.current_version + 1}`,
      change_log: '前端可视化编辑发布',
    });
    formData.current_version = Number(res?.version?.version || formData.current_version + 1);
    toast.success('发布成功');
  } catch (error) {
    console.error('发布失败', error);
    toast.error(extractErrorMessage(error, '发布失败'));
    throw error; // 重新抛出异常，让调用者知道发布失败
  } finally {
    publishing.value = false;
  }
}

async function handleRun() {
  // 对话流模式：展开对话面板
  if (isChatflow.value) {
    const saved = isDirty.value || !workflowId.value ? await handleSave() : true;
    if (!saved) return;
    showChatflowPanel.value = true;
    return;
  }

  showRunPanel.value = true;
  const saved = isDirty.value || !workflowId.value ? await handleSave() : true;
  if (!saved) return;

  if (formData.current_version <= 0) {
    await handlePublish();
    if (formData.current_version <= 0) return;
  }

  try {
    JSON.parse(runInputJson.value);
  } catch (error) {
    toast.error(`运行输入 JSON 格式错误: ${(error as Error).message}`);
    return;
  }

  running.value = true;
  runId.value = '';
  runStatus.value = 0;
  runOutputJson.value = '';
  runError.value = '';
  try {
    const res = await RunWorkflow(workflowId.value, {
      input_json: runInputJson.value,
    });
    runId.value = res?.run_id || '';
    runStatus.value = 2; // 同步执行，直接标记为已完成
    runOutputJson.value = prettyJson(res?.output_json || '');
    toast.success('运行完成');
  } catch (error) {
    console.error('运行失败', error);
    runError.value = extractErrorMessage(error, '运行失败');
    runStatus.value = 3;
    toast.error(runError.value);
  } finally {
    running.value = false;
  }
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
  const exists = edges.value.some((edge) => edge.source === connection.source && edge.target === connection.target);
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
  if (target.closest('.vue-flow__node') || target.closest('.workflow-node') || target.closest('.workflow-comment-node')) return;
  workflowState.selectNode(null);
}

// 拖拽添加节点
function handleDrop(event: DragEvent) {
  event.preventDefault();
  if (!event.dataTransfer) return;
  const type = event.dataTransfer.getData('application/node-type') as RuntimeNodeType;
  if (!type) return;

  // 使用 Vue Flow 实例的 screenToFlowCoordinate 转换坐标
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
  const canvasEl = document.querySelector('.vue-flow') as HTMLElement;
  const cw = canvasEl?.clientWidth || window.innerWidth;
  const ch = canvasEl?.clientHeight || window.innerHeight;
  return vueFlowInstance.value?.screenToFlowCoordinate({
    x: cw / 2 + offset.x,
    y: ch / 2 + offset.y,
  }) || { x: 0, y: 0 };
}

// 从面板添加节点（在画布可视区域中心）
function addNodeFromPalette(type: RuntimeNodeType) {
  const center = getCanvasCenterPosition();
  const node = workflowState.addNodeToCanvas(type, center);
  showNodePalette.value = false;
  // 选中新添加的节点
  if (node) workflowState.selectNode(node.id);
}

function addCommentNode() {
  const commentCount = nodes.value.filter((node) => node.data?.runtime_type === 'comment').length;
  const offset = Math.min(commentCount, 5) * 36;
  const node = workflowState.addNodeToCanvas('comment', getCanvasCenterPosition({ x: offset, y: offset }));
  if (node) workflowState.selectNode(node.id);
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

// 自动布局（先 fitView，再简单排列，最后再 fitView）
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
    return {
      ...node,
      position,
      data: {
        ...node.data,
        position,
      },
    };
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

function prettyJson(value: string) {
  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value;
  }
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

function handleRunInputChange(value: string) {
  runInputTouched.value = true;
  runInputJson.value = value;
}

function openRunPanel() {
  runPanelMode.value = 'workflow';
  runTargetNodeId.value = '';
  showRunPanel.value = true;
}

function openNodeRunPanel(nodeId: string) {
  const node = nodes.value.find((item) => item.id === nodeId);
  if (!node) return;
  runPanelMode.value = 'node';
  runTargetNodeId.value = nodeId;
  workflowState.selectNode(nodeId);
  showRunPanel.value = true;
  runInputTouched.value = false;
  runInputJson.value = JSON.stringify(
    Object.fromEntries(collectNodeTestVariables(node).map((name) => [name, name === 'query' ? '你好' : ''])),
    null,
    2
  );
}

function handleWorkflowTestNode(event: Event) {
  const nodeId = (event as CustomEvent<{ nodeId?: string }>).detail?.nodeId;
  if (!nodeId) return;
  openNodeRunPanel(nodeId);
}

function goBack() {
  router.push('/mindcore/library');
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

function openEditDialog() {
  editFormData.name = formData.name;
  editFormData.description = formData.description;
  editFormData.icon_uri = formData.icon_uri;
  showEditDialog.value = true;
}

async function handleSaveEdit() {
  if (!editFormData.name.trim()) {
    toast.error('请输入工作流名称');
    return;
  }

  try {
    if (workflowId.value) {
      const res = await UpdateWorkflowMeta(workflowId.value, {
        name: editFormData.name,
        description: editFormData.description,
        icon_uri: editFormData.icon_uri,
      });
      formData.name = res.name || editFormData.name;
      formData.description = res.description || editFormData.description;
      formData.icon_uri = res.icon_uri || editFormData.icon_uri;
      updatedAt.value = res.updated_at || '';
      toast.success('更新成功');
    }
    showEditDialog.value = false;
  } catch (error) {
    console.error('更新失败', error);
    toast.error(extractErrorMessage(error, '更新失败'));
  }
}

// 点击画布空白区域关闭下拉菜单和面板
function closeDropdowns() {
  zoomDropdownOpen.value = false;
  showPanModePopover.value = false;
  showNodePalette.value = false;
}

async function handleDuplicate() {
  toast.info('创建副本功能开发中');
}

function handleExport() {
  toast.info('导出功能开发中');
}

onMounted(() => {
  workflowId.value = (route.query.id as string) || '';
  loadWorkflow();
  if (isChatflow.value && workflowId.value) {
    loadChatflowRole();
  }
  window.addEventListener('resize', syncCanvasViewport);
  window.addEventListener('workflow:test-node', handleWorkflowTestNode);
});

async function loadChatflowRole() {
  if (!workflowId.value) return;
  try {
    const role = await GetChatFlowRole(Number(workflowId.value));
    chatflowRole.value = role;
  } catch {
    // 404 = no role config yet, normal
    chatflowRole.value = null;
  }
}

async function saveChatflowRole(data: any) {
  if (!workflowId.value) return;
  try {
    if (chatflowRole.value) {
      await UpdateChatFlowRole(Number(workflowId.value), data);
    } else {
      await CreateChatFlowRole(Number(workflowId.value), data);
    }
    await loadChatflowRole();
    toast.success('角色配置已保存');
  } catch (error: any) {
    toast.error('保存角色配置失败: ' + (error.message || '未知错误'));
  }
}

onUnmounted(() => {
  window.removeEventListener('resize', syncCanvasViewport);
  window.removeEventListener('workflow:test-node', handleWorkflowTestNode);
});
</script>

<template>
  <div class="workflow-editor-shell flex h-screen min-h-0 flex-col overflow-hidden bg-muted">
    <!-- 顶部工具栏 -->
    <header class="flex h-14 items-center justify-between border-b bg-background px-4">
      <!-- 左侧：返回 + 工作流信息 -->
      <div class="flex min-w-0 items-center gap-3">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 shrink-0" @click="goBack">
              <ArrowLeft class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>返回</TooltipContent>
        </Tooltip>

        <div v-if="loading" class="h-6 w-40 animate-pulse rounded bg-muted" />
        <div v-else class="flex min-w-0 items-center gap-3">
          <!-- 工作流图标 -->
          <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-primary text-primary-foreground">
            <component
              v-if="formData.icon_uri && getLucideIconComponent(formData.icon_uri)"
              :is="getLucideIconComponent(formData.icon_uri)"
              class="h-4 w-4"
            />
            <Workflow v-else class="h-4 w-4" />
          </div>

          <!-- 工作流名称和描述 -->
          <div class="flex min-w-0 flex-col">
            <div class="flex items-center gap-1.5">
              <h1 class="truncate text-sm font-semibold text-foreground">{{ formData.name }}</h1>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-6 w-6 shrink-0 text-muted-foreground hover:text-foreground" @click="openEditDialog">
                    <Edit3 class="h-3.5 w-3.5" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>编辑信息</TooltipContent>
              </Tooltip>
            </div>
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <span v-if="formData.description" class="truncate">{{ formData.description }}</span>
              <span v-else class="text-muted-foreground/60">暂无描述</span>
              <span class="text-muted-foreground/40">·</span>
              <span class="shrink-0">已自动保存 {{ lastSavedTime }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧：操作按钮组 -->
      <div class="flex items-center gap-1">
        <!-- 分享 -->
        <Tooltip>
          <TooltipTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-muted-foreground hover:text-foreground">
              <Share2 class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>分享</TooltipContent>
        </Tooltip>

        <!-- 历史 -->
        <Tooltip>
          <TooltipTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-muted-foreground hover:text-foreground" @click="showHistorySheet = true">
              <Clock class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>历史记录</TooltipContent>
        </Tooltip>

        <!-- 对话面板（仅 chatflow 模式） -->
        <Tooltip v-if="isChatflow">
          <TooltipTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-muted-foreground hover:text-foreground" :class="{ 'text-primary': showChatflowPanel }" @click="showChatflowPanel = !showChatflowPanel">
              <MessageSquare class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>对话</TooltipContent>
        </Tooltip>

        <!-- 角色配置（仅 chatflow 模式） -->
        <Tooltip v-if="isChatflow">
          <TooltipTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-muted-foreground hover:text-foreground" @click="showChatflowRolePanel = true">
              <Users class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>角色配置</TooltipContent>
        </Tooltip>

        <!-- 发布 -->
        <Popover v-model:open="showPublishPopover">
          <PopoverTrigger as-child>
            <LoadingButton 
              :loading="publishing" 
              size="sm"
              class="ml-1"
            >
              发布
            </LoadingButton>
          </PopoverTrigger>
          <PopoverContent class="w-80" align="end">
            <div class="space-y-4">
              <!-- 警告提示 -->
              <Alert v-if="!hasRunBeforePublish" class="border-amber-200 bg-amber-50 text-amber-800 [&>svg]:text-amber-600">
                <AlertCircle class="h-4 w-4" />
                <AlertTitle>发布前未试运行</AlertTitle>
                <AlertDescription>建议确保工作流程正常运行后再发布。</AlertDescription>
              </Alert>

              <!-- 版本号 -->
              <div class="space-y-2">
                <Label class="text-sm font-medium">
                  版本号
                  <span class="text-destructive">*</span>
                </Label>
                <Input 
                  v-model="publishFormData.version_number" 
                  placeholder="请输入版本号"
                />
              </div>

              <!-- 版本描述 -->
              <div class="space-y-2">
                <Label class="text-sm font-medium">
                  版本描述
                  <span class="text-destructive">*</span>
                </Label>
                <Textarea 
                  v-model="publishFormData.change_log" 
                  placeholder="请描述本次版本更新内容"
                  rows="3"
                />
              </div>

              <!-- 按钮组 -->
              <div class="flex items-center justify-end gap-2">
                <Button variant="outline" size="sm" @click="showPublishPopover = false">
                  取消
                </Button>
                <Button variant="secondary" size="sm" @click="confirmPublish">
                  坚持发布
                </Button>
                <Button size="sm" @click="handleRunAndPublish">
                  试运行
                </Button>
              </div>
            </div>
          </PopoverContent>
        </Popover>

        <!-- 更多操作 -->
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-muted-foreground hover:text-foreground">
              <MoreHorizontal class="h-4 w-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem @click="handleDuplicate">
              <Copy class="mr-2 h-4 w-4" />
              创建副本
            </DropdownMenuItem>
            <DropdownMenuItem @click="handleExport">
              <Download class="mr-2 h-4 w-4" />
              导出
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>

    <!-- 主内容区 -->
    <div v-if="loading" class="flex flex-1 items-center justify-center">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-slate-200 border-t-indigo-600" />
    </div>

    <div v-else class="relative flex min-h-0 flex-1 overflow-hidden" @click="closeDropdowns">
      <!-- 中间画布区域 -->
      <main class="relative min-w-0 flex-1" @drop="handleDrop" @dragover="handleDragOver">
        <Canvas
          :id="WORKFLOW_FLOW_ID"
          v-model:nodes="nodes"
          v-model:edges="edges"
          class="workflow-canvas h-full"
          :node-types="nodeTypes"
          :pan-on-drag="isPanOnDrag"
          :pan-on-scroll="isPanOnScroll"
          pan-on-scroll-mode="free"
          :zoom-on-scroll="isZoomOnScroll"
          :zoom-on-pinch="true"
          :select-nodes-on-drag="false"
          @connect="handleConnect"
          @node-click="handleNodeClick"
          @pane-click="handlePaneClick"
          @init="onInit"
        />

        <!-- 验证错误提示 -->
        <div
          v-if="validationErrors.length"
          class="absolute left-1/2 top-4 z-10 -translate-x-1/2 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2 text-sm text-amber-700 shadow-sm"
        >
          {{ validationErrors[0] }}
        </div>

        <!-- 底部浮动工具栏（Coze 风格） -->
        <div class="pointer-events-none absolute bottom-4 left-0 z-20 flex w-full justify-center px-2">
          <div class="pointer-events-auto flex items-center gap-2" @click.stop>
            <!-- 左侧工具组 -->
            <div class="flex h-10 items-center gap-0.5 rounded-xl border border-slate-200 bg-white px-1 shadow-lg">
              <!-- 鼠标/触控板切换 -->
              <Popover v-model:open="showPanModePopover">
                <PopoverTrigger as-child>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="h-8 gap-1 rounded-lg px-2 text-slate-600 hover:bg-slate-100"
                  >
                    <Mouse v-if="panMode === 'mouse'" class="h-4 w-4" />
                    <Touchpad v-else class="h-4 w-4" />
                    <ChevronDown class="h-3.5 w-3.5 text-slate-500" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent
                  side="top"
                  align="start"
                  :side-offset="10"
                  class="interaction-popover w-[min(460px,calc(100vw-32px))] rounded-lg border border-border bg-background p-3 shadow-lg"
                >
                  <div class="space-y-3">
                    <h2 class="px-1 text-base font-semibold leading-none tracking-normal text-foreground">
                      交互模式
                    </h2>
                    <div class="grid grid-cols-2 gap-2.5">
                      <button
                        type="button"
                        class="interaction-mode-card"
                        :class="{ 'interaction-mode-card-active': panMode === 'mouse' }"
                        @click="setPanMode('mouse')"
                      >
                        <Mouse class="interaction-mode-icon" />
                        <span class="interaction-mode-title">鼠标友好模式</span>
                        <span class="interaction-mode-description">鼠标左键拖动画布，滚轮缩放</span>
                      </button>
                      <button
                        type="button"
                        class="interaction-mode-card"
                        :class="{ 'interaction-mode-card-active': panMode === 'pad' }"
                        @click="setPanMode('pad')"
                      >
                        <Touchpad class="interaction-mode-icon" />
                        <span class="interaction-mode-title">触控板友好模式</span>
                        <span class="interaction-mode-description">双指同向移动拖动，双指张开捏合缩放</span>
                      </button>
                    </div>
                  </div>
                </PopoverContent>
              </Popover>
              <!-- 缩放 -->
              <div class="relative">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button
                      variant="ghost"
                      size="sm"
                      class="h-8 w-16 gap-1 px-2 text-xs text-slate-600"
                      @click="zoomDropdownOpen = !zoomDropdownOpen"
                    >
                      {{ Math.round(zoom * 100) }}%
                      <ChevronDown class="h-3 w-3" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent side="top" class="rounded-lg">缩放控制</TooltipContent>
                </Tooltip>
                <div v-if="zoomDropdownOpen" class="absolute bottom-full left-0 mb-1 w-32 rounded-lg border border-slate-200 bg-white py-1 shadow-lg">
                  <button class="w-full px-3 py-1.5 text-left text-xs text-slate-600 hover:bg-slate-50" @click="zoomReset(0.5); zoomDropdownOpen = false">50%</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs text-slate-600 hover:bg-slate-50" @click="zoomReset(1); zoomDropdownOpen = false">100%</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs text-slate-600 hover:bg-slate-50" @click="zoomReset(1.5); zoomDropdownOpen = false">150%</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs text-slate-600 hover:bg-slate-50" @click="zoomReset(2); zoomDropdownOpen = false">200%</button>
                  <div class="my-1 h-px bg-slate-100" />
                  <button class="w-full px-3 py-1.5 text-left text-xs text-slate-600 hover:bg-slate-50" @click="zoomIn(); zoomDropdownOpen = false">放大</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs text-slate-600 hover:bg-slate-50" @click="zoomOut(); zoomDropdownOpen = false">缩小</button>
                  <button class="w-full px-3 py-1.5 text-left text-xs text-slate-600 hover:bg-slate-50" @click="fitView(); zoomDropdownOpen = false">适应视图</button>
                </div>
              </div>
              <!-- 小地图 -->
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
                <TooltipContent side="top" class="rounded-lg">小地图</TooltipContent>
              </Tooltip>
              <!-- 优化布局 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-8 w-8 text-slate-500" @click="autoLayout">
                    <LayoutGrid class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">优化布局</TooltipContent>
              </Tooltip>
              <!-- 注释 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-8 w-8 text-slate-500" @click="addCommentNode">
                    <StickyNote class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">添加注释</TooltipContent>
              </Tooltip>
              <div class="mx-1 h-4 w-px bg-slate-200" />
              <!-- 添加节点 -->
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="sm" class="h-8 gap-1 rounded-lg bg-indigo-50 px-3 text-xs text-indigo-600 hover:bg-indigo-100" @click="showNodePalette = !showNodePalette">
                    <Plus class="h-3.5 w-3.5" />
                    添加节点
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">添加节点</TooltipContent>
              </Tooltip>
            </div>
            <!-- 右侧运行组 -->
            <div class="flex h-10 items-center gap-1 rounded-xl border border-slate-200 bg-white px-1 shadow-lg">
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    size="sm"
                    class="h-8 gap-1 rounded-lg bg-emerald-600 px-4 text-xs text-white hover:bg-emerald-700"
                    :class="{ 'ring-2 ring-emerald-200': showRunPanel }"
                    @click="openRunPanel"
                  >
                    <Play class="h-3.5 w-3.5" />
                    试运行
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top" class="rounded-lg">试运行工作流</TooltipContent>
              </Tooltip>
            </div>
          </div>
        </div>

        <!-- 小地图 -->
        <div v-if="showMinimap" class="workflow-minimap pointer-events-auto absolute bottom-20 right-4 z-20">
          <svg
            class="h-full w-full"
            :viewBox="minimapViewBox"
            role="img"
            aria-label="工作流小地图"
            preserveAspectRatio="xMidYMid meet"
          >
            <rect
              class="workflow-minimap-surface"
              :x="minimapBounds.x"
              :y="minimapBounds.y"
              :width="minimapBounds.width"
              :height="minimapBounds.height"
              rx="24"
            />
            <rect
              v-for="rect in minimapNodeRects"
              :key="rect.id"
              class="workflow-minimap-node"
              :x="rect.x"
              :y="rect.y"
              :width="rect.width"
              :height="rect.height"
              rx="14"
              :fill="rect.fill"
              :stroke="rect.stroke"
            />
            <rect
              v-if="minimapViewportRect"
              class="workflow-minimap-viewport"
              :x="minimapViewportRect.x"
              :y="minimapViewportRect.y"
              :width="minimapViewportRect.width"
              :height="minimapViewportRect.height"
              rx="18"
            />
          </svg>
        </div>

        <!-- 添加节点面板 -->
        <div v-if="showNodePalette" class="pointer-events-auto absolute bottom-20 left-1/2 z-20 w-[440px] -translate-x-1/2 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-lg">
          <!-- 搜索框 -->
          <div class="border-b border-slate-200 px-3 py-3">
            <div class="flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5">
              <Search class="h-4 w-4 text-slate-400" />
              <input
                v-model="nodeSearchKeyword"
                type="text"
                placeholder="搜索节点..."
                class="flex-1 bg-transparent text-sm text-slate-700 outline-none placeholder:text-slate-400"
              />
              <button v-if="nodeSearchKeyword" class="text-slate-400 hover:text-slate-600" @click="nodeSearchKeyword = ''">
                <X class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
          <!-- 节点列表 -->
          <div class="max-h-120 overflow-y-auto px-3 py-2">
            <template v-if="filteredNodeCategories.length === 0">
              <div class="flex flex-col items-center justify-center py-12 text-slate-400">
                <Search class="mb-2 h-8 w-8" />
                <p class="text-sm">未找到匹配的节点</p>
              </div>
            </template>
            <template v-else>
              <div v-for="cat in filteredNodeCategories" :key="cat.label" class="mb-3">
                <div class="mb-1.5 pl-1 text-xs font-medium text-slate-500">{{ cat.label }}</div>
                <div class="grid grid-cols-2 gap-1.5">
                  <div
                    v-for="item in cat.items"
                    :key="item.type"
                    draggable="true"
                    class="relative flex cursor-grab items-center gap-2 rounded-lg px-2.5 py-2 hover:bg-slate-50 active:cursor-grabbing"
                    :class="{ 'opacity-50': draggingNodeType === item.type, 'opacity-60': !item.executable }"
                    @click="item.executable ? addNodeFromPalette(item.type) : toast.info('该节点暂不可执行')"
                    @dragstart="item.executable ? onNodeDragStart($event, item.type) : $event.dataTransfer && $event.dataTransfer.clearData()"
                    @dragend="onNodeDragEnd"
                  >
                    <component :is="item.icon" class="h-5 w-5 shrink-0" :class="item.executable ? 'text-slate-600' : 'text-slate-400'" />
                    <span class="truncate text-sm" :class="item.executable ? 'text-slate-700' : 'text-slate-400'">{{ item.title }}</span>
                    <span v-if="!item.executable" class="absolute right-1.5 top-1 rounded bg-slate-100 px-1 py-0.5 text-[10px] leading-none text-slate-400">即将支持</span>
                  </div>
                </div>
              </div>
            </template>
          </div>
        </div>
      </main>

      <!-- 右侧属性面板 -->
      <aside 
        v-if="selectedNode" 
        class="w-[360px] shrink-0 border-l border-slate-200 bg-white"
      >
        <NodeInspector
          :node="selectedNode as WorkflowCanvasNode"
          @update-node="updateNode"
          @delete-node="deleteNode"
          @close="workflowState.selectNode(null)"
        />
      </aside>

      <!-- 对话流面板（chatflow 模式） -->
      <ChatflowPanel
        v-if="isChatflow && showChatflowPanel"
        :workflow-id="workflowId"
        :workflow-name="formData.name"
        class="w-[420px] shrink-0"
        @close="showChatflowPanel = false"
      />
    </div>

    <!-- 运行面板 -->
    <RunPanel
      v-if="showRunPanel || runId || runError || runOutputJson"
      :input-json="runInputJson"
      :mode="runPanelMode"
      :target-node="runTargetNode"
      :running="running"
      :run-id="runId"
      :run-status="runStatus"
      :output-json="runOutputJson"
      :error="runError"
      :can-run="canRun || isDirty || !workflowId"
      :dirty="isDirty"
      :input-variables="runPanelInputVariables"
      :workflow-id="workflowId"
      @update:input-json="handleRunInputChange"
      @run="handleRun"
      @cancel="handleCancelRun"
      @close="showRunPanel = false; runPanelMode = 'workflow'; runTargetNodeId = ''; runId = ''; runStatus = 0; runOutputJson = ''; runError = ''"
    />

    <!-- 编辑工作流信息弹窗 -->
    <Dialog v-model:open="showEditDialog">
      <DialogContent class="sm:max-w-125">
        <DialogHeader>
          <DialogTitle>编辑工作流信息</DialogTitle>
          <DialogDescription>
            修改工作流的图标、名称和描述信息
          </DialogDescription>
        </DialogHeader>
        <div class="grid gap-4 py-4">
          <div class="grid grid-cols-4 items-center gap-4">
            <Label for="icon" class="text-right">图标</Label>
            <div class="col-span-3">
              <IconPicker v-model="editFormData.icon_uri" />
            </div>
          </div>
          <div class="grid grid-cols-4 items-center gap-4">
            <Label for="name" class="text-right">名称</Label>
            <Input id="name" v-model="editFormData.name" class="col-span-3" placeholder="请输入工作流名称" />
          </div>
          <div class="grid grid-cols-4 items-start gap-4">
            <Label for="description" class="text-right pt-2">描述</Label>
            <Textarea id="description" v-model="editFormData.description" class="col-span-3" placeholder="请输入工作流描述" rows="3" />
          </div>
          <div v-if="updatedAt" class="grid grid-cols-4 items-center gap-4">
            <Label class="text-right text-slate-500">更新时间</Label>
            <span class="col-span-3 text-sm text-slate-500">{{ updatedAt }}</span>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showEditDialog = false">取消</Button>
          <Button @click="handleSaveEdit">保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 历史记录 Sheet -->
    <Sheet v-model:open="showHistorySheet">
      <SheetContent side="right" class="w-full sm:max-w-md">
        <SheetHeader class="border-b px-6 py-4">
          <SheetTitle class="text-base font-semibold">历史</SheetTitle>
        </SheetHeader>
        <div class="px-6 py-5">
          <!-- 筛选器 -->
          <Select default-value="all">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="选择筛选条件" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部</SelectItem>
              <SelectItem value="commit">提交</SelectItem>
              <SelectItem value="publish">发布</SelectItem>
            </SelectContent>
          </Select>

          <!-- 时间线 -->
          <Stepper orientation="vertical" class="mt-6 flex-col gap-0">
            <!-- 当前版本 -->
            <StepperItem :step="0" class="relative items-start gap-3">
              <div class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/10 ring-4 ring-background">
                <div class="h-2.5 w-2.5 rounded-full bg-primary" />
              </div>
              <div class="flex-1 pb-6">
                <div class="rounded-md bg-primary/5 px-3 py-2">
                  <span class="text-sm font-medium text-primary">当前</span>
                </div>
              </div>
              <StepperSeparator class="absolute left-[11px] top-6 h-[calc(100%-24px)] w-px bg-border" />
            </StepperItem>

            <!-- 历史记录项 -->
            <StepperItem :step="1" class="items-start gap-3">
              <div class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-blue-500 ring-4 ring-background">
                <div class="h-1.5 w-1.5 rounded-full bg-white" />
              </div>
              <Card class="flex-1 border shadow-none">
                <CardContent class="p-3">
                  <Badge variant="secondary" class="mb-2 text-xs">提交</Badge>
                  <div class="flex items-center gap-2">
                    <Avatar class="h-6 w-6">
                      <!-- TODO: 代替换为真实的用户信息 -->
                      <AvatarImage src="https://api.dicebear.com/7.x/avataaars/svg?seed=admin" alt="安强" />
                      <AvatarFallback>安</AvatarFallback>
                    </Avatar>
                    <span class="text-sm font-medium">安强</span>
                  </div>
                  <div class="mt-2 flex items-center justify-between">
                    <span class="text-xs text-muted-foreground">2026-02-06 16:03:59</span>
                    <DropdownMenu>
                      <DropdownMenuTrigger as-child>
                        <Button variant="ghost" size="icon" class="h-6 w-6 text-muted-foreground hover:text-foreground">
                          <MoreHorizontal class="h-3.5 w-3.5" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        <DropdownMenuItem>查看详情</DropdownMenuItem>
                        <DropdownMenuItem>恢复此版本</DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </div>
                </CardContent>
              </Card>
            </StepperItem>
          </Stepper>
        </div>
      </SheetContent>
    </Sheet>

    <!-- Chatflow 角色配置面板 -->
    <Sheet v-if="isChatflow" v-model:open="showChatflowRolePanel">
      <SheetContent side="right" class="w-full sm:max-w-md">
        <SheetHeader class="border-b px-6 py-4">
          <SheetTitle class="text-base font-semibold">角色配置</SheetTitle>
        </SheetHeader>
        <div class="px-6 py-5 space-y-4">
          <div class="space-y-2">
            <Label class="text-sm font-medium">头像 URI</Label>
            <Input v-model="chatflowRoleForm.avatar_uri" placeholder="头像地址" />
          </div>
          <div class="space-y-2">
            <Label class="text-sm font-medium">开场白</Label>
            <Textarea v-model="chatflowRoleForm.opening_message" placeholder="助手的开场白消息" :rows="3" />
          </div>
          <div class="space-y-2">
            <Label class="text-sm font-medium">建议问题 (JSON 数组)</Label>
            <Textarea v-model="chatflowRoleForm.suggested_questions_json" placeholder='["问题1", "问题2"]' :rows="3" />
          </div>
          <div class="space-y-2">
            <Label class="text-sm font-medium">背景图 URI</Label>
            <Input v-model="chatflowRoleForm.background_image_uri" placeholder="背景图地址" />
          </div>
          <div class="space-y-2">
            <Label class="text-sm font-medium">音频配置 (JSON)</Label>
            <Textarea v-model="chatflowRoleForm.audio_config_json" placeholder="音频配置 JSON" :rows="2" />
          </div>
          <div class="space-y-2">
            <Label class="text-sm font-medium">用户输入配置 (JSON)</Label>
            <Textarea v-model="chatflowRoleForm.user_input_config_json" placeholder="用户输入配置 JSON" :rows="2" />
          </div>
          <Button class="w-full" @click="handleSaveChatflowRole">保存配置</Button>
        </div>
      </SheetContent>
    </Sheet>

  </div>
</template>

<style scoped>
.workflow-canvas {
  background: var(--muted);
}

:deep(.vue-flow__background) {
  fill: rgba(100, 116, 139, 0.42);
}


:deep(.vue-flow__edge-path) {
  stroke: #6366f1;
  stroke-width: 2;
}

:deep(.vue-flow__connection-path) {
  stroke: #6366f1;
  stroke-width: 2;
}

:deep(.vue-flow__node) {
  cursor: default;
}

.workflow-minimap {
  width: 210px;
  height: 142px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--background);
  box-shadow: 0 1px 2px 0 color-mix(in oklab, var(--foreground) 5%, transparent);
}

.workflow-minimap-surface {
  fill: var(--background);
}

.workflow-minimap-node {
  opacity: 0.92;
  stroke-width: 2;
  vector-effect: non-scaling-stroke;
}

.workflow-minimap-viewport {
  fill: color-mix(in oklab, var(--ring) 10%, transparent);
  stroke: var(--ring);
  stroke-width: 2;
  vector-effect: non-scaling-stroke;
}

.interaction-popover {
  transform-origin: bottom left;
}

.interaction-mode-card {
  display: flex;
  min-height: 132px;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--background);
  color: var(--foreground);
  text-align: center;
  transition: border-color 0.16s ease, background-color 0.16s ease, color 0.16s ease, box-shadow 0.16s ease;
}

.interaction-mode-card:hover {
  border-color: var(--ring);
}

.interaction-mode-card-active {
  border-color: var(--primary);
  background: oklch(0.97 0.02 var(--primary-h));
  color: var(--primary);
  box-shadow: 0 0 0 1px var(--primary);
}

.interaction-mode-icon {
  width: 34px;
  height: 34px;
  stroke-width: 1.9;
}

.interaction-mode-title {
  font-size: 15px;
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: 0;
}

.interaction-mode-description {
  max-width: 170px;
  color: var(--muted-foreground);
  font-size: 12px;
  font-weight: 500;
  line-height: 1.35;
  letter-spacing: 0;
}

.interaction-mode-card-active .interaction-mode-description {
  color: var(--primary);
}
</style>
