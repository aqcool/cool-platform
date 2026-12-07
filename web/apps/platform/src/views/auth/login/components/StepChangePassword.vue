<template>
  <div class="space-y-5">
    <div>
      <h3 class="text-base font-semibold text-foreground">请设置新密码</h3>
      <p class="mt-1 text-xs text-muted-foreground">
        <template v-if="reasonMessage">
          {{ reasonMessage }}（<span class="font-medium text-foreground">{{ displayIdentity }}</span>）
        </template>
        <template v-else>
          为了您的账号安全，当前账号（<span class="font-medium text-foreground">{{ displayIdentity }}</span>）需要修改密码后继续登录
        </template>
      </p>
    </div>

    <div class="space-y-3.5">
      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">新密码</label>
        <Input
          v-model="modelValue"
          type="password"
          autocomplete="new-password"
          placeholder="请输入不少于 8 位的新密码"
          class="h-11 rounded-xl"
          :disabled="loading"
        />
      </div>

      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">确认新密码</label>
        <Input
          v-model="confirmPassword"
          type="password"
          autocomplete="new-password"
          placeholder="请再次输入新密码"
          class="h-11 rounded-xl"
          :disabled="loading"
          @keyup.enter="handleSubmit"
        />
      </div>
    </div>

    <Button
      class="w-full h-11 text-sm font-semibold rounded-xl"
      :style="brandButtonStyle"
      :disabled="!canSubmit || loading"
      @click="handleSubmit"
    >
      <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
      {{ loading ? '提交中...' : '确认修改并登录' }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Loader2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';

defineProps<{
  displayIdentity: string;
  reasonMessage?: string;
  loading: boolean;
  brandButtonStyle?: Record<string, string>;
}>();

const emit = defineEmits<{
  (e: 'submit'): void;
}>();

const modelValue = defineModel<string>({ required: true });
const confirmPassword = ref('');

const canSubmit = computed(
  () => modelValue.value.length >= 8 && confirmPassword.value === modelValue.value
);

function handleSubmit() {
  if (modelValue.value.length < 8) {
    toast.error('新密码至少需要 8 位');
    return;
  }
  if (modelValue.value !== confirmPassword.value) {
    toast.error('两次输入的新密码不一致');
    return;
  }
  emit('submit');
}
</script>
