<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@cool/ui/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <thead
    data-slot="table-header"
    :class="cn('[&_tr]:border-b [&_tr]:border-[var(--hairline)]', props.class)"
  >
    <slot />
  </thead>
</template>
