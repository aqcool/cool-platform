<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { CommandInput } from '@cool/ui/components/ui/command'
import { cn } from '@cool/ui/lib/utils'

type VoiceSelectorInputProps = InstanceType<typeof CommandInput>['$props']

interface Props extends /* @vue-ignore */ VoiceSelectorInputProps {
  class?: HTMLAttributes['class']
}

const props = defineProps<Props>()
</script>

<template>
  <CommandInput
    :class="cn('h-auto py-3.5', props.class)"
  />
</template>
