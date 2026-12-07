<script lang="ts" setup>
import { computed, ref } from 'vue';
import { Monitor, RefreshCw, Trash2 } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import type { Account } from '@cool/api/types/polaris/v1/account';
import type { LoginSession } from '@cool/api/types/polaris/v1/auth';
import { listSessions, revokeSession } from '@cool/api/polaris/v1/auth';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { useUserStore } from '@cool/shared/store/modules/user';

const confirm = useConfirm();
const userStore = useUserStore();

const showModal = ref(false);
const loading = ref(false);
const revokingId = ref<string | null>(null);
const targetUser = ref<Account | null>(null);
const sessions = ref<LoginSession[]>([]);

const isSelf = computed(
  () => Boolean(targetUser.value?.id) && String(targetUser.value?.id) === String(userStore.info?.id)
);
const canRevoke = computed(() => isSelf.value || userStore.isSuperAdmin);

function formatDateTime(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

function formatStatus(status: number) {
  if (status === 1) return '活跃';
  if (status === 2) return '已登出';
  if (status === 3) return '已过期';
  return '未知';
}

async function loadSessions() {
  if (!targetUser.value?.id) return;
  loading.value = true;
  try {
    const res = await listSessions(targetUser.value.id);
    sessions.value = res.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载用户会话失败');
  } finally {
    loading.value = false;
  }
}

async function openModal(user: Account) {
  targetUser.value = user;
  sessions.value = [];
  showModal.value = true;
  await loadSessions();
}

function closeModal() {
  showModal.value = false;
}

async function handleRevoke(session: LoginSession) {
  const confirmed = await confirm.show({
    title: '撤销会话',
    content: `确定要将设备 "${session.device_info || session.ip_address || session.id}" 强制下线吗？`,
    confirmText: '确认下线',
    cancelText: '取消',
  });
  if (!confirmed) return;

  revokingId.value = session.id;
  try {
    await revokeSession(session.id);
    toast.success('会话已撤销');
    await loadSessions();
  } catch (error: any) {
    toast.error(error?.message || '撤销会话失败');
  } finally {
    revokingId.value = null;
  }
}

defineExpose({
  openModal,
});
</script>

<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeModal()">
    <DialogContent class="sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          <Monitor class="h-5 w-5 text-primary" />
          登录会话 - {{ targetUser?.real_name || targetUser?.username }}
        </DialogTitle>
        <DialogDescription>
          {{
            canRevoke
              ? '查看该用户的活跃登录会话，并可强制撤销指定设备的会话。'
              : '查看该用户的活跃登录会话。'
          }}
        </DialogDescription>
      </DialogHeader>

      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <div class="text-xs text-muted-foreground">共 {{ sessions.length }} 条会话记录</div>
          <Button variant="outline" size="sm" :disabled="loading" @click="loadSessions">
            <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
            刷新
          </Button>
        </div>

        <div class="max-h-[400px] min-h-[180px] overflow-y-auto rounded-md border">
          <div v-if="loading" class="flex h-44 items-center justify-center">
            <Spinner />
            <span class="ml-2 text-sm text-muted-foreground">加载中...</span>
          </div>
          <div
            v-else-if="sessions.length === 0"
            class="flex h-44 items-center justify-center text-sm text-muted-foreground"
          >
            暂无会话记录
          </div>
          <div v-else class="divide-y">
            <div
              v-for="session in sessions"
              :key="session.id"
              class="flex flex-wrap items-center justify-between gap-3 p-3"
            >
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex items-center gap-2">
                  <span class="text-sm font-medium truncate">
                    {{ session.device_info || '未知设备' }}
                  </span>
                  <Badge :variant="session.status === 1 ? 'default' : 'secondary'" class="text-xs">
                    {{ formatStatus(session.status) }}
                  </Badge>
                </div>
                <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
                  <span>IP: {{ session.ip_address || '-' }}</span>
                  <span>最近活跃: {{ formatDateTime(session.last_active_at) }}</span>
                  <span>过期时间: {{ formatDateTime(session.expires_at) }}</span>
                </div>
                <div v-if="session.user_agent" class="truncate text-[11px] text-muted-foreground/80">
                  {{ session.user_agent }}
                </div>
              </div>
              <Button
                v-if="canRevoke && session.status === 1"
                variant="outline"
                size="sm"
                class="shrink-0 text-destructive hover:text-destructive"
                :disabled="revokingId === session.id"
                @click="handleRevoke(session)"
              >
                <Trash2 class="mr-1 h-3.5 w-3.5" />
                撤销
              </Button>
            </div>
          </div>
        </div>
      </div>

      <DialogFooter>
        <Button type="button" variant="outline" @click="closeModal">关闭</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
