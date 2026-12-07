<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import CardContent from '@cool/ui/components/ui/card/CardContent.vue'
import { cn } from '@cool/ui/lib/utils'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <CardContent :class="cn('p-3', props.class)">
    <slot />
  </CardContent>
</template>
