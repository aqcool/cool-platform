<template>
  <div class="flex flex-wrap gap-4">
    <div
      v-for="cap in capabilities"
      :key="cap.key"
      class="flex items-center gap-2 cursor-pointer"
      @click="toggleCapability(cap.key)"
    >
      <div
        class="w-10 h-6 rounded-full transition-colors relative"
        :class="modelValue[cap.key] ? 'bg-primary' : 'bg-gray-200'"
      >
        <div
          class="absolute top-0.5 w-5 h-5 rounded-full bg-white shadow transition-transform"
          :class="modelValue[cap.key] ? 'translate-x-4.5' : 'translate-x-0.5'"
        />
      </div>
      <span class="text-sm">{{ cap.label }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
export interface ModelCapabilities {
  thinking: boolean;
  image: boolean;
  tool: boolean;
}

interface Capability {
  key: keyof ModelCapabilities;
  label: string;
}

const capabilities: Capability[] = [
  { key: 'thinking', label: '思考模式' },
  { key: 'image', label: '图片输入' },
  { key: 'tool', label: '工具调用' },
];

const props = defineProps<{
  modelValue: ModelCapabilities;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: ModelCapabilities): void;
}>();

function toggleCapability(key: keyof ModelCapabilities) {
  emit('update:modelValue', {
    ...props.modelValue,
    [key]: !props.modelValue[key],
  });
}
</script>
