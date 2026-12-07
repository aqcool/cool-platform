<script setup lang="ts">
import type { EdgeProps } from "@vue-flow/core";
import { BaseEdge, EdgeLabelRenderer, getBezierPath } from "@vue-flow/core";
import { computed } from "vue";
import { Trash2 } from "lucide-vue-next";
import { Button } from "@cool/ui/components/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@cool/ui/components/ui/tooltip";
import { useWorkflowStore } from "./stores/workflow";

const props = defineProps<EdgeProps>();
const store = useWorkflowStore();

const path = computed(() =>
  getBezierPath({
    sourceX: props.sourceX,
    sourceY: props.sourceY,
    sourcePosition: props.sourcePosition,
    targetX: props.targetX,
    targetY: props.targetY,
    targetPosition: props.targetPosition,
    curvature: props.curvature,
  })
);

function removeCurrentEdge() {
  store.removeEdge(props.id);
}
</script>

<template>
  <BaseEdge
    :id="id"
    :path="path[0]"
    :marker-start="markerStart"
    :marker-end="markerEnd"
    :interaction-width="interactionWidth"
    :class="selected ? 'workflow-edge-path-selected' : 'workflow-edge-path'"
  />

  <EdgeLabelRenderer>
    <div
      class="nodrag nopan pointer-events-auto absolute flex -translate-x-1/2 -translate-y-1/2 items-center gap-1"
      :style="{ transform: `translate(-50%, -50%) translate(${path[1]}px, ${path[2]}px)` }"
      @click.stop
      @pointerdown.stop
    >
      <span
        v-if="label"
        class="rounded-full border border-border bg-background px-2 py-0.5 text-[10px] font-medium text-muted-foreground shadow-sm"
      >
        {{ label }}
      </span>
      <Tooltip v-if="selected">
        <TooltipTrigger as-child>
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            class="size-7 rounded-full bg-background text-muted-foreground shadow-sm hover:border-destructive/40 hover:text-destructive"
            aria-label="删除连线"
            @click="removeCurrentEdge"
          >
            <Trash2 class="size-3.5" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top">删除连线</TooltipContent>
      </Tooltip>
    </div>
  </EdgeLabelRenderer>
</template>

<style scoped>
:deep(.workflow-edge-path) {
  stroke: color-mix(in oklab, var(--muted-foreground) 56%, transparent);
  stroke-width: 1.75;
  stroke-linecap: round;
}

:deep(.workflow-edge-path-selected) {
  stroke: var(--primary);
  stroke-width: 2.25;
  stroke-linecap: round;
}
</style>
