<script setup lang="ts">
import { DialogTrigger } from '@cool/ui/components/ui/dialog'
</script>

<template>
  <DialogTrigger v-bind="$attrs">
    <slot />
  </DialogTrigger>
</template>
