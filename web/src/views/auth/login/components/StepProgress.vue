<template>
  <div class="flex flex-col mb-8">
    <div class="flex items-center justify-center">
      <template v-for="(_step, index) in steps" :key="index">
        <div class="flex flex-col items-center relative z-10">
          <div
            :class="[
              'w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold transition-all duration-500 ease-out border-2',
              currentStepIndex > index
                ? 'bg-primary border-primary text-primary-foreground'
                : currentStepIndex === index
                  ? 'bg-background border-primary text-primary shadow-[0_0_0_4px_hsl(var(--primary)/0.15)] ring-offset-background'
                  : 'bg-muted border-muted md:bg-secondary md:border-secondary text-muted-foreground',
            ]"
          >
            <svg
              v-if="currentStepIndex > index"
              class="w-4 h-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M5 13l4 4L19 7"
              />
            </svg>
            <span v-else>{{ index + 1 }}</span>
          </div>
        </div>
        <div v-if="index < steps.length - 1" class="flex-1 max-w-[3rem] mx-2 relative h-0.5">
          <div class="absolute inset-0 bg-muted/50 rounded-full"></div>
          <div
            class="absolute inset-y-0 left-0 bg-primary rounded-full transition-all duration-500 ease-in-out"
            :style="{ width: currentStepIndex > index ? '100%' : '0%' }"
          ></div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  currentStep: string;
}>();

const steps = ['identity', 'password', 'verify', '2fa'];

const currentStepIndex = computed(() => {
  if (props.currentStep === 'success') return steps.length;
  const index = steps.indexOf(props.currentStep);
  return index === -1 ? 0 : index;
});
</script>
