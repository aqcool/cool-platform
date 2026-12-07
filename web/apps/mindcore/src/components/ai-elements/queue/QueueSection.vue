<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Collapsible } from '@cool/ui/components/ui/collapsible'
import { cn } from '@cool/ui/lib/utils'

interface QueueSectionProps {
  defaultOpen?: boolean
  class?: HTMLAttributes['class']
}

const props = withDefaults(
  defineProps<QueueSectionProps>(),
  {
    defaultOpen: true,
  },
)
</script>

<template>
  <Collapsible
    :class="cn(props.class)"
    :default-open="props.defaultOpen"
  >
    <slot />
  </Collapsible>
</template>
