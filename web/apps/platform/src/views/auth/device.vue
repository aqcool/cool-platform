<script setup lang="ts">
import { ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { CheckCircle2, MonitorSmartphone } from 'lucide-vue-next';
import { polarisAlova } from '@cool/api/shared/alova';
import { useUserStore } from '@cool/shared/store/modules/user';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();

const userCode = ref(String(route.query.user_code || '').trim());
const submitting = ref(false);
const done = ref<'approved' | 'denied' | null>(null);

async function submit(approve: boolean) {
  if (!userStore.getToken) {
    void router.push({ path: '/login', query: { redirect: route.fullPath } });
    return;
  }
  if (!userCode.value.trim()) {
    toast.error('请输入设备上显示的 8 位确认码');
    return;
  }
  submitting.value = true;
  try {
    await polarisAlova.Post('/v1/oauth/device/approve', {
      user_code: userCode.value.trim(),
      approve,
    });
    done.value = approve ? 'approved' : 'denied';
    toast.success(approve ? '已批准该设备登录' : '已拒绝该设备授权请求');
  } catch (err: any) {
    toast.error(err?.message || '操作失败，请检查确认码是否正确或已过期');
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-background p-6">
    <div class="w-full max-w-md rounded-2xl border border-border bg-card p-8 shadow-sm space-y-6">
      <div class="text-center space-y-2">
        <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10 text-primary">
          <MonitorSmartphone class="h-6 w-6" />
        </div>
        <h1 class="text-xl font-semibold text-foreground">设备授权确认</h1>
        <p class="text-xs text-muted-foreground">
          请输入 CLI 或外部终端屏幕上显示的用户确认码以完成 OAuth 2.0 Device Flow 授权。
        </p>
      </div>

      <div v-if="done" class="space-y-3 text-center py-4">
        <CheckCircle2 class="mx-auto h-10 w-10 text-emerald-500" />
        <p class="text-sm font-medium text-foreground">
          {{ done === 'approved' ? '授权已确认，请返回终端继续操作' : '已拒绝本次设备授权' }}
        </p>
      </div>

      <div v-else class="space-y-4">
        <div class="space-y-1.5">
          <Label>设备确认码</Label>
          <Input
            v-model="userCode"
            placeholder="ABCD-EFGH"
            class="text-center font-mono text-lg tracking-widest uppercase"
          />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <Button variant="outline" :disabled="submitting" @click="submit(false)">拒绝</Button>
          <Button :disabled="submitting" @click="submit(true)">确认授权</Button>
        </div>
      </div>
    </div>
  </div>
</template>
