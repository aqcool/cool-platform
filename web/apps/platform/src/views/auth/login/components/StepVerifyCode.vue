<template>
  <div class="space-y-6">
    <div class="text-center">
      <p class="text-sm text-muted-foreground">
        验证码已发送至 <span class="font-medium text-foreground">{{ maskedTarget }}</span>
      </p>
    </div>

    <div class="space-y-4">
      <label class="block text-sm font-medium text-center text-foreground">输入 6 位验证码</label>
      <div class="flex justify-center" ref="pinInputRef">
        <!-- 包装层确保响应式，使用 PinInput -->
        <PinInput
          v-model="modelValue"
          type="text"
          inputmode="numeric"
          placeholder="○"
          class="flex justify-center gap-2"
          autocomplete="one-time-code"
        >
          <PinInputSlot
            v-for="(id, index) in 6"
            :key="id"
            :index="index"
            class="w-12 h-14 text-center text-2xl font-medium bg-input border-input transition-all ring-offset-background focus:ring-2 focus:border-primary focus:ring-primary/20"
          />
        </PinInput>
      </div>
    </div>

    <div class="space-y-3 pt-2">
      <Button
        class="w-full h-12 text-[15px] font-medium transition-all active:scale-[0.98]"
        :style="brandButtonStyle"
        :disabled="modelValue.length !== 6 || loading"
        @click="$emit('submit')"
      >
        <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
        {{ loading ? '验证中...' : '验证并登录' }}
      </Button>

      <Button
        variant="outline"
        class="w-full h-12 text-sm text-muted-foreground hover:text-foreground border-dashed"
        :disabled="!canResend || loading"
        @click="$emit('resend')"
      >
        {{ canResend ? '未收到？重新发送' : `${countdown} 秒后可重新发送` }}
      </Button>

      <div v-if="canUsePassword" class="pt-1 text-center">
        <button
          type="button"
          class="text-sm font-medium text-primary hover:underline transition-colors"
          :disabled="loading"
          @click="$emit('use-password')"
        >
          改用密码登录
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue';
import { Button } from '@cool/ui/components/ui/button';
import { PinInput, PinInputSlot } from '@cool/ui/components/ui/pin-input';
import { Loader2 } from 'lucide-vue-next';

defineProps<{
  maskedTarget: string;
  canResend: boolean;
  countdown: number;
  loading: boolean;
  canUsePassword?: boolean;
  brandButtonStyle?: Record<string, string>;
}>();

const modelValue = defineModel<string[]>({ required: true });
const pinInputRef = ref<HTMLElement | null>(null);

// 组件挂载时自动聚焦第一个验证码输入框
onMounted(() => {
  nextTick(() => {
    // PinInput 组件渲染后，第一个输入框在 pinInputRef 内
    const firstInput = pinInputRef.value?.querySelector('input');
    firstInput?.focus();
  });
});

defineEmits<{
  (e: 'submit'): void;
  (e: 'resend'): void;
  (e: 'use-password'): void;
}>();
</script>
