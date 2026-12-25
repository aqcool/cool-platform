<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import { Loader2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { licenseOidcClient } from '@/auth/oidc';

const route = useRoute();
const error = ref(String(route.meta.consoleLoginError || ''));
const showLoading = ref(false);
let loadingTimer: ReturnType<typeof setTimeout> | null = null;

onMounted(() => {
  if (!error.value) {
    loadingTimer = setTimeout(() => {
      showLoading.value = true;
    }, 200);
  }
});

onBeforeUnmount(() => {
  if (loadingTimer) {
    clearTimeout(loadingTimer);
    loadingTimer = null;
  }
});

function retryLogin() {
  void licenseOidcClient.redirectToAuthorize('/');
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-canvas p-4">
    <div
      v-if="error"
      class="w-full max-w-md rounded-2xl border-0 bg-surface p-8 text-center shadow-[var(--card-shadow)] space-y-4"
    >
      <h1 class="text-lg font-semibold">登录失败</h1>
      <p class="text-sm text-destructive">{{ error }}</p>
      <Button @click="retryLogin">重新发起登录</Button>
    </div>

    <div v-else-if="showLoading" class="flex items-center gap-2.5 text-sm text-muted-foreground">
      <Loader2 class="h-4 w-4 animate-spin text-primary" />
      <span>正在进入 Cool License...</span>
    </div>
  </div>
</template>
