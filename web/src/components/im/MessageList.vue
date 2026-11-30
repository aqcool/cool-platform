<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import { ArrowDown, Loader2, MessageSquare } from 'lucide-vue-next';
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
import { Textarea } from '@/components/ui/textarea';
import type { ImMessage, MessageReadStatus } from '@/api/message/v1/im';
import { useImStore } from '@/store/modules/im';
import { useUserStore } from '@/store/modules/user';
import { formatDateSeparator, getDisplayName } from './utils';
import MessageBubble from './MessageBubble.vue';

type RenderItem =
  | { key: string; kind: 'date'; label: string }
  | { key: string; kind: 'message'; message: ImMessage };

const imStore = useImStore();
const userStore = useUserStore();
const messageContainer = ref<HTMLElement | null>(null);
const isLoadingMore = ref(false);
const shouldStickToBottom = ref(true);
const hasHiddenNewMessages = ref(false);

const editDialogOpen = ref(false);
const editingMessage = ref<ImMessage | null>(null);
const editContent = ref('');
const savingEdit = ref(false);

const readStatusOpen = ref(false);
const readStatusLoading = ref(false);
const readStatusData = ref<MessageReadStatus | null>(null);

const pinnedIdSet = computed(() => new Set(imStore.pinnedMessages.map((m) => m.id)));
const messageById = computed(() => {
  const map = new Map<number, ImMessage>();
  for (const m of imStore.messages) {
    map.set(m.id, m);
  }
  return map;
});

const renderItems = computed<RenderItem[]>(() => {
  const items: RenderItem[] = [];
  let lastDate = '';

  for (const message of imStore.messages) {
    const dateKey = message.created_at ? new Date(message.created_at).toDateString() : '';
    if (dateKey && dateKey !== lastDate) {
      lastDate = dateKey;
      items.push({
        key: `date-${dateKey}`,
        kind: 'date',
        label: formatDateSeparator(message.created_at),
      });
    }

    items.push({
      key: `message-${message.id}`,
      kind: 'message',
      message,
    });
  }

  return items;
});

const messageIdsSignature = computed(() => imStore.messages.map((message) => message.id).join(','));

function scrollToBottom(smooth = false) {
  nextTick(() => {
    if (!messageContainer.value) {
      return;
    }

    messageContainer.value.scrollTo({
      top: messageContainer.value.scrollHeight,
      behavior: smooth ? 'smooth' : 'auto',
    });
    hasHiddenNewMessages.value = false;
  });
}

function handleScroll() {
  if (!messageContainer.value) {
    return;
  }

  const { scrollTop, scrollHeight, clientHeight } = messageContainer.value;
  shouldStickToBottom.value = scrollHeight - (scrollTop + clientHeight) < 96;

  if (shouldStickToBottom.value) {
    hasHiddenNewMessages.value = false;
  }

  if (scrollTop < 96 && !isLoadingMore.value && imStore.hasMoreHistory) {
    void loadMoreHistory();
  }
}

async function loadMoreHistory() {
  if (!imStore.currentConversation || !messageContainer.value) {
    return;
  }

  isLoadingMore.value = true;
  const previousHeight = messageContainer.value.scrollHeight;
  await imStore.loadHistory(imStore.currentConversation.id);
  await nextTick();

  if (messageContainer.value) {
    const newHeight = messageContainer.value.scrollHeight;
    messageContainer.value.scrollTop = newHeight - previousHeight;
  }

  isLoadingMore.value = false;
}

function isCurrentUser(message: ImMessage) {
  return String(message.sender_id) === userStore.info?.id;
}

function getSender(message: ImMessage) {
  return imStore.accountDirectory.get(String(message.sender_id));
}

async function handleRecall(messageId: number) {
  await imStore.recallMessageById(messageId);
}

function handleOpenEdit(message: ImMessage) {
  editingMessage.value = message;
  editContent.value = message.content;
  editDialogOpen.value = true;
}

async function handleSaveEdit() {
  if (!editingMessage.value || !editContent.value.trim()) return;
  savingEdit.value = true;
  try {
    const updated = await imStore.editMessageById(editingMessage.value.id, editContent.value.trim());
    if (updated) {
      editDialogOpen.value = false;
    }
  } finally {
    savingEdit.value = false;
  }
}

async function handleTogglePin(message: ImMessage) {
  const isPinned = pinnedIdSet.value.has(message.id);
  await imStore.pinMessageById(message.id, !isPinned);
}

async function handleOpenReadStatus(message: ImMessage) {
  readStatusOpen.value = true;
  readStatusLoading.value = true;
  readStatusData.value = null;
  try {
    readStatusData.value = await imStore.fetchMessageReadStatus(message.id);
  } finally {
    readStatusLoading.value = false;
  }
}

function getUserNameById(userId: number | string) {
  return getDisplayName(imStore.accountDirectory.get(String(userId))) || `用户 #${userId}`;
}

watch(
  () => imStore.currentConversation?.id,
  () => {
    shouldStickToBottom.value = true;
    hasHiddenNewMessages.value = false;
    scrollToBottom();
  }
);

