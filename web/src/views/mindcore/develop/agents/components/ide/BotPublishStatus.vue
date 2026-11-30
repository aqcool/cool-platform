<script setup lang="ts">
import { CheckCircle2, Info } from 'lucide-vue-next';

defineProps<{
  hasPublished?: boolean;
}>();
</script>

<template>
  <div v-if="hasPublished" class="flex items-center gap-1.5">
    <div class="h-3 w-px bg-gray-300" />
    <div class="flex items-center gap-1 text-xs text-gray-500">
      <CheckCircle2 class="size-3 text-green-500" />
      <span>已发布</span>
    </div>
  </div>
</template>
