<script setup lang="ts">
import { computed, markRaw, onMounted, provide, ref, shallowRef, watch } from 'vue';
import type { Connection } from '@vue-flow/core';
import { toast } from 'vue-sonner';
import {
  ChevronDown,
  HelpCircle,
  Maximize2,
  Minus,
  Mouse,
  Plus,
  Redo2,
  Touchpad,
  Undo2,
} from 'lucide-vue-next';
import { Canvas } from '@/components/ai-elements/canvas';
import { Button } from '@/components/ui/button';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import { useCanvasControls } from '@/components/workflow-editor/composables/useCanvasControls';
import MultiAgentAddNodeMenu from './multiAgent/MultiAgentAddNodeMenu.vue';
import MultiAgentFlowNode from './multiAgent/MultiAgentFlowNode.vue';
import WorkspaceAgentPickerDialog from './multiAgent/WorkspaceAgentPickerDialog.vue';
import type { MultiAgentPaletteItem } from './multiAgent/palette';
import {
  connectStartToFirstAgent,
  defaultDropPosition,
  flowToGraph,
  graphToFlow,
} from './multiAgent/flowAdapter';
import type {
  MultiAgentFlowEdge,
  MultiAgentFlowNode as MultiAgentFlowNodeData,
} from './multiAgent/flowAdapter';
import {
  MULTI_AGENT_GLOBAL_JUMP_LIMIT,
  START_NODE_ID,
  countGlobalJumpNodes,
  createAgentNode,
  createBotRefNode,
  createGlobalJumpNode,
  serializeMultiAgentInfo,
} from './multiAgent/types';
import type { MultiAgentGraph, MultiAgentGraphNode } from './multiAgent/types';

const props = defineProps<{
  graph: MultiAgentGraph;
  botName: string;
  defaultModel?: string;
  currentBotId?: string;
}>();

const emit = defineEmits<{
  'update:graph': [value: MultiAgentGraph];
}>();

const FLOW_ID = 'multi-agent-canvas';
const vueFlowInstance = ref<any>(null);
const { zoom, zoomIn, zoomOut, zoomReset, fitView } = useCanvasControls(vueFlowInstance);

const addMenuOpen = ref(false);
const workspacePickerOpen = ref(false);
const showPanModePopover = ref(false);
const zoomDropdownOpen = ref(false);
const syncing = ref(false);
let lastSerialized = '';

const PAN_MODE_KEY = 'workflow-pan-mode';
const panMode = shallowRef<'mouse' | 'pad'>(
  (localStorage.getItem(PAN_MODE_KEY) as 'mouse' | 'pad') || 'mouse',
);
const isPanOnDrag = computed(() => panMode.value === 'mouse');
const isPanOnScroll = computed(() => panMode.value === 'pad');
const isZoomOnScroll = computed(() => panMode.value === 'mouse');

const nodeTypes = {
  multiAgentNode: markRaw(MultiAgentFlowNode),
};

const flowNodes = ref<MultiAgentFlowNodeData[]>([]);
const flowEdges = ref<MultiAgentFlowEdge[]>([]);

function applyGraphToCanvas(graph: MultiAgentGraph, emitUpdate = false) {
  syncing.value = true;
  const { nodes, edges } = graphToFlow(graph);
  flowNodes.value = nodes;
  flowEdges.value = edges;
  syncing.value = false;
  lastSerialized = serializeMultiAgentInfo(graph);
  if (emitUpdate) emit('update:graph', graph);
}

function syncFromProps() {
  applyGraphToCanvas(props.graph);
}

function emitGraph() {
  if (syncing.value) return;
  const graph = flowToGraph(flowNodes.value, flowEdges.value, props.graph.zoom);
  const serialized = serializeMultiAgentInfo(graph);
  if (serialized === lastSerialized) return;
  applyGraphToCanvas(graph, true);
}

function patchGraphNode(id: string, patch: Partial<MultiAgentGraphNode>) {
  flowNodes.value = flowNodes.value.map((n) => {
    if (n.id !== id || !n.data.graphNode) return n;
    const graphNode = { ...n.data.graphNode, ...patch } as MultiAgentGraphNode;
    return { ...n, data: { ...n.data, graphNode } };
  });
  emitGraph();
}

provide('patchMultiAgentNode', patchGraphNode);

