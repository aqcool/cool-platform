<script setup lang="ts">
import { Blocks, Search, X } from "lucide-vue-next";
import { computed, ref, watch } from "vue";
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { ScrollArea } from "@/components/ui/scroll-area";
import { cn } from "@/lib/utils";
import type { RuntimeNodeType, WorkflowComponentView } from "./types";
import WorkflowIconBadge from "./WorkflowIconBadge.vue";

export interface WorkflowNodeCatalogCategory {
  label: string;
  description: string;
  items: WorkflowComponentView[];
}

const props = defineProps<{
  categories: WorkflowNodeCatalogCategory[];
  searchTerm: string;
  draggingNodeType?: RuntimeNodeType | null;
  disabledNodeTypes?: RuntimeNodeType[];
  docked?: boolean;
}>();

const nodeCount = computed(
  () =>
    new Set(props.categories.flatMap((category) => category.items.map((item) => item.type))).size
);

const openCategories = ref<string[]>([]);

watch(
  () => [props.searchTerm, ...props.categories.map((category) => category.label)],
  () => {
    const labels = props.categories.map((category) => category.label);
    if (props.searchTerm.trim()) {
      openCategories.value = labels;
      return;
    }
    const retained = openCategories.value.filter((label) => labels.includes(label));
    const discoverableDefaults = labels.filter((label) => ["最近使用", "入口输出"].includes(label));
    openCategories.value = Array.from(new Set([...retained, ...discoverableDefaults]));
  },
  { immediate: true }
);

const emit = defineEmits<{
  "update:searchTerm": [value: string];
  select: [type: RuntimeNodeType];
  "drag-start": [event: DragEvent, type: RuntimeNodeType];
  "drag-end": [];
}>();

function isNodeDisabled(type: RuntimeNodeType) {
  return props.disabledNodeTypes?.includes(type) ?? false;
}
</script>

<template>
  <div
    :class="
      cn(
        'nodrag nowheel overflow-hidden border border-border bg-popover text-popover-foreground',
        docked
          ? 'flex h-full flex-col rounded-none border-y-0 border-l-0 shadow-none'
          : 'rounded-xl shadow-xl'
      )
    "
    @click.stop
    @pointerdown.stop
    @wheel.stop
  >
    <div class="border-b border-border/80 px-3 pb-3 pt-3.5">
      <div class="mb-3 flex items-start justify-between gap-3">
        <div class="flex min-w-0 items-center gap-2.5">
          <WorkflowIconBadge
            :icon="Blocks"
            tone="border-primary/20 bg-primary/10 text-primary"
            size="md"
          />
          <div class="min-w-0">
            <h2 class="text-sm font-semibold leading-5 text-foreground">组件库</h2>
            <p class="text-[11px] leading-4 text-muted-foreground">点击添加，或拖到画布</p>
          </div>
        </div>
        <Badge variant="secondary" class="mt-1 h-5 px-2 text-[10px] font-normal tabular-nums">
          {{ nodeCount }} 个
        </Badge>
      </div>

      <label class="relative block">
        <span class="sr-only">搜索工作流组件</span>
        <Search
          class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          :model-value="searchTerm"
          placeholder="搜索节点"
          class="h-9 pl-9 pr-9"
          autofocus
          @update:model-value="emit('update:searchTerm', String($event))"
        />
        <Button
          v-if="searchTerm"
          type="button"
          variant="ghost"
          size="icon-sm"
          class="absolute right-1.5 top-1/2 size-6 -translate-y-1/2 text-muted-foreground"
          aria-label="清空节点搜索"
          @click="emit('update:searchTerm', '')"
        >
          <X class="size-3.5" />
        </Button>
      </label>
    </div>

    <div
      v-if="!categories.length"
      class="flex min-h-36 items-center justify-center px-6 text-sm text-muted-foreground"
    >
      没有匹配的节点
    </div>

    <ScrollArea v-else :class="docked ? 'min-h-0 flex-1' : 'h-[min(520px,60vh)]'">
      <Accordion v-model="openCategories" type="multiple" class="px-2.5 pb-3 pt-1.5">
        <AccordionItem
          v-for="category in categories"
          :key="category.label"
          :value="category.label"
          class="border-b-0"
        >
          <AccordionTrigger
            class="rounded-lg px-2 py-2.5 text-xs font-semibold hover:bg-muted/55 hover:no-underline"
          >
            <span class="flex min-w-0 flex-1 items-start justify-between gap-3 pr-1 text-left">
              <span class="min-w-0">
                <span class="block truncate text-foreground">{{ category.label }}</span>
                <span class="mt-0.5 block truncate text-[11px] font-normal text-muted-foreground">
                  {{ category.description }}
                </span>
              </span>
              <span
                class="mt-0.5 shrink-0 rounded-md bg-muted px-1.5 py-0.5 text-[10px] font-normal leading-4 text-muted-foreground tabular-nums"
              >
                {{ category.items.length }}
              </span>
            </span>
          </AccordionTrigger>
          <AccordionContent class="pb-2">
            <div :class="['grid gap-1', docked ? 'grid-cols-1' : 'grid-cols-2']">
              <button
                v-for="item in category.items"
                :key="item.type"
                type="button"
                :draggable="!isNodeDisabled(item.type)"
                :disabled="isNodeDisabled(item.type)"
                class="group nodrag flex min-w-0 cursor-grab items-center gap-2.5 rounded-lg border border-transparent px-2 py-2 text-left outline-none transition-[border-color,background-color,box-shadow] hover:border-border/80 hover:bg-muted/50 hover:shadow-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/40 active:cursor-grabbing disabled:cursor-not-allowed disabled:opacity-60 disabled:hover:border-transparent disabled:hover:bg-transparent disabled:hover:shadow-none"
                :class="draggingNodeType === item.type && 'opacity-50'"
                @click="emit('select', item.type)"
                @dragstart="emit('drag-start', $event, item.type)"
                @dragend="emit('drag-end')"
              >
                <WorkflowIconBadge :icon="item.icon" :tone="item.tone" size="sm" interactive />
                <span class="min-w-0">
                  <span class="flex min-w-0 items-center gap-1.5">
                    <span class="truncate text-sm font-medium text-foreground">
                      {{ item.title }}
                    </span>
                    <Badge
                      v-if="isNodeDisabled(item.type)"
                      variant="secondary"
                      class="shrink-0 px-1.5 py-0 text-[10px]"
                    >
                      已添加
                    </Badge>
                  </span>
                  <span class="block truncate text-[11px] text-muted-foreground">
                    {{ item.description }}
                  </span>
                </span>
              </button>
            </div>
          </AccordionContent>
        </AccordionItem>
      </Accordion>
    </ScrollArea>
  </div>
</template>
