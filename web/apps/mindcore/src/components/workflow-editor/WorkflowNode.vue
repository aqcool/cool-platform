<script setup lang="ts">
import { computed, nextTick, provide, shallowRef, watch } from "vue";
import {
  Bot,
  Ban,
  Check,
  CheckCircle2,
  CircleAlert,
  Code2,
  Copy,
  Ellipsis,
  Maximize2,
  Minimize2,
  Loader2,
  PencilLine,
  Settings2,
  SlidersHorizontal,
  Trash2,
  XCircle,
} from "lucide-vue-next";
import { Handle, Position } from "@vue-flow/core";
import { Node, NodeContent, NodeHeader, NodeTitle } from "@/components/ai-elements/node";
import { Button } from "@cool/ui/components/ui/button";
import { Badge } from "@cool/ui/components/ui/badge";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@cool/ui/components/ui/dropdown-menu";
import { Input } from "@cool/ui/components/ui/input";
import { Textarea } from "@cool/ui/components/ui/textarea";
import { Tooltip, TooltipContent, TooltipTrigger } from "@cool/ui/components/ui/tooltip";
import { cn } from "@cool/ui/lib/utils";
import type {
  WorkflowCanvasData,
  WorkflowInputBindings,
  WorkflowInputSegments,
  WorkflowTemplateSegment,
  WorkflowVariableReference,
} from "./types";
import WorkflowNodeConfigDialog from "./WorkflowNodeConfigDialog.vue";
import WorkflowNodeField from "./WorkflowNodeField.vue";
import WorkflowIconBadge from "./WorkflowIconBadge.vue";
import WorkflowNodeParametersSheet from "./WorkflowNodeParametersSheet.vue";
import { useWorkflowStore } from "./stores/workflow";
import { useWorkflowRuntimeContract } from "./runtime-contract";
import {
  collectLoopBodyContextVariables,
  collectUpstreamContextVariables,
} from "./context-variables";
import {
  WORKFLOW_INPUT_BINDING_ACCESS,
  WORKFLOW_INPUT_BINDING_RECORDER,
  WORKFLOW_TEMPLATE_SEGMENT_ACCESS,
  type WorkflowBindingAction,
} from "./variable-bindings";
import {
  cloneInputBindings,
  cloneInputSegments,
  cloneTemplateSegments,
  templateSegmentReferences,
} from "./template-segments";
import {
  resolveWorkflowNodePresentation,
  type WorkflowFieldPresentation,
  type WorkflowPortPresentation,
} from "./presentation";
import { findOpenNodePosition } from "./positioning";

const props = defineProps<{
  id: string;
  data: WorkflowCanvasData;
  selected?: boolean;
}>();

const store = useWorkflowStore();
const runtimeContract = useWorkflowRuntimeContract();
const isEditingComment = shallowRef(false);
const commentTextareaRef = shallowRef<HTMLTextAreaElement | null>(null);
const commentContent = shallowRef(String(props.data.content || ""));
const isEditingNodeDetails = shallowRef(false);
const nodeTitleDraft = shallowRef(props.data.title);
const nodeDescriptionDraft = shallowRef(props.data.description || "");
const showNodeConfigDialog = shallowRef(false);
const showNodeParameters = shallowRef(false);
const nodeParametersPanelTarget = shallowRef<HTMLElement | null>(null);
const visibleAdvancedFieldKeys = shallowRef<string[]>(
  Array.isArray(props.data.ui_visible_fields) ? props.data.ui_visible_fields.map(String) : []
);
watch(
  () => props.selected,
  (isSelected) => {
    if (isSelected) {
      store.selectNode(props.id);
    } else if (store.selectedNode?.id === props.id) {
      store.selectNode(null);
    }
    if (!isSelected) {
      isEditingComment.value = false;
      showNodeParameters.value = false;
      cancelNodeDetailsEditing();
    }
  }
);

watch(
  () => props.data.content,
  (content) => {
    commentContent.value = String(content || "");
  }
);

watch(
  () => [props.data.title, props.data.description] as const,
  ([title, description]) => {
    if (isEditingNodeDetails.value) return;
    nodeTitleDraft.value = title;
    nodeDescriptionDraft.value = description || "";
  }
);

watch(
  () => props.data.ui_visible_fields,
  (fields) => {
    visibleAdvancedFieldKeys.value = Array.isArray(fields) ? fields.map(String) : [];
  }
);

