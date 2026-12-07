<script setup lang="ts">
import { CommandGroup } from '@cool/ui/components/ui/command'
</script>

<template>
  <CommandGroup v-bind="$attrs">
    <slot />
  </CommandGroup>
</template>
