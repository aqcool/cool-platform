<template>
  <div class="flex flex-col items-center justify-center py-12 text-muted-foreground">
    <div
      v-if="icon"
      data-kubai-trigger
      class="mb-4 flex h-12 w-12 items-center justify-center rounded-2xl bg-surface text-muted-foreground shadow-[var(--card-shadow)]"
    >
      <component :is="icon" :size="24" variant="solid-tint" surface="surface" class="h-6 w-6 opacity-75" />
    </div>
    <slot>
      <span class="text-sm">{{ message }}</span>
    </slot>
    <Button
      v-if="actionLabel"
      variant="link"
      size="sm"
      class="mt-2 text-foreground"
      @click="$emit('action')"
    >
      {{ actionLabel }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import type { Component } from 'vue';
import { Button } from '@cool/ui/components/ui/button';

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
