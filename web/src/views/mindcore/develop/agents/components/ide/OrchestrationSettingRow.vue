<script setup lang="ts">
import { ChevronDown, ChevronRight, Info, Plus } from 'lucide-vue-next';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { cn } from '@/lib/utils';

const open = defineModel<boolean>('open', { default: false });

const props = withDefaults(
  defineProps<{
    title: string;
    hint?: string;
    showAdd?: boolean;
    showAuto?: boolean;
    showInfo?: boolean;
    /** 紧凑行（知识库 文本/表格/照片） */
    compact?: boolean;
    /** 分组内扁平样式（技能/记忆等 Coze collapse-panel） */
    variant?: 'card' | 'grouped';
    /** 无已配置内容时仅展示说明文案 */
    emptyContent?: boolean;
  }>(),
  { variant: 'card', emptyContent: false },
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
        variant === 'card' && 'rounded-lg bg-[rgba(46,46,56,0.04)]',
        variant === 'grouped' && 'collapse-panel border-b border-[rgba(28,29,35,0.08)] last:border-b-0',
      )
    "
  >
    <div
      :class="
        cn(
          'flex items-center gap-0.5',
          variant === 'card' ? 'min-h-11 pr-2' : 'h-10 px-[7px]',
        )
      "
    >
      <CollapsibleTrigger
        :class="
          cn(
            'flex min-w-0 flex-1 items-center gap-2 text-left transition-colors',
            variant === 'card'
              ? 'rounded-lg px-3 py-2.5 hover:bg-[rgba(46,46,56,0.03)]'
              : 'h-full rounded-[3px] hover:bg-[rgba(46,46,56,0.04)] active:bg-[rgba(46,46,56,0.06)]',
          )
        "
      >
        <span class="flex size-4 shrink-0 items-center justify-center">
          <ChevronDown
            v-if="open"
            class="size-3.5 text-[#86909c]"
          />
          <ChevronRight
            v-else
            class="size-3.5 text-[#86909c]"
          />
        </span>
        <span
          class="truncate text-sm font-semibold leading-5 text-[#1d2129]"
          :class="compact && 'font-medium'"
        >
          {{ title }}
        </span>
      </CollapsibleTrigger>

      <button
        v-if="showAuto"
        type="button"
        class="inline-flex size-7 shrink-0 items-center justify-center rounded-md text-[#7c3aed] hover:bg-[#f5f3ff]"
        title="自动调用"
        @click.stop
      >
        <span class="inline-flex size-4 items-center justify-center rounded-full border border-[#7c3aed] text-[10px] font-semibold leading-none">
          A
        </span>
      </button>
      <button
        v-if="showInfo"
        type="button"
        class="inline-flex size-7 shrink-0 items-center justify-center rounded-md text-[#86909c] hover:bg-[rgba(46,46,56,0.06)]"
        title="说明"
        @click.stop
      >
        <Info class="size-3.5" stroke-width="1.75" />
      </button>
      <button
        v-if="showAdd"
        type="button"
        class="inline-flex size-7 shrink-0 items-center justify-center rounded-md text-[#86909c] hover:bg-[rgba(46,46,56,0.06)] hover:text-[#1d2129]"
        @click.stop="emit('add')"
      >
        <Plus class="size-3.5" stroke-width="1.75" />
      </button>
      <slot name="trailing" />
    </div>

    <CollapsibleContent>
      <div
        :class="
          cn(
            variant === 'card' ? 'px-3 pb-3' : 'px-2 pb-4 pt-1',
          )
        "
      >
        <p
          v-if="hint && (variant === 'card' || emptyContent)"
          :class="
            cn(
              'font-normal text-[rgba(28,29,35,0.6)]',
              variant === 'grouped'
                ? 'text-sm leading-[22px]'
                : 'pb-2 text-xs leading-relaxed',
            )
          "
        >
          {{ hint }}
        </p>

        <div
          v-show="variant === 'card' || !emptyContent"
          :class="variant === 'grouped' && !emptyContent ? 'pt-2' : ''"
        >
          <slot />
        </div>
      </div>
    </CollapsibleContent>
  </Collapsible>
</template>
