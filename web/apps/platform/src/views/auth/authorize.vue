<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import { ExternalLink, ShieldCheck } from 'lucide-vue-next';
import { Alert, AlertDescription, AlertTitle } from '@cool/ui/components/ui/alert';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Label } from '@cool/ui/components/ui/label';
import {
  decideAuthorization,
  previewAuthorization,
  type AuthorizeRequest,
  type OAuthConsentPreview,
} from '@cool/api/polaris/v1/oauth-client';

const route = useRoute();
const preview = ref<OAuthConsentPreview | null>(null);
const loading = ref(true);
const submitting = ref(false);
const error = ref('');
const remember = ref(true);

const SCOPE_LABELS: Record<string, string> = {
  openid: '确认您的身份标识',
  profile: '查看您的基本资料（用户名、昵称、头像）',
  email: '查看您的电子邮箱地址',
  phone: '查看您的手机号码',
  offline_access: '在您离线时保持访问权限',
};

async function submitDecision(approve: boolean) {
  if (!preview.value) return;
  submitting.value = true;
  error.value = '';
  try {
    const result = await decideAuthorization({
      request_token: preview.value.request_token,
      approve,
      remember: remember.value,
    });
    if (result.redirect_url) {
      window.location.replace(result.redirect_url);
      return;
    }
    error.value = '未获取到有效的回调地址，请重新发起授权';
  } catch (e: any) {
    error.value = e?.message || '授权提交失败，请重新发起授权';
  } finally {
    submitting.value = false;
  }
}

onMounted(async () => {
  const query = route.query;
  const request: AuthorizeRequest = {
    client_id: String(query.client_id || ''),
    redirect_uri: String(query.redirect_uri || ''),
    response_type: String(query.response_type || 'code'),
    scope: String(query.scope || ''),
    state: String(query.state || ''),
    nonce: String(query.nonce || ''),
    code_challenge: String(query.code_challenge || ''),
    code_challenge_method: String(query.code_challenge_method || ''),
  };

  if (!request.client_id || !request.redirect_uri) {
    error.value = '授权请求缺少必要参数（client_id 或 redirect_uri）';
    loading.value = false;
    return;
  }

  try {
    const res = await previewAuthorization(request);
    preview.value = res;
    if (!res.consent_required) {
      await submitDecision(true);
    }
  } catch (e: any) {
    error.value = e?.message || '无法加载授权请求，请检查客户端配置';
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <main class="flex min-h-screen items-center justify-center bg-muted/30 p-4">
    <section class="flex w-full max-w-md flex-col gap-6 rounded-xl border bg-card p-6 shadow-sm">
      <div class="flex items-center gap-3">
        <div
          class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary"
        >
          <img
            v-if="preview?.logo_url"
            :src="preview.logo_url"
            :alt="preview.client_name"
            class="h-7 w-7 rounded object-contain"
          />
          <ShieldCheck v-else class="h-5 w-5" />
        </div>
        <div class="min-w-0">
          <h1 class="text-lg font-semibold tracking-tight">应用授权确认</h1>
          <p class="text-xs text-muted-foreground">OAuth 2.0 单点登录授权</p>
        </div>
      </div>

      <p v-if="loading" class="py-6 text-center text-sm text-muted-foreground">
        正在校验授权请求...
      </p>

      <Alert v-else-if="error" variant="destructive">
        <AlertTitle>无法继续授权</AlertTitle>
        <AlertDescription>{{ error }}</AlertDescription>
      </Alert>

      <template v-else-if="preview">
        <div class="space-y-2 rounded-lg bg-muted/50 p-3.5 text-sm">
          <div class="flex items-center justify-between gap-2">
            <span class="font-medium text-foreground">{{ preview.client_name }}</span>
            <a
              v-if="preview.homepage_url"
              :href="preview.homepage_url"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center gap-1 text-xs text-primary hover:underline"
            >
              访问主页
              <ExternalLink class="h-3 w-3" />
            </a>
          </div>
          <p v-if="preview.description" class="text-xs text-muted-foreground">
            {{ preview.description }}
          </p>
          <p class="text-xs text-muted-foreground">
            授权后将跳转至：<code class="break-all text-foreground/80">{{ preview.redirect_uri }}</code>
          </p>
        </div>

        <div class="space-y-2.5">
          <div class="text-sm font-medium">该应用请求获取以下权限：</div>
          <ul class="space-y-2 rounded-lg border p-3.5 text-sm">
            <li
              v-for="scope in preview.scopes || []"
              :key="scope"
              class="flex items-start gap-2 text-muted-foreground"
            >
              <span class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-primary" />
              <span>{{ SCOPE_LABELS[scope] || scope }}</span>
            </li>
          </ul>
        </div>

        <div class="flex items-center gap-2">
          <Checkbox
            id="remember-consent"
            :checked="remember"
            @update:checked="(val) => (remember = Boolean(val))"
          />
          <Label for="remember-consent" class="cursor-pointer text-sm font-normal">
            记住此次授权，下次不再提示
          </Label>
        </div>

        <div class="flex justify-end gap-2 pt-1">
          <Button variant="outline" :disabled="submitting" @click="submitDecision(false)">
            拒绝
          </Button>
          <Button :disabled="submitting" @click="submitDecision(true)">
            {{ submitting ? '处理中...' : '允许授权' }}
          </Button>
        </div>
      </template>
    </section>
  </main>
</template>