const component = computed(() => runtimeContract.componentFor(props.data.runtime_type));
const iconComponent = computed(() => component.value?.icon || Bot);
const nodeToneClass = computed(
  () =>
    component.value?.tone ||
    "border-slate-200 bg-slate-50 text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
);
const nodeDescription = computed(() =>
  String(props.data.description || component.value?.description || "").trim()
);
const presentation = computed(() => resolveWorkflowNodePresentation(props.data));
const contextVariables = computed(() =>
  collectUpstreamContextVariables(props.id, store.nodes, store.edges)
);
const loopConditionVariables = computed(() =>
  props.data.runtime_type === "loop"
    ? collectLoopBodyContextVariables(props.id, store.nodes, store.edges)
    : []
);
const isCommentNode = computed(() => props.data.runtime_type === "comment");
const isCollapsed = computed(() => Boolean(props.data.ui_collapsed));
const isNodeSelected = computed(() => Boolean(props.selected || store.selectedNodeId === props.id));
const nodeFeedback = computed(() => store.nodeFeedback[props.id] || {});
const runFeedbackPresentation = computed(() => {
  switch (nodeFeedback.value.runState) {
    case "pending":
      return { label: "等待", icon: Loader2, class: "text-muted-foreground" };
    case "running":
      return { label: "运行中", icon: Loader2, class: "border-primary/30 text-primary" };
    case "success":
      return { label: "成功", icon: CheckCircle2, class: "border-emerald-200 text-emerald-700" };
    case "failed":
      return { label: "失败", icon: XCircle, class: "border-destructive/30 text-destructive" };
    case "cancelled":
      return { label: "取消", icon: Ban, class: "text-muted-foreground" };
    case "skipped":
      return { label: "跳过", icon: Ban, class: "text-muted-foreground" };
    default:
      return null;
  }
});
const connectedTargetPortIds = computed(
  () =>
    new Set(
      store.edges
        .filter((edge) => edge.target === props.id && edge.targetHandle)
        .map((edge) => String(edge.targetHandle))
    )
);
const connectedSourcePortIds = computed(
  () =>
    new Set(
      store.edges
        .filter((edge) => edge.source === props.id && edge.sourceHandle)
        .map((edge) => String(edge.sourceHandle))
    )
);
const loopCandidates = computed(() =>
  store.nodes.filter((node) => node.id !== props.id && node.data?.runtime_type === "loop")
);
const canAssignLoopScope = computed(
  () =>
    !["start", "end", "loop", "comment"].includes(props.data.runtime_type) &&
    (loopCandidates.value.length > 0 || Boolean(props.data.parent_id))
);
const renderedFields = computed<WorkflowFieldPresentation[]>(() => {
  if (!canAssignLoopScope.value) return presentation.value.fields;
  return [
    ...presentation.value.fields,
    {
      label: "所属循环",
      value: String(props.data.parent_id || "__none__"),
      field: "parent_id",
      control: "select",
      options: [
        { label: "无（主流程）", value: "__none__" },
        ...loopCandidates.value.map((node) => ({
          label: String(node.data?.title || node.id),
          value: node.id,
        })),
      ],
    },
  ];
});
function fieldHasStableBinding(field: WorkflowFieldPresentation) {
  const bindingField = field.inputPort?.bindingField;
  if (!bindingField) return false;
  const bindings = props.data.input_bindings as WorkflowInputBindings | undefined;
  const segments = props.data.input_segments as WorkflowInputSegments | undefined;
  return Boolean(bindings?.[bindingField]?.length || segments?.[bindingField]?.length);
}
const advancedFields = computed(() => renderedFields.value.filter((field) => field.advanced));
function fieldIdentity(field: WorkflowFieldPresentation) {
  return field.field || `${field.label}:${field.control || "readonly"}`;
}

function isAdvancedFieldVisible(field: WorkflowFieldPresentation) {
  return (
    fieldHasStableBinding(field) || visibleAdvancedFieldKeys.value.includes(fieldIdentity(field))
  );
}

function setAdvancedFieldVisible(field: WorkflowFieldPresentation, visible: boolean) {
  const key = fieldIdentity(field);
  const next = new Set(visibleAdvancedFieldKeys.value);
  if (visible) next.add(key);
  else if (!fieldHasStableBinding(field)) next.delete(key);
  visibleAdvancedFieldKeys.value = Array.from(next);
  const currentData = store.nodes.find((node) => node.id === props.id)?.data || props.data;
  const nextData = {
    ...currentData,
  };
  if (visibleAdvancedFieldKeys.value.length) {
    nextData.ui_visible_fields = visibleAdvancedFieldKeys.value;
  } else {
    delete nextData.ui_visible_fields;
  }
  store.updateNode(props.id, {
    data: nextData,
  });
}

