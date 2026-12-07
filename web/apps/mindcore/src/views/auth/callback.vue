<script setup lang="ts">
import { ref } from 'vue';
import { useRoute } from 'vue-router';
import { Loader2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { mindcoreOidcClient } from '@/auth/oidc';

const route = useRoute();
const error = ref(String(route.meta.consoleLoginError || ''));

function retryLogin() {
  void mindcoreOidcClient.redirectToAuthorize('/');
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-canvas p-4">
    <div class="w-full max-w-md rounded-2xl border-0 bg-surface p-8 text-center shadow-[var(--card-shadow)]">
      <div v-if="!error" class="space-y-4">
        <Loader2 class="mx-auto h-8 w-8 animate-spin text-primary" />
        <h1 class="text-lg font-semibold">正在完成单点登录</h1>
        <p class="text-sm text-muted-foreground">请稍候，正在校验身份令牌并进入智能中枢。</p>
      </div>

      <div v-else class="space-y-4">
        <h1 class="text-lg font-semibold">登录失败</h1>
        <p class="text-sm text-destructive">{{ error }}</p>
        <Button @click="retryLogin">重新发起登录</Button>
      </div>
    </div>
  </div>
</template>
