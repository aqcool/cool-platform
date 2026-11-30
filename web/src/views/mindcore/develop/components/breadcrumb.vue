<template>
  <nav class="flex items-center gap-1 text-sm">
    <template v-for="(item, index) in items" :key="item.id">
      <button
        v-if="index < items.length - 1"
        type="button"
        class="text-gray-500 hover:text-gray-700 transition-colors"
        @click="handleNavigate(item)"
      >
        {{ item.name }}
      </button>
      <span v-else class="text-gray-900 font-medium">
        {{ item.name }}
      </span>
      <ChevronRight v-if="index < items.length - 1" class="h-4 w-4 text-gray-400" />
    </template>
  </nav>
</template>

<script setup lang="ts">
import { ChevronRight } from 'lucide-vue-next';

interface BreadcrumbItem {
  id: number;
  name: string;
}

defineProps<{
  items: BreadcrumbItem[];
}>();

const emit = defineEmits<{
  navigate: [item: BreadcrumbItem];
}>();

function handleNavigate(item: BreadcrumbItem) {
  emit('navigate', item);
}
</script>
