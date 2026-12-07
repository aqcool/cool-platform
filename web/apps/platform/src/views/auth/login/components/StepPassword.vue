<template>
  <div class="space-y-6">
    <div class="space-y-2">
      <div class="flex justify-between items-center">
        <label class="text-sm font-medium leading-none text-foreground"> 密码 </label>
        <button
          v-if="canResetPassword"
          type="button"
          class="text-xs font-medium text-primary hover:underline"
          @click="$emit('forgot-password')"
        >
          忘记密码？
        </button>
      </div>
      <Input
        ref="inputRef"
        v-model="modelValue"
        type="password"
        autocomplete="current-password"
        placeholder="请输入密码"
        :disabled="Boolean(loading || lockedMinutes)"
        @keyup.enter="!lockedMinutes && $emit('submit')"
      />
    </div>

    <div class="flex items-center space-x-2">
      <Checkbox id="remember-device" v-model="rememberDevice" />
      <label
        for="remember-device"
        class="text-sm cursor-pointer select-none font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70 text-muted-foreground"
      >
        记住此设备（30天内免验证）
      </label>
    </div>

    <Button
      class="w-full h-12 text-[15px] font-semibold rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground shadow-sm shadow-primary/25 hover:shadow-md hover:shadow-primary/30 active:shadow-none transition-all duration-200 active:scale-[0.98] disabled:opacity-50 disabled:cursor-not-allowed"
      :style="brandButtonStyle"
      :disabled="!modelValue || loading"
      @click="$emit('submit')"
    >
      <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
      {{ loading ? '登录中...' : '登录' }}
    </Button>

    <div v-if="canUseVerifyCode" class="text-center">
      <button
        type="button"
        class="text-sm font-medium text-primary hover:underline transition-colors"
        :disabled="loading"
        @click="$emit('use-verify-code')"
      >
        {{ verifyCodeLabel || '改用验证码登录' }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Loader2 } from 'lucide-vue-next';

defineProps<{
  displayIdentity: string;
  loading: boolean;
  lockedMinutes?: number;
  canUseVerifyCode?: boolean;
  verifyCodeLabel?: string;
  canResetPassword?: boolean;
  brandButtonStyle?: Record<string, string>;
}>();

const modelValue = defineModel<string>({ required: true });
const rememberDevice = defineModel<boolean>('rememberDevice', { default: false });
const inputRef = ref<InstanceType<typeof Input> | null>(null);

// 组件挂载时自动聚焦密码输入框
onMounted(() => {
  nextTick(() => {
    // Input 是 Vue 组件，需要通过 $el 访问原生 DOM 元素
    const el = inputRef.value?.$el as HTMLElement | undefined;
    if (el?.tagName === 'INPUT') {
      (el as HTMLInputElement).focus();
    } else {
      // 如果 $el 不是 input，尝试查找内部的 input 元素
      el?.querySelector('input')?.focus();
    }
  });
});

defineEmits<{
  (e: 'submit'): void;
  (e: 'use-verify-code'): void;
  (e: 'forgot-password'): void;
}>();
</script>
