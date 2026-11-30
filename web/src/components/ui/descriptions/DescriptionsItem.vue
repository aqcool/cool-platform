<template>
  <td :class="['py-2', labelClass, 'font-medium', 'align-top']">
    <slot>{{ label }}</slot>
  </td>
  <td :class="['py-2', contentClass, 'align-top']">
    <slot>{{ value }}</slot>
  </td>
</template>

<script lang="ts" setup>
defineProps({
  label: {
    type: String,
    default: '',
  },
  value: {
    type: [String, Number],
    default: '',
  },
  labelClass: {
    type: String,
    default: 'text-gray-500',
  },
  contentClass: {
    type: String,
    default: 'text-gray-900',
  },
});
</script>
