<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { AppWindow } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { Badge } from '@cool/ui/components/ui/badge';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import {
  listOwnAuthorizations,
  revokeOwnAuthorization,
  type OAuthAuthorization,
} from '@cool/api/polaris/v1/oauth-client';

const { t } = useI18n();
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
    toast.error(error?.message || t('accountCenter.apps.loadFailed'));
  } finally {
    loading.value = false;
  }
}

async function handleRevoke(item: OAuthAuthorization) {
  const ok = await confirm.show({
    title: t('accountCenter.apps.revokeTitle'),
    content: t('accountCenter.apps.revokeConfirm', {
      name: item.client_name || item.client_id,
    }),
    confirmText: t('accountCenter.apps.revokeConfirmBtn'),
    cancelText: t('common.cancel'),
  });
  if (!ok) return;

  try {
    await revokeOwnAuthorization(item.client_id);
    items.value = items.value.filter((v) => v.client_id !== item.client_id);
    toast.success(t('accountCenter.apps.revoked'));
  } catch (error: any) {
    toast.error(error?.message || t('accountCenter.apps.revokeFailed'));
  }
}

onMounted(() => {
  void loadAuthorizations();
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-xl font-semibold tracking-tight text-foreground">{{ t('accountCenter.apps.title') }}</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        {{ t('accountCenter.apps.subtitle') }}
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
        {{ t('accountCenter.apps.empty') }}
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
                · {{ t('accountCenter.apps.authorizedAt', { date: formatDate(item.created_at) }) }}
              </span>
            </div>
          </div>
        </div>

        <button
          type="button"
          class="shrink-0 text-sm font-medium text-destructive transition-opacity hover:opacity-80"
          @click="handleRevoke(item)"
        >
          {{ t('common.revoke') }}
        </button>
      </div>
    </div>
  </div>
</template>
