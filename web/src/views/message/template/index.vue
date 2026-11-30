<script lang="ts" setup>
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  EllipsisVertical,
  Eye,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Trash2,
} from 'lucide-vue-next';

import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import {
  deleteTemplate,
  listTemplates,
  previewTemplate,
  type PreviewTemplateResponse,
  type Template,
} from '@/api/message/v1/template';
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
import { Textarea } from '@/components/ui/textarea';
import { useConfirm } from '@/composables/useConfirm';
import EditTemplate from './edit.vue';

const confirm = useConfirm();
const editRef = ref<InstanceType<typeof EditTemplate> | null>(null);
const keyword = ref('');
const channelFilter = ref('all');

const previewDialogOpen = ref(false);
const previewTarget = ref<Template | null>(null);
const previewVariablesJson = ref('{}');
const previewLoading = ref(false);
const previewResult = ref<PreviewTemplateResponse | null>(null);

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
    listTemplates({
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
  return rawList.value.filter((item) => {
    if (channelFilter.value !== 'all' && String(item.channel) !== channelFilter.value) {
      return false;
    }
    if (!q) return true;
    return (
      item.name?.toLowerCase().includes(q) ||
      item.code?.toLowerCase().includes(q) ||
      item.subject?.toLowerCase().includes(q)
    );
  });
});

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

const CHANNEL_LABELS: Record<number, string> = {
  1: '站内信',
  2: '邮件',
  3: '短信',
};

function formatDate(value?: string) {
  if (!value) return '-';
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? value : d.toLocaleString();
}

function handleAdd() {
  editRef.value?.openModal(null);
}

function handleEdit(record: Template) {
  editRef.value?.openModal(record);
}

function handleOpenPreview(record: Template) {
  previewTarget.value = record;
  previewResult.value = null;
  if (record.variables) {
    try {
      const parsed = JSON.parse(record.variables);
      if (parsed && typeof parsed === 'object') {
        const sample: Record<string, string> = {};
        for (const key of Object.keys(parsed)) {
          sample[key] = `示例_${key}`;
        }
        previewVariablesJson.value = JSON.stringify(sample, null, 2);
      } else {
        previewVariablesJson.value = '{}';
      }
    } catch {
      previewVariablesJson.value = '{}';
    }
  } else {
    previewVariablesJson.value = '{}';
  }
  previewDialogOpen.value = true;
}

async function handleRunPreview() {
  if (!previewTarget.value) return;
  let vars: Record<string, string> = {};
  if (previewVariablesJson.value.trim()) {
    try {
      const parsed = JSON.parse(previewVariablesJson.value);
      if (parsed && typeof parsed === 'object') {
        for (const [k, v] of Object.entries(parsed)) {
          vars[k] = String(v ?? '');
        }
      }
    } catch {
      toast.error('变量 JSON 格式无效');
      return;
    }
  }

  previewLoading.value = true;
  try {
    previewResult.value = await previewTemplate(previewTarget.value.code, vars);
  } catch (error: any) {
    toast.error(error?.message || '模板渲染预览失败');
  } finally {
    previewLoading.value = false;
  }
}