function getDropPosition(clientX?: number, clientY?: number) {
  const x = clientX ?? window.innerWidth / 2;
  const y = clientY ?? window.innerHeight / 2;
  return defaultDropPosition(
    vueFlowInstance.value?.screenToFlowCoordinate?.bind(vueFlowInstance.value),
    x,
    y,
  );
}

function appendNode(node: MultiAgentGraphNode) {
  const graph = connectStartToFirstAgent(
    flowToGraph(flowNodes.value, flowEdges.value, props.graph.zoom),
    node.id,
  );
  applyGraphToCanvas({ ...graph, nodes: [...graph.nodes, node] }, true);
}

function handlePickPalette(item: MultiAgentPaletteItem) {
  addMenuOpen.value = false;
  if (item.type === 'bot_ref') {
    workspacePickerOpen.value = true;
    return;
  }
  if (item.type === 'global_jump') {
    const count = countGlobalJumpNodes(props.graph);
    if (count >= MULTI_AGENT_GLOBAL_JUMP_LIMIT) {
      toast.error(`最多添加 ${MULTI_AGENT_GLOBAL_JUMP_LIMIT} 个全局跳转条件`);
      return;
    }
    const node = createGlobalJumpNode(count + 1);
    node.position = getDropPosition();
    appendNode(node);
    return;
  }
  const index = props.graph.nodes.filter((n) => n.type === 'agent').length + 1;
  const node = createAgentNode(`Agent ${index}`, props.defaultModel);
  node.position = getDropPosition();
  appendNode(node);
}

function handleWorkspaceSelect(agent: { id: string; name: string; avatar_uri?: string }) {
  if (props.currentBotId && agent.id === props.currentBotId) {
    toast.error('不能引用当前智能体自己');
    return;
  }
  const node = createBotRefNode(agent.id, agent.name, agent.avatar_uri);
  node.position = getDropPosition();
  appendNode(node);
}

function handleConnect(connection: Connection) {
  if (!connection.source || !connection.target) return;
  if (connection.source === connection.target) return;
  if (connection.target === START_NODE_ID) {
    toast.error('开始节点不能作为目标');
    return;
  }
  const exists = flowEdges.value.some(
    (e) => e.source === connection.source && e.target === connection.target,
  );
  if (exists) return;
  flowEdges.value = [
    ...flowEdges.value,
    {
      id: `edge_${connection.source}_${connection.target}_${Date.now()}`,
      source: connection.source,
      target: connection.target,
      type: 'smoothstep',
      animated: true,
    },
  ];
  emitGraph();
}

function handlePaneClick() {
  addMenuOpen.value = false;
  zoomDropdownOpen.value = false;
}

function setPanMode(mode: 'mouse' | 'pad') {
  panMode.value = mode;
  localStorage.setItem(PAN_MODE_KEY, mode);
  showPanModePopover.value = false;
}

function onInit(instance: any) {
  vueFlowInstance.value = instance;
  const z = props.graph.zoom ?? 1;
  if (z !== 1) {
    instance.setTransform({ zoom: z, x: 0, y: 0 });
  } else {
    fitView();
  }
}

watch(
  () => serializeMultiAgentInfo(props.graph),
  (serialized) => {
    if (serialized === lastSerialized) return;
    lastSerialized = serialized;
    syncFromProps();
  },
);

watch(flowNodes, () => emitGraph(), { deep: true });
watch(flowEdges, () => emitGraph(), { deep: true });

onMounted(() => {
  lastSerialized = serializeMultiAgentInfo(props.graph);
  syncFromProps();
});
</script>

