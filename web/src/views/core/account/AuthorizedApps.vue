<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { RefreshCw, ShieldOff } from 'lucide-vue-next';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { useConfirm } from '@/composables/useConfirm';
import {
  listOwnAuthorizations,
  revokeOwnAuthorization,
  type OAuthAuthorization,
} from '@/api/core/v1/oauth-client';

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
    toast.error(error?.message || '加载已授权应用失败');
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
  loadAuthorizations();
});
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-2">
      <div>
        <h3 class="text-sm font-medium">已授权应用</h3>
        <p class="text-xs text-muted-foreground">
          查看您通过单点登录授权访问当前账号的第三方应用，可随时撤销授权并吊销令牌。
        </p>
      </div>
      <Button type="button" variant="outline" size="sm" :disabled="loading" @click="loadAuthorizations">
        <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
        刷新
      </Button>
    </div>

    <div class="overflow-auto rounded-md border">
      <Table>
        <TableHeader class="bg-muted/50">
          <TableRow class="hover:bg-transparent">
            <TableHead class="font-medium">应用名称</TableHead>
            <TableHead class="font-medium">授权范围</TableHead>
            <TableHead class="font-medium">授权时间</TableHead>
            <TableHead class="w-[100px] text-right font-medium">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading">
            <TableCell colspan="4" class="h-28 text-center text-sm text-muted-foreground">
              加载中...
            </TableCell>
          </TableRow>
          <TableRow v-else-if="items.length === 0">
            <TableCell colspan="4" class="h-28 text-center text-sm text-muted-foreground">
              暂无已授权应用
            </TableCell>
          </TableRow>
          <TableRow v-for="item in items" :key="item.client_id">
            <TableCell>
              <div class="font-medium text-sm">{{ item.client_name || item.client_id }}</div>
              <code class="text-xs text-muted-foreground">{{ item.client_id }}</code>
            </TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                <Badge
                  v-for="scope in item.scopes || []"
                  :key="scope"
                  variant="outline"
                  class="font-mono text-xs"
                >
                  {{ scope }}
                </Badge>
              </div>
            </TableCell>
            <TableCell class="text-xs text-muted-foreground">
              {{ formatDate(item.created_at) }}
            </TableCell>
            <TableCell class="text-right">
              <Button
                variant="ghost"
                size="sm"
                class="text-destructive hover:text-destructive"
                @click="handleRevoke(item)"
              >
                <ShieldOff class="mr-1 h-3.5 w-3.5" />
                撤销
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>
  </div>
</template>
