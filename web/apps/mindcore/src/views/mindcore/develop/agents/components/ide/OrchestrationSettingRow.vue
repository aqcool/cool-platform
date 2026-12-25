<script setup lang="ts">
import type { Component } from 'vue';
import { ChevronDown, ChevronRight, Info, Plus } from 'lucide-vue-next';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@cool/ui/components/ui/collapsible';
import { Button } from '@cool/ui/components/ui/button';
import { cn } from '@cool/ui/lib/utils';

const open = defineModel<boolean>('open', { default: false });

withDefaults(
  defineProps<{
    title: string;
    icon?: Component;
    count?: number;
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
        variant === 'card' && 'rounded-xl border border-[var(--hairline)] bg-surface',
        variant === 'grouped' && 'collapse-panel border-b border-[var(--hairline)] last:border-b-0'
      )
    "
  >
    <div
      :class="
        cn(
          'flex items-center gap-1',
          variant === 'card' ? 'min-h-11 pr-2' : compact ? 'h-10 px-2' : 'h-11 px-3.5'
        )
      "
    >
      <CollapsibleTrigger
        :class="
          cn(
            'flex min-w-0 flex-1 items-center gap-2 text-left transition-colors',
            variant === 'card'
              ? 'rounded-xl px-3.5 py-2 hover:bg-surface-hover'
              : compact
                ? 'h-full rounded-md px-0.5 hover:bg-surface-hover'
                : 'h-full'
          )
        "
      >
        <span class="flex size-4 shrink-0 items-center justify-center">
          <ChevronDown v-if="open" class="size-3.5 text-muted-foreground" />
          <ChevronRight v-else class="size-3.5 text-muted-foreground" />
        </span>
        <span
          v-if="icon"
          class="flex size-6 shrink-0 items-center justify-center rounded-lg bg-surface text-muted-foreground shadow-2xs"
        >
          <component :is="icon" class="size-3.5" stroke-width="1.8" />
        </span>
        <span class="truncate text-[13px] font-medium leading-5 text-foreground">
          {{ title }}
        </span>
        <span
          v-if="count && count > 0"
          class="inline-flex h-4.5 min-w-4.5 shrink-0 items-center justify-center rounded-full bg-accent-soft px-1.5 text-[11px] font-medium tabular-nums text-pill-active-icon"
        >
          {{ count }}
        </span>
      </CollapsibleTrigger>

      <Button
        v-if="showInfo"
        variant="ghost"
        size="icon-sm"
        class="size-7 shrink-0 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
        title="说明"
        @click.stop
      >
        <Info class="size-3.5" stroke-width="1.75" />
      </Button>
      <Button
        v-if="showAdd"
        variant="ghost"
        size="icon-sm"
        class="size-7 shrink-0 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
        aria-label="添加"
        @click.stop="emit('add')"
      >
        <Plus class="size-4" stroke-width="1.75" />
      </Button>
      <slot name="trailing" />
    </div>

    <CollapsibleContent>
      <div :class="variant === 'grouped' && !compact ? 'px-3.5 pb-3.5 pl-9.5' : 'px-3 pb-2.5'">
        <p
          v-if="hint && variant === 'card'"
          class="pb-1.5 text-xs font-normal leading-relaxed text-muted-foreground"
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
