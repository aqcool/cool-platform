<script lang="ts" setup>
import { computed, onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { BellRing, Check, Megaphone, Search, Send, Users } from 'lucide-vue-next';
import { listAccounts } from '@/api/core/v1/account';
import type { Account } from '@/api/types/core/v1/account';
import {
  createBroadcastNotification,
  createNotification,
} from '@/api/message/v1/notification';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';

interface SentRecord {
  id: string;
  mode: 'single' | 'broadcast';
  title: string;
  receiverCount: number;
  sentAt: string;
}

const mode = ref<'single' | 'broadcast'>('broadcast');
const loadingAccounts = ref(false);
const submitting = ref(false);
const accounts = ref<Account[]>([]);
const accountKeyword = ref('');
const selectedUserIds = ref<string[]>([]);
const recentRecords = ref<SentRecord[]>([]);

const form = reactive({
  type: '1',
  priority: '1',
  title: '',
  content: '',
  link: '',
});

const filteredAccounts = computed(() => {
  const q = accountKeyword.value.trim().toLowerCase();
  if (!q) return accounts.value;
  return accounts.value.filter(
    (acc) =>
      acc.username?.toLowerCase().includes(q) ||
      acc.real_name?.toLowerCase().includes(q) ||
      acc.email?.toLowerCase().includes(q)
  );
});

function isSelected(id: string) {
  return selectedUserIds.value.includes(id);
}

function toggleSelectUser(id: string) {
  if (mode.value === 'single') {
    selectedUserIds.value = isSelected(id) ? [] : [id];
    return;
  }
  if (isSelected(id)) {
    selectedUserIds.value = selectedUserIds.value.filter((item) => item !== id);
  } else {
    selectedUserIds.value = [...selectedUserIds.value, id];
  }
}

function selectAllFiltered() {
  mode.value = 'broadcast';
  const merged = new Set(selectedUserIds.value);
  for (const acc of filteredAccounts.value) {
    merged.add(String(acc.id));
  }
  selectedUserIds.value = Array.from(merged);
}

function clearSelection() {
  selectedUserIds.value = [];
}

async function loadAccounts() {
  loadingAccounts.value = true;
  try {
    const res = await listAccounts({ page: 1, page_size: 200 });
    accounts.value = res.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载用户列表失败');
  } finally {
    loadingAccounts.value = false;
  }
}

async function handlePublish() {
  if (selectedUserIds.value.length === 0) {
    toast.error('请至少选择一名接收用户');
    return;
  }
  if (!form.title.trim() || !form.content.trim()) {
    toast.error('请填写通知标题和正文内容');
    return;
  }

  const dataJson = form.link.trim() ? JSON.stringify({ link: form.link.trim() }) : '';
  submitting.value = true;
  try {
    if (mode.value === 'single' || selectedUserIds.value.length === 1) {
      await createNotification({
        receiver_id: selectedUserIds.value[0],
        type: Number(form.type),
        priority: Number(form.priority),
        title: form.title.trim(),
        content: form.content.trim(),
        data: dataJson,
      });
    } else {
      await createBroadcastNotification({
        receiver_ids: selectedUserIds.value,
        type: Number(form.type),
        priority: Number(form.priority),
        title: form.title.trim(),
        content: form.content.trim(),
        data: dataJson,
      });
    }

    recentRecords.value.unshift({
      id: `${Date.now()}`,
      mode: selectedUserIds.value.length > 1 ? 'broadcast' : 'single',
      title: form.title.trim(),
      receiverCount: selectedUserIds.value.length,
      sentAt: new Date().toLocaleTimeString(),
    });
    toast.success(`已向 ${selectedUserIds.value.length} 位用户发送通知`);
    form.title = '';
    form.content = '';
    form.link = '';
  } catch (error: any) {
    toast.error(error?.message || '发送通知失败');
  } finally {
    submitting.value = false;
  }
}

onMounted(() => {
  loadAccounts();
});
</script>

<template>
  <div class="grid h-full grid-cols-1 gap-4 overflow-auto lg:grid-cols-12">
    <!-- 左侧发布表单 -->
    <div class="space-y-4 lg:col-span-7">
      <Card>
        <CardHeader>
          <CardTitle class="flex items-center gap-2 text-base">
            <Megaphone class="h-4 w-4 text-primary" />
            发布站内通知
          </CardTitle>
          <CardDescription>
            向当前租户内的单个用户或批量成员发送系统公告、业务提醒或安全告警。
          </CardDescription>
        </CardHeader>
        <CardContent class="space-y-4">
          <div class="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              size="sm"
              :variant="mode === 'broadcast' ? 'default' : 'outline'"
              @click="mode = 'broadcast'"
            >
              <Users class="mr-1.5 h-3.5 w-3.5" />
              批量广播
            </Button>
            <Button
              type="button"
              size="sm"
              :variant="mode === 'single' ? 'default' : 'outline'"
              @click="
                mode = 'single';
                selectedUserIds = selectedUserIds.slice(0, 1);
              "
            >
              <BellRing class="mr-1.5 h-3.5 w-3.5" />
              单人定向
            </Button>
            <Badge variant="secondary" class="ml-auto">
              已选 {{ selectedUserIds.length }} 位接收人
            </Badge>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-1.5">
              <Label>通知类型</Label>
              <Select v-model="form.type">
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="1">系统通知</SelectItem>
                  <SelectItem value="2">用户消息</SelectItem>
                  <SelectItem value="3">安全告警</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="space-y-1.5">
              <Label>优先级</Label>
              <Select v-model="form.priority">
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="1">普通</SelectItem>
                  <SelectItem value="2">重要</SelectItem>
                  <SelectItem value="3">紧急</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <div class="space-y-1.5">
            <Label for="notify-title">通知标题 *</Label>
            <Input
              id="notify-title"
              v-model="form.title"
              placeholder="例如：系统例行维护公告"
            />
          </div>

          <div class="space-y-1.5">
            <Label for="notify-content">通知正文 *</Label>
            <Textarea
              id="notify-content"
              v-model="form.content"
              rows="5"
              placeholder="请输入详细的通知内容..."
            />
          </div>

          <div class="space-y-1.5">
            <Label for="notify-link">业务跳转链接（可选）</Label>
            <Input
              id="notify-link"
              v-model="form.link"
              placeholder="站内路径（如 /dashboard/workplace）或外部 URL"
            />
          </div>

          <div class="flex justify-end">
            <Button type="button" :disabled="submitting" @click="handlePublish">
              <Send class="mr-1.5 h-4 w-4" />
              {{ submitting ? '发送中...' : '立即发送' }}
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card v-if="recentRecords.length > 0">
        <CardHeader class="pb-2">
          <CardTitle class="text-sm">本次发送记录</CardTitle>
        </CardHeader>
        <CardContent class="space-y-2">
          <div
            v-for="item in recentRecords"
            :key="item.id"
            class="flex items-center justify-between rounded-md border px-3 py-2 text-xs"
          >
            <div class="flex items-center gap-2">
              <Badge variant="outline">{{ item.mode === 'broadcast' ? '广播' : '定向' }}</Badge>
              <span class="font-medium">{{ item.title }}</span>
            </div>
            <span class="text-muted-foreground">
              {{ item.receiverCount }} 人 · {{ item.sentAt }}
            </span>
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- 右侧接收人选择器 -->
    <div class="lg:col-span-5">
      <Card class="flex h-full flex-col">
        <CardHeader class="pb-3">
          <div class="flex items-center justify-between gap-2">
            <CardTitle class="text-base">选择接收人</CardTitle>
            <div class="flex items-center gap-1.5">
              <Button type="button" variant="outline" size="sm" @click="selectAllFiltered">
                全选
              </Button>
              <Button type="button" variant="ghost" size="sm" @click="clearSelection">
                清空
              </Button>
            </div>
          </div>
          <div class="relative pt-2">
            <Search
              class="absolute left-2.5 top-[calc(50%+4px)] h-4 w-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="accountKeyword"
              placeholder="搜索用户名、姓名或邮箱"
              class="pl-8"
            />
          </div>
        </CardHeader>
        <CardContent class="min-h-0 flex-1 overflow-auto">
          <div v-if="loadingAccounts" class="py-12 text-center text-sm text-muted-foreground">
            加载用户中...
          </div>
          <div
            v-else-if="filteredAccounts.length === 0"
            class="py-12 text-center text-sm text-muted-foreground"
          >
            未找到匹配的用户
          </div>
          <div v-else class="space-y-1">
            <button
              v-for="acc in filteredAccounts"
              :key="String(acc.id)"
              type="button"
              class="flex w-full items-center justify-between rounded-md border px-3 py-2 text-left text-sm transition-colors"
              :class="
                isSelected(String(acc.id))
                  ? 'border-primary bg-primary/5'
                  : 'border-transparent hover:bg-muted/60'
              "
              @click="toggleSelectUser(String(acc.id))"
            >
              <div class="min-w-0">
                <div class="truncate font-medium">
                  {{ acc.real_name || acc.username }}
                  <span class="text-xs font-normal text-muted-foreground">@{{ acc.username }}</span>
                </div>
                <div class="truncate text-xs text-muted-foreground">
                  {{ acc.email || acc.mobile || `ID: ${acc.id}` }}
                </div>
              </div>
              <div
                class="flex h-5 w-5 shrink-0 items-center justify-center rounded border"
                :class="
                  isSelected(String(acc.id))
                    ? 'border-primary bg-primary text-primary-foreground'
                    : 'border-muted-foreground/30'
                "
              >
                <Check v-if="isSelected(String(acc.id))" class="h-3.5 w-3.5" />
              </div>
            </button>
          </div>
        </CardContent>
      </Card>
    </div>
  </div>
</template>
