<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Ban, Copy, KeyRound, Plus, RefreshCw, Terminal } from 'lucide-vue-next';
import {
  createScimToken,
  listDirectorySyncLogs,
  listScimTokens,
  revokeScimToken,
} from '@cool/api/polaris/v1/directory-sync';
import type { DirectorySyncLogItem, ScimTokenItem } from '@cool/api/types/polaris/v1/directory_sync';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Badge } from '@cool/ui/components/ui/badge';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty';

const confirm = useConfirm();
const loading = ref(false);
const items = ref<ScimTokenItem[]>([]);
const syncLogs = ref<DirectorySyncLogItem[]>([]);
const scimBaseUrl = ref('');
const tokenName = ref('');
const creating = ref(false);
const latestRawToken = ref('');

const curlSnippet = computed(() => {
  const base = scimBaseUrl.value || `${window.location.origin}/scim/v2`;
  const token = latestRawToken.value || '<SCIM_BEARER_TOKEN>';
  return `curl -H "Authorization: Bearer ${token}" "${base}/Users"`;
});

async function loadData() {
  loading.value = true;
  try {
    const [tokenResp, logsResp] = await Promise.all([
      listScimTokens(),
      listDirectorySyncLogs({ page: 1, page_size: 20 }).catch(() => ({ items: [] })),
    ]);
    items.value = tokenResp.items || [];
    scimBaseUrl.value = tokenResp.scim_base_url || `${window.location.origin}/scim/v2`;
    syncLogs.value = logsResp.items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载 SCIM 配置失败');
  } finally {
    loading.value = false;
  }
}

async function handleCreate() {
  if (!tokenName.value.trim()) {
    toast.error('请输入令牌名称');
    return;
  }
  creating.value = true;
  try {
    const resp = await createScimToken({ name: tokenName.value.trim(), expire_days: 365 });
    latestRawToken.value = resp.raw_token || '';
    tokenName.value = '';
    toast.success('SCIM 令牌已生成，请立即复制保存');
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '创建失败');
  } finally {
    creating.value = false;
  }
}

async function handleRevoke(item: ScimTokenItem) {
  const ok = await confirm.show({
    title: '撤销 SCIM 令牌',
    content: `确定要撤销令牌「${item.name}」吗？上游 IdP 使用该令牌的 SCIM 同步请求将立即被拒绝。`,
    confirmText: '确认撤销',
    confirmVariant: 'destructive',
  });
  if (!ok) return;
  try {
    await revokeScimToken(item.id);
    toast.success(`已撤销令牌 ${item.name}`);
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '撤销失败');
  }
}

async function copyText(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text);
    toast.success(`已复制${label}`);
  } catch {
    toast.error('复制失败');
  }
}

onMounted(loadData);
</script>

