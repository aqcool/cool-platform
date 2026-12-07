<script setup lang="ts">
import { CommandShortcut } from '@cool/ui/components/ui/command'
</script>

<template>
  <CommandShortcut v-bind="$attrs">
    <slot />
  </CommandShortcut>
</template>
