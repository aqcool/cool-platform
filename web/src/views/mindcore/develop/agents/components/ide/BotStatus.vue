<script setup lang="ts">
import { computed } from 'vue';
import { AlertCircle, CheckCircle2, Clock } from 'lucide-vue-next';

const props = defineProps<{
  status: number;
}>();

const statusConfig = computed(() => {
  switch (props.status) {
    case 1:
      return {
        label: '草稿',
        icon: Clock,
        class: 'bg-gray-100 text-gray-500',
        iconClass: 'text-gray-400',
      };
    case 2:
      return {
        label: '已发布',
        icon: CheckCircle2,
        class: 'bg-green-50 text-green-600',
        iconClass: 'text-green-500',
      };
    case 3:
      return {
        label: '已下线',
        icon: AlertCircle,
        class: 'bg-yellow-50 text-yellow-600',
        iconClass: 'text-yellow-500',
      };
    default:
      return {
        label: '未知',
        icon: Clock,
        class: 'bg-gray-100 text-gray-500',
        iconClass: 'text-gray-400',
      };
  }
});
</script>

<template>
  <div
    :class="[
      'inline-flex items-center gap-1 rounded px-2 py-0.5 text-xs',
      statusConfig.class
    ]"
  >
    <component :is="statusConfig.icon" :class="['size-3', statusConfig.iconClass]" />
    <span>{{ statusConfig.label }}</span>
  </div>
</template>