const visibleFields = computed(() =>
  renderedFields.value.filter((field) => !field.advanced || isAdvancedFieldVisible(field))
);
const canConfigureNode = computed(() =>
  renderedFields.value.some((field) => field.control === "config")
);
const configureNodeLabel = computed(() => {
  switch (props.data.runtime_type) {
    case "code":
      return "代码";
    case "http":
      return "请求";
    case "sub_workflow":
      return "工作流";
    case "agent":
      return "Agent";
    default:
      return "配置";
  }
});
const parameterItems = computed(() =>
  renderedFields.value
    .filter((field) => field.control !== "config")
    .map((field) => ({
      key: fieldIdentity(field),
      label: field.label,
      value: field.value,
      visible: !field.advanced || isAdvancedFieldVisible(field),
      locked: !field.advanced || fieldHasStableBinding(field),
      info: field.info,
    }))
);
const canDuplicateNode = computed(
  () => !["start", "end", "comment"].includes(props.data.runtime_type)
);
const canDeleteNode = computed(() => !["start", "end"].includes(props.data.runtime_type));

const nodeWidthClass = computed(() => {
  if (isCollapsed.value) return "w-48";
  if (presentation.value.size === "wide") return "w-[360px]";
  if (presentation.value.size === "compact") return "w-72";
  return "w-80";
});

const compactHandleCount = computed(() =>
  Math.max(presentation.value.inputs.length, presentation.value.outputs.length, 1)
);
const compactNodeHeight = computed(() => Math.max(52, (compactHandleCount.value + 1) * 18));

function collectionBindingKeys(field: WorkflowFieldPresentation) {
  const collection = field.collection;
  if (!collection) return [];
  const value = props.data[collection.field];
  if (!Array.isArray(value)) return [];
  const identityField = collection.identityField || "id";
  return value.flatMap((item, index) => {
    if (!item || typeof item !== "object") return [];
    const row = item as Record<string, unknown>;
    return collection.columns
      .map((column) => column.bindingKey)
      .filter((key): key is string => Boolean(key))
      .map((key) =>
        key
          .replaceAll("{index}", String(index))
          .replaceAll("{id}", String(row[identityField] || index))
      );
  });
}

const standaloneInputs = computed(() => {
  const collectionFields = new Set(
    presentation.value.fields.flatMap((field) => collectionBindingKeys(field))
  );
  return presentation.value.inputs.filter(
    (port) =>
      !presentation.value.fields.some((field) => field.inputPort === port) &&
      !collectionFields.has(port.bindingField || "")
  );
});

const nodeClass = computed(() =>
  cn(
    "workflow-node group overflow-visible rounded-xl border bg-card [background-clip:padding-box] text-foreground transition-[border-color,box-shadow,transform] duration-150",
    nodeWidthClass.value,
    nodeFeedback.value.validationMessage || nodeFeedback.value.runState === "failed"
      ? "border-destructive shadow-[0_0_0_3px_color-mix(in_oklab,var(--destructive)_10%,transparent),0_12px_32px_rgba(15,23,42,0.08)]"
      : nodeFeedback.value.runState === "running"
      ? "border-primary shadow-[0_0_0_3px_color-mix(in_oklab,var(--primary)_12%,transparent),0_12px_32px_rgba(15,23,42,0.08)]"
      : isNodeSelected.value
      ? "border-primary shadow-[0_0_0_2px_color-mix(in_oklab,var(--primary)_14%,transparent),0_14px_36px_rgba(15,23,42,0.10)]"
      : "border-border/90 shadow-[0_8px_26px_rgba(15,23,42,0.06)] hover:border-foreground/20 hover:shadow-[0_12px_32px_rgba(15,23,42,0.09)]"
  )
);

function portTitle(port: WorkflowPortPresentation, direction: "输入" | "输出") {
  return `${direction}：${port.label} · ${port.variable} · ${port.dataType}`;
}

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
  commentContent.value = target?.value || "";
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

function startNodeDetailsEditing() {
  nodeTitleDraft.value = props.data.title;
  nodeDescriptionDraft.value = props.data.description || "";
  isEditingNodeDetails.value = true;
}

function cancelNodeDetailsEditing() {
  nodeTitleDraft.value = props.data.title;
  nodeDescriptionDraft.value = props.data.description || "";
  isEditingNodeDetails.value = false;
}

function saveNodeDetails() {
  const title = nodeTitleDraft.value.trim() || component.value?.title || "未命名节点";
  store.updateNode(props.id, {
    data: {
      ...props.data,
      title,
      description: nodeDescriptionDraft.value.trim(),
    },
  });
  isEditingNodeDetails.value = false;
}

function updateNodeDescriptionDraft(event: Event) {
  const target = event.target as HTMLTextAreaElement | null;
  nodeDescriptionDraft.value = target?.value || "";
}

