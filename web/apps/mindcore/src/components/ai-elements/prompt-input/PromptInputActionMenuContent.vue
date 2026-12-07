<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { DropdownMenuContent } from '@cool/ui/components/ui/dropdown-menu'
import { cn } from '@cool/ui/lib/utils'

type DropdownMenuContentProps = InstanceType<typeof DropdownMenuContent>['$props']

interface Props extends /* @vue-ignore */ DropdownMenuContentProps {
  class?: HTMLAttributes['class']
}

const props = defineProps<Props>()

const { align, class: _, ...restProps } = props
</script>

<template>
  <DropdownMenuContent align="start" :class="cn(props.class)" v-bind="restProps">
    <slot />
  </DropdownMenuContent>
</template>
