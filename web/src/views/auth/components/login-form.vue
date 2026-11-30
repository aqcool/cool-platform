<template>
  <form class="space-y-5" @submit.prevent="handleLogin">
    <!-- 身份标识输入 -->
    <FormField v-slot="{ componentField }" name="identity">
      <FormItem>
        <FormControl>
          <div class="relative">
            <User
              class="absolute left-3 top-1/2 -translate-y-1/2 h-[18px] w-[18px] text-slate-400"
            />
            <Input
              v-bind="componentField"
              type="text"
              autocomplete="username"
              placeholder="请输入账号、邮箱或手机号"
              :class="cn(
                'pl-10 h-11 rounded-lg bg-white text-slate-900 placeholder:text-slate-400 focus:ring-blue-500/20 transition-colors',
                errors.identity ? 'border-red-300 focus:border-red-500' : 'border-slate-200 focus:border-blue-500'
              )"
              @keyup.enter="handleLogin"
            />
          </div>
        </FormControl>
        <FormMessage class="text-red-500 text-xs mt-1.5 flex items-center gap-1" />
      </FormItem>
    </FormField>

    <!-- 自动登录 & 忘记密码 -->
    <div class="flex items-center justify-between">
      <label class="flex items-center gap-2 cursor-pointer">
        <Checkbox v-model:checked="autoLogin" class="border-slate-300 data-[state=checked]:bg-blue-600 data-[state=checked]:border-blue-600" />
        <span class="text-sm text-slate-600">自动登录</span>
      </label>
      <Button
        type="button"
        variant="link"
        class="text-slate-600 hover:text-blue-600 p-0 h-auto"
        @click="showResetPasswordDialog = true"
      >
        忘记密码？
      </Button>
    </div>

    <!-- 忘记密码提示对话框 -->
    <AlertDialog v-model:open="showResetPasswordDialog">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>忘记密码</AlertDialogTitle>
          <AlertDialogDescription>
            如果你忘记了密码，请联系管理员找回。
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogAction @click="showResetPasswordDialog = false">我知道了</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>

    <!-- 登录按钮 + 行为验证码弹层 -->
    <Popover v-model:open="captchaPopupVisible">
      <PopoverTrigger as-child>
        <Button
          type="button"
          class="w-full h-11 text-base font-medium rounded-lg bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 text-white shadow-md hover:shadow-lg transition-all"
          :loading="loading"
          @click="handleLoginClick"
        >
          登录
        </Button>
      </PopoverTrigger>
      <PopoverContent v-if="captchaEnable" class="w-80">
        <ActionCaptcha
          ref="actionCaptchaRef"
          :type="captchaType"
          :enabled="true"
          :prefetch="{ key: captchaPrefetchKey, data: captchaPrefetchData }"
          @pass="onCaptchaPass"
          @click-refresh="handleCaptchaRefresh"
        />
      </PopoverContent>
    </Popover>

    <!-- 其他登录方式 -->
    <div class="mt-4">
      <FormOther moduleKey="login" tag="其他登录方式" @update-active-module="updateActiveModule" />
    </div>
  </form>
</template>

<script lang="ts" setup>
import { ref, onMounted, nextTick } from 'vue';
import { toast } from 'vue-sonner';
import FormOther from './form-other.vue';
import ActionCaptcha from './action-captcha.vue';
import { GetActionCaptcha } from '@/api/core/v1/site';
import { checkIdentity } from '@/api/core/v1/auth';
import { useFingerprint } from '@/composables/useFingerprint';
import { useForm } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import * as z from 'zod';
import { User } from 'lucide-vue-next';
import { FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form';
import { cn } from '@/lib/utils';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';

interface Props {
  captchaEnable?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  captchaEnable: true,
});

const loading = ref(false);
const autoLogin = ref(true);
const showResetPasswordDialog = ref(false);
const actionCaptchaRef = ref<any>(null);
const { getFingerprint } = useFingerprint();
const emit = defineEmits(['updateActiveModule', 'loginSuccess', 'loginError']);

// 表单验证
const identitySchema = toTypedSchema(
  z.object({
    identity: z.string().min(1, '请输入账号、邮箱或手机号'),
  })
);

const { handleSubmit, values, errors } = useForm({
  validationSchema: identitySchema,
});

