<template>
  <div class="space-y-5">
    <!-- 输入框区域 -->
    <div>
      <label class="text-sm font-medium text-foreground/90 mb-3 block">
        {{ inputLabel }}
      </label>
      <div class="relative p-1 -m-1">
        <Input
          ref="inputRef"
          v-model="modelValue"
          type="text"
          autocomplete="username"
          :placeholder="inputPlaceholder"
          :disabled="loading"
          class="h-9 px-3 text-sm bg-white dark:bg-background border-border/80 rounded-xl transition-all duration-200 focus:outline-none focus:outline-2 focus:outline-primary/30 focus:border-primary"
          @keyup.enter="$emit('submit')"
        />
      </div>
    </div>

    <!-- 服务协议勾选 -->
    <div class="flex items-start gap-2">
      <Checkbox id="terms" v-model="agreed" class="mt-0.5" />
      <label for="terms" class="text-xs text-muted-foreground leading-5 cursor-pointer">
        我已阅读并同意
        <a href="#" class="text-primary hover:underline" @click.prevent>服务协议</a>
        和
        <a href="#" class="text-primary hover:underline" @click.prevent>隐私条款</a>
      </label>
    </div>

    <!-- 继续按钮 -->
    <div class="relative">
      <Button
        class="w-full h-12 text-[15px] font-semibold rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground shadow-sm shadow-primary/25 hover:shadow-md hover:shadow-primary/30 active:shadow-none transition-all duration-200 active:scale-[0.98] disabled:opacity-50 disabled:cursor-not-allowed"
        :disabled="!modelValue || loading"
        @click="$emit('submit')"
      >
        <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
        {{ loading ? '安全环境检查中...' : '登录' }}
      </Button>
    </div>

    <OAuthGroup @select="(p) => $emit('oauth', p)" />
  </div>
</template>

<script setup lang="ts">
import { ref, onActivated, nextTick, computed } from 'vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Checkbox } from '@/components/ui/checkbox';
import { Loader2 } from 'lucide-vue-next';
import OAuthGroup from './OAuthGroup.vue';

interface LoginSettings {
  disableLoginWithEmail?: boolean;
  disableLoginWithPhone?: boolean;
}

const props = defineProps<{
  loading: boolean;
  loginSettings?: LoginSettings;
}>();

const modelValue = defineModel<string>({ required: true });
const agreed = ref(true);
const inputRef = ref<InstanceType<typeof Input> | null>(null);

// 根据配置动态计算输入框标签
const inputLabel = computed(() => {
  const settings = props.loginSettings || {};

  // 如果邮箱和手机号都被禁用，只显示用户名
  if (settings.disableLoginWithEmail && settings.disableLoginWithPhone) {
    return '用户名';
  }

  // 如果邮箱被禁用，显示用户名和手机号
  if (settings.disableLoginWithEmail) {
    return '用户名 / 手机号';
  }

  // 如果手机号被禁用，显示用户名和邮箱
  if (settings.disableLoginWithPhone) {
    return '用户名 / 邮箱';
  }

  // 默认显示全部三种方式
  return '邮箱 / 用户名 / 手机号';
});

// 根据配置动态计算输入框提示文本
const inputPlaceholder = computed(() => {
  const settings = props.loginSettings || {};

  if (settings.disableLoginWithEmail && settings.disableLoginWithPhone) {
    return '请输入用户名';
  }

  if (settings.disableLoginWithEmail) {
    return '请输入用户名或手机号';
  }

  if (settings.disableLoginWithPhone) {
    return '请输入用户名或邮箱';
  }

  return '请输入邮箱、用户名或手机号';
});

// 组件激活时自动聚焦输入框（KeepAlive 场景）
onActivated(() => {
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
  (e: 'oauth', provider: string): void;
}>();
</script>
