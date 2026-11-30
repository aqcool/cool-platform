<template>
  <Form ref="formRef" :validation-schema="registerSchema" class="space-y-5" @submit="handleSubmit">
    <FormField v-slot="{ componentField }" name="username">
      <FormItem>
        <FormControl>
          <div class="relative">
            <User
              class="absolute left-3 top-1/2 -translate-y-1/2 h-[18px] w-[18px] text-slate-400"
            />
            <Input
              v-bind="componentField"
              type="text"
              placeholder="请输入用户名"
              class="pl-10 h-11 rounded-lg bg-white border-slate-200 text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:ring-blue-500/20"
              @keyup.enter="handleSubmit"
            />
          </div>
        </FormControl>
        <FormMessage class="text-red-500 text-sm mt-1" />
      </FormItem>
    </FormField>

    <FormField v-slot="{ componentField }" name="pass">
      <FormItem>
        <FormControl>
          <div class="relative">
            <Lock
              class="absolute left-3 top-1/2 -translate-y-1/2 h-[18px] w-[18px] text-slate-400"
            />
            <Input
              v-bind="componentField"
              :type="showPassword ? 'text' : 'password'"
              placeholder="请输入密码"
              class="pl-10 pr-10 h-11 rounded-lg bg-white border-slate-200 text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:ring-blue-500/20"
              @keyup.enter="handleSubmit"
            />
            <button
              type="button"
              class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 transition-colors"
              @click="showPassword = !showPassword"
            >
              <Eye v-if="showPassword" class="h-4 w-4" />
              <EyeOff v-else class="h-4 w-4" />
            </button>
          </div>
        </FormControl>
        <FormMessage class="text-red-500 text-sm mt-1" />
      </FormItem>
    </FormField>

    <FormField v-slot="{ componentField }" name="confirmPwd">
      <FormItem>
        <FormControl>
          <div class="relative">
            <Lock
              class="absolute left-3 top-1/2 -translate-y-1/2 h-[18px] w-[18px] text-slate-400"
            />
            <Input
              v-bind="componentField"
              :type="showConfirmPassword ? 'text' : 'password'"
              placeholder="再次输入密码"
              class="pl-10 pr-10 h-11 rounded-lg bg-white border-slate-200 text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:ring-blue-500/20"
              @keyup.enter="handleSubmit"
            />
            <button
              type="button"
              class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 transition-colors"
              @click="showConfirmPassword = !showConfirmPassword"
            >
              <Eye v-if="showConfirmPassword" class="h-4 w-4" />
              <EyeOff v-else class="h-4 w-4" />
            </button>
          </div>
        </FormControl>
        <FormMessage class="text-red-500 text-sm mt-1" />
      </FormItem>
    </FormField>

    <FormField v-slot="{ componentField }" name="mobile">
      <FormItem>
        <FormControl>
          <div class="relative">
            <Smartphone
              class="absolute left-3 top-1/2 -translate-y-1/2 h-[18px] w-[18px] text-slate-400"
            />
            <Input
              v-bind="componentField"
              type="text"
              placeholder="请输入手机号码"
              class="pl-10 h-11 rounded-lg bg-white border-slate-200 text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:ring-blue-500/20"
              @keyup.enter="handleSubmit"
            />
          </div>
        </FormControl>
        <FormMessage class="text-red-500 text-sm mt-1" />
      </FormItem>
    </FormField>

    <FormField v-slot="{ componentField }" name="code">
      <FormItem>
        <div class="flex w-full items-center gap-3">
          <FormControl>
            <div class="relative flex-1">
              <ShieldCheck
                class="absolute left-3 top-1/2 -translate-y-1/2 h-[18px] w-[18px] text-slate-400"
              />
              <Input
                v-bind="componentField"
                type="text"
                placeholder="请输入验证码"
                class="pl-10 h-11 rounded-lg bg-white border-slate-200 text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:ring-blue-500/20"
                @keyup.enter="handleSubmit"
              />
            </div>
          </FormControl>
          <Button
            type="button"
            variant="outline"
            class="h-11 rounded-lg shrink-0 bg-white border-slate-200 text-slate-700 hover:bg-slate-50 hover:text-slate-900"
            :disabled="isCounting"
            :loading="sendLoading"
            @click="sendMobileCode"
          >
            {{ sendLabel }}
          </Button>
        </div>
        <FormMessage class="text-red-500 text-sm mt-1" />
      </FormItem>
    </FormField>

    <FormItem>
      <Agreement
        v-model:value="agreement"
        @click-protocol="handleClickProtocol"
        @click-policy="handleClickPolicy"
      />
    </FormItem>

    <FormItem>
      <Button
        type="submit"
        class="w-full h-11 text-base font-medium rounded-lg bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 text-white shadow-md hover:shadow-lg transition-all"
        :loading="loading"
      >
        注册
      </Button>
    </FormItem>

    <div class="mt-2">
      <FormOther moduleKey="login" tag="登录账号" @update-active-module="updateActiveModule" />
    </div>
  </Form>

  <!-- 协议弹窗 -->
  <Dialog v-model:open="showModal">
    <DialogContent class="max-w-lg">
      <DialogHeader>
        <DialogTitle class="text-center text-lg">《{{ agreeTitle }}》</DialogTitle>
      </DialogHeader>
      <div
        class="max-h-[60vh] overflow-y-auto text-sm text-gray-600"
        v-html="safeModalContent"
      ></div>
      <Separator />
      <DialogFooter class="flex justify-center gap-3 sm:justify-center">
        <Button variant="outline" @click="handleAgreement(true)">我已知晓并接受</Button>
        <Button variant="destructive" @click="handleAgreement(false)">我拒绝</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { ref, computed } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import { aesEcb } from '@/utils/encrypt';
