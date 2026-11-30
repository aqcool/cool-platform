<template>
  <div class="space-y-4">
    <!-- 加载状态 -->
    <div v-if="loading" class="space-y-4">
      <Card class="border-0 shadow-sm">
        <CardHeader class="pb-4">
          <Skeleton class="h-5 w-28" />
        </CardHeader>
        <CardContent class="space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Skeleton class="h-4 w-20" />
              <Skeleton class="h-9 w-full" />
            </div>
            <div class="space-y-2">
              <Skeleton class="h-4 w-20" />
              <Skeleton class="h-9 w-full" />
            </div>
            <div class="space-y-2">
              <Skeleton class="h-4 w-20" />
              <Skeleton class="h-9 w-full" />
            </div>
            <div class="space-y-2">
              <Skeleton class="h-4 w-20" />
              <Skeleton class="h-9 w-full" />
            </div>
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- 表单内容 -->
    <div v-else class="space-y-4">
      <!-- 个人信息 -->
      <Card class="border-0 shadow-sm">
        <CardHeader class="pb-4">
          <div class="flex items-center gap-2">
            <div class="w-8 h-8 rounded-lg bg-primary/10 flex items-center justify-center">
              <User class="w-4 h-4 text-primary" />
            </div>
            <div>
              <CardTitle class="text-base">个人信息</CardTitle>
              <CardDescription class="text-xs mt-0.5">更新您的个人资料和联系方式</CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <form class="space-y-4" @submit="onSubmit">
            <div class="grid grid-cols-2 gap-4">
              <!-- 用户名 -->
              <FormField v-slot="{ componentField }" name="username">
                <FormItem>
                  <FormLabel class="flex items-center gap-1.5 text-xs">
                    <AtSign class="w-3 h-3 text-muted-foreground" />
                    用户名
                    <Badge variant="outline" class="text-xs ml-1.5 px-1.5 py-0">不可修改</Badge>
                  </FormLabel>
                  <FormControl>
                    <Input v-bind="componentField" disabled class="h-9 bg-muted/50 text-sm" />
                  </FormControl>
                  <FormDescription class="text-xs">用户名用于登录,创建后不可修改</FormDescription>
                  <FormMessage />
                </FormItem>
              </FormField>

              <!-- 姓名 -->
              <FormField v-slot="{ componentField }" name="real_name">
                <FormItem>
                  <FormLabel class="flex items-center gap-1.5 text-xs">
                    <User class="w-3 h-3 text-muted-foreground" />
                    姓名
                  </FormLabel>
                  <FormControl>
                    <Input
                      v-bind="componentField"
                      placeholder="请输入您的姓名"
                      class="h-9 text-sm"
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              </FormField>

              <!-- 邮箱 -->
              <FormField v-slot="{ componentField }" name="email">
                <FormItem>
                  <FormLabel class="flex items-center gap-1.5 text-xs">
                    <Mail class="w-3 h-3 text-muted-foreground" />
                    邮箱地址
                  </FormLabel>
                  <FormControl>
                    <Input
                      v-bind="componentField"
                      placeholder="请输入邮箱地址"
                      type="email"
                      class="h-9 text-sm"
                    />
                  </FormControl>
                  <FormDescription class="text-xs">用于接收系统通知和找回密码</FormDescription>
                  <FormMessage />
                </FormItem>
              </FormField>

              <!-- 手机号 -->
              <FormField v-slot="{ componentField }" name="mobile">
                <FormItem>
                  <FormLabel class="flex items-center gap-1.5 text-xs">
                    <Phone class="w-3 h-3 text-muted-foreground" />
                    手机号码
                  </FormLabel>
                  <FormControl>
                    <Input
                      v-bind="componentField"
                      placeholder="请输入手机号"
                      type="tel"
                      class="h-9 text-sm"
                    />
                  </FormControl>
                  <FormDescription class="text-xs">用于身份验证和安全提醒</FormDescription>
                  <FormMessage />
                </FormItem>
              </FormField>
            </div>

            <!-- 性别 -->
            <FormField v-slot="{ componentField }" name="sex">
              <FormItem>
                <FormLabel class="flex items-center gap-1.5 mb-2 text-xs">
                  <Heart class="w-3 h-3 text-muted-foreground" />
                  性别
                </FormLabel>
                <FormControl>
                  <RadioGroup v-bind="componentField" class="flex gap-4">
                    <div
                      class="flex items-center gap-2 px-3 py-2 rounded-lg border-2 transition-all hover:border-primary/30 cursor-pointer"
                      :class="
                        componentField.modelValue === 1
                          ? 'border-primary bg-primary/5'
                          : 'border-muted'
                      "
                    >
                      <RadioGroupItem :value="1" id="sex-male" />
                      <Label for="sex-male" class="cursor-pointer font-medium text-sm">男</Label>
                      <User class="w-3.5 h-3.5 text-blue-500" />
                    </div>
                    <div
                      class="flex items-center gap-2 px-3 py-2 rounded-lg border-2 transition-all hover:border-primary/30 cursor-pointer"
                      :class="
                        componentField.modelValue === 2
                          ? 'border-primary bg-primary/5'
                          : 'border-muted'
                      "
                    >
                      <RadioGroupItem :value="2" id="sex-female" />
                      <Label for="sex-female" class="cursor-pointer font-medium text-sm">女</Label>
                      <User class="w-3.5 h-3.5 text-pink-500" />
                    </div>
                    <div
                      class="flex items-center gap-2 px-3 py-2 rounded-lg border-2 transition-all hover:border-primary/30 cursor-pointer"
                      :class="
                        componentField.modelValue === 0
                          ? 'border-primary bg-primary/5'
                          : 'border-muted'
                      "
                    >
                      <RadioGroupItem :value="0" id="sex-unknown" />
                      <Label for="sex-unknown" class="cursor-pointer font-medium text-sm"
                        >保密</Label
                      >
                      <HelpCircle class="w-3.5 h-3.5 text-muted-foreground" />
                    </div>
                  </RadioGroup>
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>

            <!-- 备注 -->
            <FormField v-slot="{ componentField }" name="remark">
              <FormItem>
                <FormLabel class="flex items-center gap-1.5 text-xs">
                  <MessageSquare class="w-3 h-3 text-muted-foreground" />
                  个人简介
                </FormLabel>
                <FormControl>
                  <Textarea
                    v-bind="componentField"
                    placeholder="介绍一下自己吧..."
                    class="min-h-24 resize-none text-sm"
                  />
                </FormControl>
                <FormDescription class="text-xs">最多200字,展示在您的个人主页</FormDescription>
                <FormMessage />
              </FormItem>
            </FormField>

            <!-- 提交按钮 -->
            <div class="flex items-center gap-3 pt-4 border-t">
              <Button type="submit" :disabled="submitting" class="min-w-24 h-9 text-sm">
                <Loader2 v-if="submitting" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
                <Save v-else class="w-3.5 h-3.5 mr-1.5" />
                保存修改
              </Button>
              <Button
                type="button"
                variant="outline"
                :disabled="submitting"
                @click="resetForm"
                class="min-w-24 h-9 text-sm"
              >
                <RotateCcw class="w-3.5 h-3.5 mr-1.5" />
                重置表单
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, watch, onMounted } from 'vue';
import { toast } from 'vue-sonner';
import { toTypedSchema } from '@vee-validate/zod';
import { useForm } from 'vee-validate';
import * as z from 'zod';
import {
  User,
  AtSign,
  Mail,
  Phone,
  Heart,
  MessageSquare,
  Loader2,
  Save,
  RotateCcw,
  HelpCircle,
} from 'lucide-vue-next';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Skeleton } from '@/components/ui/skeleton';
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import { updateAccount } from '@/api/core/v1/account';
import type { Account } from '@/api/types/core/v1/account';

