<template>
  <div class="flex flex-col items-center justify-center py-12 text-gray-400">
    <div
      v-if="icon"
      class="w-12 h-12 bg-gray-100 rounded-xl flex items-center justify-center mb-4"
    >
      <component :is="icon" class="h-6 w-6 opacity-50" />
    </div>
    <slot>
      <span class="text-sm">{{ message }}</span>
    </slot>
    <Button
      v-if="actionLabel"
      variant="link"
      size="sm"
      class="text-purple-600 mt-2"
      @click="$emit('action')"
    >
      {{ actionLabel }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import type { Component } from 'vue';
import { Button } from '@/components/ui/button';

interface Props {
  icon?: Component;
  message?: string;
  actionLabel?: string;
}

withDefaults(defineProps<Props>(), {
  message: '暂无数据',
});

defineEmits<{
  action: [];
}>();
</script>
