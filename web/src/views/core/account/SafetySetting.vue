<template>
  <div class="space-y-4">
    <!-- 安全概览 -->
    <Card class="border-0 shadow-sm bg-linear-to-br from-emerald-500/5 to-background">
      <CardContent class="p-4">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-full bg-emerald-500/10 flex items-center justify-center">
            <ShieldCheck class="w-5 h-5 text-emerald-600" />
          </div>
          <div class="flex-1">
            <h3 class="text-base font-semibold mb-0.5">安全等级: 良好</h3>
            <p class="text-xs text-muted-foreground">您的账户已启用基础安全保护,建议定期更换密码</p>
          </div>
          <div class="text-right">
            <div class="text-xl font-bold text-emerald-600">85</div>
            <div class="text-xs text-muted-foreground">安全评分</div>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 安全设置项 -->
    <div class="grid grid-cols-2 gap-4">
      <!-- 登录密码 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-shadow">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center">
                <KeyRound class="w-5 h-5 text-primary" />
              </div>
              <div>
                <h4 class="font-semibold text-sm mb-0.5">登录密码</h4>
                <p class="text-xs text-muted-foreground">定期更换密码提升安全性</p>
              </div>
            </div>
            <Badge variant="outline" class="bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-xs">
              已设置
            </Badge>
          </div>
          <Button variant="outline" class="w-full h-9 text-sm" @click="showPasswordModal = true">
            <Edit class="w-3.5 h-3.5 mr-1.5" />
            修改密码
          </Button>
        </CardContent>
      </Card>

      <!-- 绑定手机 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-shadow">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-blue-500/10 flex items-center justify-center">
                <Smartphone class="w-5 h-5 text-blue-600" />
              </div>
              <div>
                <h4 class="font-semibold text-sm mb-0.5">绑定手机</h4>
                <p class="text-xs text-muted-foreground">{{ profile?.mobile || '未绑定手机号' }}</p>
              </div>
            </div>
            <Badge :variant="profile?.mobile ? 'outline' : 'secondary'" :class="profile?.mobile ? 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-xs' : 'text-xs'">
              {{ profile?.mobile ? '已绑定' : '未绑定' }}
            </Badge>
          </div>
          <Button variant="outline" class="w-full h-9 text-sm" @click="showMobileModal = true">
            <Edit class="w-3.5 h-3.5 mr-1.5" />
            {{ profile?.mobile ? '更换手机' : '绑定手机' }}
          </Button>
        </CardContent>
      </Card>

      <!-- 绑定邮箱 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-shadow">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-purple-500/10 flex items-center justify-center">
                <Mail class="w-5 h-5 text-purple-600" />
              </div>
              <div>
                <h4 class="font-semibold text-sm mb-0.5">绑定邮箱</h4>
                <p class="text-xs text-muted-foreground">{{ profile?.email || '未绑定邮箱' }}</p>
              </div>
            </div>
            <Badge :variant="profile?.email ? 'outline' : 'secondary'" :class="profile?.email ? 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-xs' : 'text-xs'">
              {{ profile?.email ? '已绑定' : '未绑定' }}
            </Badge>
          </div>
          <Button variant="outline" class="w-full h-9 text-sm" @click="showEmailModal = true">
            <Edit class="w-3.5 h-3.5 mr-1.5" />
            {{ profile?.email ? '更换邮箱' : '绑定邮箱' }}
          </Button>
        </CardContent>
      </Card>

      <!-- 两步验证 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-shadow">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-orange-500/10 flex items-center justify-center">
                <ScanFace class="w-5 h-5 text-orange-600" />
              </div>
              <div>
                <h4 class="font-semibold text-sm mb-0.5">两步验证</h4>
                <p class="text-xs text-muted-foreground">增强账户安全性</p>
              </div>
            </div>
            <Badge
              :variant="is2FAEnabled ? 'outline' : 'secondary'"
              :class="is2FAEnabled ? 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-xs' : 'text-xs'"
            >
              {{ is2FAEnabled ? '已启用' : '未启用' }}
            </Badge>
          </div>
          <Button
            :variant="is2FAEnabled ? 'destructive' : 'outline'"
            class="w-full h-9 text-sm"
            @click="is2FAEnabled ? showDisable2FADialog = true : startEnable2FA()"
          >
            <ShieldCheck v-if="!is2FAEnabled" class="w-3.5 h-3.5 mr-1.5" />
            <Edit v-if="is2FAEnabled" class="w-3.5 h-3.5 mr-1.5" />
            {{ is2FAEnabled ? '禁用验证' : '启用验证' }}
          </Button>
        </CardContent>
      </Card>
    </div>

    <!-- 安全提示 -->
    <Card class="border-0 shadow-sm">
      <CardContent class="p-4">
        <div class="flex items-start gap-3">
          <div class="w-8 h-8 rounded-lg bg-blue-500/10 flex items-center justify-center">
            <Info class="w-4 h-4 text-blue-600" />
          </div>
          <div class="flex-1 space-y-2">
            <h4 class="font-semibold text-sm">安全建议</h4>
            <div class="space-y-1.5 text-xs text-muted-foreground">
              <div class="flex items-center gap-1.5">
                <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
                <span>定期更换密码,建议每3个月更换一次</span>
              </div>
              <div class="flex items-center gap-1.5">
                <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
                <span>绑定手机和邮箱,方便找回密码</span>
              </div>
              <div class="flex items-center gap-1.5">
                <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
                <span>不要在公共场合保存登录状态</span>
              </div>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 修改密码对话框 -->
    <Dialog v-model:open="showPasswordModal">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <KeyRound class="w-5 h-5 text-primary" />
            修改登录密码
          </DialogTitle>
          <DialogDescription>
            为了您的账号安全,修改密码后需要重新登录
          </DialogDescription>
        </DialogHeader>
        <Form class="space-y-5 mt-4" @submit="onPasswordSubmit">
          <FormField v-slot="{ componentField }" name="old_password">
            <FormItem>
              <FormLabel>当前密码</FormLabel>
              <FormControl>
                <Input type="password" v-bind="componentField" placeholder="请输入当前密码" class="h-11" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="new_password">
            <FormItem>
              <FormLabel>新密码</FormLabel>
              <FormControl>
                <Input type="password" v-bind="componentField" placeholder="请输入新密码 (至少8位)" class="h-11" />
              </FormControl>
              <FormDescription class="text-xs">建议使用字母、数字和符号的组合</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="confirm_password">
            <FormItem>
              <FormLabel>确认新密码</FormLabel>
              <FormControl>
                <Input type="password" v-bind="componentField" placeholder="请再次输入新密码" class="h-11" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <DialogFooter class="gap-3 sm:gap-0 mt-6">
            <Button type="button" variant="outline" @click="showPasswordModal = false" class="min-w-24 h-11">
              取消
            </Button>
            <Button type="submit" :disabled="passwordSubmitting" class="min-w-24 h-11">
              <Loader2 v-if="passwordSubmitting" class="w-4 h-4 mr-2 animate-spin" />
              确认修改
            </Button>
          </DialogFooter>
        </Form>
      </DialogContent>
    </Dialog>

    <!-- 修改手机对话框 -->
    <Dialog v-model:open="showMobileModal">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <Smartphone class="w-5 h-5 text-blue-600" />
            {{ profile?.mobile ? '更换手机号' : '绑定手机号' }}
          </DialogTitle>
          <DialogDescription>
            {{ profile?.mobile ? '验证原手机号后更换新手机号' : '绑定手机号以增强账户安全' }}
          </DialogDescription>
        </DialogHeader>
        <Form class="space-y-5 mt-4" @submit="onMobileSubmit">
          <FormField v-if="profile?.mobile" v-slot="{ componentField }" name="verify_code">
            <FormItem>
              <FormLabel>验证码</FormLabel>
              <FormControl>
                <div class="flex gap-3">
                  <Input v-bind="componentField" placeholder="请输入验证码" class="flex-1 h-11" />
                  <Button type="button" variant="outline" :disabled="counting > 0" @click="sendMobileCode" class="min-w-28 h-11">
                    {{ counting > 0 ? `${counting}s` : '发送验证码' }}
                  </Button>
                </div>
              </FormControl>
              <FormDescription class="text-xs">验证码将发送至 {{ profile?.mobile }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="new_mobile">
            <FormItem>
              <FormLabel>{{ profile?.mobile ? '新手机号' : '手机号' }}</FormLabel>
              <FormControl>
                <Input v-bind="componentField" placeholder="请输入手机号" type="tel" class="h-11" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <DialogFooter class="gap-3 sm:gap-0 mt-6">
            <Button type="button" variant="outline" @click="showMobileModal = false" class="min-w-24 h-11">
              取消
            </Button>
            <Button type="submit" :disabled="mobileSubmitting" class="min-w-24 h-11">
              <Loader2 v-if="mobileSubmitting" class="w-4 h-4 mr-2 animate-spin" />
              确认绑定
            </Button>
          </DialogFooter>
        </Form>
      </DialogContent>
    </Dialog>

    <!-- 修改邮箱对话框 -->
    <Dialog v-model:open="showEmailModal">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <Mail class="w-5 h-5 text-purple-600" />
            {{ profile?.email ? '更换邮箱' : '绑定邮箱' }}
          </DialogTitle>
          <DialogDescription>
            {{ profile?.email ? '验证原邮箱后更换新邮箱' : '绑定邮箱以增强账户安全' }}
          </DialogDescription>
        </DialogHeader>
        <Form class="space-y-5 mt-4" @submit="onEmailSubmit">
          <FormField v-if="profile?.email" v-slot="{ componentField }" name="verify_code">
            <FormItem>
              <FormLabel>验证码</FormLabel>
              <FormControl>
                <div class="flex gap-3">
                  <Input v-bind="componentField" placeholder="请输入验证码" class="flex-1 h-11" />
                  <Button type="button" variant="outline" :disabled="counting > 0" @click="sendEmailCode" class="min-w-28 h-11">
                    {{ counting > 0 ? `${counting}s` : '发送验证码' }}
                  </Button>
                </div>
              </FormControl>
              <FormDescription class="text-xs">验证码将发送至 {{ profile?.email }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="new_email">
            <FormItem>
              <FormLabel>{{ profile?.email ? '新邮箱' : '邮箱地址' }}</FormLabel>
              <FormControl>
                <Input v-bind="componentField" placeholder="请输入邮箱地址" type="email" class="h-11" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <DialogFooter class="gap-3 sm:gap-0 mt-6">
            <Button type="button" variant="outline" @click="showEmailModal = false" class="min-w-24 h-11">
              取消
            </Button>
            <Button type="submit" :disabled="emailSubmitting" class="min-w-24 h-11">
              <Loader2 v-if="emailSubmitting" class="w-4 h-4 mr-2 animate-spin" />
              确认绑定
            </Button>
          </DialogFooter>
        </Form>
      </DialogContent>
    </Dialog>

    <!-- 启用两步验证对话框 -->
    <Dialog v-model:open="showEnable2FADialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <ScanFace class="w-5 h-5 text-orange-600" />
            启用两步验证
          </DialogTitle>
          <DialogDescription>
            按照以下步骤启用基于 TOTP 的两步验证
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-4 py-4">
          <!-- 步骤1: 显示二维码 -->
          <div v-if="setupStep === 1" class="space-y-4">
            <p class="text-sm text-muted-foreground">
              1. 在您的手机上安装 Google Authenticator 或类似的验证器应用
            </p>
            <p class="text-sm text-muted-foreground">
              2. 扫描下方的二维码或手动输入密钥
            </p>
            <div class="flex justify-center py-4">
              <img v-if="qrCodeUrl" :src="qrCodeUrl" alt="2FA QR Code" class="w-48 h-48" />
              <div v-else class="w-48 h-48 bg-muted flex items-center justify-center rounded-lg">
                <Loader2 class="w-8 h-8 animate-spin text-muted-foreground" />
              </div>
            </div>
            <div class="flex items-center gap-2 p-3 bg-muted rounded-lg">
              <code class="text-sm flex-1 break-all">{{ setupSecret }}</code>
              <Button variant="ghost" size="sm" @click="copySecret">复制</Button>
            </div>
          </div>
          <!-- 步骤2: 验证 -->
          <div v-else-if="setupStep === 2" class="space-y-4">
            <p class="text-sm text-muted-foreground">
              3. 输入验证器应用中的6位验证码以完成设置
            </p>
            <div class="flex justify-center">
              <PinInput v-model="verifyCode" type="number" placeholder="○">
                <PinInputSlot
                  v-for="(id, index) in 6"
                  :key="id"
                  :index="index"
                  class="w-10 h-11 text-center text-lg font-semibold"
                />
              </PinInput>
            </div>
            <Alert v-if="verifyError" variant="destructive">
              <AlertCircle class="h-4 w-4" />
              <AlertDescription>{{ verifyError }}</AlertDescription>
            </Alert>
          </div>
          <!-- 步骤3: 显示备用码 -->
          <div v-else-if="setupStep === 3" class="space-y-4">
            <p class="text-sm text-muted-foreground">
              请妥善保存以下备用码。如果您无法使用验证器应用，可以使用备用码登录。
            </p>
            <p class="text-sm text-red-600 font-medium">
              每个备用码只能使用一次！
            </p>
            <div class="grid grid-cols-2 gap-2">
              <div
                v-for="(code, index) in backupCodes"
                :key="index"
                class="p-2 bg-muted rounded text-center font-mono text-sm"
              >
                {{ code }}
              </div>
            </div>
            <Button variant="outline" class="w-full" @click="downloadBackupCodes">
              下载备用码
            </Button>
          </div>
        </div>
        <DialogFooter class="gap-3 sm:gap-0">
          <Button v-if="setupStep === 1" @click="setupStep = 2">下一步</Button>
          <Button v-else-if="setupStep === 2" :disabled="verifyCode.length !== 6" @click="verifyAndEnable">
            验证并启用
          </Button>
          <Button v-else @click="showEnable2FADialog = false; setupStep = 1">完成</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 禁用两步验证对话框 -->
    <Dialog v-model:open="showDisable2FADialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <ScanFace class="w-5 h-5 text-orange-600" />
            禁用两步验证
          </DialogTitle>
          <DialogDescription>
            请输入验证码以确认禁用两步验证
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-4 py-4">
          <PinInput v-model="disableCode" type="number" placeholder="○">
            <PinInputSlot
              v-for="(id, index) in 6"
              :key="id"
              :index="index"
              class="w-10 h-11 text-center text-lg font-semibold"
            />
          </PinInput>
          <Alert v-if="disableError" variant="destructive">
            <AlertCircle class="h-4 w-4" />
            <AlertDescription>{{ disableError }}</AlertDescription>
          </Alert>
        </div>
        <DialogFooter class="gap-3 sm:gap-0">
          <Button type="button" variant="outline" @click="showDisable2FADialog = false" class="min-w-24 h-11">
            取消
          </Button>
          <Button variant="destructive" :disabled="disableCode.length !== 6" @click="disable2FAHandler" class="min-w-24 h-11">
            确认禁用
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue';
import { toast } from 'vue-sonner';
import { toTypedSchema } from '@vee-validate/zod';
import { useForm } from 'vee-validate';
import * as z from 'zod';
import {
  ShieldCheck,
  KeyRound,
  Smartphone,
  Mail,
  ScanFace,
  Info,
  CheckCircle2,
  AlertCircle,
  Edit,
  Loader2,
} from 'lucide-vue-next';
import { Card, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { PinInput, PinInputSlot } from '@/components/ui/pin-input';
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import type { Account } from '@/api/shared/types';
import {
  disable2FA,
  enable2FA,
  verifyAndEnable2FA,
  generateBackupCodes,
  resetPassword,
  verify2FA,
  sendSmsCode,
  sendEmailCode,
} from '@/api/core/v1/auth';
import { updateAccount } from '@/api/core/v1/account';

interface Props {
  profile: Account | null;
}

interface Emits {
  (e: 'refresh'): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

// 对话框状态
const showPasswordModal = ref(false);
const showMobileModal = ref(false);
const showEmailModal = ref(false);
const showEnable2FADialog = ref(false);
const showDisable2FADialog = ref(false);
const is2FAEnabled = ref(false);
const setupStep = ref(1);
const setupSecret = ref('');
const qrCodeUrl = ref('');
const verifyCode = ref('');
const verifyError = ref('');
const disableCode = ref('');
const disableError = ref('');
const backupCodes = ref<string[]>([]);

// 提交状态
const passwordSubmitting = ref(false);
const mobileSubmitting = ref(false);
const emailSubmitting = ref(false);

// 验证码倒计时
const counting = ref(0);

// 密码表单
const passwordSchema = toTypedSchema(
  z.object({
    old_password: z.string().min(1, '请输入当前密码'),
    new_password: z.string().min(8, '密码至少8位'),
    confirm_password: z.string().min(8, '请确认新密码'),
  }).refine((data) => data.new_password === data.confirm_password, {
    message: '两次输入的密码不一致',
    path: ['confirm_password'],
  })
);

const { handleSubmit: handlePasswordSubmit } = useForm({
  validationSchema: passwordSchema,
});

const onPasswordSubmit = handlePasswordSubmit(async (values) => {
  passwordSubmitting.value = true;
  try {
    await resetPassword({
      identity: props.profile?.username || props.profile?.email || props.profile?.mobile || '',
      code: values.old_password,
      new_password: values.new_password,
    });
    toast.success('密码修改成功,请重新登录');
    showPasswordModal.value = false;
  } catch (error: any) {
    toast.error(error?.message || '密码修改失败');
  } finally {
    passwordSubmitting.value = false;
  }
});

// 手机表单
const mobileSchema = toTypedSchema(
  z.object({
    verify_code: z.string().optional(),
    new_mobile: z.string().min(11, '请输入正确的手机号'),
  })
);

const { handleSubmit: handleMobileSubmit } = useForm({
  validationSchema: mobileSchema,
});

const onMobileSubmit = handleMobileSubmit(async (values) => {
  mobileSubmitting.value = true;
  try {
    if (!props.profile?.id) throw new Error('账号信息不存在');
    await updateAccount(props.profile.id, {
      ...props.profile,
      mobile: values.new_mobile,
    });
    toast.success('手机号绑定成功');
    showMobileModal.value = false;
    emit('refresh');
  } catch (error: any) {
    toast.error(error?.message || '手机号绑定失败');
  } finally {
    mobileSubmitting.value = false;
  }
});

// 邮箱表单
const emailSchema = toTypedSchema(
  z.object({
    verify_code: z.string().optional(),
    new_email: z.string().email('请输入正确的邮箱格式'),
  })
);

const { handleSubmit: handleEmailSubmit } = useForm({
  validationSchema: emailSchema,
});

const onEmailSubmit = handleEmailSubmit(async (values) => {
  emailSubmitting.value = true;
  try {
    if (!props.profile?.id) throw new Error('账号信息不存在');
    await updateAccount(props.profile.id, {
      ...props.profile,
      email: values.new_email,
    });
    toast.success('邮箱绑定成功');
    showEmailModal.value = false;
    emit('refresh');
  } catch (error: any) {
    toast.error(error?.message || '邮箱绑定失败');
  } finally {
    emailSubmitting.value = false;
  }
});

// 发送验证码
async function sendMobileCode() {
  try {
    // 发送验证码到当前绑定的手机号
    const mobile = props.profile?.mobile;
    if (!mobile) {
      toast.error('当前未绑定手机号');
      return;
    }
    await sendSmsCode({ mobile, event: 'bind-mobile' });
    toast.success('验证码已发送');
    counting.value = 60;
    const timer = setInterval(() => {
      counting.value--;
      if (counting.value <= 0) {
        clearInterval(timer);
      }
    }, 1000);
  } catch (error: any) {
    toast.error(error?.message || '验证码发送失败');
  }
}

async function sendEmailCode() {
  try {
    // 发送验证码到当前绑定的邮箱
    const email = props.profile?.email;
    if (!email) {
      toast.error('当前未绑定邮箱');
      return;
    }
    await sendEmailCode({ email, event: 'bind-email' });
    toast.success('验证码已发送');
    counting.value = 60;
    const timer = setInterval(() => {
      counting.value--;
      if (counting.value <= 0) {
        clearInterval(timer);
      }
    }, 1000);
  } catch (error: any) {
    toast.error(error?.message || '验证码发送失败');
  }
}

// 2FA - 两步启用流程
// 第一步：Enable2FA 返回 secret 和 qr_code_png
// 第二步：VerifyAndEnable2FA 返回 backup_codes
async function startEnable2FA() {
  verifyError.value = '';
  verifyCode.value = '';
  setupStep.value = 1;
  showEnable2FADialog.value = true;
  try {
    const response = await enable2FA({ method: 'totp' });
    setupSecret.value = response.secret;
    // QR码是 base64 编码的 PNG 图片，需要加上 data URI 前缀
    qrCodeUrl.value = `data:image/png;base64,${response.qr_code_png}`;
    backupCodes.value = []; // backup_codes 在第二步返回
  } catch (error: any) {
    verifyError.value = error.message || '初始化 2FA 失败';
  }
}

async function verifyAndEnable() {
  verifyError.value = '';
  try {
    // 使用两步流程的第二步 API
    const response = await verifyAndEnable2FA({
      totp_code: verifyCode.value,
      temp_secret: setupSecret.value,
    });
    setupStep.value = 3;
    is2FAEnabled.value = true;
    backupCodes.value = response.backup_codes;
  } catch (error: any) {
    verifyError.value = error.message || '验证失败';
  }
}

async function disable2FAHandler() {
  disableError.value = '';
  try {
    await disable2FA({ code: disableCode.value });
    is2FAEnabled.value = false;
    showDisable2FADialog.value = false;
    disableCode.value = '';
  } catch (error: any) {
    disableError.value = error.message || '禁用失败';
  }
}

function copySecret() {
  navigator.clipboard.writeText(setupSecret.value);
}

function downloadBackupCodes() {
  const content = backupCodes.value.join('\n');
  const blob = new Blob([content], { type: 'text/plain' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = '2fa-backup-codes.txt';
  a.click();
  URL.revokeObjectURL(url);
}
</script>
