<script setup lang="ts">
import { Panel } from '@vue-flow/core';
import { CircleHelp, X } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@cool/ui/components/ui/card';
import { ScrollArea } from '@cool/ui/components/ui/scroll-area';
import { Separator } from '@cool/ui/components/ui/separator';
import { Switch } from '@cool/ui/components/ui/switch';
import { Tooltip, TooltipContent, TooltipTrigger } from '@cool/ui/components/ui/tooltip';

interface NodeParameterItem {
  key: string;
  label: string;
  value: string;
  visible: boolean;
  locked: boolean;
  info?: string;
}

defineProps<{
  open: boolean;
  items: NodeParameterItem[];
  target: HTMLElement | null;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
  'update:visibility': [key: string, visible: boolean];
}>();
</script>

<template>
  <Teleport v-if="target" :to="target">
    <Transition
      enter-active-class="transition duration-150 ease-out motion-reduce:transition-none"
      enter-from-class="translate-x-3 opacity-0"
      enter-to-class="translate-x-0 opacity-100"
      leave-active-class="transition duration-100 ease-in motion-reduce:transition-none"
      leave-from-class="translate-x-0 opacity-100"
      leave-to-class="translate-x-3 opacity-0"
    >
      <Panel
        v-if="open"
        position="top-right"
        class="nodrag nowheel pointer-events-none !bottom-16 !right-0 !top-12 !m-0 w-[340px] max-w-[calc(100%-24px)]"
      >
        <Card
          class="pointer-events-auto ml-auto mr-3 flex max-h-full w-80 max-w-full gap-0 overflow-hidden py-0 shadow-xl"
          @click.stop
          @pointerdown.stop
          @wheel.stop
        >
          <CardHeader
            class="grid grid-cols-[minmax(0,1fr)_auto] gap-x-3 gap-y-1 px-4 py-3"
          >
            <CardTitle class="text-sm">节点参数</CardTitle>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="row-span-2 -mr-1 -mt-1"
              aria-label="关闭节点参数"
              @click="emit('update:open', false)"
            >
              <X data-icon="inline-start" />
            </Button>
            <CardDescription class="text-xs leading-5">
              选择在节点上显示的参数。
            </CardDescription>
          </CardHeader>

          <Separator />

          <CardContent class="min-h-0 flex-1 p-0">
            <ScrollArea class="max-h-[min(64vh,560px)]">
              <div class="flex flex-col">
                <div
                  v-for="item in items"
                  :key="item.key"
                  class="flex min-h-14 items-center gap-3 border-b border-border/60 px-4 py-2.5 last:border-b-0"
                >
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1">
                      <span class="truncate text-sm font-medium text-foreground">
                        {{ item.label }}
                      </span>
                      <Tooltip v-if="item.info">
                        <TooltipTrigger as-child>
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon-sm"
                            class="size-5 shrink-0 text-muted-foreground"
                            :aria-label="`${item.label}说明`"
                          >
                            <CircleHelp data-icon="inline-start" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent side="left" class="max-w-72">
                          {{ item.info }}
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="mt-0.5 truncate text-xs text-muted-foreground">
                      {{ item.value ? `当前值：${item.value}` : item.info || '暂无值' }}
                    </div>
                  </div>
                  <div class="flex shrink-0 items-center gap-2">
                    <span class="w-7 text-right text-xs text-muted-foreground">
                      {{ item.visible ? '显示' : '隐藏' }}
                    </span>
                    <Switch
                      :model-value="item.visible"
                      :disabled="item.locked"
                      :aria-label="`${item.visible ? '隐藏' : '显示'}${item.label}`"
                      @update:model-value="emit('update:visibility', item.key, Boolean($event))"
                    />
                  </div>
                </div>
              </div>
            </ScrollArea>
          </CardContent>
        </Card>
      </Panel>
    </Transition>
  </Teleport>
</template>
