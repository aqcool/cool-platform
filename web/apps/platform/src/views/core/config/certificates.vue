<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Copy, KeyRound, RefreshCw, ShieldAlert } from 'lucide-vue-next';
import {
  listCertificates,
  revokeCertificate,
  rotateCertificate,
} from '@cool/api/polaris/v1/certificate';
import type { SigningCertificate } from '@cool/api/types/polaris/v1/certificate';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Button } from '@cool/ui/components/ui/button';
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
const rotating = ref(false);
const items = ref<SigningCertificate[]>([]);
const activeType = ref<'jwt' | 'oidc'>('jwt');
const gracePeriodHours = ref('24');

const jwksUrl = computed(() => `${window.location.origin}/.well-known/jwks.json`);

async function loadData() {
  loading.value = true;
  try {
    const resp = await listCertificates({ type: activeType.value });
    items.value = resp.items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载签名密钥失败');
  } finally {
    loading.value = false;
  }
}

async function handleRotate() {
  const hours = Number(gracePeriodHours.value);
  const ok = await confirm.show({
    title: '确认轮换签名密钥',
    content:
      hours > 0
        ? `即将生成新的 ${activeType.value.toUpperCase()} 主签名密钥，旧密钥将保留在 JWKS 中 ${hours} 小时用于平滑验签。`
        : `即将生成新的 ${activeType.value.toUpperCase()} 主签名密钥并立即停用旧密钥，已签发令牌可能立即失效。`,
    confirmText: '立即轮换',
    confirmVariant: hours === 0 ? 'destructive' : 'default',
  });
  if (!ok) return;

  rotating.value = true;
  try {
    await rotateCertificate({
      type: activeType.value,
      algorithm: 'RS256',
      grace_period_hours: hours,
    });
    toast.success('密钥轮换成功，新密钥已即时生效');
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '轮换失败');
  } finally {
    rotating.value = false;
  }
}

async function handleRevoke(cert: SigningCertificate) {
  const ok = await confirm.show({
    title: '撤销签名密钥',
    content: `确定要撤销密钥「${cert.key_id}」吗？撤销后使用该密钥签发的 Token 将无法通过验签。`,
    confirmText: '确认撤销',
    confirmVariant: 'destructive',
  });
  if (!ok) return;

  try {
    await revokeCertificate(cert.id);
    toast.success(`已撤销密钥 ${cert.key_id}`);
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
  <div class="mx-auto max-w-4xl space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h2 class="text-base font-semibold text-foreground">JWKS 签名密钥管理</h2>
        <p class="mt-1 text-xs text-muted-foreground">
          支持平滑密钥轮换（双密钥并存验签），轮换后即时生效，无需重启服务。
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <div class="inline-flex rounded-lg border border-border p-0.5 text-xs">
          <button
            type="button"
            class="rounded-md px-3 py-1 transition-colors"
            :class="activeType === 'jwt' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'"
            @click="activeType = 'jwt'; loadData()"
          >
            Access JWT
          </button>
          <button
            type="button"
            class="rounded-md px-3 py-1 transition-colors"
            :class="activeType === 'oidc' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'"
            @click="activeType = 'oidc'; loadData()"
          >
            OIDC ID / Logout
          </button>
        </div>

        <Select v-model="gracePeriodHours">
          <SelectTrigger class="h-8 w-36 text-xs">
            <SelectValue placeholder="宽限期" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="24">宽限期 24 小时</SelectItem>
            <SelectItem value="72">宽限期 72 小时</SelectItem>
            <SelectItem value="0">立即失效 (0h)</SelectItem>
          </SelectContent>
        </Select>

        <Button size="sm" :disabled="rotating" @click="handleRotate">
          <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': rotating }" />
          立即轮换密钥
        </Button>
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-border bg-muted/30 px-4 py-3 text-xs">
      <div class="min-w-0 flex-1 truncate font-mono text-muted-foreground">
        <span class="font-sans font-medium text-foreground">JWKS 端点：</span>{{ jwksUrl }}
      </div>
      <Button size="sm" variant="outline" class="h-7 text-xs" @click="copyText(jwksUrl, 'JWKS 端点')">
        <Copy class="mr-1 h-3.5 w-3.5" />
        复制地址
      </Button>
    </div>

    <div v-if="loading" class="space-y-3">
      <Skeleton v-for="i in 2" :key="i" class="h-24 w-full rounded-xl" />
    </div>

    <div v-else-if="items.length > 0" class="space-y-3">
      <div
        v-for="cert in items"
        :key="cert.id"
        class="rounded-xl border border-border bg-card p-4 transition-colors"
      >
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2.5">
            <KeyRound class="h-4 w-4 text-muted-foreground" />
            <code class="font-mono text-sm font-medium text-foreground">{{ cert.key_id }}</code>
            <Badge variant="outline">{{ cert.algorithm }}</Badge>
            <Badge v-if="cert.is_primary" variant="default">主签名密钥</Badge>
            <Badge v-else-if="cert.is_active && cert.status === 1" variant="secondary">宽限期验签</Badge>
            <Badge v-else variant="destructive">已撤销</Badge>
          </div>
          <div class="flex items-center gap-2">
            <Button
              v-if="cert.public_key"
              size="sm"
              variant="outline"
              class="h-8 text-xs"
              @click="copyText(cert.public_key, '公钥 PEM')"
            >
              <Copy class="mr-1.5 h-3.5 w-3.5" />
              复制公钥
            </Button>
            <Button
              v-if="cert.is_active && cert.status === 1 && !cert.is_primary"
              size="sm"
              variant="destructive"
              class="h-8 text-xs"
              @click="handleRevoke(cert)"
            >
              <ShieldAlert class="mr-1.5 h-3.5 w-3.5" />
              撤销
            </Button>
          </div>
        </div>
        <div class="mt-2 flex flex-wrap gap-4 text-xs text-muted-foreground">
          <span>序列号: {{ cert.sequence }}</span>
          <span v-if="cert.created_at">创建时间: {{ new Date(cert.created_at).toLocaleString() }}</span>
          <span v-if="cert.revoked_at">撤销时间: {{ new Date(cert.revoked_at).toLocaleString() }}</span>
        </div>
      </div>
    </div>

    <Empty v-else class="rounded-xl border border-dashed border-border py-10">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <KeyRound class="h-5 w-5" />
        </EmptyMedia>
        <EmptyTitle>暂无签名密钥记录</EmptyTitle>
        <EmptyDescription>
          点击右上角「立即轮换密钥」可生成首个托管签名密钥。
        </EmptyDescription>
      </EmptyHeader>
    </Empty>
  </div>
</template>