watch(messageIdsSignature, (current, previous) => {
  const previousCount = previous ? previous.split(',').filter(Boolean).length : 0;
  const currentCount = current ? current.split(',').filter(Boolean).length : 0;

  if (currentCount <= previousCount) {
    return;
  }

  if (shouldStickToBottom.value) {
    scrollToBottom();
    return;
  }

  hasHiddenNewMessages.value = true;
});

onMounted(() => {
  scrollToBottom();
});
</script>

<template>
  <div class="relative h-full min-h-0">
    <div ref="messageContainer" class="h-full overflow-y-auto px-5 py-4" @scroll="handleScroll">
      <div v-if="isLoadingMore" class="flex justify-center py-2 text-xs text-muted-foreground">
        <Loader2 class="mr-2 h-3.5 w-3.5 animate-spin" />
        正在加载更早的消息
      </div>

      <div
        v-if="imStore.messages.length === 0"
        class="flex h-full min-h-[360px] items-center justify-center"
      >
        <div class="text-center">
          <div
            class="mx-auto flex h-12 w-12 items-center justify-center rounded-md bg-muted text-muted-foreground"
          >
            <MessageSquare class="h-5 w-5" />
          </div>
          <p class="mt-3 text-sm font-medium text-foreground">还没有消息</p>
          <p class="mt-1 text-xs text-muted-foreground">发送文本、图片或文件开始这段会话。</p>
        </div>
      </div>

      <div v-else class="space-y-4">
        <template v-for="item in renderItems" :key="item.key">
          <div v-if="item.kind === 'date'" class="flex justify-center">
            <span class="rounded-md bg-muted px-2 py-1 text-[11px] text-muted-foreground">
              {{ item.label }}
            </span>
          </div>

          <MessageBubble
            v-else
            :message="item.message"
            :sender="getSender(item.message)"
            :own="isCurrentUser(item.message)"
            :pinned="pinnedIdSet.has(item.message.id)"
            :reply-message="item.message.reply_to_id ? messageById.get(item.message.reply_to_id) : undefined"
            :reply-sender="
              item.message.reply_to_id && messageById.get(item.message.reply_to_id)
                ? getSender(messageById.get(item.message.reply_to_id)!)
                : undefined
            "
            @recall="handleRecall"
            @edit="handleOpenEdit"
            @pin="handleTogglePin"
            @read-status="handleOpenReadStatus"
            @reply="(msg) => (imStore.replyingTo = msg)"
            @forward="(msg) => (imStore.forwardingMessage = msg)"
          />
        </template>
      </div>
    </div>

    <Button
      v-if="hasHiddenNewMessages || !shouldStickToBottom"
      size="sm"
      class="absolute bottom-4 left-1/2 h-8 -translate-x-1/2 rounded-full px-3 text-xs shadow-md"
      @click="scrollToBottom(true)"
    >
      <ArrowDown class="mr-1 h-3.5 w-3.5" />
      {{ hasHiddenNewMessages ? '新消息' : '回到底部' }}
    </Button>

    <!-- 编辑消息弹窗 -->
    <Dialog v-model:open="editDialogOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>编辑消息</DialogTitle>
          <DialogDescription>修改已发送的文本消息内容，保存后将标记为“已编辑”。</DialogDescription>
        </DialogHeader>
        <div class="py-2">
          <Textarea v-model="editContent" rows="4" placeholder="请输入新的消息内容" />
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" @click="editDialogOpen = false">取消</Button>
          <Button type="button" :disabled="savingEdit || !editContent.trim()" @click="handleSaveEdit">
            {{ savingEdit ? '保存中...' : '保存' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 已读回执详情弹窗 -->
    <Dialog v-model:open="readStatusOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>消息已读回执</DialogTitle>
          <DialogDescription v-if="readStatusData">
            已读 {{ readStatusData.read_count }} / {{ readStatusData.total_recipients }} 人
          </DialogDescription>
        </DialogHeader>
        <div v-if="readStatusLoading" class="py-6 text-center text-sm text-muted-foreground">
          加载中...
        </div>
        <div v-else-if="readStatusData" class="space-y-4 py-2 text-sm">
          <div class="space-y-1.5">
            <div class="text-xs font-medium text-muted-foreground">
              已读 ({{ readStatusData.read_by_user_ids?.length || 0 }})
            </div>
            <div class="flex flex-wrap gap-1.5">
              <Badge
                v-for="uid in readStatusData.read_by_user_ids || []"
                :key="String(uid)"
                variant="secondary"
              >
                {{ getUserNameById(uid) }}
              </Badge>
              <span
                v-if="!readStatusData.read_by_user_ids?.length"
                class="text-xs text-muted-foreground"
              >
                暂无已读成员
              </span>
            </div>
          </div>
          <div class="space-y-1.5">
            <div class="text-xs font-medium text-muted-foreground">
              未读 ({{ readStatusData.unread_by_user_ids?.length || 0 }})
            </div>
            <div class="flex flex-wrap gap-1.5">
              <Badge
                v-for="uid in readStatusData.unread_by_user_ids || []"
                :key="String(uid)"
                variant="outline"
              >
                {{ getUserNameById(uid) }}
              </Badge>
              <span
                v-if="!readStatusData.unread_by_user_ids?.length"
                class="text-xs text-muted-foreground"
              >
                全部成员已读
              </span>
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" @click="readStatusOpen = false">关闭</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
