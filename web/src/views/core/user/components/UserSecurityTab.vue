<script lang="ts" setup>
import { AppWindow, Link2, RefreshCw } from 'lucide-vue-next';

import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import type { Account } from '@/api/types/core/v1/account';
import {
  listClientAuthorizations,
  listOAuthClients,
  revokeClientAuthorization,
  type OAuthAuthorization,
} from '@/api/core/v1/oauth-client';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty';
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from '@/components/ui/item';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { useConfirm } from '@/composables/useConfirm';

const props = defineProps<{ account: Account; lockedUntil: Date | null }>();
const emit = defineEmits<{ (e: 'unlock'): void }>();

const confirm = useConfirm();
const appsLoading = ref(false);
const authorizedApps = ref<OAuthAuthorization[]>([]);

// 后端暂无「按用户查询授权」接口，原型阶段按应用逐个拉取后在前端过滤；应用数量增长后应替换为专用接口。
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

function formatDateTime(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}

onMounted(loadAuthorizedApps);
</script>

<template>
  <div class="space-y-6">
    <section class="space-y-3">
      <h3 class="text-sm font-medium">登录凭据</h3>
      <ItemGroup class="divide-y overflow-hidden rounded-lg border bg-card">
        <Item class="rounded-none border-0">
          <ItemContent>
            <ItemTitle>密码</ItemTitle>
            <ItemDescription>重置后生成一次性临时密码，用户首次登录需修改</ItemDescription>
          </ItemContent>
          <ItemActions>
            <Badge variant="outline" class="text-muted-foreground">待接入</Badge>
            <Button variant="outline" size="sm" disabled>重置密码</Button>
          </ItemActions>
        </Item>
        <Item class="rounded-none border-0">
          <ItemContent>
            <ItemTitle>两步验证</ItemTitle>
            <ItemDescription>用户丢失验证器时，由管理员清除已绑定的 TOTP</ItemDescription>
          </ItemContent>
          <ItemActions>
            <Badge variant="outline" class="text-muted-foreground">待接入</Badge>
            <Button variant="outline" size="sm" disabled>重置</Button>
          </ItemActions>
        </Item>
        <Item class="rounded-none border-0">
          <ItemContent>
            <ItemTitle>登录锁定</ItemTitle>
            <ItemDescription>
              {{ lockedUntil ? `连续登录失败已锁定，${lockedUntil.toLocaleString()} 自动解除` : '未锁定' }}
            </ItemDescription>
          </ItemContent>
          <ItemActions>
            <Button v-if="lockedUntil" variant="outline" size="sm" @click="emit('unlock')">解锁</Button>
          </ItemActions>
        </Item>
      </ItemGroup>
    </section>

    <section class="space-y-3">
      <h3 class="text-sm font-medium">第三方身份</h3>
      <Empty class="rounded-lg border border-dashed py-8">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <Link2 />
          </EmptyMedia>
          <EmptyTitle class="text-sm">待接入</EmptyTitle>
          <EmptyDescription>钉钉、飞书、企业微信等绑定关系，需要管理员查询与解绑接口</EmptyDescription>
        </EmptyHeader>
      </Empty>
    </section>

    <section class="space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-medium">
          已授权应用
          <span class="ml-1 text-muted-foreground">{{ authorizedApps.length }}</span>
        </h3>
        <Button variant="ghost" size="sm" :disabled="appsLoading" @click="loadAuthorizedApps">
          <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': appsLoading }" />
          刷新
        </Button>
      </div>
      <div class="overflow-hidden rounded-md border">
        <Table>
          <TableHeader class="bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 pl-4 font-medium">应用</TableHead>
              <TableHead class="h-10 font-medium">权限范围</TableHead>
              <TableHead class="h-10 font-medium">授权时间</TableHead>
              <TableHead class="h-10 pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="appsLoading">
              <TableCell colspan="4" class="p-4"><Skeleton class="h-16 w-full" /></TableCell>
            </TableRow>
            <TableRow v-else-if="authorizedApps.length === 0">
              <TableCell colspan="4" class="h-24 text-center text-sm text-muted-foreground">
                <span class="inline-flex items-center gap-2">
                  <AppWindow class="h-4 w-4" />
                  未授权任何应用
                </span>
              </TableCell>
            </TableRow>
            <TableRow
              v-for="item in authorizedApps"
              v-else
              :key="item.client_id"
              class="h-11 border-b border-border/50 hover:bg-muted/30"
            >
              <TableCell class="pl-4">
                <div class="text-sm">{{ item.client_name || '-' }}</div>
                <div class="font-mono text-xs text-muted-foreground">{{ item.client_id }}</div>
              </TableCell>
              <TableCell>
                <div class="flex flex-wrap gap-1">
                  <Badge v-for="scope in item.scopes" :key="scope" variant="secondary" class="font-mono text-[10px]">
                    {{ scope }}
                  </Badge>
                </div>
              </TableCell>
              <TableCell class="text-sm text-muted-foreground">{{ formatDateTime(item.created_at) }}</TableCell>
              <TableCell class="pr-4 text-right">
                <Button variant="ghost" size="sm" class="text-destructive hover:text-destructive" @click="handleRevoke(item)">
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
