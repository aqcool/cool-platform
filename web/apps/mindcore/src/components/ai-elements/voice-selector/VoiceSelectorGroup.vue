<script setup lang="ts">
import { CommandGroup } from '@cool/ui/components/ui/command'

type VoiceSelectorGroupProps = InstanceType<typeof CommandGroup>['$props']

interface Props extends /* @vue-ignore */ VoiceSelectorGroupProps {}

defineProps<Props>()
</script>

<template>
  <CommandGroup>
    <slot />
  </CommandGroup>
</template>
