<script lang="ts" setup>
import {
  CheckCircle2,
  Copy,
  EllipsisVertical,
  ExternalLink,
  FlaskConical,
  Pencil,
  Plus,
  Power,
  RefreshCw,
  Search,
  Trash2,
} from 'lucide-vue-next';

import { computed, onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useClipboard } from '@vueuse/core';
import {
  deleteOAuthProvider,
  listOAuthProviderConfigs,
  testOAuthProvider,
  updateOAuthProvider,
  type OAuthProviderConfig,
  type TestOAuthProviderResponse,
} from '@/api/core/v1/oauth-provider';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { useConfirm } from '@/composables/useConfirm';
import EditOAuthProvider from './edit.vue';

const confirm = useConfirm();
const { copy } = useClipboard();

const loading = ref(false);
const list = ref<OAuthProviderConfig[]>([]);
const keyword = ref('');
const editRef = ref<InstanceType<typeof EditOAuthProvider> | null>(null);

const testDialogOpen = ref(false);
const testTarget = ref<OAuthProviderConfig | null>(null);
const testResult = ref<TestOAuthProviderResponse | null>(null);
const testingId = ref<string | number | null>(null);

const callbackUrl = computed(() => `${window.location.origin}/auth/callback`);

const PROVIDER_TYPE_LABELS: Record<string, string> = {
  dingtalk: '钉钉',
  wecom: '企业微信',
  feishu: '飞书',
  wechat: '微信',
  qq: 'QQ',
};

const filteredList = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  if (!q) return list.value;
  return list.value.filter(
    (item) =>
      item.name?.toLowerCase().includes(q) ||
      item.display_name?.toLowerCase().includes(q) ||
      item.provider_type?.toLowerCase().includes(q) ||
      item.client_id?.toLowerCase().includes(q)
  );
});

function formatProviderType(type: string) {
  return PROVIDER_TYPE_LABELS[type] || type;
}

function formatDate(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

async function handleCopyText(value: string, label: string) {
  if (!value) return;
  await copy(value);
  toast.success(`${label}已复制到剪贴板`);
}

async function loadList() {
  loading.value = true;
  try {
    const res = await listOAuthProviderConfigs();
    list.value = res.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载第三方身份源失败');
  } finally {
    loading.value = false;
  }
}

function handleAdd() {
  editRef.value?.openModal(null);
}

function handleEdit(record: OAuthProviderConfig) {
  editRef.value?.openModal(record);
}

async function handleTestProvider(record: OAuthProviderConfig) {
  testingId.value = record.id;
  try {
    const res = await testOAuthProvider(record.id, { redirect_uri: callbackUrl.value });
    testTarget.value = record;
    testResult.value = res;
    testDialogOpen.value = true;
  } catch (error: any) {
    toast.error(error?.message || '配置连通性测试失败');
  } finally {
    testingId.value = null;
  }
}

function handleOpenTestAuthUrl() {
  if (testResult.value?.auth_url) {
    window.open(testResult.value.auth_url, '_blank', 'noopener,noreferrer');
  }
}

async function handleToggleStatus(record: OAuthProviderConfig) {
  const nextStatus = record.status === 1 ? 2 : 1;
  const actionLabel = nextStatus === 1 ? '启用' : '禁用';
  try {
    await updateOAuthProvider(record.id, {
      name: record.name,
      display_name: record.display_name,
      provider_type: record.provider_type,
      client_id: record.client_id,
      client_secret: '',
      extra_config: record.extra_config || '',
      status: nextStatus,
    });
    toast.success(`已${actionLabel} "${record.display_name}"`);
    await loadList();
  } catch (error: any) {
    toast.error(error?.message || `${actionLabel}失败`);
  }
}

async function handleDelete(record: OAuthProviderConfig) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除身份源 "${record.display_name}" 吗？删除后登录页将不再展示该第三方登录入口。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    await deleteOAuthProvider(record.id);
    toast.success('删除成功');
    await loadList();
  } catch (error: any) {
    toast.error(error?.message || '删除失败');
  }
}

