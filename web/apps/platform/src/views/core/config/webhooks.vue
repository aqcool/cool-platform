<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  ChevronDown,
  ChevronRight,
  Copy,
  Pencil,
  Plus,
  RefreshCw,
  Send,
  Trash2,
  Webhook,
} from 'lucide-vue-next';
import {
  createWebhook,
  deleteWebhook,
  listWebhookDeliveries,
  listWebhooks,
  replayWebhookDelivery,
  testWebhook,
  updateWebhook,
} from '@cool/api/polaris/v1/webhook';
import type {
  WebhookConfig,
  WebhookDeliveryRecord,
} from '@cool/api/types/polaris/v1/webhook';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Badge } from '@cool/ui/components/ui/badge';
import { Switch } from '@cool/ui/components/ui/switch';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';

const EVENT_GROUPS = [
  {
    label: '账号生命周期',
    events: [
      { value: 'account.created', label: '账号创建' },
      { value: 'account.updated', label: '账号更新' },
      { value: 'account.disabled', label: '账号禁用' },
      { value: 'account.deleted', label: '账号注销' },
    ],
  },
  {
    label: '认证与安全',
    events: [
      { value: 'auth.login', label: '用户登录' },
      { value: 'auth.impersonate', label: '管理员模拟登录' },
      { value: 'auth.mfa_reset', label: 'MFA 重置' },
      { value: 'certificate.rotated', label: '签名密钥轮换' },
    ],
  },
  {
    label: '组织与权限',
    events: [
      { value: 'invitation.created', label: '创建成员邀请' },
      { value: 'invitation.accepted', label: '成员接受邀请' },
      { value: 'role.assigned', label: '角色分配变更' },
      { value: 'group.member_changed', label: '组织成员变更' },
    ],
  },
];

const confirm = useConfirm();
const loading = ref(false);
const items = ref<WebhookConfig[]>([]);
const modalOpen = ref(false);
const editingId = ref<string | null>(null);
const submitting = ref(false);
const createdSecret = ref('');

const deliveriesOpen = ref(false);
const deliveriesLoading = ref(false);
const activeWebhookName = ref('');
const deliveries = ref<WebhookDeliveryRecord[]>([]);
const expandedDeliveryId = ref<string | null>(null);

const form = reactive({
  name: '',
  url: '',
  allEvents: false,
  events: ['account.created', 'account.disabled', 'auth.impersonate'] as string[],
});

async function loadData() {
  loading.value = true;
  try {
    const resp = await listWebhooks();
    items.value = resp.items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载 Webhook 列表失败');
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  editingId.value = null;
  form.name = '';
  form.url = '';
  form.allEvents = false;
  form.events = ['account.created', 'account.disabled', 'auth.impersonate'];
  createdSecret.value = '';
  modalOpen.value = true;
}

function openEdit(wh: WebhookConfig) {
  editingId.value = wh.id;
  form.name = wh.name;
  form.url = wh.url;
  const evs = wh.events || [];
  form.allEvents = evs.includes('*');
  form.events = evs.filter((e) => e !== '*');
  createdSecret.value = '';
  modalOpen.value = true;
}

function toggleEvent(ev: string) {
  if (form.allEvents) return;
  const idx = form.events.indexOf(ev);
  if (idx >= 0) {
    form.events.splice(idx, 1);
  } else {
    form.events.push(ev);
  }
}

async function handleSubmit() {
  if (!form.name.trim() || !form.url.trim()) {
    toast.error('请填写名称和回调地址');
    return;
  }
  const selectedEvents = form.allEvents ? ['*'] : [...form.events];
  if (selectedEvents.length === 0) {
    toast.error('请至少选择一个订阅事件');
    return;
  }
  submitting.value = true;
  try {
    if (editingId.value) {
      await updateWebhook(editingId.value, {
        name: form.name.trim(),
        url: form.url.trim(),
        events: selectedEvents,
        update_events: true,
      });
      toast.success('Webhook 订阅已更新');
      modalOpen.value = false;
    } else {
      const resp = await createWebhook({
        name: form.name.trim(),
        url: form.url.trim(),
        events: selectedEvents,
      });
      createdSecret.value = resp.signing_secret || '';
      toast.success('Webhook 订阅已创建');
      if (!createdSecret.value) {
        modalOpen.value = false;
      }
    }
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || (editingId.value ? '更新失败' : '创建失败'));
  } finally {
    submitting.value = false;
  }
}

async function handleToggleStatus(wh: WebhookConfig, enabled: boolean) {
  try {
    await updateWebhook(wh.id, {
      name: wh.name,
      url: wh.url,
      status: enabled ? 1 : 0,
    });
    wh.status = enabled ? 1 : 0;
    toast.success(enabled ? `已启用 ${wh.name}` : `已禁用 ${wh.name}`);
  } catch (err: any) {
    toast.error(err?.message || '状态更新失败');
  }
}

