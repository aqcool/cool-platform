<template>
  <div class="space-y-5">
    <div>
      <h3 class="text-base font-semibold text-foreground">重置登录密码</h3>
      <p class="mt-1 text-xs text-muted-foreground">{{ channelDescription }}</p>
    </div>

    <div class="space-y-3.5">
      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">{{ identityLabel }}</label>
        <Input
          v-model="identity"
          type="text"
          :placeholder="identityPlaceholder"
          :disabled="submitting"
        />
      </div>

      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">验证码</label>
        <div class="flex gap-2">
          <Input
            v-model="code"
            type="text"
            inputmode="numeric"
            maxlength="6"
            placeholder="请输入 6 位验证码"
            class="flex-1"
            :disabled="submitting"
          />
          <Button
            type="button"
            variant="outline"
            class="shrink-0"
            :disabled="!canSendCode || sendingCode || countdown > 0 || submitting"
            @click="handleSendCode"
          >
            {{ countdown > 0 ? `${countdown}s 后重试` : sendingCode ? '发送中...' : '发送验证码' }}
          </Button>
        </div>
      </div>

      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">新密码</label>
        <Input
          v-model="newPassword"
          type="password"
          autocomplete="new-password"
          placeholder="请输入至少 8 位新密码"
          :disabled="submitting"
        />
      </div>

      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">确认新密码</label>
        <Input
          v-model="confirmPassword"
          type="password"
          autocomplete="new-password"
          placeholder="请再次输入新密码"
          :disabled="submitting"
          @keyup.enter="handleSubmit"
        />
      </div>
    </div>

    <Button
      class="w-full h-11 text-sm font-semibold rounded-xl"
      :style="brandButtonStyle"
      :disabled="!canSubmit || submitting"
      @click="handleSubmit"
    >
      <Loader2 v-if="submitting" class="w-4 h-4 mr-2 animate-spin" />
      {{ submitting ? '正在重置...' : '确认重置密码' }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Loader2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { resetPassword, sendResetCode } from '@cool/api/polaris/v1/auth';

const props = defineProps<{
  initialIdentity?: string;
  allowedMethods: string[];
  brandButtonStyle?: Record<string, string>;
}>();

const emit = defineEmits<{
  (e: 'done', identity: string): void;
}>();

const allowsEmail = computed(() => props.allowedMethods.includes('email'));
const allowsMobile = computed(() => props.allowedMethods.includes('mobile'));

function matchesAllowedChannel(value: string): boolean {
  const trimmed = value.trim();
  if (!trimmed) return false;
  if (trimmed.includes('@')) return allowsEmail.value;
  if (/^1\d{10}$/.test(trimmed)) return allowsMobile.value;
  return false;
}

const identity = ref(matchesAllowedChannel(props.initialIdentity || '') ? (props.initialIdentity || '').trim() : '');
const code = ref('');
const newPassword = ref('');
const confirmPassword = ref('');
const sendingCode = ref(false);
const submitting = ref(false);
const countdown = ref(0);
let timer: number | null = null;

onBeforeUnmount(() => {
  if (timer) {
    clearInterval(timer);
    timer = null;
  }
});

const identityLabel = computed(() => {
  if (allowsEmail.value && allowsMobile.value) return '绑定邮箱或手机号';
  if (allowsMobile.value) return '绑定手机号';
  return '绑定邮箱';
});

const identityPlaceholder = computed(() => {
  if (allowsEmail.value && allowsMobile.value) return '请输入账号绑定的邮箱或手机号';
  if (allowsMobile.value) return '请输入账号绑定的 11 位手机号';
  return '请输入账号绑定的邮箱地址';
});

const channelDescription = computed(() => {
  if (allowsEmail.value && allowsMobile.value) return '输入账号绑定的邮箱或手机号，接收验证码后设置新密码';
  if (allowsMobile.value) return '输入账号绑定的手机号，接收短信验证码后设置新密码';
  return '输入账号绑定的邮箱，接收邮件验证码后设置新密码';
});

const canSendCode = computed(() => matchesAllowedChannel(identity.value));
const canSubmit = computed(
  () =>
    canSendCode.value &&
    code.value.trim().length >= 4 &&
    newPassword.value.length >= 8 &&
    confirmPassword.value === newPassword.value
);

async function handleSendCode() {
  if (!canSendCode.value || sendingCode.value || countdown.value > 0) return;
  sendingCode.value = true;
  try {
    await sendResetCode({ identity: identity.value.trim() });
    toast.success('如果账号已绑定该联系方式，验证码已发送');
    countdown.value = 60;
    timer = window.setInterval(() => {
      countdown.value--;
      if (countdown.value <= 0 && timer) {
        clearInterval(timer);
        timer = null;
      }
    }, 1000);
  } catch (err: any) {
    toast.error(err?.message || '发送验证码失败');
  } finally {
    sendingCode.value = false;
  }
}

async function handleSubmit() {
  if (newPassword.value.length < 8) {
    toast.error('新密码至少需要 8 位');
    return;
  }
  if (newPassword.value !== confirmPassword.value) {
    toast.error('两次输入的新密码不一致');
    return;
  }
  submitting.value = true;
  try {
    const trimmedIdentity = identity.value.trim();
    await resetPassword({
      identity: trimmedIdentity,
      code: code.value.trim(),
      new_password: newPassword.value,
    });
    toast.success('密码重置成功，请使用新密码登录');
    emit('done', trimmedIdentity);
  } catch (err: any) {
    toast.error(err?.message || '密码重置失败');
  } finally {
    submitting.value = false;
  }
}
</script>
