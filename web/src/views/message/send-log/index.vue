<script lang="ts" setup>
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Eye,
  Mail,
  MessageSquareText,
  RefreshCw,
  Search,
} from 'lucide-vue-next';

import { computed, reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import {
  listSendLogs,
  sendEmail,
  sendTemplateEmail,
  type SendLog,
} from '@/api/message/v1/email';
import { sendSms, sendTemplateSms } from '@/api/message/v1/sms';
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

const channelFilter = ref('0');
const statusFilter = ref('0');
const receiverKeyword = ref('');

const detailOpen = ref(false);
const detailRecord = ref<SendLog | null>(null);

const emailDialogOpen = ref(false);
const emailSending = ref(false);
const emailForm = reactive({
  mode: 'plain' as 'plain' | 'template',
  to: '',
  subject: '',
  content: '',
  template_code: '',
  variables: '{}',
});

const smsDialogOpen = ref(false);
const smsSending = ref(false);
const smsForm = reactive({
  mode: 'template' as 'plain' | 'template',
  phones: '',
  content: '',
  template_code: '',
  template_params: '{}',
  sign_name: '',
});

const {
  loading,
  data: logs,
  page,
  pageSize,
  pageCount,
  total,
  reload,
} = usePagination(
  (currentPage, currentPageSize) =>
    listSendLogs({
      page: currentPage,
      page_size: currentPageSize,
      channel: Number(channelFilter.value) || undefined,
      status: Number(statusFilter.value) || undefined,
      receiver: receiverKeyword.value.trim() || undefined,
    }),
  {
    data: (res) => res.send_logs || [],
    total: (res) => Number(res.total || 0),
    initialData: { send_logs: [], total: 0 },
    initialPage: 1,
    initialPageSize: 15,
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

watch([channelFilter, statusFilter], () => {
  page.value = 1;
  reload();
});

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

const CHANNEL_LABELS: Record<number, string> = {
  1: '站内信',
  2: '邮件',
  3: '短信',
};

const STATUS_META: Record<
  number,
  { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }
> = {
  1: { label: '待发送', variant: 'outline' },
  2: { label: '发送中', variant: 'secondary' },
  3: { label: '发送成功', variant: 'default' },
  4: { label: '发送失败', variant: 'destructive' },
};

function formatDate(value?: string) {
  if (!value) return '-';
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? value : d.toLocaleString();
}

function handleOpenDetail(record: SendLog) {
  detailRecord.value = record;
  detailOpen.value = true;
}

function parseRecipients(raw: string): string[] {
  return raw
    .split(/[\s,;，；]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

function parseJsonMap(raw: string): Record<string, string> | null {
  if (!raw.trim()) return {};
  try {
    const parsed = JSON.parse(raw);
    if (!parsed || typeof parsed !== 'object') return null;
    const out: Record<string, string> = {};
    for (const [k, v] of Object.entries(parsed)) {
      out[k] = String(v ?? '');
    }
    return out;
  } catch {
    return null;
  }
}

async function handleSendTestEmail() {
  const to = parseRecipients(emailForm.to);
  if (to.length === 0) {
    toast.error('请填写至少一个收件人邮箱');
    return;
  }
  emailSending.value = true;
  try {
    if (emailForm.mode === 'template') {
      if (!emailForm.template_code.trim()) {
        toast.error('请填写模板编码');
        return;
      }
      const vars = parseJsonMap(emailForm.variables);
      if (!vars) {
        toast.error('变量 JSON 格式无效');
        return;
      }
      await sendTemplateEmail({
        to,
        template_code: emailForm.template_code.trim(),
        variables: vars,
      });
    } else {
      if (!emailForm.subject.trim() || !emailForm.content.trim()) {
        toast.error('请填写邮件主题和正文');
        return;
      }
      await sendEmail({
        to,
        subject: emailForm.subject.trim(),
        content: emailForm.content,
        is_html: false,
      });
    }
    toast.success('邮件发送任务已提交');
    emailDialogOpen.value = false;
    reload();
  } catch (error: any) {
    toast.error(error?.message || '邮件发送失败');
    reload();
  } finally {
    emailSending.value = false;
  }
}

async function handleSendTestSms() {
  const phones = parseRecipients(smsForm.phones);
  if (phones.length === 0) {
    toast.error('请填写至少一个手机号');
    return;
  }
  smsSending.value = true;
  try {
    if (smsForm.mode === 'template') {
      if (!smsForm.template_code.trim()) {
        toast.error('请填写短信模板编码');
        return;
      }
      const params = parseJsonMap(smsForm.template_params);
      if (!params) {
        toast.error('模板参数 JSON 格式无效');
        return;
      }
      await sendTemplateSms({
        phones,
        template_code: smsForm.template_code.trim(),
        template_params: params,
        sign_name: smsForm.sign_name.trim() || undefined,
      });
    } else {
      if (!smsForm.content.trim()) {
        toast.error('请填写短信内容');
        return;
      }
      await sendSms({
        phones,
        content: smsForm.content.trim(),
        sign_name: smsForm.sign_name.trim() || undefined,
      });
    }
    toast.success('短信发送任务已提交');
    smsDialogOpen.value = false;
    reload();
  } catch (error: any) {
    toast.error(error?.message || '短信发送失败');
    reload();
  } finally {
    smsSending.value = false;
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
            v-model="receiverKeyword"
            placeholder="按接收方邮箱或手机号搜索"
            class="w-60 pl-8"
            @keyup.enter="
              page = 1;
              reload();
            "
          />
        </div>
        <Select v-model="channelFilter">
          <SelectTrigger class="w-28">
            <SelectValue placeholder="渠道" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="0">全部渠道</SelectItem>
            <SelectItem value="1">站内信</SelectItem>
            <SelectItem value="2">邮件</SelectItem>
            <SelectItem value="3">短信</SelectItem>
          </SelectContent>
        </Select>
        <Select v-model="statusFilter">
          <SelectTrigger class="w-28">
            <SelectValue placeholder="状态" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="0">全部状态</SelectItem>
            <SelectItem value="1">待发送</SelectItem>
            <SelectItem value="2">发送中</SelectItem>
            <SelectItem value="3">发送成功</SelectItem>
            <SelectItem value="4">发送失败</SelectItem>
          </SelectContent>
        </Select>
        <Button type="button" variant="outline" size="sm" :disabled="loading" @click="reload">
          <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
          查询
        </Button>
      </div>

      <div class="flex items-center gap-2">
        <Button variant="outline" size="sm" @click="emailDialogOpen = true">
          <Mail class="mr-1.5 h-4 w-4" />
          测试邮件
        </Button>
        <Button variant="outline" size="sm" @click="smsDialogOpen = true">
          <MessageSquareText class="mr-1.5 h-4 w-4" />
          测试短信
        </Button>
      </div>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[1040px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 min-w-[200px] pl-4 font-medium">接收方</TableHead>
              <TableHead class="h-10 w-[90px] font-medium">渠道</TableHead>
              <TableHead class="h-10 min-w-[140px] font-medium">模板编码</TableHead>
              <TableHead class="h-10 min-w-[200px] font-medium">主题 / 内容</TableHead>
              <TableHead class="h-10 w-[100px] font-medium">状态</TableHead>
              <TableHead class="h-10 w-[80px] font-medium">重试</TableHead>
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
            <TableRow v-else-if="logs.length === 0">
              <TableCell colspan="8" class="h-32 text-center text-sm text-muted-foreground">
                暂无发送记录
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="item in logs"
                :key="String(item.id)"
                class="h-12 border-b border-border/50 hover:bg-muted/30"
              >
                <TableCell class="pl-4 font-mono text-xs">
                  <div class="max-w-[220px] truncate">{{ item.receiver }}</div>
                </TableCell>
                <TableCell>
                  <Badge variant="secondary" class="text-xs">
                    {{ CHANNEL_LABELS[item.channel] || item.channel }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <code v-if="item.template_code" class="rounded bg-muted px-1.5 py-0.5 text-xs">
                    {{ item.template_code }}
                  </code>
                  <span v-else class="text-xs text-muted-foreground">-</span>
                </TableCell>
                <TableCell>
                  <div class="max-w-[260px] truncate text-xs text-muted-foreground">
                    {{ item.subject || item.content || '-' }}
                  </div>
                </TableCell>
                <TableCell>
                  <Badge :variant="STATUS_META[item.status]?.variant || 'outline'">
                    {{ STATUS_META[item.status]?.label || item.status }}
                  </Badge>
                </TableCell>
                <TableCell class="text-xs text-muted-foreground">{{ item.retry_count || 0 }}</TableCell>
                <TableCell class="text-xs text-muted-foreground">
                  {{ formatDate(item.created_at) }}
                </TableCell>
                <TableCell class="pr-4 text-right">
                  <Button variant="ghost" size="sm" @click="handleOpenDetail(item)">
                    <Eye class="mr-1 h-3.5 w-3.5" />
                    详情
                  </Button>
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
                <SelectItem v-for="size in [15, 30, 50]" :key="size" :value="String(size)">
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

    <!-- 日志详情弹窗 -->
    <Dialog v-model:open="detailOpen">
      <DialogContent class="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>发送记录详情</DialogTitle>
          <DialogDescription>记录 ID：{{ detailRecord?.id }}</DialogDescription>
        </DialogHeader>
        <div v-if="detailRecord" class="space-y-3 py-2 text-sm">
          <div class="grid grid-cols-2 gap-3 text-xs">
            <div><span class="text-muted-foreground">渠道：</span>{{ CHANNEL_LABELS[detailRecord.channel] || detailRecord.channel }}</div>
            <div><span class="text-muted-foreground">状态：</span>{{ STATUS_META[detailRecord.status]?.label || detailRecord.status }}</div>
            <div><span class="text-muted-foreground">服务商：</span>{{ detailRecord.provider || '-' }}</div>
            <div><span class="text-muted-foreground">外部消息 ID：</span>{{ detailRecord.provider_message_id || '-' }}</div>
            <div><span class="text-muted-foreground">发送时间：</span>{{ formatDate(detailRecord.sent_at) }}</div>
            <div><span class="text-muted-foreground">送达时间：</span>{{ formatDate(detailRecord.delivered_at) }}</div>
          </div>
          <div class="space-y-1">
            <Label class="text-xs text-muted-foreground">接收方</Label>
            <div class="rounded bg-muted/50 p-2 font-mono text-xs break-all">
              {{ detailRecord.receiver }}
            </div>
          </div>
          <div v-if="detailRecord.subject" class="space-y-1">
            <Label class="text-xs text-muted-foreground">主题</Label>
            <div class="rounded bg-muted/50 p-2 text-xs">{{ detailRecord.subject }}</div>
          </div>
          <div class="space-y-1">
            <Label class="text-xs text-muted-foreground">内容</Label>
            <pre class="max-h-40 overflow-auto whitespace-pre-wrap break-words rounded bg-muted/50 p-2 font-sans text-xs">{{ detailRecord.content || '-' }}</pre>
          </div>
          <div v-if="detailRecord.error_message" class="space-y-1">
            <Label class="text-xs text-destructive">错误信息</Label>
            <div class="rounded border border-destructive/30 bg-destructive/5 p-2 font-mono text-xs text-destructive break-all">
              {{ detailRecord.error_message }}
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" @click="detailOpen = false">关闭</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 测试邮件弹窗 -->
    <Dialog v-model:open="emailDialogOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>发送测试邮件</DialogTitle>
          <DialogDescription>提交后将异步入队执行并在发送记录表中追踪状态。</DialogDescription>
        </DialogHeader>
        <div class="space-y-3 py-2">
          <div class="flex gap-2">
            <Button
              type="button"
              size="sm"
              :variant="emailForm.mode === 'plain' ? 'default' : 'outline'"
              @click="emailForm.mode = 'plain'"
            >
              普通邮件
            </Button>
            <Button
              type="button"
              size="sm"
              :variant="emailForm.mode === 'template' ? 'default' : 'outline'"
              @click="emailForm.mode = 'template'"
            >
              模板邮件
            </Button>
          </div>
          <div class="space-y-1.5">
            <Label>收件人邮箱（多个用逗号分隔）*</Label>
            <Input v-model="emailForm.to" placeholder="user@example.com" />
          </div>
          <template v-if="emailForm.mode === 'plain'">
            <div class="space-y-1.5">
              <Label>邮件主题 *</Label>
              <Input v-model="emailForm.subject" placeholder="测试邮件主题" />
            </div>
            <div class="space-y-1.5">
              <Label>邮件正文 *</Label>
              <Textarea v-model="emailForm.content" rows="4" placeholder="请输入测试内容" />
            </div>
          </template>
          <template v-else>
            <div class="space-y-1.5">
              <Label>模板编码 *</Label>
              <Input v-model="emailForm.template_code" placeholder="例如：email_verify_code" class="font-mono" />
            </div>
            <div class="space-y-1.5">
              <Label>模板变量 JSON</Label>
              <Textarea v-model="emailForm.variables" rows="3" class="font-mono text-xs" />
            </div>
          </template>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" @click="emailDialogOpen = false">取消</Button>
          <Button type="button" :disabled="emailSending" @click="handleSendTestEmail">
            {{ emailSending ? '发送中...' : '发送' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 测试短信弹窗 -->
    <Dialog v-model:open="smsDialogOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>发送测试短信</DialogTitle>
          <DialogDescription>阿里云 SMS 仅支持模板短信，请优先选择模板模式。</DialogDescription>
        </DialogHeader>
        <div class="space-y-3 py-2">
          <div class="flex gap-2">
            <Button
              type="button"
              size="sm"
              :variant="smsForm.mode === 'template' ? 'default' : 'outline'"
              @click="smsForm.mode = 'template'"
            >
              模板短信
            </Button>
            <Button
              type="button"
              size="sm"
              :variant="smsForm.mode === 'plain' ? 'default' : 'outline'"
              @click="smsForm.mode = 'plain'"
            >
              普通短信
            </Button>
          </div>
          <div class="space-y-1.5">
            <Label>手机号（多个用逗号分隔）*</Label>
            <Input v-model="smsForm.phones" placeholder="13800138000" />
          </div>
          <div class="space-y-1.5">
            <Label>短信签名（可选）</Label>
            <Input v-model="smsForm.sign_name" placeholder="留空使用默认签名" />
          </div>
          <template v-if="smsForm.mode === 'template'">
            <div class="space-y-1.5">
              <Label>短信模板编码 *</Label>
              <Input v-model="smsForm.template_code" placeholder="例如：SMS_123456789" class="font-mono" />
            </div>
            <div class="space-y-1.5">
              <Label>模板参数 JSON</Label>
              <Textarea v-model="smsForm.template_params" rows="3" class="font-mono text-xs" />
            </div>
          </template>
          <template v-else>
            <div class="space-y-1.5">
              <Label>短信正文 *</Label>
              <Textarea v-model="smsForm.content" rows="3" placeholder="请输入短信内容" />
            </div>
          </template>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" @click="smsDialogOpen = false">取消</Button>
          <Button type="button" :disabled="smsSending" @click="handleSendTestSms">
            {{ smsSending ? '发送中...' : '发送' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
