<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { useCarousel } from '@cool/ui/components/ui/carousel'
import { cn } from '@cool/ui/lib/utils'
import { ArrowLeft } from 'lucide-vue-next'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()

const { scrollPrev } = useCarousel()
</script>

<template>
  <button
    :class="cn('shrink-0', props.class)"
    type="button"
    aria-label="Previous"
    @click="scrollPrev"
  >
    <ArrowLeft class="size-4 text-muted-foreground" />
  </button>
</template>