async function handleDelete(record: Template) {
  if (record.is_builtin) {
    toast.warning('内置预设模板不可删除');
    return;
  }
  const ok = await confirm.show({
    title: '确认删除模板',
    content: `确定要删除消息模板「${record.name}」(${record.code}) 吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!ok) return;

  try {
    await deleteTemplate(record.id);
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
    <div class="shrink-0 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <div class="relative">
          <Search
            class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            v-model="keyword"
            placeholder="搜索模板名称、编码或主题"
            class="w-64 pl-8"
          />
        </div>
        <Select v-model="channelFilter">
          <SelectTrigger class="w-32">
            <SelectValue placeholder="全部渠道" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部渠道</SelectItem>
            <SelectItem value="1">站内信</SelectItem>
            <SelectItem value="2">邮件</SelectItem>
            <SelectItem value="3">短信</SelectItem>
          </SelectContent>
        </Select>
        <Button type="button" variant="outline" size="sm" :disabled="loading" @click="reload">
          <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
          刷新
        </Button>
      </div>

      <Button size="sm" @click="handleAdd">
        <Plus class="mr-1.5 h-4 w-4" />
        新建模板
      </Button>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[960px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 min-w-[180px] pl-4 font-medium">模板名称</TableHead>
              <TableHead class="h-10 min-w-[180px] font-medium">模板编码</TableHead>
              <TableHead class="h-10 w-[100px] font-medium">渠道</TableHead>
              <TableHead class="h-10 min-w-[200px] font-medium">主题 / 摘要</TableHead>
              <TableHead class="h-10 w-[90px] font-medium">状态</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">更新时间</TableHead>
              <TableHead class="h-10 w-[80px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="7" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="filteredList.length === 0">
              <TableCell colspan="7" class="h-32 text-center text-sm text-muted-foreground">
                暂无消息模板
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="record in filteredList"
                :key="String(record.id)"
                class="h-12 border-b border-border/50 hover:bg-muted/30"
              >
                <TableCell class="pl-4">
                  <div class="flex items-center gap-2">
                    <span class="font-medium text-sm">{{ record.name }}</span>
                    <Badge v-if="record.is_builtin" variant="outline" class="text-[11px]">
                      内置
                    </Badge>
                  </div>
                  <div
                    v-if="record.description"
                    class="max-w-[220px] truncate text-xs text-muted-foreground"
                  >
                    {{ record.description }}
                  </div>
                </TableCell>
                <TableCell>
                  <code class="rounded bg-muted px-1.5 py-0.5 text-xs">{{ record.code }}</code>
                </TableCell>
                <TableCell>
                  <Badge variant="secondary" class="text-xs">
                    {{ CHANNEL_LABELS[record.channel] || record.channel }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="max-w-[280px] truncate text-xs text-muted-foreground">
                    {{ record.subject || record.content }}
                  </div>
                </TableCell>
                <TableCell>
                  <Badge :variant="record.status === 1 ? 'default' : 'destructive'">
                    {{ record.status === 1 ? '启用' : '禁用' }}
                  </Badge>
                </TableCell>
                <TableCell class="text-xs text-muted-foreground">
                  {{ formatDate(record.updated_at || record.created_at) }}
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
                      <DropdownMenuItem @click="handleOpenPreview(record)">
                        <Eye class="mr-2 h-4 w-4" />
                        渲染预览
                      </DropdownMenuItem>
                      <DropdownMenuItem @click="handleEdit(record)">
                        <Pencil class="mr-2 h-4 w-4" />
                        编辑
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        :disabled="Boolean(record.is_builtin)"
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
                <SelectItem v-for="size in [10, 20, 30, 50]" :key="size" :value="String(size)">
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

    <EditTemplate ref="editRef" @reload-table="reload" />

    <!-- 模板预览弹窗 -->
    <Dialog v-model:open="previewDialogOpen">
      <DialogContent class="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>模板渲染预览 — {{ previewTarget?.name }}</DialogTitle>
          <DialogDescription>
            输入测试变量 JSON，实时验证后端模板引擎的渲染输出。
          </DialogDescription>
        </DialogHeader>

        <div class="space-y-4 py-2">
          <div class="space-y-1.5">
            <Label>变量 JSON</Label>
            <Textarea v-model="previewVariablesJson" rows="4" class="font-mono text-xs" />
          </div>

          <div v-if="previewResult" class="space-y-2 rounded-md border bg-muted/40 p-3.5 text-sm">
            <div v-if="previewResult.subject" class="font-medium">
              主题：{{ previewResult.subject }}
            </div>
            <pre class="whitespace-pre-wrap break-words font-sans text-sm text-foreground">{{
              previewResult.rendered_content
            }}</pre>
          </div>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" @click="previewDialogOpen = false">关闭</Button>
          <Button type="button" :disabled="previewLoading" @click="handleRunPreview">
            {{ previewLoading ? '渲染中...' : '执行预览' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