// 行为验证码相关
const ACTION_TYPES = [
  'click',
  'chap_click',
  'slide',
  'slide_region',
  'rotate',
  'digit',
  'string',
  'math',
  'chinese',
] as const;

type ActionType = (typeof ACTION_TYPES)[number];
const captchaType = ref<ActionType>('slide');
const captchaPassed = ref(false);
const captchaPopupVisible = ref(false);
const captchaPrefetchKey = ref<string>('');
const captchaPrefetchData = ref<any>({});

const captchaResult = ref({
  captchaType: '',
  captchaKey: '',
  captchaValue: '',
});

function pickRandomActionType(): ActionType {
  const idx = Math.floor(Math.random() * ACTION_TYPES.length);
  return ACTION_TYPES[idx];
}

async function preloadActionCaptcha() {
  try {
    captchaType.value = pickRandomActionType();
    const resp = await GetActionCaptcha({ type: captchaType.value });
    captchaPrefetchKey.value = resp.captcha_key;
    captchaPrefetchData.value = {
      image: resp.captcha_image,
      thumb: resp.thumb,
      x: resp.x,
      y: resp.y,
      width: resp.width,
      height: resp.height,
      angle: resp.angle,
      thumbSize: resp.thumb_size,
    };
    actionCaptchaRef.value?.preloadCaptcha?.();
  } catch {
    // 静默失败
  }
}

function handleCaptchaRefresh() {
  const newType = pickRandomActionType();
  if (newType === captchaType.value) {
    actionCaptchaRef.value?.fetchCaptcha?.();
  } else {
    captchaType.value = newType;
  }
}

function onCaptchaPass(payload: {
  captchaType: string;
  captchaKey: string;
  captchaValue: string | number;
}) {
  if (loading.value) return;

  captchaResult.value.captchaType = String(payload.captchaType || '');
  captchaResult.value.captchaKey = String(payload.captchaKey || '');
  captchaResult.value.captchaValue = String(payload.captchaValue ?? '');
  captchaPassed.value = true;
  captchaPopupVisible.value = false;
  
  // 验证码通过后自动提交
  submitLogin();
}

/** 统一登录流程 */
async function submitLogin() {
  if (loading.value) return;

  const identity = (values as any).identity as string;
  if (!identity) return;

  loading.value = true;
  try {
    // 1. 调用 check-identity
    const fingerprint = await getFingerprint();
    const checkResp = await checkIdentity({
      identity,
      captcha_key: '',
      captcha_value: '',
      device_fingerprint: fingerprint,
    });
    
    if (!checkResp.session_token) {
      toast.error('登录流程初始化失败');
      return;
    }

    // 2. CheckIdentity 现在仅返回 session_token，身份关联信息在密码验证成功后返回
    const nextStep = checkResp.next_step;
    
    // 这里触发父组件的流程切换
    emit('loginSuccess', {
      identity,
      sessionToken: checkResp.session_token,
      identityType: identity.includes('@') ? 'email' : /^1\d{10}$/.test(identity) ? 'mobile' : 'username',
      nextStep,
      captcha: captchaPassed.value ? captchaResult.value : null,
    });
  } catch (error: any) {
    toast.error(error.message || '登录失败');
    emit('loginError', error);
  } finally {
    loading.value = false;
    captchaPassed.value = false;
  }
}

/** 登录按钮点击 */
function handleLoginClick() {
  if (loading.value) return;

  handleSubmit((formValues: Record<string, unknown>) => {
    if (loading.value) return;

    const identity = formValues.identity as string;
    if (!identity) return;

    // 如果启用了行为验证码且未通过，弹出验证码
    if (props.captchaEnable && !captchaPassed.value) {
      if (!captchaPrefetchKey.value) {
        preloadActionCaptcha();
      }
      captchaPopupVisible.value = true;
      nextTick(() => {
        actionCaptchaRef.value?.openCaptcha?.();
      });
      return;
    }

    // 直接提交
    submitLogin();
  })();
}

/** 表单提交处理 */
const handleLogin = handleSubmit(() => {
  handleLoginClick();
});

function updateActiveModule(key: string) {
  emit('updateActiveModule', key);
}

onMounted(() => {
  if (props.captchaEnable) {
    preloadActionCaptcha();
  }
});
</script>
