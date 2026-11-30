<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  class?: HTMLAttributes['class']
  variant?: 'default' | 'promo'
}>()
</script>

<template>
  <div
    :class="
      cn(
        'flex h-[120px] flex-col overflow-hidden rounded-2xl border border-border/50 shadow-[0_8px_30px_rgb(0,0,0,0.04)]',
        props.variant === 'promo'
          ? 'border-0 bg-[#1B2559] text-white dark:bg-[#1B2559]'
          : 'bg-card',
        props.class,
      )
    "
  >
    <slot />
  </div>
</template>
