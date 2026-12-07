<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { AppWindow } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { Badge } from '@cool/ui/components/ui/badge';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import {
  listOwnAuthorizations,
  revokeOwnAuthorization,
  type OAuthAuthorization,
} from '@cool/api/core/v1/oauth-client';

const confirm = useConfirm();
const loading = ref(true);
const items = ref<OAuthAuthorization[]>([]);

function formatDate(value?: string) {
  if (!value) return '-';
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? value : d.toLocaleString();
}

async function loadAuthorizations() {
  loading.value = true;
  try {
    const res = await listOwnAuthorizations();
    items.value = res.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载授权应用失败');
  } finally {
    loading.value = false;
  }
}

async function handleRevoke(item: OAuthAuthorization) {
  const ok = await confirm.show({
    title: '撤销应用授权',
    content: `确定要撤销对「${item.client_name || item.client_id}」的授权吗？撤销后该应用将无法继续访问您的账号。`,
    confirmText: '确认撤销',
    cancelText: '取消',
  });
  if (!ok) return;

  try {
    await revokeOwnAuthorization(item.client_id);
    items.value = items.value.filter((v) => v.client_id !== item.client_id);
    toast.success('已撤销授权');
  } catch (error: any) {
    toast.error(error?.message || '撤销授权失败');
  }
}

onMounted(() => {
  void loadAuthorizations();
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-xl font-semibold tracking-tight text-foreground">授权应用</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        查看已授权访问当前账号的第三方应用，可随时撤销授权并吊销令牌。
      </p>
    </div>

    <div
      v-if="loading"
      class="space-y-4 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]"
    >
      <Skeleton class="h-12 w-full rounded-lg" />
      <Skeleton class="h-12 w-full rounded-lg" />
    </div>

    <div
      v-else
      class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
    >
      <div v-if="items.length === 0" class="px-5 py-10 text-center text-sm text-muted-foreground">
        暂无已授权应用
      </div>

      <div
        v-for="item in items"
        v-else
        :key="item.client_id"
        class="flex items-center justify-between gap-4 px-5 py-4"
      >
        <div class="flex min-w-0 flex-1 items-start gap-3">
          <div class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon">
            <AppWindow class="h-4 w-4" />
          </div>
          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="truncate text-sm font-medium text-foreground">
                {{ item.client_name || item.client_id }}
              </span>
              <code class="rounded bg-canvas px-1.5 py-0.5 font-mono text-[11px] text-muted-foreground">
                {{ item.client_id }}
              </code>
            </div>
            <div class="flex flex-wrap items-center gap-1.5">
              <Badge
                v-for="scope in item.scopes || []"
                :key="scope"
                variant="outline"
                class="font-mono text-[11px] font-normal"
              >
                {{ scope }}
              </Badge>
              <span class="text-xs text-muted-foreground">
                · 授权于 {{ formatDate(item.created_at) }}
              </span>
            </div>
          </div>
        </div>

        <button
          type="button"
          class="shrink-0 text-sm font-medium text-destructive transition-opacity hover:opacity-80"
          @click="handleRevoke(item)"
        >
          撤销
        </button>
      </div>
    </div>
  </div>
</template>
