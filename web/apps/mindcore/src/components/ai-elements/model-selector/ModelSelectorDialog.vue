<script setup lang="ts">
import { CommandDialog } from '@cool/ui/components/ui/command'
</script>

<template>
  <CommandDialog v-bind="$attrs">
    <slot />
  </CommandDialog>
</template>
