<template>
  <div class="relative w-full">
    <KubaiIcon
      name="search"
      :size="16"
      surface="surface"
      trigger="none"
      class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground"
    />
    <Input
      :model-value="modelValue"
      :placeholder="placeholder"
      class="h-9 rounded-xl border-border/50 bg-surface pl-9 shadow-[var(--mc-elev-pill)]"
      @update:model-value="$emit('update:modelValue', String($event))"
      @keyup.enter="$emit('search')"
    />
  </div>
</template>

<script setup lang="ts">
import { KubaiIcon } from '@cool/shared/components/kubai-icons';
import { Input } from '@cool/ui/components/ui/input';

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