onMounted(() => {
  loadList();
});
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <!-- 说明卡片 -->
    <div class="shrink-0">
      <div class="rounded-lg border bg-card px-4 py-3">
        <div class="space-y-2">
          <div class="text-sm text-muted-foreground">
            配置第三方 OAuth 身份源（钉钉、企业微信、飞书、微信、QQ），启用后将自动出现在登录页及个人中心账号绑定页。
          </div>
          <div class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <span>统一回调地址：</span>
            <Badge variant="secondary" class="font-mono text-xs">
              {{ callbackUrl }}
            </Badge>
            <Button
              variant="ghost"
              size="icon"
              class="h-6 w-6"
              title="复制回调地址"
              @click="handleCopyText(callbackUrl, '回调地址')"
            >
              <Copy class="h-3.5 w-3.5" />
            </Button>
          </div>
        </div>
      </div>
    </div>

    <!-- 工具栏 -->
    <div class="shrink-0 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <Label for="oauth-provider-search" class="text-sm">搜索</Label>
        <div class="relative">
          <Search
            class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            id="oauth-provider-search"
            v-model="keyword"
            placeholder="搜索名称、标识、类型或 Client ID"
            class="w-64 pl-8"
          />
        </div>
        <Button type="button" variant="outline" size="sm" :disabled="loading" @click="loadList">
          <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
          刷新
        </Button>
      </div>

      <Button size="sm" @click="handleAdd">
        <Plus class="mr-1.5 h-4 w-4" />
        添加身份源
      </Button>
    </div>

    <!-- 列表 -->
    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[980px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 min-w-[160px] pl-4 font-medium">显示名称</TableHead>
              <TableHead class="h-10 min-w-[140px] font-medium">唯一标识</TableHead>
              <TableHead class="h-10 w-[120px] font-medium">类型</TableHead>
              <TableHead class="h-10 min-w-[220px] font-medium">Client ID / AppID</TableHead>
              <TableHead class="h-10 w-[110px] font-medium">密钥状态</TableHead>
              <TableHead class="h-10 w-[90px] font-medium">状态</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">创建时间</TableHead>
              <TableHead class="h-10 w-[80px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="8" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="filteredList.length === 0">
              <TableCell colspan="8" class="h-32 text-center text-sm text-muted-foreground">
                暂无外部身份源配置
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="record in filteredList"
                :key="record.id"
                class="h-12 border-b border-border/50 hover:bg-muted/30"
              >
                <TableCell class="pl-4 font-medium text-sm">
                  {{ record.display_name }}
                </TableCell>
                <TableCell>
                  <code class="rounded bg-muted px-1.5 py-0.5 text-xs">{{ record.name }}</code>
                </TableCell>
                <TableCell>
                  <Badge variant="secondary" class="text-xs">
                    {{ formatProviderType(record.provider_type) }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="flex min-w-0 items-center gap-1.5">
                    <code class="max-w-[190px] truncate rounded bg-muted px-1.5 py-0.5 text-xs">
                      {{ record.client_id }}
                    </code>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="h-7 w-7 shrink-0"
                      title="复制 Client ID"
                      @click="handleCopyText(record.client_id, 'Client ID')"
                    >
                      <Copy class="h-3.5 w-3.5" />
                    </Button>
                  </div>
                </TableCell>
                <TableCell>
                  <Badge
                    variant="outline"
                    :class="
                      record.has_secret
                        ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600 text-xs'
                        : 'text-xs'
                    "
                  >
                    {{ record.has_secret ? '已配置' : '未配置' }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <Badge :variant="record.status === 1 ? 'default' : 'destructive'">
                    {{ record.status === 1 ? '启用' : '禁用' }}
                  </Badge>
                </TableCell>
                <TableCell class="text-xs text-muted-foreground">
                  {{ formatDate(record.created_at) }}
                </TableCell>
                <TableCell class="pr-4 text-right">
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button
                        variant="ghost"
                        size="icon"
                        class="h-8 w-8 text-muted-foreground hover:text-foreground"
                      >
                        <EllipsisVertical class="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="w-36">
                      <DropdownMenuItem @click="handleEdit(record)">
                        <Pencil class="mr-2 h-4 w-4" />
                        编辑
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        :disabled="testingId === record.id"
                        @click="handleTestProvider(record)"
                      >
                        <FlaskConical class="mr-2 h-4 w-4" />
                        测试连接
                      </DropdownMenuItem>
                      <DropdownMenuItem @click="handleToggleStatus(record)">
                        <Power class="mr-2 h-4 w-4" />
                        {{ record.status === 1 ? '禁用' : '启用' }}
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        class="text-destructive focus:text-destructive"
                        @click="handleDelete(record)"
                      >
                        <Trash2 class="mr-2 h-4 w-4" />
                        删除
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
      </div>

      <div class="shrink-0 flex items-center justify-between p-4 text-sm text-muted-foreground">
        <div>共 {{ filteredList.length }} 条</div>
      </div>
    </div>

    <EditOAuthProvider ref="editRef" @reload-table="loadList" />

    <!-- 身份源测试结果弹窗 -->
    <Dialog v-model:open="testDialogOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="flex items-center gap-2">
            <CheckCircle2 class="h-5 w-5 text-emerald-600" />
            连接测试通过 — {{ testTarget?.display_name }}
          </DialogTitle>
          <DialogDescription>
            {{ testResult?.message || '配置校验通过，已成功生成第三方授权链接。' }}
          </DialogDescription>
        </DialogHeader>

        <div v-if="testResult?.auth_url" class="space-y-2 py-2">
          <Label>生成的授权链接</Label>
          <div class="flex gap-2">
            <Input :model-value="testResult.auth_url" readonly class="font-mono text-xs" />
            <Button
              type="button"
              variant="outline"
              size="sm"
              @click="handleCopyText(testResult.auth_url, '授权链接')"
            >
              复制
            </Button>
          </div>
        </div>

        <DialogFooter>
          <Button
            v-if="testResult?.auth_url"
            type="button"
            variant="outline"
            @click="handleOpenTestAuthUrl"
          >
            <ExternalLink class="mr-1.5 h-4 w-4" />
            在新窗口验证跳转
          </Button>
          <Button type="button" @click="testDialogOpen = false">完成</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
