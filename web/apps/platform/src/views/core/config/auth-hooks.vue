<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Pencil, Play, Plus, Trash2, Workflow } from 'lucide-vue-next';
import {
  createAuthHook,
  deleteAuthHook,
  listAuthHooks,
  testAuthHook,
  updateAuthHook,
} from '@cool/api/polaris/v1/auth-hook';
import type { AuthHookConfig } from '@cool/api/types/polaris/v1/hook';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Badge } from '@cool/ui/components/ui/badge';
import { Switch } from '@cool/ui/components/ui/switch';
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
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';

const confirm = useConfirm();
const loading = ref(false);
const items = ref<AuthHookConfig[]>([]);
const open = ref(false);
const editingId = ref<string | null>(null);
const submitting = ref(false);

const triggerLabels: Record<string, string> = {
  pre_login: '登录前 (pre_login)',
  pre_register: '注册前 (pre_register)',
  pre_token_issue: '签发令牌前 (pre_token_issue)',
};

const form = reactive({
  name: '',
  trigger: 'pre_login',
  url: '',
  fail_policy: 'open',
  timeout_ms: 2000,
});

async function loadData() {
  loading.value = true;
  try {
    const resp = await listAuthHooks();
    items.value = resp.items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载登录管道 Hook 失败');
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  editingId.value = null;
  form.name = '';
  form.trigger = 'pre_login';
  form.url = '';
  form.fail_policy = 'open';
  form.timeout_ms = 2000;
  open.value = true;
}

function openEdit(item: AuthHookConfig) {
  editingId.value = item.id;
  form.name = item.name;
  form.trigger = item.trigger;
  form.url = item.url;
  form.fail_policy = item.fail_policy || 'open';
  form.timeout_ms = item.timeout_ms || 2000;
  open.value = true;
}

async function handleSubmit() {
  if (!form.name.trim() || !form.url.trim()) {
    toast.error('请填写名称与回调 URL');
    return;
  }
  submitting.value = true;
  try {
    if (editingId.value) {
      await updateAuthHook(editingId.value, {
        name: form.name.trim(),
        url: form.url.trim(),
        fail_policy: form.fail_policy,
        timeout_ms: Number(form.timeout_ms) || 2000,
      });
      toast.success('登录管道 Hook 已更新');
    } else {
      await createAuthHook({
        name: form.name.trim(),
        trigger: form.trigger,
        url: form.url.trim(),
        fail_policy: form.fail_policy,
        timeout_ms: Number(form.timeout_ms) || 2000,
      });
      toast.success('登录管道 Hook 已创建');
    }
    open.value = false;
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || (editingId.value ? '更新失败' : '创建失败'));
  } finally {
    submitting.value = false;
  }
}

async function handleToggleStatus(item: AuthHookConfig, enabled: boolean) {
  try {
    await updateAuthHook(item.id, {
      name: item.name,
      url: item.url,
      status: enabled ? 1 : 0,
    });
    item.status = enabled ? 1 : 0;
    toast.success(enabled ? `已启用 ${item.name}` : `已停用 ${item.name}`);
  } catch (err: any) {
    toast.error(err?.message || '状态更新失败');
  }
}

async function handleTest(item: AuthHookConfig) {
  try {
    const resp = await testAuthHook(item.id);
    toast.success(`测试完成：${resp.allowed ? '放行' : '拦截'} (HTTP ${resp.http_status || 0}, ${resp.latency_ms}ms)`);
  } catch (err: any) {
    toast.error(err?.message || '测试失败');
  }
}

async function handleDelete(item: AuthHookConfig) {
  const ok = await confirm.show({
    title: '删除登录管道 Hook',
    content: `确定要删除「${item.name}」吗？删除后该外部准入/风控校验将立即停止生效。`,
    confirmText: '确认删除',
    confirmVariant: 'destructive',
  });
  if (!ok) return;
  try {
    await deleteAuthHook(item.id);
    toast.success(`已删除 ${item.name}`);
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '删除失败');
  }
}