async function handleTest(wh: WebhookConfig) {
  try {
    const rec = await testWebhook(wh.id);
    if (rec.status === 'success') {
      toast.success(`测试投递成功 (HTTP ${rec.http_status})`);
    } else {
      toast.error(`测试投递失败 (HTTP ${rec.http_status || '网络错误'})`);
    }
  } catch (err: any) {
    toast.error(err?.message || '测试失败');
  }
}

async function openDeliveries(wh: WebhookConfig) {
  activeWebhookName.value = wh.name;
  expandedDeliveryId.value = null;
  deliveriesOpen.value = true;
  deliveriesLoading.value = true;
  try {
    const resp = await listWebhookDeliveries(wh.id, { page: 1, page_size: 30 });
    deliveries.value = resp.items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载投递日志失败');
  } finally {
    deliveriesLoading.value = false;
  }
}

async function handleReplay(rec: WebhookDeliveryRecord) {
  try {
    const updated = await replayWebhookDelivery(rec.id);
    toast.success(`重放完成，状态: ${updated.status} (HTTP ${updated.http_status})`);
    const idx = deliveries.value.findIndex((d) => d.id === rec.id);
    if (idx >= 0) deliveries.value[idx] = updated;
  } catch (err: any) {
    toast.error(err?.message || '重放失败');
  }
}

async function handleDelete(wh: WebhookConfig) {
  const ok = await confirm.show({
    title: '删除 Webhook 订阅',
    content: `确定要删除「${wh.name}」吗？删除后将停止向该端点推送事件。`,
    confirmText: '确认删除',
    confirmVariant: 'destructive',
  });
  if (!ok) return;
  try {
    await deleteWebhook(wh.id);
    toast.success(`已删除 ${wh.name}`);
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '删除失败');
  }
}

