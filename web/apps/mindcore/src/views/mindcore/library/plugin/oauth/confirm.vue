<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Plug, CheckCircle2, AlertCircle } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { ConfirmPluginOauth, GetPluginOauthInfo } from '@cool/api/mindcore/v1/plugin';
import { toast } from 'vue-sonner';

const route = useRoute();
const router = useRouter();

const confirmCode = computed(() => String(route.query.confirm_code || ''));
const loading = ref(true);
const confirming = ref(false);
const error = ref('');
const pluginName = ref('');
const pluginIcon = ref('');
const pluginId = ref<string | number>('');

onMounted(async () => {
  if (!confirmCode.value) {
    error.value = '缺少 confirm_code 参数';
    loading.value = false;
    return;
  }
  try {
    const info = await GetPluginOauthInfo(confirmCode.value);
    pluginName.value = info.plugin_name || '插件';
    pluginIcon.value = info.plugin_icon || '';
    pluginId.value = info.plugin_id;
  } catch (e: any) {
    error.value = e?.message || '授权信息已过期，请重新发起授权';
  } finally {
    loading.value = false;
  }
});

async function onConfirm() {
  if (!confirmCode.value) return;
  confirming.value = true;
  try {
    await ConfirmPluginOauth(confirmCode.value);
    toast.success('授权成功');
    if (pluginId.value) {
      router.replace({ path: '/mindcore/library/plugin', query: { id: String(pluginId.value) } });
    } else {
      router.replace({ path: '/mindcore/library' });
    }
  } catch (e: any) {
    toast.error(e?.message || '授权失败');
  } finally {
    confirming.value = false;
  }
}

function onCancel() {
  router.back();
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-canvas p-6">
    <div class="w-full max-w-md rounded-2xl border-0 bg-surface p-8 shadow-[var(--card-shadow)]">
      <div v-if="loading" class="flex flex-col items-center gap-3 py-8">
        <Spinner class="h-8 w-8" />
        <p class="text-sm text-muted-foreground">加载授权信息…</p>
      </div>

      <div v-else-if="error" class="flex flex-col items-center gap-4 py-4 text-center">
        <AlertCircle class="h-10 w-10 text-destructive" />
        <p class="text-sm text-foreground">{{ error }}</p>
        <Button variant="outline" class="rounded-xl" @click="onCancel">返回</Button>
      </div>

      <div v-else class="space-y-6">
        <div class="flex flex-col items-center gap-3 text-center">
          <div class="flex h-14 w-14 items-center justify-center rounded-2xl bg-accent-soft text-pill-active-icon">
            <img v-if="pluginIcon" :src="pluginIcon" alt="" class="h-full w-full rounded-2xl object-cover" />
            <Plug v-else class="h-7 w-7" />
          </div>
          <h1 class="text-lg font-semibold">确认 OAuth 授权</h1>
          <p class="text-sm text-muted-foreground">
            即将为 <strong>{{ pluginName }}</strong> 绑定您的账号访问权限
          </p>
        </div>

        <div class="flex items-start gap-2 rounded-xl border border-emerald-200/70 bg-emerald-50/80 px-3 py-2.5 text-sm text-emerald-800 dark:border-emerald-900/50 dark:bg-emerald-950/30 dark:text-emerald-300">
          <CheckCircle2 class="mt-0.5 h-4 w-4 shrink-0" />
          <span>授权后可在智能体与工作流中调用该插件</span>
        </div>

        <div class="flex gap-3">
          <Button variant="outline" class="flex-1 rounded-xl" :disabled="confirming" @click="onCancel">
            取消
          </Button>
          <Button class="flex-1 rounded-xl shadow-sm" :disabled="confirming" @click="onConfirm">
            <Spinner v-if="confirming" class="mr-2 h-4 w-4" />
            确认授权
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