interface Props {
  profile: Account | null;
}

interface Emits {
  (e: 'refresh'): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();
const loading = ref(false);
const submitting = ref(false);

// 表单验证规则
const formSchema = toTypedSchema(
  z.object({
    username: z.string(),
    real_name: z.string().min(1, '请输入姓名').max(50, '姓名最多50字'),
    email: z.string().email('请输入正确的邮箱格式').optional().or(z.literal('')),
    mobile: z.string().optional().or(z.literal('')),
    sex: z.number().optional(),
    remark: z.string().max(200, '简介最多200字').optional().or(z.literal('')),
  })
);

const { resetForm, handleSubmit, setValues } = useForm({
  validationSchema: formSchema,
  initialValues: {
    username: '',
    real_name: '',
    email: '',
    mobile: '',
    sex: 0,
    remark: '',
  },
});

// 监听 profile 变化,更新表单
watch(
  () => props.profile,
  (newProfile) => {
    if (newProfile) {
      setValues({
        username: newProfile.username || '',
        real_name: newProfile.real_name || '',
        email: newProfile.email || '',
        mobile: newProfile.mobile || '',
        sex: newProfile.sex || 0,
        remark: newProfile.remark || '',
      });
    }
  },
  { immediate: true }
);

// 提交表单
const onSubmit = handleSubmit(async (values) => {
  submitting.value = true;
  try {
    // 调用 updateAccount API
    await updateAccount(props.profile?.id || 0, {
      ...props.profile,
      real_name: values.real_name,
      email: values.email,
      mobile: values.mobile,
      sex: values.sex,
      remark: values.remark,
    });

    toast.success('个人信息更新成功');
    emit('refresh');
  } catch (error) {
    toast.error('更新失败,请重试');
  } finally {
    submitting.value = false;
  }
});

onMounted(() => {
  loading.value = true;
  setTimeout(() => {
    loading.value = false;
  }, 300);
});
</script>
