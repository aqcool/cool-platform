<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Loader2, XCircle } from 'lucide-vue-next';
import { polarisAlova } from '@cool/api/shared/alova';
import { authorizeConsole } from '@/auth/oidc';
import { Button } from '@cool/ui/components/ui/button';

const route = useRoute();
const router = useRouter();
const loading = ref(true);
const errorMsg = ref('');

onMounted(async () => {
  const token = String(route.query.token || '').trim();
  if (!token) {
    errorMsg.value = '缺少免密登录令牌';
    loading.value = false;
    return;
  }
  try {
    const resp = await polarisAlova.Post<{ access_token?: string }>(
      '/v1/auth/magic-link/verify',
      { token },
      { meta: { auth: 'none' } }
    );
    if (!resp.access_token) {
      throw new Error('未能获取有效的登录凭证');
    }
    await authorizeConsole(resp.access_token);
  } catch (err: any) {
    errorMsg.value = err?.message || '免密登录链接无效或已过期';
    loading.value = false;
  }
});
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-background p-6">
    <div class="w-full max-w-sm rounded-2xl border border-border bg-card p-8 text-center shadow-sm">
      <div v-if="loading" class="flex flex-col items-center gap-3 py-6 text-muted-foreground">
        <Loader2 class="h-6 w-6 animate-spin" />
        <span class="text-sm">正在验证免密登录链接...</span>
      </div>
      <div v-else class="space-y-4">
        <XCircle class="mx-auto h-10 w-10 text-destructive" />
        <h2 class="text-base font-semibold text-foreground">登录验证失败</h2>
        <p class="text-xs text-muted-foreground">{{ errorMsg }}</p>
        <Button variant="outline" class="w-full" @click="router.replace('/login')">返回登录</Button>
      </div>
    </div>
  </div>
</template>
