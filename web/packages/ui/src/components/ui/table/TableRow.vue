<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@cool/ui/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <tr
    data-slot="table-row"
    :class="cn('border-b border-[var(--hairline)] transition-colors hover:bg-surface-hover data-[state=selected]:bg-accent-soft', props.class)"
  >
    <slot />
  </tr>
</template>
