<script setup lang="ts">
import { computed } from 'vue';
import { cn } from '@cool/ui/lib/utils';

interface LabelProps {
  class?: string;
  for?: string;
}

const props = defineProps<LabelProps>();

const labelFor = computed(() => props.for);
</script>

<template>
  <label
    :for="labelFor"
    :class="
      cn(
        'text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70',
        props.class
      )
    "
  >
    <slot />
  </label>
</template>
