<script setup lang="ts">
import { computed } from 'vue';
import { MessageSquare, GitBranch } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';

const props = defineProps<{
  modelValue: 'chat' | 'workflow';
}>();

const emit = defineEmits<{
  'update:modelValue': [value: 'chat' | 'workflow'];
}>();

const options = [
  { value: 'chat', label: '单聊模式', icon: MessageSquare },
  { value: 'workflow', label: '工作流模式', icon: GitBranch },
] as const;

const currentOption = computed(() => 
  options.find(opt => opt.value === props.modelValue) || options[0]
);

function handleSelect(value: 'chat' | 'workflow') {
  emit('update:modelValue', value);
}
</script>

<template>
  <div class="flex items-center gap-1 rounded-lg bg-gray-100 p-1">
    <Button
      v-for="option in options"
      :key="option.value"
      :variant="modelValue === option.value ? 'default' : 'ghost'"
      size="sm"
      class="h-7 gap-1.5 px-3 text-xs"
      @click="handleSelect(option.value)"
    >
      <component :is="option.icon" class="size-3.5" />
      {{ option.label }}
    </Button>
  </div>
</template>