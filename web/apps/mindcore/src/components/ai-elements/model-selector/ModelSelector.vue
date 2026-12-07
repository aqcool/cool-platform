<script setup lang="ts">
import { Dialog } from '@cool/ui/components/ui/dialog'
</script>

<template>
  <Dialog v-bind="$attrs">
    <slot />
  </Dialog>
</template>
