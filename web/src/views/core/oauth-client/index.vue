<script lang="ts" setup>
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Copy,
  EllipsisVertical,
  KeyRound,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  ShieldAlert,
  ShieldOff,
  Trash2,
  Users,
} from 'lucide-vue-next';

import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useClipboard } from '@vueuse/core';
import { usePagination } from 'alova/client';
import {
  deleteOAuthClient,
  listClientAuthorizations,
  listOAuthClients,
  regenerateOAuthClientSecret,
  revokeClientAuthorization,
  type OAuthAuthorization,
  type OAuthClient,
} from '@/api/core/v1/oauth-client';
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
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { useConfirm } from '@/composables/useConfirm';
import { useUserStore } from '@/store/modules/user';
import EditOAuthClient from './edit.vue';

const confirm = useConfirm();
const userStore = useUserStore();
const { copy } = useClipboard();
const editRef = ref<InstanceType<typeof EditOAuthClient> | null>(null);
const keyword = ref('');

const secretDialogOpen = ref(false);
const secretDialogTitle = ref('客户端凭据');
const revealedClientId = ref('');
const revealedSecret = ref('');

const authDialogOpen = ref(false);
const authDialogClient = ref<OAuthClient | null>(null);
const authLoading = ref(false);
const clientAuthorizations = ref<OAuthAuthorization[]>([]);

const {
  loading,
  data: rawList,
  page,
  pageSize,
  pageCount,
  total,
  reload,
  refresh,
} = usePagination(
  (currentPage, currentPageSize) =>
    listOAuthClients({
      tenant_id: userStore.currentTenantId || userStore.info?.tenantId || 0,
      page: currentPage,
      page_size: currentPageSize,
    }),
  {
    data: (res) => res.items || [],
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const filteredList = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  if (!q) return rawList.value;
  return rawList.value.filter(
    (item) =>
      item.name?.toLowerCase().includes(q) ||
      item.client_id?.toLowerCase().includes(q) ||
      item.description?.toLowerCase().includes(q)
  );
});

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

const GRANT_TYPE_LABELS: Record<string, string> = {
  authorization_code: '授权码',
  refresh_token: '刷新令牌',
  client_credentials: '客户端凭证',
  'urn:ietf:params:oauth:grant-type:device_code': '设备码',
};

function formatGrantType(type: string) {
  return GRANT_TYPE_LABELS[type] || type;
}