function recordInputBinding(
  targetField: string,
  reference: WorkflowVariableReference,
  action: WorkflowBindingAction
) {
  const currentData = store.nodes.find((node) => node.id === props.id)?.data || props.data;
  const inputBindings = cloneInputBindings(
    currentData.input_bindings as WorkflowInputBindings | undefined
  );
  const current = inputBindings[targetField] || [];
  const referenceKey = `${reference.source_node_id}:${reference.source_port_id}`;
  if (action === "remove") {
    inputBindings[targetField] = current.filter(
      (item) => `${item.source_node_id}:${item.source_port_id}` !== referenceKey
    );
  } else if (action === "append") {
    inputBindings[targetField] = [
      ...current.filter((item) => `${item.source_node_id}:${item.source_port_id}` !== referenceKey),
      reference,
    ];
  } else {
    inputBindings[targetField] = [reference];
  }
  store.updateNode(props.id, {
    data: {
      ...currentData,
      input_bindings: inputBindings,
    },
  });
}

provide(WORKFLOW_INPUT_BINDING_RECORDER, recordInputBinding);

provide(WORKFLOW_INPUT_BINDING_ACCESS, {
  read(targetField: string): WorkflowVariableReference[] {
    const currentData = store.nodes.find((node) => node.id === props.id)?.data || props.data;
    const inputBindings = currentData.input_bindings as WorkflowInputBindings | undefined;
    return cloneInputBindings(inputBindings)[targetField] || [];
  },
});

function readTemplateSegments(targetField: string): WorkflowTemplateSegment[] {
  const currentData = store.nodes.find((node) => node.id === props.id)?.data || props.data;
  const inputSegments = currentData.input_segments as WorkflowInputSegments | undefined;
  return cloneTemplateSegments(inputSegments?.[targetField] || []);
}

function writeTemplateSegments(targetField: string, segments: WorkflowTemplateSegment[]) {
  const currentData = store.nodes.find((node) => node.id === props.id)?.data || props.data;
  const inputSegments = cloneInputSegments(
    currentData.input_segments as WorkflowInputSegments | undefined
  );
  const inputBindings = cloneInputBindings(
    currentData.input_bindings as WorkflowInputBindings | undefined
  );
  const references = templateSegmentReferences(segments);
  if (segments.length) {
    inputSegments[targetField] = segments;
  } else {
    delete inputSegments[targetField];
  }
  if (references.length) {
    inputBindings[targetField] = references;
  } else {
    delete inputBindings[targetField];
  }
  store.updateNode(props.id, {
    data: {
      ...currentData,
      input_segments: inputSegments,
      input_bindings: inputBindings,
    },
  });
}

provide(WORKFLOW_TEMPLATE_SEGMENT_ACCESS, {
  read: readTemplateSegments,
  write: writeTemplateSegments,
});

function updateNodeConfig(data: Record<string, unknown>) {
  const nextData = pruneInactiveInputBindings(data as WorkflowCanvasData);
  const nextPresentation = resolveWorkflowNodePresentation(nextData);
  const activeInputPortIDs = new Set(
    nextPresentation.inputs.map((port) => String(port.id || "")).filter(Boolean)
  );
  const activeOutputPortIDs = new Set(
    nextPresentation.outputs.map((port) => String(port.id || "")).filter(Boolean)
  );
  const inactiveEdges = store.edges.filter(
    (edge) =>
      (edge.target === props.id &&
        Boolean(edge.targetHandle) &&
        !activeInputPortIDs.has(String(edge.targetHandle))) ||
      (edge.source === props.id &&
        Boolean(edge.sourceHandle) &&
        !activeOutputPortIDs.has(String(edge.sourceHandle)))
  );
  for (const edge of inactiveEdges) store.removeEdge(edge.id);
  store.updateNode(props.id, {
    data: nextData,
  });
}

function pruneInactiveInputBindings(data: WorkflowCanvasData): WorkflowCanvasData {
  const activeFields = new Set(
    resolveWorkflowNodePresentation(data)
      .inputs.map((port) => port.bindingField)
      .filter((field): field is string => Boolean(field))
  );
  const inputBindings = cloneInputBindings(
    data.input_bindings as WorkflowInputBindings | undefined
  );
  const inputSegments = cloneInputSegments(
    data.input_segments as WorkflowInputSegments | undefined
  );
  let changed = false;
  for (const field of Object.keys(inputBindings)) {
    if (activeFields.has(field)) continue;
    delete inputBindings[field];
    changed = true;
  }
  for (const field of Object.keys(inputSegments)) {
    if (activeFields.has(field)) continue;
    delete inputSegments[field];
    changed = true;
  }
  if (!changed) return data;
  return {
    ...data,
    input_bindings: inputBindings,
    input_segments: inputSegments,
  };
}

