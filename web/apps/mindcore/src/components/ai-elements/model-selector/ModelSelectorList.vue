<script setup lang="ts">
import { CommandList } from '@cool/ui/components/ui/command'
</script>

<template>
  <CommandList v-bind="$attrs">
    <slot />
  </CommandList>
</template>
