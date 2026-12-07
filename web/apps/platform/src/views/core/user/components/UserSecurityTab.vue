<script lang="ts" setup>
import { RefreshCw } from 'lucide-vue-next';

import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { resetAccountMFA } from '@cool/api/polaris/v1/account';
import {
  listClientAuthorizations,
  listOAuthClients,
  revokeClientAuthorization,
  type OAuthAuthorization,
} from '@cool/api/polaris/v1/oauth-client';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import { useConfirm } from '@cool/shared/composables/useConfirm';

const props = defineProps<{ account: Account; lockedUntil: Date | null }>();
const emit = defineEmits<{
  (e: 'unlock'): void;
  (e: 'reset-password'): void;
  (e: 'mfa-reset'): void;
}>();

const confirm = useConfirm();
const appsLoading = ref(false);
const mfaResetting = ref(false);
const authorizedApps = ref<OAuthAuthorization[]>([]);

// 后端暂无「按用户查询授权」接口，当前按应用逐个拉取后在前端过滤；应用数量增长后应替换为专用接口。
async function loadAuthorizedApps() {
  appsLoading.value = true;
  try {
    const clients = await listOAuthClients({
      tenant_id: props.account.tenant_id,
      page: 1,
      page_size: 100,
    });
    const results = await Promise.all(
      (clients.items || []).map((client) => listClientAuthorizations(client.client_id))
    );
    authorizedApps.value = results
      .flatMap((res) => res.items || [])
      .filter((item) => String(item.user_id) === String(props.account.id));
  } catch (error: any) {
    toast.error(error?.message || '加载已授权应用失败');
  } finally {
    appsLoading.value = false;
  }
}

async function handleResetMFA() {
  const ok = await confirm.show({
    title: '重置两步验证 (MFA)',
    content: `确定要强制重置「${props.account.real_name || props.account.username}」的两步验证吗？此操作将清空其 TOTP 绑定与恢复码，并强制下线所有已登录会话。`,
    confirmText: '确认重置',
    cancelText: '取消',
  });
  if (!ok) return;
  mfaResetting.value = true;
  try {
    await resetAccountMFA(props.account.id);
    toast.success('已重置该用户的两步验证并下线其所有会话');
    emit('mfa-reset');
  } catch (error: any) {
    toast.error(error?.message || '重置两步验证失败');
  } finally {
    mfaResetting.value = false;
  }
}

