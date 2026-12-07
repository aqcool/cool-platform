<template>
  <div class="space-y-4">
    <div>
      <h3 class="text-base font-semibold text-foreground">注册新账号</h3>
      <p class="mt-1 text-xs text-muted-foreground">验证邮箱或手机号并设置登录密码，即可完成注册</p>
    </div>

    <div class="space-y-3">
      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">邮箱或手机号</label>
        <Input
          v-model="identity"
          type="text"
          placeholder="请输入邮箱地址或 11 位手机号"
          :disabled="submitting"
        />
      </div>

      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">验证码</label>
        <div class="flex gap-2">
          <Input
            v-model="verificationCode"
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
            :disabled="!isValidIdentity || sendingCode || countdown > 0 || submitting"
            @click="triggerSendCode"
          >
            {{ countdown > 0 ? `${countdown}s 后重试` : sendingCode ? '发送中...' : '发送验证码' }}
          </Button>
        </div>
      </div>

      <div class="grid grid-cols-2 gap-2.5">
        <div class="space-y-1.5">
          <label class="text-sm font-medium text-foreground">用户名 <span class="text-xs text-muted-foreground">(可选)</span></label>
          <Input
            v-model="username"
            type="text"
            placeholder="默认自动生成"
            :disabled="submitting"
          />
        </div>
        <div class="space-y-1.5">
          <label class="text-sm font-medium text-foreground">姓名 <span class="text-xs text-muted-foreground">(可选)</span></label>
          <Input
            v-model="realName"
            type="text"
            placeholder="请输入姓名"
            :disabled="submitting"
          />
        </div>
      </div>

      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">登录密码</label>
        <Input
          v-model="password"
          type="password"
          autocomplete="new-password"
          placeholder="请输入至少 8 位登录密码"
          :disabled="submitting"
        />
      </div>

      <div class="space-y-1.5">
        <label class="text-sm font-medium text-foreground">确认密码</label>
        <Input
          v-model="confirmPassword"
          type="password"
          autocomplete="new-password"
          placeholder="请再次输入登录密码"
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
      {{ submitting ? '注册中...' : '注册并登录' }}
    </Button>

    <Dialog :open="showCaptcha" @update:open="showCaptcha = $event">
      <DialogContent class="gap-5 sm:max-w-[390px]">
        <DialogHeader class="pr-6">
          <DialogTitle class="flex items-center gap-2">
            <ShieldCheck class="text-primary" data-icon="inline-start" />
            请完成安全检查
          </DialogTitle>
          <DialogDescription class="sr-only">完成人机校验后发送注册验证码</DialogDescription>
        </DialogHeader>

        <ActionCaptcha
          ref="actionCaptchaRef"
          :type="captchaType"
          @pass="handleCaptchaPassed"
        />
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Loader2, ShieldCheck } from 'lucide-vue-next';
import { authorizeConsole } from '@/auth/oidc';
import { register, sendRegisterCode } from '@cool/api/polaris/v1/auth';
import { useUserStore } from '@cool/shared/store/modules/user';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import ActionCaptcha from '@/views/auth/components/action-captcha.vue';
import type { CaptchaPayload } from '../composables/useCaptcha';

defineProps<{
  brandButtonStyle?: Record<string, string>;
}>();

const emit = defineEmits<{
  (e: 'done', identity: string): void;
}>();

const userStore = useUserStore();
const identity = ref('');
const verificationCode = ref('');
const username = ref('');
const realName = ref('');
const password = ref('');
const confirmPassword = ref('');
const sendingCode = ref(false);
const submitting = ref(false);
const countdown = ref(0);
const showCaptcha = ref(false);
const actionCaptchaRef = ref<InstanceType<typeof ActionCaptcha> | null>(null);
let timer: number | null = null;

onBeforeUnmount(() => {
  if (timer) {
    clearInterval(timer);
    timer = null;
  }
});

const captchaRequired = computed(() => (userStore.loginConfig?.captcha_enable ?? 1) === 1);
const captchaType = computed(() => {
  const t = Number(userStore.loginConfig?.captcha_type ?? 0);
  if (t === 1) return 'slide';
  if (t === 2) return 'rotate';
  return 'click';
});

const isValidIdentity = computed(() => {
  const val = identity.value.trim();
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(val) || /^1\d{10}$/.test(val);
});

const canSubmit = computed(
  () =>
    isValidIdentity.value &&
    verificationCode.value.trim().length >= 4 &&
    password.value.length >= 8 &&
    confirmPassword.value === password.value
);

async function triggerSendCode() {
  if (!isValidIdentity.value || sendingCode.value || countdown.value > 0) return;
  if (captchaRequired.value) {
    showCaptcha.value = true;
    await nextTick();
    actionCaptchaRef.value?.openCaptcha();
    return;
  }
  await performSendCode();
}

async function handleCaptchaPassed(payload: CaptchaPayload) {
  showCaptcha.value = false;
  await performSendCode(payload);
}

async function performSendCode(captcha?: CaptchaPayload) {
  sendingCode.value = true;
  try {
    await sendRegisterCode({
      identity: identity.value.trim(),
      captcha_type: captcha?.captchaType,
      captcha_key: captcha?.captchaKey,
      captcha_value: captcha?.captchaValue,
    });
    toast.success('验证码已发送');
    countdown.value = 60;
    timer = window.setInterval(() => {
      countdown.value--;
      if (countdown.value <= 0 && timer) {
        clearInterval(timer);
        timer = null;
      }
    }, 1000);
  } catch (error: any) {
    toast.error(error?.message || '发送验证码失败');
  } finally {
    sendingCode.value = false;
  }
}

async function handleSubmit() {
  if (password.value.length < 8) {
    toast.error('登录密码至少需要 8 位');
    return;
  }
  if (password.value !== confirmPassword.value) {
    toast.error('两次输入的密码不一致');
    return;
  }
  submitting.value = true;
  try {
    const trimmed = identity.value.trim();
    const res = await register({
      identity: trimmed,
      verification_code: verificationCode.value.trim(),
      password: password.value,
      username: username.value.trim() || undefined,
      real_name: realName.value.trim() || undefined,
    });
    toast.success('注册成功');
    if (res.access_token) {
      await authorizeConsole(res.access_token);
      return;
    }
    emit('done', trimmed);
  } catch (error: any) {
    toast.error(error?.message || '注册失败');
  } finally {
    submitting.value = false;
  }
}
</script>
