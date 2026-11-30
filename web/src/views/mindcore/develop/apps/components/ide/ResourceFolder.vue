<script setup lang="ts">
import { computed } from 'vue';
import { ChevronDown, ChevronRight, Workflow, Plug, Database } from 'lucide-vue-next';

const props = defineProps<{
  title: string;
  icon: 'workflow' | 'plugin' | 'data';
  expanded: boolean;
}>();

const emit = defineEmits<{
  toggle: [];
}>();

const iconMap = {
  workflow: Workflow,
  plugin: Plug,
  data: Database,
};

const IconComponent = computed(() => iconMap[props.icon]);
</script>

<template>
  <div class="border-b border-gray-100">
    <!-- Header -->
    <div
      class="flex h-9 cursor-pointer items-center gap-1.5 px-3 hover:bg-gray-50"
      @click="emit('toggle')"
    >
      <component
        :is="IconComponent"
        class="size-3.5 text-gray-400"
      />
      <span class="flex-1 text-xs font-medium text-gray-700">{{ title }}</span>
      <ChevronDown
        v-if="expanded"
        class="size-3.5 text-gray-400"
      />
      <ChevronRight
        v-else
        class="size-3.5 text-gray-400"
      />
    </div>

    <!-- Content -->
    <div v-show="expanded" class="pb-1">
      <slot />
    </div>
  </div>
</template>