<template>
  <div class="mx-auto max-w-4xl space-y-6 overflow-y-auto pr-1">
    <div>
      <h2 class="text-base font-semibold text-foreground">SCIM 2.0 自动化同步与目录日志</h2>
      <p class="mt-1 text-xs text-muted-foreground">
        通过标准 SCIM 2.0 协议，接收上游身份源（如 Okta、Azure AD、飞书等）同步的员工与组织变更。
      </p>
    </div>

    <div class="space-y-3 rounded-xl border border-border bg-muted/30 p-4 text-xs">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="min-w-0 flex-1 truncate font-mono text-foreground">
          <span class="font-sans font-medium text-muted-foreground">SCIM Base URL: </span>{{ scimBaseUrl }}
        </div>
        <Button size="sm" variant="outline" class="h-7 text-xs" @click="copyText(scimBaseUrl, 'SCIM Base URL')">
          <Copy class="mr-1 h-3.5 w-3.5" />
          复制地址
        </Button>
      </div>
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border/70 bg-background px-3 py-2">
        <div class="flex min-w-0 flex-1 items-center gap-2 font-mono text-[11px] text-muted-foreground">
          <Terminal class="h-3.5 w-3.5 shrink-0" />
          <span class="truncate">{{ curlSnippet }}</span>
        </div>
        <Button size="sm" variant="ghost" class="h-6 px-2 text-xs" @click="copyText(curlSnippet, '测试命令')">
          <Copy class="mr-1 h-3 w-3" />
          复制 curl
        </Button>
      </div>
    </div>

    <div v-if="latestRawToken" class="rounded-xl border border-amber-500/40 bg-amber-500/10 p-4 space-y-2 text-xs">
      <div class="font-medium text-foreground">新 SCIM Bearer Token（仅显示一次）：</div>
      <div class="flex items-center gap-2">
        <Input :model-value="latestRawToken" readonly class="font-mono text-xs" />
        <Button size="sm" @click="copyText(latestRawToken, 'SCIM Token')">复制</Button>
      </div>
    </div>

    <div class="flex items-center gap-2">
      <Input v-model="tokenName" placeholder="如：Okta 组织同步" class="max-w-xs text-xs" @keyup.enter="handleCreate" />
      <Button size="sm" :disabled="creating" @click="handleCreate">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        生成 SCIM 令牌
      </Button>
    </div>

    <div v-if="loading" class="space-y-3">
      <Skeleton v-for="i in 2" :key="i" class="h-16 w-full rounded-xl" />
    </div>

    <div v-else-if="items.length > 0" class="space-y-2.5">
      <div
        v-for="item in items"
        :key="item.id"
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-3"
      >
        <div class="space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-medium text-foreground">{{ item.name }}</span>
            <code class="rounded bg-muted px-1.5 py-0.5 font-mono text-xs">{{ item.token_prefix }}...</code>
            <Badge :variant="item.status === 1 ? 'default' : 'destructive'">
              {{ item.status === 1 ? '有效' : '已撤销' }}
            </Badge>
          </div>
          <div class="text-xs text-muted-foreground">
            <span v-if="item.last_used_at">最近调用: {{ new Date(item.last_used_at).toLocaleString() }}</span>
            <span v-else>尚未调用</span>
          </div>
        </div>
        <Button v-if="item.status === 1" size="sm" variant="outline" class="h-8 text-xs" @click="handleRevoke(item)">
          <Ban class="mr-1 h-3.5 w-3.5" />
          撤销
        </Button>
      </div>
    </div>

    <Empty v-else class="rounded-xl border border-dashed border-border py-8">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <KeyRound class="h-5 w-5" />
        </EmptyMedia>
        <EmptyTitle>暂未生成 SCIM 令牌</EmptyTitle>
        <EmptyDescription>
          生成 Bearer Token 后配置到上游身份源即可开启 SCIM 2.0 自动同步。
        </EmptyDescription>
      </EmptyHeader>
    </Empty>

    <div class="space-y-3 pt-2">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-semibold text-foreground">企业目录同步日志</h3>
        <Button size="sm" variant="ghost" class="h-7 text-xs" @click="loadData">
          <RefreshCw class="mr-1 h-3.5 w-3.5" />
          刷新
        </Button>
      </div>
      <div v-if="syncLogs.length > 0" class="space-y-2">
        <div
          v-for="log in syncLogs"
          :key="log.id"
          class="rounded-xl border border-border bg-card px-4 py-3 text-xs space-y-1"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <Badge :variant="log.status === 'success' ? 'default' : log.status === 'running' ? 'secondary' : 'destructive'">
                {{ log.status }}
              </Badge>
              <span class="font-medium text-foreground">Provider #{{ log.provider_id }}</span>
              <span class="text-muted-foreground">({{ log.trigger || 'manual' }})</span>
            </div>
            <span v-if="log.started_at" class="text-muted-foreground">
              {{ new Date(log.started_at).toLocaleString() }}
            </span>
          </div>
          <div class="flex flex-wrap gap-3 text-muted-foreground">
            <span>新增用户: {{ log.users_created }}</span>
            <span>更新用户: {{ log.users_updated }}</span>
            <span>停用用户: {{ log.users_disabled }}</span>
            <span>同步分组: {{ log.groups_synced }}</span>
          </div>
          <div v-if="log.error_summary" class="font-mono text-[11px] text-destructive">
            {{ log.error_summary }}
          </div>
        </div>
      </div>
      <div v-else class="rounded-xl border border-dashed border-border p-6 text-center text-xs text-muted-foreground">
        暂无企业目录同步记录
      </div>
    </div>
  </div>
</template>
