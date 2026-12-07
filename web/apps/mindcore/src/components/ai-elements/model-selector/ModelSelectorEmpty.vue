<script setup lang="ts">
import { CommandEmpty } from '@cool/ui/components/ui/command'
</script>

<template>
  <CommandEmpty v-bind="$attrs">
    <slot />
  </CommandEmpty>
</template>