import { sanitizeHtml } from '@/utils/xss';
import Agreement from './register-agreement.vue';
import FormOther from './form-other.vue';
import useSendCode from '@/composables/useSendCode';
import { validate } from '@/utils/validateUtil';
import { register, sendRegisterCode } from '@/api/core/v1/auth';
import { useUserStore } from '@/store/modules/user';
import { useForm, handleSubmit } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import * as z from 'zod';
import { User, Lock, Smartphone, ShieldCheck, Eye, EyeOff } from 'lucide-vue-next';
import { Form, FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Separator } from '@/components/ui/separator';

const emit = defineEmits(['updateActiveModule']);
const router = useRouter();
const userStore = useUserStore();
const loading = ref(false);
const showModal = ref(false);
const agreeTitle = ref('');
const modalContent = ref('');
const safeModalContent = computed(() => sanitizeHtml(modalContent.value));
const { sendLabel, isCounting, loading: sendLoading, activateSend } = useSendCode();
const agreement = ref(false);
const showPassword = ref(false);
const showConfirmPassword = ref(false);

// Zod schema
const registerSchema = toTypedSchema(
  z.object({
    username: z.string().min(1, '请输入用户名'),
    pass: z.string().min(1, '请输入密码'),
    confirmPwd: z.string().min(1, '请再次输入密码'),
    mobile: z.string().min(1, '请输入手机号码'),
    code: z.string().min(1, '请输入验证码'),
  })
);

const formRef = ref();

const onSubmit = handleSubmit(async (formValues) => {
  if (formValues.pass !== formValues.confirmPwd) {
    toast.info('两次输入的密码不一致，请检查');
    return;
  }

  if (!agreement.value) {
    toast.info('请确认你已经仔细阅读并接受《用户协议》和《隐私权政策》并已勾选接受选项');
    return;
  }

  toast.loading('注册中...');
  loading.value = true;

  try {
    await register({
      identity: formValues.mobile,
      username: formValues.username,
      password: aesEcb.encrypt(formValues.pass),
      code_type: 1,
      verification_code: formValues.code,
    });
    toast.success('注册成功，请登录！');
    updateActiveModule('login');
  } catch (error: any) {
    toast.error(error?.message || '注册失败');
  } finally {
    loading.value = false;
  }
});

function handleSubmit(e?: Event) {
  if (e) e.preventDefault();
  onSubmit();
}

function updateActiveModule(key: string) {
  emit('updateActiveModule', key);
}

function sendMobileCode() {
  const form = formRef.value;
  if (!form) return;

  validate.phone(
    { required: true, message: '请输入手机号码' },
    form.values?.mobile,
    (error?: Error) => {
      if (error === undefined) {
        activateSend(sendRegisterCode({ identity: form.values?.mobile }));
        return;
      }
      toast.error(error.message);
    }
  );
}

function handleClickProtocol() {
  showModal.value = true;
  agreeTitle.value = '用户协议';
  modalContent.value = userStore.loginConfig?.protocol as string;
}

function handleClickPolicy() {
  showModal.value = true;
  agreeTitle.value = '隐私权政策';
  modalContent.value = userStore.loginConfig?.policy as string;
}

function handleAgreement(agree: boolean) {
  showModal.value = false;
  agreement.value = agree;
}
</script>
