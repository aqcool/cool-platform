<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import { X } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';

const props = defineProps<{
  type?: 'info' | 'warning' | 'success' | 'error';
  persistentKey: string;
}>();

const dismissed = ref(false);
const closed = ref(false);

const bgClass = {
  info: 'bg-blue-50',
  warning: 'bg-yellow-50',
  success: 'bg-green-50',
  error: 'bg-red-50',
};

onMounted(() => {
  dismissed.value = Boolean(localStorage.getItem(props.persistentKey));
});

function handleDismiss() {
  localStorage.setItem(props.persistentKey, '1');
  dismissed.value = true;
}

function handleClose() {
  closed.value = true;
}

const isVisible = computed(() => !dismissed.value && !closed.value);
</script>

<template>
  <div
    v-if="isVisible"
    :class="['flex items-center justify-between px-3 py-2 text-sm', bgClass[type || 'info']]"
  >
    <div class="flex-1 text-center">
      <slot />
    </div>
    <div class="flex items-center gap-2">
      <button
        class="text-xs text-gray-500 hover:text-gray-700"
        @click="handleDismiss"
      >
        不再提示
      </button>
      <Button variant="ghost" size="icon" class="size-5" @click="handleClose">
        <X class="size-3" />
      </Button>
    </div>
  </div>
</template>