function duplicateCurrentNode() {
  const currentNode = store.nodes.find((node) => node.id === props.id);
  if (!currentNode || !canDuplicateNode.value) return;

  const nextId = `node-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`;
  const position = findOpenNodePosition(
    store.nodes,
    {
      x: currentNode.position.x + 48,
      y: currentNode.position.y + 32,
    },
    currentNode.data?.runtime_type
  );
  const nextNode = {
    ...currentNode,
    id: nextId,
    selected: false,
    position,
    data: structuredClone(currentNode.data),
  };
  store.addNode(nextNode);
  store.selectNode(nextId);
}

function deleteCurrentNode() {
  store.removeNode(props.id);
}

function compactHandleStyle(index: number, count: number) {
  return {
    top: `${((index + 1) / (Math.max(count, 1) + 1)) * 100}%`,
  };
}

function toggleCollapsed() {
  store.updateNode(props.id, {
    data: {
      ...props.data,
      ui_collapsed: !isCollapsed.value,
    },
  });
}

function updateParameterVisibility(key: string, visible: boolean) {
  const field = advancedFields.value.find((item) => fieldIdentity(item) === key);
  if (!field) return;
  setAdvancedFieldVisible(field, visible);
}

function openNodeParameters(event: MouseEvent) {
  nodeParametersPanelTarget.value = (event.currentTarget as HTMLElement | null)?.closest(
    ".vue-flow"
  ) as HTMLElement | null;
  if (!nodeParametersPanelTarget.value) return;
  showNodeParameters.value = true;
}
</script>