async function handleRevoke(item: OAuthAuthorization) {
  const ok = await confirm.show({
    title: '撤销授权',
    content: `撤销后「${item.client_name || item.client_id}」需重新获得用户同意。`,
    confirmText: '撤销',
    cancelText: '取消',
  });
  if (!ok) return;
  try {
    await revokeClientAuthorization(item.client_id, item.user_id);
    toast.success('已撤销');
    await loadAuthorizedApps();
  } catch (error: any) {
    toast.error(error?.message || '撤销失败');
  }
}

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatDateTime(value?: string) {
  if (!value) return '—';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`;
}

onMounted(loadAuthorizedApps);
</script>

<template>
  <div class="max-w-5xl space-y-5">
    <section class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="border-b border-[var(--hairline)] px-5 py-3.5">
        <h2 class="text-sm font-semibold text-foreground">登录安全</h2>
      </div>
      <div class="divide-y divide-[var(--hairline)]">
        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="space-y-1">
            <div class="text-sm font-medium text-foreground">登录锁定状态</div>
            <div class="flex items-center gap-2 text-xs text-muted-foreground">
              <span
                :class="lockedUntil ? 'bg-amber-500' : 'bg-emerald-500'"
                class="size-1.5 rounded-full"
              />
              <span>
                {{
                  lockedUntil
                    ? `连续登录失败已锁定，将于 ${formatDateTime(lockedUntil.toISOString())} 自动解除`
                    : '正常，当前未锁定'
                }}
              </span>
            </div>
          </div>
          <Button
            v-if="lockedUntil"
            variant="outline"
            size="sm"
            class="h-8"
            @click="emit('unlock')"
          >
            解除锁定
          </Button>
        </div>

        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="space-y-1">
            <div class="text-sm font-medium text-foreground">登录密码</div>
            <div class="text-xs text-muted-foreground">
              {{
                account.must_change_password
                  ? '当前已标记为下次登录必须修改密码'
                  : '用户可在个人账户中心自助修改，管理员也可强制重置'
              }}
            </div>
          </div>
          <Button
            v-if="account.status !== 3"
            variant="outline"
            size="sm"
            class="h-8 shrink-0"
            @click="emit('reset-password')"
          >
            重置密码
          </Button>
        </div>

        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="space-y-1">
            <div class="text-sm font-medium text-foreground">两步验证 (MFA)</div>
            <div class="flex items-center gap-2 text-xs text-muted-foreground">
              <span
                :class="account.totp_enabled ? 'bg-emerald-500' : 'bg-muted-foreground/40'"
                class="size-1.5 rounded-full"
              />
              <span>
                {{
                  account.totp_enabled
                    ? '已绑定基于 TOTP 验证器应用的两步验证；如设备丢失可由管理员强制重置'
                    : '未绑定，用户可在个人账户中心自助绑定 TOTP 验证器'
                }}
              </span>
            </div>
          </div>
          <Button
            v-if="account.totp_enabled"
            variant="outline"
            size="sm"
            class="h-8 shrink-0 text-destructive hover:text-destructive"
            :disabled="mfaResetting"
            @click="handleResetMFA"
          >
            {{ mfaResetting ? '重置中...' : '重置 MFA' }}
          </Button>
          <span v-else class="shrink-0 text-xs text-muted-foreground">用户自助绑定</span>
        </div>
      </div>
    </section>

    <section class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="border-b border-[var(--hairline)] px-5 py-3.5">
        <h2 class="text-sm font-semibold text-foreground">第三方身份绑定</h2>
      </div>
      <div class="px-5 py-6 text-center text-sm text-muted-foreground">
        暂未绑定第三方身份账号
      </div>
    </section>

    <section class="space-y-3">
      <div class="flex items-center justify-between">
        <div class="flex items-baseline gap-2">
          <h2 class="text-sm font-semibold text-foreground">已授权应用</h2>
          <span class="font-mono text-xs tabular-nums text-muted-foreground">
            {{ authorizedApps.length }}
          </span>
        </div>
        <Button
          variant="ghost"
          size="sm"
          class="h-8 gap-1.5 text-xs text-muted-foreground hover:text-foreground"
          :disabled="appsLoading"
          @click="loadAuthorizedApps"
        >
          <RefreshCw class="size-3.5" :class="{ 'animate-spin': appsLoading }" />
          刷新
        </Button>
      </div>

      <div class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
        <Table>
          <TableHeader class="bg-surface">
            <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
              <TableHead class="pl-5 font-medium">应用</TableHead>
              <TableHead class="font-medium">权限范围</TableHead>
              <TableHead class="font-medium">授权时间</TableHead>
              <TableHead class="pr-5 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="appsLoading" class="hover:bg-transparent">
              <TableCell colspan="4" class="p-4">
                <Skeleton class="h-16 w-full" />
              </TableCell>
            </TableRow>
            <TableRow v-else-if="authorizedApps.length === 0" class="hover:bg-transparent">
              <TableCell colspan="4" class="h-24 text-center text-sm text-muted-foreground">
                未授权任何应用
              </TableCell>
            </TableRow>
            <TableRow
              v-for="item in authorizedApps"
              v-else
              :key="item.client_id"
              class="h-12 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
            >
              <TableCell class="pl-5">
                <div class="text-sm font-medium text-foreground">{{ item.client_name || '—' }}</div>
                <div class="font-mono text-xs text-muted-foreground">{{ item.client_id }}</div>
              </TableCell>
              <TableCell>
                <div class="flex flex-wrap gap-1">
                  <Badge
                    v-for="scope in item.scopes"
                    :key="scope"
                    variant="secondary"
                    class="font-mono text-[11px] font-normal"
                  >
                    {{ scope }}
                  </Badge>
                </div>
              </TableCell>
              <TableCell class="font-mono text-xs tabular-nums text-muted-foreground">
                {{ formatDateTime(item.created_at) }}
              </TableCell>
              <TableCell class="pr-5 text-right">
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-7 px-2 text-xs text-destructive hover:text-destructive"
                  @click="handleRevoke(item)"
                >
                  撤销
                </Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </section>
  </div>
</template>
