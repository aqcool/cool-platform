<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { CheckCircle2, Copy, Globe, Plus, ShieldCheck, Trash2 } from 'lucide-vue-next';
import {
  bindDomainProvider,
  createDomain,
  deleteDomain,
  listDomains,
  verifyDomain,
} from '@cool/api/polaris/v1/domain';
import {
  listOAuthProviderConfigs,
  type OAuthProviderConfig,
} from '@cool/api/polaris/v1/oauth-provider';
import type { TenantDomain } from '@cool/api/types/polaris/v1/domain';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Badge } from '@cool/ui/components/ui/badge';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty';

const confirm = useConfirm();
const loading = ref(false);
const items = ref<TenantDomain[]>([]);
const providers = ref<OAuthProviderConfig[]>([]);
const newDomain = ref('');
const adding = ref(false);
const verifyingId = ref<string | null>(null);

async function loadData() {
  loading.value = true;
  try {
    const [domainResp, providerResp] = await Promise.all([
      listDomains(),
      listOAuthProviderConfigs().catch(() => ({ providers: [] })),
    ]);
    items.value = domainResp.items || [];
    providers.value = (providerResp as any).providers || (providerResp as any).items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载域名列表失败');
  } finally {
    loading.value = false;
  }
}

async function handleAdd() {
  if (!newDomain.value.trim()) return;
  adding.value = true;
  try {
    await createDomain({ domain: newDomain.value.trim().toLowerCase() });
    newDomain.value = '';
    toast.success('已添加域名，请按提示配置 DNS TXT 记录后点击验证');
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '添加失败');
  } finally {
    adding.value = false;
  }
}

async function handleVerify(item: TenantDomain) {
  verifyingId.value = item.id;
  try {
    const resp = await verifyDomain(item.id);
    if (resp.verified) {
      toast.success(resp.message || 'DNS 验证通过');
    } else {
      toast.error(resp.message || '尚未检测到 TXT 记录');
    }
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '验证失败');
  } finally {
    verifyingId.value = null;
  }
}

async function handleBindProvider(item: TenantDomain, value: unknown) {
  const providerId = String(value || '__none__');
  try {
    await bindDomainProvider(item.id, providerId === '__none__' ? 0 : providerId);
    toast.success(providerId === '__none__' ? '已解除 SSO 路由绑定' : '已更新企业 SSO 路由');
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '更新 SSO 路由失败');
  }
}

async function handleDelete(item: TenantDomain) {
  const ok = await confirm.show({
    title: '删除企业域名',
    content: `确定要删除域名「${item.domain}」吗？删除后该邮箱后缀将不再自动路由至企业 SSO。`,
    confirmText: '确认删除',
    confirmVariant: 'destructive',
  });
  if (!ok) return;
  try {
    await deleteDomain(item.id);
    toast.success(`已删除域名 ${item.domain}`);
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '删除失败');
  }
}

async function copyToken(token: string) {
  try {
    await navigator.clipboard.writeText(token);
    toast.success('TXT 验证值已复制');
  } catch {
    toast.error('复制失败');
  }
}

onMounted(loadData);
</script>

<template>
  <div class="mx-auto max-w-4xl space-y-6">
    <div>
      <h2 class="text-base font-semibold text-foreground">企业域名与 HRD 路由</h2>
      <p class="mt-1 text-xs text-muted-foreground">
        通过 DNS TXT 验证企业邮箱域名所有权，用户在登录页输入该后缀邮箱时自动路由至绑定的企业 SSO。
      </p>
    </div>

    <div class="flex items-center gap-2">
      <Input
        v-model="newDomain"
        placeholder="输入企业邮箱域名，例如 corp.com"
        class="max-w-xs font-mono text-xs"
        @keyup.enter="handleAdd"
      />
      <Button size="sm" :disabled="adding" @click="handleAdd">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        添加域名
      </Button>
    </div>

    <div v-if="loading" class="space-y-3">
      <Skeleton v-for="i in 2" :key="i" class="h-24 w-full rounded-xl" />
    </div>

    <div v-else-if="items.length > 0" class="space-y-3">
      <div
        v-for="item in items"
        :key="item.id"
        class="rounded-xl border border-border bg-card p-4 space-y-3"
      >
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-mono text-sm font-medium text-foreground">{{ item.domain }}</span>
            <Badge v-if="item.verified" variant="default">
              <CheckCircle2 class="mr-1 h-3 w-3" />
              已验证
            </Badge>
            <Badge v-else variant="secondary">待验证</Badge>
            <Badge v-if="item.provider_name" variant="outline">SSO: {{ item.provider_name }}</Badge>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <Select
              :model-value="item.provider_id && item.provider_id !== '0' ? String(item.provider_id) : '__none__'"
              @update:model-value="(val) => handleBindProvider(item, val)"
            >
              <SelectTrigger class="h-8 w-44 text-xs">
                <SelectValue placeholder="绑定企业 SSO" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">不绑定（默认登录）</SelectItem>
                <SelectItem
                  v-for="p in providers"
                  :key="p.id"
                  :value="String(p.id)"
                >
                  {{ p.display_name || p.name }}
                </SelectItem>
              </SelectContent>
            </Select>

            <Button
              v-if="!item.verified"
              size="sm"
              variant="outline"
              class="h-8 text-xs"
              :disabled="verifyingId === item.id"
              @click="handleVerify(item)"
            >
              <ShieldCheck class="mr-1 h-3.5 w-3.5" />
              {{ verifyingId === item.id ? '验证中...' : '验证 DNS' }}
            </Button>
            <Button size="sm" variant="ghost" class="h-8 text-destructive" @click="handleDelete(item)">
              <Trash2 class="h-4 w-4" />
            </Button>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <span>请在 DNS 添加 TXT 记录：</span>
          <code class="rounded bg-muted px-1.5 py-0.5 font-mono text-foreground">{{ item.verification_token }}</code>
          <button
            type="button"
            class="inline-flex items-center gap-1 text-primary hover:underline"
            @click="copyToken(item.verification_token)"
          >
            <Copy class="h-3.5 w-3.5" />
            复制
          </button>
        </div>
      </div>
    </div>

    <Empty v-else class="rounded-xl border border-dashed border-border py-10">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <Globe class="h-5 w-5" />
        </EmptyMedia>
        <EmptyTitle>暂未配置企业邮箱域名</EmptyTitle>
        <EmptyDescription>
          添加企业域名并验证 DNS 后，员工登录时即可自动识别所属身份源。
        </EmptyDescription>
      </EmptyHeader>
    </Empty>
  </div>
</template>