<template>
  <div class="relative h-full min-h-0 w-full overflow-hidden bg-[#f5f6f8]">
    <Canvas
      :id="FLOW_ID"
      v-model:nodes="flowNodes"
      v-model:edges="flowEdges"
      class="multi-agent-canvas h-full"
      :node-types="nodeTypes"
      :pan-on-drag="isPanOnDrag"
      :pan-on-scroll="isPanOnScroll"
      pan-on-scroll-mode="free"
      :zoom-on-scroll="isZoomOnScroll"
      :zoom-on-pinch="true"
      :select-nodes-on-drag="false"
      :fit-view-on-init="false"
      :delete-key-code="null"
      @connect="handleConnect"
      @pane-click="handlePaneClick"
      @init="onInit"
    />

    <div class="pointer-events-none absolute bottom-4 left-0 z-20 flex w-full justify-center px-2">
      <div class="pointer-events-auto flex items-end gap-2" @click.stop>
        <div class="relative flex flex-col items-center">
          <div class="absolute bottom-full mb-2">
            <MultiAgentAddNodeMenu :open="addMenuOpen" @pick="handlePickPalette" />
          </div>
          <div class="flex h-10 items-center gap-0.5 rounded-xl border border-[#e5e6eb] bg-white px-1 shadow-lg">
            <Button
              size="sm"
              class="h-8 gap-1 rounded-lg bg-[#3370ff] px-3 text-xs text-white hover:bg-[#2860e0]"
              @click="addMenuOpen = !addMenuOpen"
            >
              <Plus class="h-3.5 w-3.5" />
              添加节点
            </Button>

            <Popover v-model:open="showPanModePopover">
              <PopoverTrigger as-child>
                <Button variant="ghost" size="sm" class="h-8 w-8 p-0 text-[#86909c]">
                  <Mouse v-if="panMode === 'mouse'" class="h-4 w-4" />
                  <Touchpad v-else class="h-4 w-4" />
                </Button>
              </PopoverTrigger>
              <PopoverContent side="top" class="w-48 p-2">
                <button
                  type="button"
                  class="block w-full rounded px-2 py-1.5 text-left text-sm hover:bg-[#f7f8fa]"
                  @click="setPanMode('mouse')"
                >
                  鼠标模式
                </button>
                <button
                  type="button"
                  class="block w-full rounded px-2 py-1.5 text-left text-sm hover:bg-[#f7f8fa]"
                  @click="setPanMode('pad')"
                >
                  触控板模式
                </button>
              </PopoverContent>
            </Popover>

            <Button variant="ghost" size="icon" class="h-8 w-8 text-[#86909c]" @click="zoomOut">
              <Minus class="h-4 w-4" />
            </Button>
            <Button
              variant="ghost"
              size="sm"
              class="h-8 w-14 px-1 text-xs text-[#86909c]"
              @click="zoomDropdownOpen = !zoomDropdownOpen"
            >
              {{ Math.round(zoom * 100) }}%
              <ChevronDown class="h-3 w-3" />
            </Button>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-[#86909c]" @click="zoomIn">
              <Plus class="h-4 w-4" />
            </Button>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-[#86909c]" @click="fitView">
              <Maximize2 class="h-4 w-4" />
            </Button>

            <div class="mx-0.5 h-4 w-px bg-[#e5e6eb]" />

            <Button variant="ghost" size="icon" class="h-8 w-8 text-[#c9cdd4]" disabled>
              <Undo2 class="h-4 w-4" />
            </Button>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-[#c9cdd4]" disabled>
              <Redo2 class="h-4 w-4" />
            </Button>
          </div>
        </div>

        <Button variant="ghost" size="icon" class="h-10 w-10 rounded-xl border border-[#e5e6eb] bg-white shadow-lg">
          <HelpCircle class="h-4 w-4 text-[#86909c]" />
        </Button>
      </div>
    </div>

    <div
      v-if="zoomDropdownOpen"
      class="pointer-events-auto absolute bottom-16 left-1/2 z-30 -translate-x-1/2 rounded-lg border border-[#e5e6eb] bg-white py-1 shadow-lg"
    >
      <button class="block w-28 px-3 py-1.5 text-left text-xs hover:bg-[#f7f8fa]" @click="zoomReset(0.5); zoomDropdownOpen = false">50%</button>
      <button class="block w-28 px-3 py-1.5 text-left text-xs hover:bg-[#f7f8fa]" @click="zoomReset(1); zoomDropdownOpen = false">100%</button>
      <button class="block w-28 px-3 py-1.5 text-left text-xs hover:bg-[#f7f8fa]" @click="fitView(); zoomDropdownOpen = false">适应视图</button>
    </div>

    <WorkspaceAgentPickerDialog
      v-model:open="workspacePickerOpen"
      :exclude-bot-id="currentBotId"
      @select="handleWorkspaceSelect"
    />
  </div>
</template>

<style scoped>
:deep(.multi-agent-canvas .vue-flow__node) {
  cursor: default;
}
</style>
