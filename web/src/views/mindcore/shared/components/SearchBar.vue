<template>
  <div class="relative w-full">
    <Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
    <Input
      :model-value="modelValue"
      :placeholder="placeholder"
      class="pl-9"
      @update:model-value="$emit('update:modelValue', String($event))"
      @keyup.enter="$emit('search')"
    />
  </div>
</template>

<script setup lang="ts">
import { Search } from 'lucide-vue-next';
import { Input } from '@/components/ui/input';

interface Props {
  modelValue?: string;
  placeholder?: string;
}

withDefaults(defineProps<Props>(), {
  modelValue: '',
  placeholder: '搜索...',
});

defineEmits<{
  'update:modelValue': [value: string];
  search: [];
}>();
</script>