onMounted(loadData);
</script>

<template>
  <div class="mx-auto max-w-4xl space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h2 class="text-base font-semibold text-foreground">登录管道同步 Hook</h2>
        <p class="mt-1 text-xs text-muted-foreground">
          在注册、登录及签发令牌前调用外部接口，实现风控拦截或准入校验。
        </p>
      </div>
      <Button size="sm" @click="openCreate">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        新增 Hook
      </Button>
    </div>

    <div v-if="loading" class="space-y-3">
      <Skeleton v-for="i in 2" :key="i" class="h-20 w-full rounded-xl" />
    </div>

    <div v-else-if="items.length > 0" class="space-y-2.5">
      <div
        v-for="item in items"
        :key="item.id"
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-3.5"
      >
        <div class="min-w-0 flex-1 space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-medium text-foreground">{{ item.name }}</span>
            <Badge variant="outline" class="font-mono text-[11px]">{{ triggerLabels[item.trigger] || item.trigger }}</Badge>
            <Badge variant="secondary">fail-{{ item.fail_policy }}</Badge>
            <Badge variant="outline" class="text-[11px]">{{ item.timeout_ms || 2000 }}ms</Badge>
          </div>
          <div class="truncate font-mono text-xs text-muted-foreground">{{ item.url }}</div>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          <Switch
            :model-value="item.status === 1"
            @update:model-value="(v) => handleToggleStatus(item, Boolean(v))"
          />
          <Button size="sm" variant="outline" class="h-8 text-xs" @click="handleTest(item)">
            <Play class="mr-1 h-3.5 w-3.5" />
            测试
          </Button>
          <Button size="sm" variant="ghost" class="h-8" @click="openEdit(item)">
            <Pencil class="h-4 w-4" />
          </Button>
          <Button size="sm" variant="ghost" class="h-8 text-destructive" @click="handleDelete(item)">
            <Trash2 class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>

    <Empty v-else class="rounded-xl border border-dashed border-border py-10">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <Workflow class="h-5 w-5" />
        </EmptyMedia>
        <EmptyTitle>暂未配置登录管道 Hook</EmptyTitle>
        <EmptyDescription>
          可通过同步 HTTP Hook 在认证关键节点引入企业自定义风控或准入规则。
        </EmptyDescription>
      </EmptyHeader>
    </Empty>

    <Dialog :open="open" @update:open="open = $event">
      <DialogContent class="sm:max-w-[460px]">
        <DialogHeader>
          <DialogTitle>{{ editingId ? '编辑登录管道 Hook' : '新增登录管道 Hook' }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-4 py-2">
          <div class="space-y-1.5">
            <Label>名称</Label>
            <Input v-model="form.name" placeholder="外部风控引擎" />
          </div>
          <div class="space-y-1.5">
            <Label>触发点</Label>
            <Select v-model="form.trigger" :disabled="Boolean(editingId)">
              <SelectTrigger>
                <SelectValue placeholder="选择触发点" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="pre_login">pre_login（登录前）</SelectItem>
                <SelectItem value="pre_register">pre_register（注册前）</SelectItem>
                <SelectItem value="pre_token_issue">pre_token_issue（签发令牌前）</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="space-y-1.5">
            <Label>回调 URL</Label>
            <Input v-model="form.url" placeholder="https://risk.corp.com/hooks/polaris" class="font-mono text-xs" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label>故障策略</Label>
              <Select v-model="form.fail_policy">
                <SelectTrigger>
                  <SelectValue placeholder="选择策略" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="open">fail-open（放行）</SelectItem>
                  <SelectItem value="closed">fail-closed（拒绝）</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="space-y-1.5">
              <Label>超时时间 (ms)</Label>
              <Input v-model.number="form.timeout_ms" type="number" min="200" max="10000" />
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="open = false">取消</Button>
          <Button :disabled="submitting" @click="handleSubmit">
            {{ editingId ? '保存修改' : '创建' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
