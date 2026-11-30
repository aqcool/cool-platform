<script setup lang="ts">
import { ChevronDown, ChevronRight, Info, Plus } from 'lucide-vue-next';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

const open = defineModel<boolean>('open', { default: false });

withDefaults(
  defineProps<{
    title: string;
    hint?: string;
    showAdd?: boolean;
    showInfo?: boolean;
    /** 紧凑行（知识库等分组项） */
    compact?: boolean;
    /** 分组内扁平样式（技能、数据等折叠面板） */
    variant?: 'card' | 'grouped';
  }>(),
  { variant: 'card' }
);

const emit = defineEmits<{
  add: [];
}>();
</script>

<template>
  <Collapsible
    v-model:open="open"
    :class="
      cn(
        'content-block',
        variant === 'card' && 'rounded-lg bg-muted/50',
        variant === 'grouped' && 'collapse-panel border-b last:border-b-0'
      )
    "
  >
    <div
      :class="cn('flex items-center gap-0.5', variant === 'card' ? 'min-h-10 pr-2' : 'h-10 px-2')"
    >
      <CollapsibleTrigger
        :class="
          cn(
            'flex min-w-0 flex-1 items-center gap-2 text-left transition-colors',
            variant === 'card'
              ? 'rounded-lg px-3 py-2 hover:bg-muted'
              : 'h-full rounded-md px-0.5 hover:bg-muted/60 active:bg-muted'
          )
        "
      >
        <span class="flex size-4 shrink-0 items-center justify-center">
          <ChevronDown v-if="open" class="size-3.5 text-muted-foreground" />
          <ChevronRight v-else class="size-3.5 text-muted-foreground" />
        </span>
        <span
          class="truncate text-sm font-medium leading-5 text-foreground"
          :class="compact && 'font-medium'"
        >
          {{ title }}
        </span>
      </CollapsibleTrigger>

      <Button
        v-if="showInfo"
        variant="ghost"
        size="icon-sm"
        class="shrink-0 text-muted-foreground"
        title="说明"
        @click.stop
      >
        <Info data-icon="inline-start" stroke-width="1.75" />
      </Button>
      <Button
        v-if="showAdd"
        variant="ghost"
        size="icon-sm"
        class="shrink-0 text-muted-foreground hover:text-foreground"
        aria-label="添加"
        @click.stop="emit('add')"
      >
        <Plus data-icon="inline-start" stroke-width="1.75" />
      </Button>
      <slot name="trailing" />
    </div>

    <CollapsibleContent>
      <div class="px-3 pb-2.5">
        <p
          v-if="hint && variant === 'card'"
          :class="cn('font-normal text-muted-foreground', 'pb-1.5 text-xs leading-relaxed')"
        >
          {{ hint }}
        </p>

        <div :class="variant === 'grouped' ? 'pt-0.5' : ''">
          <slot />
        </div>
      </div>
    </CollapsibleContent>
  </Collapsible>
</template>
