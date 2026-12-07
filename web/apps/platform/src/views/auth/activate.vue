<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { AlertCircle, CheckCircle2, KeyRound, Loader2 } from 'lucide-vue-next';
import { authorizeConsole } from '@/auth/oidc';
import { useFingerprint } from '@/composables/useFingerprint';
import { activateAccount, getActivationInfo, type ActivationInfo } from '@cool/api/polaris/v1/auth';
import { Alert, AlertDescription, AlertTitle } from '@cool/ui/components/ui/alert';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';

const route = useRoute();
const router = useRouter();
const { getFingerprint } = useFingerprint();

const loading = ref(true);
const submitting = ref(false);
const activated = ref(false);
const info = ref<ActivationInfo | null>(null);
const error = ref('');
const password = ref('');
const confirmPassword = ref('');

const token = computed(() => String(route.query.token || '').trim());
const canSubmit = computed(
  () => password.value.length >= 8 && confirmPassword.value === password.value
);

async function handleActivate() {
  if (!token.value) return;
  if (password.value.length < 8) {
    toast.error('密码至少需要 8 位');
    return;
  }
  if (password.value !== confirmPassword.value) {
    toast.error('两次输入的密码不一致');
    return;
  }
  submitting.value = true;
  error.value = '';
  try {
    const fingerprint = await getFingerprint();
    const res = await activateAccount({
      token: token.value,
      password: password.value,
      device_fingerprint: fingerprint,
    });
    activated.value = true;
    toast.success('账号激活成功');
    if (res.access_token) {
      await authorizeConsole(res.access_token);
      return;
    }
    void router.replace('/login');
  } catch (err: any) {
    error.value = err?.message || '账号激活失败，请联系管理员重发邀请';
  } finally {
    submitting.value = false;
  }
}

onMounted(async () => {
  if (!token.value) {
    error.value = '激活链接缺少有效令牌，请检查邮件中的完整地址。';
    loading.value = false;
    return;
  }
  try {
    const res = await getActivationInfo(token.value);
    if (!res.valid) {
      error.value = '激活链接无效、已使用或已过期，请联系管理员重新发送邀请。';
    } else {
      info.value = res;
    }
  } catch (err: any) {
    error.value = err?.message || '加载激活信息失败';
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <main class="flex min-h-screen items-center justify-center bg-muted/30 p-4">
    <section class="flex w-full max-w-md flex-col gap-6 rounded-xl border bg-card p-6 shadow-sm">
      <div class="flex items-center gap-3">
        <div class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
          <KeyRound class="size-5" />
        </div>
        <div>
          <h1 class="text-lg font-semibold text-foreground">激活您的账号</h1>
          <p class="text-xs text-muted-foreground">设置登录密码后即可完成账号激活</p>
        </div>
      </div>

      <div v-if="loading" class="flex items-center justify-center py-8 text-sm text-muted-foreground">
        <Loader2 class="mr-2 size-4 animate-spin" />
        正在校验激活链接...
      </div>

      <Alert v-else-if="activated" class="border-emerald-500/30 bg-emerald-500/10">
        <CheckCircle2 class="size-4 text-emerald-600" />
        <AlertTitle>激活完成</AlertTitle>
        <AlertDescription>正在为您进入工作台...</AlertDescription>
      </Alert>

      <div v-else-if="error && !info?.valid" class="space-y-4">
        <Alert variant="destructive">
          <AlertCircle class="size-4" />
          <AlertTitle>链接不可用</AlertTitle>
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
        <Button variant="outline" class="w-full" @click="router.replace('/login')">
          返回登录页
        </Button>
      </div>

      <form v-else-if="info?.valid" class="space-y-4" @submit.prevent="handleActivate">
        <div class="rounded-lg border border-[var(--hairline)] bg-muted/40 p-3 text-xs space-y-1">
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">账号用户名</span>
            <span class="font-mono font-medium text-foreground">@{{ info.username }}</span>
          </div>
          <div v-if="info.real_name" class="flex items-center justify-between">
            <span class="text-muted-foreground">成员姓名</span>
            <span class="text-foreground">{{ info.real_name }}</span>
          </div>
          <div v-if="info.masked_email" class="flex items-center justify-between">
            <span class="text-muted-foreground">绑定邮箱</span>
            <span class="text-foreground">{{ info.masked_email }}</span>
          </div>
        </div>

        <Alert v-if="error" variant="destructive">
          <AlertCircle class="size-4" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>

        <div class="space-y-2">
          <Label for="activate-password">设置登录密码</Label>
          <Input
            id="activate-password"
            v-model="password"
            type="password"
            autocomplete="new-password"
            placeholder="请输入不少于 8 位的登录密码"
            :disabled="submitting"
          />
        </div>

        <div class="space-y-2">
          <Label for="activate-confirm-password">确认登录密码</Label>
          <Input
            id="activate-confirm-password"
            v-model="confirmPassword"
            type="password"
            autocomplete="new-password"
            placeholder="请再次输入登录密码"
            :disabled="submitting"
          />
        </div>

        <Button type="submit" class="w-full h-11" :disabled="!canSubmit || submitting">
          <Loader2 v-if="submitting" class="mr-2 size-4 animate-spin" />
          {{ submitting ? '正在激活...' : '完成激活并登录' }}
        </Button>
      </form>
    </section>
  </main>
</template>
