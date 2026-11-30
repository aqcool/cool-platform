<template>
  <div class="flex items-center gap-2">
    <LucideSelector v-model="formValue" />
    <div class="flex h-9 flex-1 items-center rounded-md border bg-background px-3">
      <div class="flex min-w-0 flex-1 items-center gap-2">
        <div class="flex h-4 w-4 shrink-0 items-center justify-center text-muted-foreground">
          <component
            v-if="formValue && getIconComponent(formValue)"
            :is="getIconComponent(formValue)"
            class="h-4 w-4 shrink-0"
          />
          <Smile v-else class="h-4 w-4 shrink-0" />
        </div>
        <span
          class="min-w-0 truncate text-sm leading-none"
          :class="formValue ? 'text-foreground' : 'text-muted-foreground'"
        >
          {{ formValue || '请选择图标' }}
        </span>
      </div>
      <Button
        v-if="formValue"
        variant="ghost"
        size="icon-sm"
        class="ml-2 h-7 w-7 shrink-0"
        @click="clearIcon"
      >
        <X class="h-4 w-4" />
      </Button>
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent, computed } from 'vue';
import LucideSelector from '@/components/icon-picker/LucideSelector.vue';
import { Button } from '@/components/ui/button';
import { Smile, X } from 'lucide-vue-next';
import { getLucideIconComponent } from '@/utils/icons';

export default defineComponent({
  name: 'IconPicker',
  components: { Button, LucideSelector, Smile, X },
  props: {
    modelValue: {
      type: String,
      default: '',
    },
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    const formValue = computed({
      get() {
        return props.modelValue;
      },
      set(value) {
        emit('update:modelValue', value);
      },
    });

    function getIconComponent(name: string) {
      return getLucideIconComponent(name);
    }

    function clearIcon() {
      formValue.value = '';
    }

    return {
      formValue,
      getIconComponent,
      clearIcon,
    };
  },
});
</script>
