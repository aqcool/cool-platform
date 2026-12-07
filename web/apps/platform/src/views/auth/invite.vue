<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { Building2, CheckCircle2, Loader2, XCircle } from 'lucide-vue-next';
import { acceptInvitation, getInvitationInfo } from '@cool/api/polaris/v1/invitation';
import type { GetInvitationInfoResponse } from '@cool/api/types/polaris/v1/invitation';
import { useUserStore } from '@cool/shared/store/modules/user';
import { Button } from '@cool/ui/components/ui/button';

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();

const token = computed(() => String(route.query.token || '').trim());
const loading = ref(true);
const accepting = ref(false);
const errorMsg = ref('');
const info = ref<GetInvitationInfoResponse | null>(null);
const accepted = ref(false);

async function loadInfo() {
  if (!token.value) {
    errorMsg.value = '缺少邀请令牌';
    loading.value = false;
    return;
  }
  loading.value = true;
  errorMsg.value = '';
  try {
    info.value = await getInvitationInfo(token.value);
  } catch (err: any) {
    errorMsg.value = err?.message || '邀请链接无效或已过期';
  } finally {
    loading.value = false;
  }
}

async function handleAccept() {
  if (!userStore.getToken) {
    void router.push({
      path: '/login',
      query: { redirect: route.fullPath },
    });
    return;
  }
  accepting.value = true;
  try {
    const resp = await acceptInvitation(token.value);
    accepted.value = true;
    toast.success(`已成功加入 ${resp.tenant_name || '目标租户'}`);
    setTimeout(() => {
      void router.replace('/overview/index');
    }, 1200);
  } catch (err: any) {
    toast.error(err?.message || '接受邀请失败');
  } finally {
    accepting.value = false;
  }
}

onMounted(loadInfo);
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-background p-6">
    <div class="w-full max-w-md rounded-2xl border border-border bg-card p-8 shadow-sm">
      <div v-if="loading" class="flex flex-col items-center gap-3 py-8 text-muted-foreground">
        <Loader2 class="h-6 w-6 animate-spin" />
        <span class="text-sm">正在校验邀请信息...</span>
      </div>

      <div v-else-if="errorMsg" class="space-y-4 text-center">
        <XCircle class="mx-auto h-10 w-10 text-destructive" />
        <h2 class="text-lg font-semibold text-foreground">邀请不可用</h2>
        <p class="text-sm text-muted-foreground">{{ errorMsg }}</p>
        <Button variant="outline" class="w-full" @click="router.replace('/login')">返回登录</Button>
      </div>

      <div v-else-if="accepted" class="space-y-4 text-center">
        <CheckCircle2 class="mx-auto h-10 w-10 text-emerald-500" />
        <h2 class="text-lg font-semibold text-foreground">已加入组织</h2>
        <p class="text-sm text-muted-foreground">正在为您跳转至控制台...</p>
      </div>

      <div v-else-if="info" class="space-y-6">
        <div class="text-center space-y-2">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <Building2 class="h-6 w-6" />
          </div>
          <h1 class="text-xl font-semibold text-foreground">
            受邀加入 {{ info.tenant_name || info.tenant_slug }}
          </h1>
          <p class="text-xs text-muted-foreground">
            <span v-if="info.invited_by_name">{{ info.invited_by_name }} 邀请你加入该租户空间</span>
            <span v-else>你收到了一份租户成员邀请</span>
          </p>
        </div>

        <div class="rounded-xl bg-muted/40 p-4 text-xs space-y-1.5 text-muted-foreground">
          <div v-if="info.email">受邀邮箱：<span class="font-medium text-foreground">{{ info.email }}</span></div>
          <div>当前状态：<span class="font-medium text-foreground">{{ info.status === 'pending' ? '有效' : info.status }}</span></div>
          <div v-if="info.expires_at">有效期至：{{ new Date(info.expires_at).toLocaleString() }}</div>
        </div>

        <Button
          class="w-full"
          :disabled="accepting || info.status !== 'pending'"
          @click="handleAccept"
        >
          <Loader2 v-if="accepting" class="mr-2 h-4 w-4 animate-spin" />
          {{ userStore.getToken ? '接受邀请并加入' : '前往登录并接受邀请' }}
        </Button>
      </div>
    </div>
  </div>
</template>
