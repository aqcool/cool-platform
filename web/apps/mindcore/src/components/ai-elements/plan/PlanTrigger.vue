<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Button } from '@cool/ui/components/ui/button'
import { CollapsibleTrigger } from '@cool/ui/components/ui/collapsible'
import { cn } from '@cool/ui/lib/utils'
import { ChevronsUpDownIcon } from 'lucide-vue-next'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <CollapsibleTrigger as-child>
    <Button
      :class="cn('size-8', props.class)"
      data-slot="plan-trigger"
      size="icon"
      variant="ghost"
    >
      <ChevronsUpDownIcon class="size-4" />
      <span class="sr-only">Toggle plan</span>
    </Button>
  </CollapsibleTrigger>
</template>
