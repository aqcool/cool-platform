<template>
  <div class="flex items-center gap-2 text-xs">
    <Checkbox :checked="checked" @update:checked="handleCheckedChange" class="border-slate-300 data-[state=checked]:bg-blue-600 data-[state=checked]:border-blue-600" />
    <span class="text-slate-600">我已阅读并接受</span>
    <Button
      type="button"
      variant="link"
      class="h-auto p-0 text-xs text-blue-600 hover:text-blue-700"
      @click="handleClickProtocol"
    >
      《用户协议》
    </Button>
    <Button
      type="button"
      variant="link"
      class="h-auto p-0 text-xs text-blue-600 hover:text-blue-700"
      @click="handleClickPolicy"
    >
      《隐私权政策》
    </Button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { Checkbox } from '@/components/ui/checkbox';
import { Button } from '@/components/ui/button';

interface Props {
  value?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  value: true,
});

interface Emits {
  (e: 'update:value', value: boolean): void;
  (e: 'click-protocol'): void;
  (e: 'click-policy'): void;
}

const emit = defineEmits<Emits>();

const checked = computed({
  get() {
    return props.value;
  },
  set(newValue: boolean) {
    emit('update:value', newValue);
  },
});

function handleCheckedChange(value: boolean) {
  emit('update:value', value);
}

function handleClickProtocol() {
  emit('click-protocol');
}

function handleClickPolicy() {
  emit('click-policy');
}
</script>
