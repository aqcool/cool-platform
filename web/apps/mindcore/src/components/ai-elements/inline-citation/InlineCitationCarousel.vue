<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Carousel } from '@cool/ui/components/ui/carousel'
import { cn } from '@cool/ui/lib/utils'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <Carousel :class="cn('w-full', props.class)">
    <slot />
  </Carousel>
</template>
