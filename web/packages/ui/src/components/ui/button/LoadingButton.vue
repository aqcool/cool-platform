<script setup lang="ts">
import { computed, type HTMLAttributes } from 'vue';
import type { ButtonVariants } from '.';
import { cn } from '@cool/ui/lib/utils';
import { Button } from '.';
import { Spinner } from '@cool/ui/components/ui/spinner';

interface Props {
  variant?: ButtonVariants['variant'];
  size?: ButtonVariants['size'];
  class?: HTMLAttributes['class'];
  loading?: boolean;
  disabled?: boolean;
  type?: 'button' | 'submit' | 'reset';
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'default',
  size: 'default',
  loading: false,
  disabled: false,
  type: 'button',
});

const isDisabled = computed(() => props.loading || props.disabled);
</script>

<template>
  <Button
    :variant="variant"
    :size="size"
    :class="cn('relative', props.class)"
    :disabled="isDisabled"
    :type="type"
  >
    <Spinner v-if="loading" class="mr-2" />
    <slot></slot>
  </Button>
</template>
