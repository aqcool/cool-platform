<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import type { TagVariants } from '.';
import { cn } from '@cool/ui/lib/utils';
import { tagVariants } from '.';
import { X } from 'lucide-vue-next';

interface Props {
  variant?: TagVariants['variant'];
  class?: HTMLAttributes['class'];
  closable?: boolean;
}

interface Emits {
  (e: 'close'): void;
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'default',
  closable: false,
});

const emit = defineEmits<Emits>();

const handleClose = (event: Event) => {
  event.stopPropagation();
  emit('close');
};
</script>

<template>
  <div :class="cn(tagVariants({ variant }), props.class)">
    <slot></slot>
    <button
      v-if="closable"
      type="button"
      class="ml-0.5 inline-flex h-4 w-4 items-center justify-center rounded-full hover:bg-black/5 focus:outline-none focus:ring-1 focus:ring-black/5"
      @click="handleClose"
    >
      <X class="h-3 w-3" />
    </button>
  </div>
</template>
