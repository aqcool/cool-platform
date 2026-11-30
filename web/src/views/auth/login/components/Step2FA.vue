<template>
  <div class="space-y-6">
    <!-- 2FA 模式 -->
    <div
      v-if="!useBackupMode"
      class="space-y-6 animate-in fade-in slide-in-from-right-4 duration-300"
    >
      <div class="text-center">
        <div
          class="w-16 h-16 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4"
        >
          <Shield class="w-8 h-8 text-primary" />
        </div>
        <p class="text-sm text-muted-foreground">请输入您认证器应用中的 6 位数字代码</p>
      </div>

      <div class="space-y-4">
        <div class="flex justify-center" ref="pinInputRef">
          <PinInput
            v-model="twoFACodeModel"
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
              class="w-12 h-14 text-center text-2xl font-medium transition-all"
            />
          </PinInput>
        </div>
      </div>

      <Button
        class="w-full h-12 text-[15px] font-medium transition-all active:scale-[0.98]"
        :disabled="twoFACodeModel.length !== 6 || loading"
        @click="$emit('submit', false)"
      >
        <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
        {{ loading ? '验证中...' : '安全验证' }}
      </Button>

      <div class="text-center">
        <button
          class="text-sm text-primary hover:text-primary/80 font-medium hover:underline transition-colors"
          @click="useBackupMode = true"
        >
          无法访问认证器？使用备用码
        </button>
      </div>
    </div>

    <!-- 备用码模式 -->
    <div v-else class="space-y-6 animate-in fade-in slide-in-from-left-4 duration-300">
      <div class="bg-destructive/10 border border-destructive/20 rounded-xl p-4 text-center">
        <p class="text-sm text-destructive font-medium">备用恢复码</p>
        <p class="text-xs text-destructive/80 mt-1">注意：每个备用码只能使用一次。</p>
      </div>

      <div class="space-y-2">
        <label class="text-sm font-medium leading-none text-foreground"> 输入 8 位备用码 </label>
        <Input
          ref="inputRef"
          v-model="backupCodeModel"
          type="text"
          placeholder="请输入备用恢复码"
          maxlength="8"
          :disabled="loading"
          @keyup.enter="$emit('submit', true)"
        />
      </div>

      <Button
        class="w-full h-12 text-[15px] font-medium transition-all active:scale-[0.98]"
        :disabled="backupCodeModel.length !== 8 || loading"
        @click="$emit('submit', true)"
      >
        <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
        {{ loading ? '验证中...' : '使用备用码恢复访问' }}
      </Button>

      <div class="text-center pt-2">
        <button
          class="text-sm text-muted-foreground hover:text-foreground font-medium transition-colors"
          @click="
            useBackupMode = false;
            backupCodeModel = '';
          "
        >
          返回认证器代码输入
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, nextTick } from 'vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { PinInput, PinInputSlot } from '@/components/ui/pin-input';
import { Loader2, Shield } from 'lucide-vue-next';

defineProps<{
  loading: boolean;
}>();

const twoFACodeModel = defineModel<string[]>('twoFACode', { required: true });
const backupCodeModel = defineModel<string>('backupCode', { required: true });

const useBackupMode = ref(false);
const pinInputRef = ref<HTMLElement | null>(null);
const inputRef = ref<InstanceType<typeof Input> | null>(null);

// 组件挂载时自动聚焦 2FA 输入框
onMounted(() => {
  nextTick(() => {
    const firstInput = pinInputRef.value?.querySelector('input');
    firstInput?.focus();
  });
});

// 监听模式切换，自动聚焦对应的输入框
watch(useBackupMode, (isBackup) => {
  nextTick(() => {
    if (isBackup) {
      // Input 是 Vue 组件，需要通过 $el 访问原生 DOM 元素
      const el = inputRef.value?.$el as HTMLElement | undefined;
      if (el?.tagName === 'INPUT') {
        (el as HTMLInputElement).focus();
      } else {
        el?.querySelector('input')?.focus();
      }
    } else {
      const firstInput = pinInputRef.value?.querySelector('input');
      firstInput?.focus();
    }
  });
});

defineEmits<{
  // isBackup 表示是否使用了备份码提交
  (e: 'submit', isBackup: boolean): void;
}>();
</script>