<template>
  <div
    v-if="isCommentNode"
    :class="['workflow-comment-node', isNodeSelected ? 'workflow-comment-node-selected' : '']"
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
      {{ commentContent || "输入要添加的注释..." }}
    </div>
  </div>

  <div
    v-else
    :class="['workflow-node-shell relative', { 'workflow-node-shell-selected': isNodeSelected }]"
    @click.stop="selectCurrentNode"
  >
    <div
      v-if="isNodeSelected"
      class="nodrag nowheel absolute bottom-full left-1/2 z-20 mb-2 flex -translate-x-1/2 items-center gap-0.5 whitespace-nowrap rounded-lg border border-border bg-background p-1 shadow-md"
      @click.stop
      @pointerdown.stop
    >
      <Button
        v-if="canConfigureNode"
        variant="ghost"
        size="sm"
        class="h-7 gap-1.5 px-2 text-xs font-medium"
        @click.stop="showNodeConfigDialog = true"
      >
        <Code2 v-if="data.runtime_type === 'code'" data-icon="inline-start" />
        <Settings2 v-else data-icon="inline-start" />
        {{ configureNodeLabel }}
      </Button>

      <Button
        v-if="parameterItems.length"
        variant="ghost"
        size="sm"
        class="h-8 gap-1.5 px-2.5 text-sm font-medium"
        aria-label="节点参数"
        @click.stop="openNodeParameters"
      >
        <SlidersHorizontal data-icon="inline-start" />
        参数
      </Button>

      <div class="mx-0.5 h-5 w-px bg-border" aria-hidden="true" />

      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon-sm"
            :aria-label="isEditingNodeDetails ? '保存节点名称和说明' : '编辑节点名称和说明'"
            @click.stop="isEditingNodeDetails ? saveNodeDetails() : startNodeDetailsEditing()"
          >
            <Check v-if="isEditingNodeDetails" data-icon="inline-start" />
            <PencilLine v-else data-icon="inline-start" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top">
          {{ isEditingNodeDetails ? "保存名称和说明" : "编辑名称和说明" }}
        </TooltipContent>
      </Tooltip>

      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon-sm" aria-label="更多节点操作">
            <Ellipsis data-icon="inline-start" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="center" class="w-48">
          <DropdownMenuGroup>
            <DropdownMenuItem v-if="isEditingNodeDetails" @select="cancelNodeDetailsEditing">
              <XCircle />
              取消编辑
            </DropdownMenuItem>
            <DropdownMenuItem
              @select="isEditingNodeDetails ? saveNodeDetails() : startNodeDetailsEditing()"
            >
              <PencilLine />
              {{ isEditingNodeDetails ? "保存名称" : "编辑名称" }}
            </DropdownMenuItem>
            <DropdownMenuItem v-if="canDuplicateNode" @select="duplicateCurrentNode">
              <Copy />
              创建副本
            </DropdownMenuItem>
            <DropdownMenuItem @select="toggleCollapsed">
              <Maximize2 v-if="isCollapsed" />
              <Minimize2 v-else />
              {{ isCollapsed ? "展开节点" : "收起节点" }}
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator v-if="canDeleteNode" />
          <DropdownMenuGroup v-if="canDeleteNode">
            <DropdownMenuItem
              class="text-destructive focus:bg-destructive/10 focus:text-destructive"
              @select="deleteCurrentNode"
            >
              <Trash2 />
              删除节点
            </DropdownMenuItem>
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>

    <Node :handles="{ target: false, source: false }" :class="nodeClass">
      <div
        class="bg-card"
        :class="
          isCollapsed
            ? 'rounded-[calc(var(--radius-xl)-1px)]'
            : 'rounded-t-[calc(var(--radius-xl)-1px)]'
        "
      >
        <NodeHeader
          class="flex flex-row items-start gap-3 bg-transparent px-4"
          :class="
            isCollapsed
              ? 'rounded-[calc(var(--radius-xl)-1px)] border-0 py-3'
              : 'rounded-t-[calc(var(--radius-xl)-1px)] border-x-0 border-t-0 border-b border-border/70 py-3'
          "
          :style="isCollapsed ? { minHeight: `${compactNodeHeight}px` } : undefined"
        >
          <WorkflowIconBadge :icon="iconComponent" :tone="nodeToneClass" size="md" />
          <div class="min-w-0 flex-1">
            <Input
              v-if="isEditingNodeDetails"
              v-model="nodeTitleDraft"
              class="nodrag nowheel h-8 min-w-0 text-sm font-medium"
              aria-label="节点名称"
              @click.stop
              @pointerdown.stop
              @keydown.enter.stop.prevent="saveNodeDetails"
              @keydown.esc.stop.prevent="cancelNodeDetailsEditing"
            />
            <NodeTitle v-else class="truncate text-sm font-semibold leading-5 text-foreground">
              {{ data.title }}
            </NodeTitle>
            <p
              v-if="!isCollapsed && !isEditingNodeDetails && nodeDescription"
              class="mt-0.5 line-clamp-2 text-[11px] font-normal leading-4 text-muted-foreground"
            >
              {{ nodeDescription }}
            </p>
          </div>
          <span
            v-if="data.parent_id"
            class="mt-0.5 shrink-0 rounded-md bg-muted px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground"
          >
            循环体
          </span>
          <Tooltip v-if="runFeedbackPresentation">
            <TooltipTrigger as-child>
              <Badge
                variant="outline"
                class="nodrag nowheel h-6 shrink-0 gap-1 px-1.5 font-normal"
                :class="runFeedbackPresentation.class"
              >
                <component
                  :is="runFeedbackPresentation.icon"
                  :class="[
                    'size-3',
                    ['pending', 'running'].includes(String(nodeFeedback.runState)) &&
                      'animate-spin motion-reduce:animate-none',
                  ]"
                />
                {{ runFeedbackPresentation.label }}
              </Badge>
            </TooltipTrigger>
            <TooltipContent side="top">
              <span v-if="nodeFeedback.durationMs">耗时 {{ nodeFeedback.durationMs }}ms</span>
              <span v-else>{{ runFeedbackPresentation.label }}</span>
              <span v-if="nodeFeedback.error"> · {{ nodeFeedback.error }}</span>
            </TooltipContent>
          </Tooltip>
        </NodeHeader>

        <Textarea
          v-if="isEditingNodeDetails && !isCollapsed"
          :value="nodeDescriptionDraft"
          class="nodrag nowheel mx-4 mb-3 min-h-14 w-[calc(100%-2rem)] resize-none text-xs leading-5"
          placeholder="节点说明"
          aria-label="节点说明"
          @click.stop
          @pointerdown.stop
          @wheel.stop
          @input="updateNodeDescriptionDraft"
          @keydown.esc.stop.prevent="cancelNodeDetailsEditing"
        />
      </div>

      <template v-if="isCollapsed">
        <Handle
          v-for="(port, index) in presentation.inputs"
          :id="port.id"
          :key="`compact-input-${port.id || port.variable}-${index}`"
          type="target"
          :position="Position.Left"
          class="workflow-port-handle"
          :data-port-type="port.dataType"
          :data-connected="connectedTargetPortIds.has(String(port.id)) || undefined"
          :style="compactHandleStyle(index, presentation.inputs.length)"
          :title="portTitle(port, '输入')"
          :aria-label="portTitle(port, '输入')"
        />
        <Handle
          v-for="(port, index) in presentation.outputs"
          :id="port.id"
          :key="`compact-output-${port.id || port.variable}-${index}`"
          type="source"
          :position="Position.Right"
          class="workflow-port-handle"
          :data-port-type="port.dataType"
          :data-connected="connectedSourcePortIds.has(String(port.id)) || undefined"
          :style="compactHandleStyle(index, presentation.outputs.length)"
          :title="portTitle(port, '输出')"
          :aria-label="portTitle(port, '输出')"
        />
      </template>

      <NodeContent v-else class="flex flex-col gap-0 p-0">
        <div
          v-if="nodeFeedback.validationMessage"
          class="nodrag nowheel mx-3 mt-3 flex items-start gap-2 rounded-md border border-destructive/25 bg-destructive/10 px-2.5 py-2 text-xs leading-4 text-destructive"
          role="alert"
        >
          <CircleAlert class="mt-0.5 size-3.5 shrink-0" />
          <span>{{ nodeFeedback.validationMessage }}</span>
        </div>
        <div
          v-for="port in standaloneInputs"
          :key="`${port.label}-${port.variable}`"
          class="workflow-parameter-row"
        >
          <Handle
            :id="port.id"
            type="target"
            :position="Position.Left"
            class="workflow-port-handle"
            :data-port-type="port.dataType"
            :data-connected="connectedTargetPortIds.has(String(port.id)) || undefined"
            :title="portTitle(port, '输入')"
            :aria-label="portTitle(port, '输入')"
          />
          <div class="flex items-center justify-between gap-3">
            <span class="text-sm font-medium text-foreground">{{ port.label }}</span>
            <span class="workflow-port-type" :data-port-type="port.dataType">
              {{ port.dataType }}
            </span>
          </div>
          <div class="workflow-parameter-value font-mono">
            {{ port.variable }}
          </div>
        </div>

        <WorkflowNodeField
          v-for="field in visibleFields"
          :key="field.field || `${field.label}-${field.value}`"
          :field="field"
          :data="data"
          :context-variables="contextVariables"
          :loop-condition-variables="loopConditionVariables"
          :input-ports="presentation.inputs"
          :connected-port-ids="connectedTargetPortIds"
          @update="updateNodeConfig"
          @open-config="showNodeConfigDialog = true"
        />

        <div
          v-for="port in presentation.outputs"
          :key="port.id || `${port.label}-${port.variable}`"
          class="workflow-output-row"
        >
          <div class="min-w-0 text-right">
            <div class="truncate text-sm font-medium text-foreground">{{ port.label }}</div>
            <div class="truncate font-mono text-[11px] text-muted-foreground">
              {{ port.variable }} · {{ port.dataType }}
            </div>
          </div>
          <Handle
            :id="port.id"
            type="source"
            :position="Position.Right"
            class="workflow-port-handle"
            :data-port-type="port.dataType"
            :data-connected="connectedSourcePortIds.has(String(port.id)) || undefined"
            :title="portTitle(port, '输出')"
            :aria-label="portTitle(port, '输出')"
          />
        </div>
      </NodeContent>
    </Node>

    <WorkflowNodeConfigDialog
      v-model:open="showNodeConfigDialog"
      :data="data"
      :context-variables="contextVariables"
      @update="updateNodeConfig"
    />
    <WorkflowNodeParametersSheet
      v-model:open="showNodeParameters"
      :items="parameterItems"
      :target="nodeParametersPanelTarget"
      @update:visibility="updateParameterVisibility"
    />
  </div>