function formatDuration(seconds?: number) {
  if (!seconds || seconds <= 0) return '-';
  if (seconds >= 86400 && seconds % 86400 === 0) return `${seconds / 86400} 天`;
  if (seconds >= 3600 && seconds % 3600 === 0) return `${seconds / 3600} 小时`;
  if (seconds >= 60 && seconds % 60 === 0) return `${seconds / 60} 分钟`;
  return `${seconds} 秒`;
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

function openSecretDialog(title: string, clientId: string, secret: string) {
  secretDialogTitle.value = title;
  revealedClientId.value = clientId;
  revealedSecret.value = secret;
  secretDialogOpen.value = true;
}

function handleAdd() {
  editRef.value?.openModal(null);
}

function handleEdit(record: OAuthClient) {
  editRef.value?.openModal(record);
}

async function handleOpenAuthorizations(record: OAuthClient) {
  authDialogClient.value = record;
  authDialogOpen.value = true;
  authLoading.value = true;
  clientAuthorizations.value = [];
  try {
    const res = await listClientAuthorizations(record.client_id);
    clientAuthorizations.value = res.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载授权用户列表失败');
  } finally {
    authLoading.value = false;
  }
}

async function handleRevokeUserAuthorization(item: OAuthAuthorization) {
  const result = await confirm.show({
    title: '撤销用户授权',
    content: `确定要撤销「${item.username || item.user_id}」对「${item.client_name || item.client_id}」的授权吗？`,
    confirmText: '确认撤销',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    await revokeClientAuthorization(item.client_id, item.user_id);
    clientAuthorizations.value = clientAuthorizations.value.filter(
      (v) => String(v.user_id) !== String(item.user_id)
    );
    toast.success('已撤销该用户的授权');
  } catch (error: any) {
    toast.error(error?.message || '撤销授权失败');
  }
}

function handleCreated(payload: { client?: OAuthClient; client_secret?: string }) {
  reload();
  if (payload.client_secret) {
    openSecretDialog(
      '客户端创建成功',
      payload.client?.client_id || '',
      payload.client_secret
    );
  }
}

async function handleRegenerateSecret(record: OAuthClient) {
  const result = await confirm.show({
    title: '重置客户端密钥',
    content: `确定要为 "${record.name}" 重新生成密钥吗？旧密钥将立即失效，使用旧密钥的应用需要同步更新。`,
    confirmText: '确认重置',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    const res = await regenerateOAuthClientSecret(record.id);
    if (res.client_secret) {
      openSecretDialog('密钥重置成功', record.client_id, res.client_secret);
    } else {
      toast.success('密钥已重置');
    }
  } catch (error: any) {
    toast.error(error?.message || '重置密钥失败');
  }
}

async function handleDelete(record: OAuthClient) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除 OAuth 客户端 "${record.name}" 吗？删除后依赖该客户端的单点登录将不可用。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    await deleteOAuthClient(record.id);
    toast.success('删除成功');
    refresh();
  } catch (error: any) {
    toast.error(error?.message || '删除失败');
  }
}

function handlePageSizeChange(value: unknown) {
  pageSize.value = Number(value);
  page.value = 1;
}

function goToPage(targetPage: number) {
  const nextPage = Math.min(Math.max(targetPage, 1), totalPages.value);
  if (nextPage === page.value) return;
  page.value = nextPage;
}
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <!-- 说明卡片 -->
    <div class="shrink-0">
      <div class="rounded-lg border bg-card px-4 py-3">
        <div class="space-y-1.5">
          <div class="text-sm text-muted-foreground">
            管理本租户下的 OAuth 2.0 / OIDC 客户端应用，用于第三方应用接入统一身份认证与单点登录。
          </div>
          <div class="flex items-center gap-2 text-sm">
            <span class="font-medium text-amber-600 dark:text-amber-400">安全提示：</span>
            <span class="text-muted-foreground">
              Client Secret 仅在创建或重置时明文展示一次，请妥善保存；回调地址请严格配置为可信域名。
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- 工具栏 -->
    <div class="shrink-0 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <Label for="oauth-client-search" class="text-sm">搜索</Label>
        <div class="relative">
          <Search
            class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            id="oauth-client-search"
            v-model="keyword"
            placeholder="过滤当前页应用名称或 Client ID"
            class="w-64 pl-8"
          />
        </div>
        <Button type="button" variant="outline" size="sm" :disabled="loading" @click="reload">
          <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
          刷新
        </Button>
      </div>

      <Button size="sm" @click="handleAdd">
        <Plus class="mr-1.5 h-4 w-4" />
        创建客户端
      </Button>
    </div>

    <!-- 列表 -->
    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[1120px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 min-w-[200px] pl-4 font-medium">应用名称</TableHead>
              <TableHead class="h-10 min-w-[240px] font-medium">Client ID</TableHead>
              <TableHead class="h-10 w-[100px] font-medium">类型</TableHead>
              <TableHead class="h-10 min-w-[180px] font-medium">授权模式</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">权限范围</TableHead>
              <TableHead class="h-10 min-w-[140px] font-medium">令牌有效期</TableHead>
              <TableHead class="h-10 w-[90px] font-medium">状态</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">创建时间</TableHead>
              <TableHead class="h-10 w-[80px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="9" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="filteredList.length === 0">
              <TableCell colspan="9" class="h-32 text-center text-sm text-muted-foreground">
                暂无 OAuth 客户端
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="record in filteredList"
                :key="record.id"
                class="h-12 border-b border-border/50 hover:bg-muted/30"
              >
                <TableCell class="pl-4">
                  <div class="min-w-0">
                    <div class="truncate font-medium text-sm">{{ record.name }}</div>
                    <div
                      v-if="record.description"
                      class="max-w-[220px] truncate text-xs text-muted-foreground"
                    >
                      {{ record.description }}
                    </div>
                  </div>
                </TableCell>
                <TableCell>
                  <div class="flex min-w-0 items-center gap-1.5">
                    <code class="max-w-[200px] truncate rounded bg-muted px-1.5 py-0.5 text-xs">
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
                  <Badge variant="outline" class="text-xs">
                    {{ record.is_confidential ? '机密' : '公开' }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="flex flex-wrap gap-1">
                    <Badge
                      v-for="gt in record.grant_types || []"
                      :key="gt"
                      variant="secondary"
                      class="text-xs"
                    >
                      {{ formatGrantType(gt) }}
                    </Badge>
                    <span
                      v-if="!record.grant_types?.length"
                      class="text-xs text-muted-foreground"
                    >
                      -
                    </span>
                  </div>
                </TableCell>
                <TableCell>
                  <div class="flex flex-wrap gap-1">
                    <Badge
                      v-for="scope in record.scopes || []"
                      :key="scope"
                      variant="outline"
                      class="font-mono text-xs"
                    >
                      {{ scope }}
                    </Badge>
                    <span v-if="!record.scopes?.length" class="text-xs text-muted-foreground">
                      -
                    </span>
                  </div>
                </TableCell>
                <TableCell class="text-xs text-muted-foreground">
                  <div>访问：{{ formatDuration(record.token_lifetime) }}</div>
                  <div>刷新：{{ formatDuration(record.refresh_token_lifetime) }}</div>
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
                      <DropdownMenuItem @click="handleOpenAuthorizations(record)">
                        <Users class="mr-2 h-4 w-4" />
                        授权用户
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        v-if="record.is_confidential"
                        @click="handleRegenerateSecret(record)"
                      >
                        <KeyRound class="mr-2 h-4 w-4" />
                        重置密钥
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

      <div class="shrink-0 flex items-center justify-between gap-4 p-4">
        <div class="text-sm text-muted-foreground">共 {{ total }} 条</div>
        <div class="flex items-center gap-6 lg:gap-8">
          <div class="flex items-center gap-2">
            <p class="text-sm font-medium">每页行数</p>
            <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
              <SelectTrigger class="h-8 w-[70px]">
                <SelectValue :placeholder="String(pageSize)" />
              </SelectTrigger>
              <SelectContent side="top">
                <SelectItem v-for="size in [10, 20, 30, 40, 50]" :key="size" :value="String(size)">
                  {{ size }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex w-[100px] items-center justify-center text-sm font-medium">
            第 {{ page }} / {{ totalPages }} 页
          </div>
          <div class="flex items-center gap-2">
            <Button
              variant="outline"
              size="icon"
              class="hidden h-8 w-8 lg:flex"
              :disabled="page <= 1"
              @click="goToPage(1)"
            >
              <ChevronsLeft />
            </Button>
            <Button
              variant="outline"
              size="icon"
              class="h-8 w-8"
              :disabled="page <= 1"
              @click="goToPage(page - 1)"
            >
              <ChevronLeft />
            </Button>
            <Button
              variant="outline"
              size="icon"
              class="h-8 w-8"
              :disabled="page >= totalPages"
              @click="goToPage(page + 1)"
            >
              <ChevronRight />
            </Button>
            <Button
              variant="outline"
              size="icon"
              class="hidden h-8 w-8 lg:flex"
              :disabled="page >= totalPages"
              @click="goToPage(totalPages)"
            >
              <ChevronsRight />
            </Button>
          </div>
        </div>
      </div>
    </div>

    <!-- 创建/编辑弹窗 -->
    <EditOAuthClient ref="editRef" @created="handleCreated" @reload-table="reload" />

    <!-- 一次性密钥展示弹窗 -->
    <Dialog v-model:open="secretDialogOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="flex items-center gap-2">
            <ShieldAlert class="h-5 w-5 text-amber-600 dark:text-amber-400" />
            {{ secretDialogTitle }}
          </DialogTitle>
          <DialogDescription>
            Client Secret 仅在此处完整显示一次，关闭弹窗后无法再次查看，请立即安全保存。
          </DialogDescription>
        </DialogHeader>

        <div class="space-y-4 py-2">
          <div v-if="revealedClientId" class="space-y-1.5">
            <Label>Client ID</Label>
            <div class="flex gap-2">
              <Input :model-value="revealedClientId" readonly class="font-mono text-xs" />
              <Button
                type="button"
                variant="outline"
                size="sm"
                @click="handleCopyText(revealedClientId, 'Client ID')"
              >
                复制
              </Button>
            </div>
          </div>

          <div class="space-y-1.5">
            <Label>Client Secret</Label>
            <div class="flex gap-2">
              <Input :model-value="revealedSecret" readonly class="font-mono text-xs" />
              <Button
                type="button"
                variant="outline"
                size="sm"
                @click="handleCopyText(revealedSecret, 'Client Secret')"
              >
                复制
              </Button>
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button type="button" @click="secretDialogOpen = false">我已妥善保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 授权用户管理弹窗 -->
    <Dialog v-model:open="authDialogOpen">
      <DialogContent class="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>授权用户 — {{ authDialogClient?.name }}</DialogTitle>
          <DialogDescription>
            查看已授权访问该应用的用户列表，可随时撤销单个用户的授权并吊销关联令牌。
          </DialogDescription>
        </DialogHeader>

        <div class="max-h-[420px] overflow-auto rounded-md border">
          <Table>
            <TableHeader class="bg-muted/50">
              <TableRow class="hover:bg-transparent">
                <TableHead class="font-medium">用户</TableHead>
                <TableHead class="font-medium">授权范围</TableHead>
                <TableHead class="font-medium">授权时间</TableHead>
                <TableHead class="w-[90px] text-right font-medium">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="authLoading">
                <TableCell colspan="4" class="h-24 text-center text-sm text-muted-foreground">
                  加载中...
                </TableCell>
              </TableRow>
              <TableRow v-else-if="clientAuthorizations.length === 0">
                <TableCell colspan="4" class="h-24 text-center text-sm text-muted-foreground">
                  暂无已授权用户
                </TableCell>
              </TableRow>
              <TableRow v-for="item in clientAuthorizations" :key="String(item.user_id)">
                <TableCell>
                  <div class="text-sm font-medium">{{ item.username || `用户 #${item.user_id}` }}</div>
                  <code class="text-xs text-muted-foreground">{{ item.user_id }}</code>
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
                    @click="handleRevokeUserAuthorization(item)"
                  >
                    <ShieldOff class="mr-1 h-3.5 w-3.5" />
                    撤销
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" @click="authDialogOpen = false">关闭</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