function formatJson(raw?: string) {
  if (!raw) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

async function copySecret() {
  try {
    await navigator.clipboard.writeText(createdSecret.value);
    toast.success('签名密钥已复制');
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
        <h2 class="text-base font-semibold text-foreground">Webhook 事件订阅</h2>
        <p class="mt-1 text-xs text-muted-foreground">
          将账号变更与安全事件实时推送至外部系统，支持签名校验与失败重放。
        </p>
      </div>
      <Button size="sm" @click="openCreate">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        新增订阅
      </Button>
    </div>

    <div v-if="loading" class="space-y-3">
      <Skeleton v-for="i in 3" :key="i" class="h-24 w-full rounded-xl" />
    </div>

    <div v-else-if="items.length > 0" class="space-y-3">
      <div
        v-for="wh in items"
        :key="wh.id"
        class="rounded-xl border border-border bg-card p-4 space-y-2.5"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span class="text-sm font-medium text-foreground">{{ wh.name }}</span>
            <Badge :variant="wh.status === 1 ? 'default' : 'secondary'">
              {{ wh.status === 1 ? '已启用' : '已禁用' }}
            </Badge>
          </div>
          <div class="flex flex-wrap items-center gap-1.5">
            <Switch
              :model-value="wh.status === 1"
              @update:model-value="(v) => handleToggleStatus(wh, Boolean(v))"
            />
            <Button size="sm" variant="outline" class="h-8 text-xs" @click="handleTest(wh)">
              <Send class="mr-1 h-3.5 w-3.5" />
              测试
            </Button>
            <Button size="sm" variant="outline" class="h-8 text-xs" @click="openDeliveries(wh)">
              投递日志
            </Button>
            <Button size="sm" variant="ghost" class="h-8" @click="openEdit(wh)">
              <Pencil class="h-4 w-4" />
            </Button>
            <Button size="sm" variant="ghost" class="h-8 text-destructive" @click="handleDelete(wh)">
              <Trash2 class="h-4 w-4" />
            </Button>
          </div>
        </div>
        <div class="font-mono text-xs text-muted-foreground break-all">{{ wh.url }}</div>
        <div v-if="wh.events?.length" class="flex flex-wrap gap-1.5">
          <Badge v-for="ev in wh.events" :key="ev" variant="outline" class="font-mono text-[11px]">
            {{ ev === '*' ? '全部事件 (*)' : ev }}
          </Badge>
        </div>
      </div>
    </div>

    <Empty v-else class="rounded-xl border border-dashed border-border py-10">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <Webhook class="h-5 w-5" />
        </EmptyMedia>
        <EmptyTitle>暂无 Webhook 订阅</EmptyTitle>
        <EmptyDescription>
          新增订阅后，账号变更与安全事件将携带签名实时推送到目标 URL。
        </EmptyDescription>
      </EmptyHeader>
    </Empty>

    <Dialog :open="modalOpen" @update:open="modalOpen = $event">
      <DialogContent class="sm:max-w-[520px]">
        <DialogHeader>
          <DialogTitle>{{ editingId ? '编辑 Webhook 订阅' : '新增 Webhook 订阅' }}</DialogTitle>
        </DialogHeader>
        <div v-if="createdSecret" class="space-y-3 py-2">
          <p class="text-xs text-muted-foreground">
            签名密钥仅展示一次，请妥善保存用于校验请求头 <code class="font-mono">X-Polaris-Signature-256</code>：
          </p>
          <div class="flex items-center gap-2">
            <Input :model-value="createdSecret" readonly class="font-mono text-xs" />
            <Button size="sm" @click="copySecret">
              <Copy class="mr-1 h-3.5 w-3.5" />
              复制
            </Button>
          </div>
        </div>
        <div v-else class="space-y-4 py-2">
          <div class="space-y-1.5">
            <Label>名称</Label>
            <Input v-model="form.name" placeholder="业务系统同步" />
          </div>
          <div class="space-y-1.5">
            <Label>回调 URL</Label>
            <Input v-model="form.url" placeholder="https://api.example.com/webhooks/polaris" class="font-mono text-xs" />
          </div>
          <div class="space-y-2.5">
            <div class="flex items-center justify-between">
              <Label>订阅事件</Label>
              <label class="flex cursor-pointer items-center gap-2 text-xs text-muted-foreground">
                <Switch
                  :model-value="form.allEvents"
                  @update:model-value="(v) => (form.allEvents = Boolean(v))"
                />
                订阅全部事件 (*)
              </label>
            </div>
            <div
              class="max-h-56 space-y-3 overflow-y-auto rounded-lg border border-border bg-muted/20 p-3"
              :class="{ 'pointer-events-none opacity-50': form.allEvents }"
            >
              <div v-for="group in EVENT_GROUPS" :key="group.label" class="space-y-1.5">
                <div class="text-[11px] font-medium text-muted-foreground">{{ group.label }}</div>
                <div class="grid grid-cols-2 gap-1.5">
                  <button
                    v-for="ev in group.events"
                    :key="ev.value"
                    type="button"
                    class="flex items-center justify-between rounded-md border px-2.5 py-1.5 text-left text-xs transition-colors"
                    :class="
                      form.events.includes(ev.value)
                        ? 'border-primary bg-primary/10 text-foreground'
                        : 'border-border bg-background text-muted-foreground hover:text-foreground'
                    "
                    @click="toggleEvent(ev.value)"
                  >
                    <span class="truncate">{{ ev.label }}</span>
                    <code class="ml-1 shrink-0 font-mono text-[10px] opacity-75">{{ ev.value }}</code>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="modalOpen = false">关闭</Button>
          <Button v-if="!createdSecret" :disabled="submitting" @click="handleSubmit">
            {{ editingId ? '保存修改' : '创建' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Dialog :open="deliveriesOpen" @update:open="deliveriesOpen = $event">
      <DialogContent class="sm:max-w-[680px]">
        <DialogHeader>
          <DialogTitle>投递日志 - {{ activeWebhookName }}</DialogTitle>
        </DialogHeader>
        <div class="max-h-[460px] space-y-2 overflow-y-auto py-2">
          <div v-if="deliveriesLoading" class="space-y-2">
            <Skeleton v-for="i in 3" :key="i" class="h-14 w-full rounded-lg" />
          </div>
          <div
            v-for="rec in deliveries"
            v-else
            :key="rec.id"
            class="rounded-lg border border-border text-xs"
          >
            <div class="flex items-center justify-between gap-3 p-3">
              <button
                type="button"
                class="flex min-w-0 flex-1 items-center gap-2 text-left"
                @click="expandedDeliveryId = expandedDeliveryId === rec.id ? null : rec.id"
              >
                <ChevronDown v-if="expandedDeliveryId === rec.id" class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                <ChevronRight v-else class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                <code class="font-mono font-medium">{{ rec.event_type }}</code>
                <Badge :variant="rec.status === 'success' ? 'default' : 'destructive'">
                  {{ rec.status }} ({{ rec.http_status || 0 }})
                </Badge>
                <span class="text-muted-foreground">尝试 {{ rec.attempt_count }} 次</span>
                <span v-if="rec.created_at" class="ml-auto text-[11px] text-muted-foreground">
                  {{ new Date(rec.created_at).toLocaleString() }}
                </span>
              </button>
              <Button size="sm" variant="outline" class="h-7 shrink-0 text-xs" @click="handleReplay(rec)">
                <RefreshCw class="mr-1 h-3 w-3" />
                重放
              </Button>
            </div>
            <div v-if="expandedDeliveryId === rec.id" class="space-y-2 border-t border-border bg-muted/30 p-3">
              <div>
                <div class="mb-1 text-[11px] font-medium text-muted-foreground">Request Payload</div>
                <pre class="max-h-40 overflow-auto rounded-md bg-background p-2 font-mono text-[11px] text-foreground">{{ formatJson(rec.payload) || '(空)' }}</pre>
              </div>
              <div>
                <div class="mb-1 text-[11px] font-medium text-muted-foreground">Response Body</div>
                <pre class="max-h-32 overflow-auto rounded-md bg-background p-2 font-mono text-[11px] text-muted-foreground">{{ rec.response_body || '(空)' }}</pre>
              </div>
            </div>
          </div>
          <div v-if="!deliveriesLoading && deliveries.length === 0" class="py-8 text-center text-xs text-muted-foreground">
            暂无投递记录
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