</template>

<style scoped>
.workflow-node-shell {
  --workflow-port-string: #4f46e5;
  --workflow-port-number: #7c3aed;
  --workflow-port-boolean: #d97706;
  --workflow-port-object: #0891b2;
  --workflow-port-array: #db2777;
  --workflow-port-model: #c026d3;
  --workflow-port-tool: #059669;
  --workflow-port-control: #475569;
  --workflow-port-any: #94a3b8;
}

.workflow-parameter-row {
  position: relative;
  display: flex;
  min-height: 40px;
  flex-direction: column;
  gap: 7px;
  padding: 10px 16px;
}

.workflow-parameter-value {
  min-height: 32px;
  overflow: hidden;
  border: 1px solid var(--input);
  border-radius: calc(var(--radius) - 2px);
  background: var(--background);
  padding: 7px 10px;
  color: var(--muted-foreground);
  font-size: 12px;
  line-height: 16px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.workflow-output-row {
  position: relative;
  display: flex;
  min-height: 48px;
  align-items: center;
  justify-content: flex-end;
  border-top: 1px solid color-mix(in oklab, var(--border) 72%, transparent);
  background: color-mix(in oklab, var(--muted) 48%, var(--card));
  padding: 9px 16px;
}

.workflow-output-row:last-child {
  border-bottom: 0;
  border-bottom-right-radius: calc(var(--radius-xl) - 1px);
  border-bottom-left-radius: calc(var(--radius-xl) - 1px);
}

.workflow-port-type {
  flex: none;
  color: var(--muted-foreground);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 10px;
  line-height: 16px;
}

:deep(.workflow-port-handle) {
  --workflow-port-color: var(--workflow-port-any);
  z-index: 12;
  width: 28px;
  height: 28px;
  border: 0;
  background: transparent;
  box-shadow: none;
}

:deep(.workflow-port-handle::after) {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 11px;
  height: 11px;
  border: 2px solid var(--background);
  border-radius: 999px;
  background: var(--workflow-port-color);
  box-shadow: 0 0 0 1px color-mix(in oklab, var(--workflow-port-color) 78%, var(--border));
  content: "";
  transform: translate(-50%, -50%);
  transition: border-color 0.16s ease, background-color 0.16s ease, box-shadow 0.16s ease,
    transform 0.16s ease;
}

:deep(.workflow-port-handle.vue-flow__handle-left) {
  left: 0;
}

:deep(.workflow-port-handle.vue-flow__handle-right) {
  right: 0;
}

:deep(.workflow-port-handle[data-connected="true"]::after) {
  border-color: var(--background);
  background: var(--workflow-port-color);
}

:deep(.workflow-port-handle.connecting::after),
:deep(.workflow-port-handle.valid::after),
.workflow-node-shell-selected :deep(.workflow-port-handle::after),
:deep(.workflow-port-handle:hover::after) {
  border-color: var(--workflow-port-color);
  background: var(--workflow-port-color);
  box-shadow: 0 0 0 2px var(--background),
    0 0 0 4px color-mix(in oklab, var(--workflow-port-color) 16%, transparent),
    0 0 12px color-mix(in oklab, var(--workflow-port-color) 28%, transparent);
}

:deep(.workflow-port-handle.connecting:not(.valid)::after) {
  border-color: var(--destructive);
  background: color-mix(in oklab, var(--destructive) 8%, var(--background));
  box-shadow: 0 0 0 2px var(--background),
    0 0 0 4px color-mix(in oklab, var(--destructive) 18%, transparent);
}

:deep(.workflow-port-handle:hover::after) {
  transform: translate(-50%, -50%) scale(1.12);
}

:deep(.workflow-port-handle[data-port-type="string"]) {
  --workflow-port-color: var(--workflow-port-string);
}
:deep(.workflow-port-handle[data-port-type="number"]) {
  --workflow-port-color: var(--workflow-port-number);
}
:deep(.workflow-port-handle[data-port-type="boolean"]) {
  --workflow-port-color: var(--workflow-port-boolean);
}
:deep(.workflow-port-handle[data-port-type="object"]) {
  --workflow-port-color: var(--workflow-port-object);
}
:deep(.workflow-port-handle[data-port-type="array"]) {
  --workflow-port-color: var(--workflow-port-array);
}
:deep(.workflow-port-handle[data-port-type="model"]) {
  --workflow-port-color: var(--workflow-port-model);
}
:deep(.workflow-port-handle[data-port-type="tool"]) {
  --workflow-port-color: var(--workflow-port-tool);
}
:deep(.workflow-port-handle[data-port-type="control"]) {
  --workflow-port-color: var(--workflow-port-control);
}

.workflow-port-type[data-port-type="string"] {
  color: var(--workflow-port-string);
}
.workflow-port-type[data-port-type="number"] {
  color: var(--workflow-port-number);
}
.workflow-port-type[data-port-type="boolean"] {
  color: var(--workflow-port-boolean);
}
.workflow-port-type[data-port-type="object"] {
  color: var(--workflow-port-object);
}
.workflow-port-type[data-port-type="array"] {
  color: var(--workflow-port-array);
}
.workflow-port-type[data-port-type="model"] {
  color: var(--workflow-port-model);
}
.workflow-port-type[data-port-type="tool"] {
  color: var(--workflow-port-tool);
}
.workflow-port-type[data-port-type="control"] {
  color: var(--workflow-port-control);
}

:deep(.vue-flow__edge-path) {
  transition: stroke 0.2s, stroke-width 0.2s;
}

:deep(.vue-flow__edge.selected .vue-flow__edge-path),
:deep(.vue-flow__edge:focus .vue-flow__edge-path) {
  stroke: var(--primary);
  stroke-width: 3;
}

@media (prefers-reduced-motion: reduce) {
  :deep(.workflow-port-handle::after),
  :deep(.vue-flow__edge-path) {
    transition: none;
  }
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
