<script setup lang="ts">
import type { PrimitiveProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { Primitive } from 'reka-ui'
import { cn } from '@cool/ui/lib/utils'

const props = withDefaults(defineProps<PrimitiveProps & {
  class?: HTMLAttributes['class']
  width?: number
  height?: number
}>(), {
  as: 'div',
  width: 300,
  height: 220,
})
</script>

<template>
  <Primitive
    data-slot="captcha-frame"
    :as="props.as"
    :as-child="props.asChild"
    :class="cn('relative h-auto w-full max-w-[300px] touch-none select-none overflow-hidden rounded-lg border bg-muted shadow-xs', props.class)"
    :style="{ aspectRatio: `${props.width} / ${props.height}` }"
  >
    <slot />
  </Primitive>
</template>
