<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Bell, MessageSquare, RefreshCw, Search } from 'lucide-vue-next';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import ChatPanel from '@/components/im/ChatPanel.vue';
import NotificationList from '@/components/notification/NotificationList.vue';
import { useInbox, type InboxTab } from '@/composables/useInbox';
import type { Notification } from '@/api/message/v1/notification';

const route = useRoute();
const router = useRouter();
const { imStore, notificationStore } = useInbox();

const activeTab = computed<InboxTab>({
  get: () => (route.query.tab === 'notifications' ? 'notifications' : 'messages'),
  set: (tab) => {
    const { tab: _tab, conversation_id: _conv, ...rest } = route.query;
    void router.replace({
      query: tab === 'notifications' ? { ...rest, tab } : rest,
    });
  },
});

const selectedConversationId = computed(() => {
  const raw = route.query.conversation_id;
  if (typeof raw !== 'string') return null;
  const parsed = Number(raw);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : null;
});

const notifyKeyword = ref('');
const notifyFilter = ref<'all' | 'unread' | 'read'>('all');

const filteredNotifications = computed(() => {
  const kw = notifyKeyword.value.trim().toLowerCase();
  return notificationStore.notifications.filter((item) => {
    if (notifyFilter.value === 'unread' && item.is_read) return false;
    if (notifyFilter.value === 'read' && !item.is_read) return false;
    if (!kw) return true;
    return [item.title, item.content]
      .filter(Boolean)
      .some((v) => v.toLowerCase().includes(kw));
  });
});

async function resolveConversationSelection() {
  if (activeTab.value !== 'messages' || !imStore.conversations.length) return;
  if (selectedConversationId.value) {
    await imStore.selectConversationById(selectedConversationId.value);
    return;
  }
  if (!imStore.currentConversation) {
    await imStore.selectConversation(imStore.sortedConversations[0]);
  }
}

async function openNotification(notification: Notification) {
  await notificationStore.handleNotificationClick(notification);
  if (notification.link) {
    if (/^https?:\/\//.test(notification.link)) {
      window.open(notification.link, '_blank', 'noopener,noreferrer');
      return;
    }
    await router.push(notification.link);
  }
}

onMounted(async () => {
  imStore.initWebSocket();
  await Promise.all([
    imStore.fetchConversations(),
    imStore.ensureAccountDirectory(),
    notificationStore.fetchUnreadCount(),
  ]);
  await resolveConversationSelection();
});

watch([selectedConversationId, () => imStore.conversations.length], resolveConversationSelection);

watch(
  activeTab,
  (tab) => {
    if (tab === 'notifications') {
      void notificationStore.fetchNotifications(true);
    } else {
      void resolveConversationSelection();
    }
  },
  { immediate: true }
);
</script>

<template>
  <Tabs
    v-model="activeTab"
    class="flex h-full min-h-0 flex-col gap-0 overflow-hidden rounded-lg border bg-background"
  >
    <div class="shrink-0 border-b px-4">
      <TabsList class="h-11 gap-4 rounded-none bg-transparent p-0">
        <TabsTrigger
          value="messages"
          class="h-full gap-1.5 rounded-none border-0 border-b-2 border-transparent px-2 data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none"
        >
          <MessageSquare class="h-4 w-4" />
          会话
          <Badge
            v-if="imStore.unreadCount > 0"
            variant="secondary"
            class="h-5 min-w-5 justify-center rounded-full px-1.5 text-[11px]"
          >
            {{ imStore.unreadCount > 99 ? '99+' : imStore.unreadCount }}
          </Badge>
        </TabsTrigger>

        <TabsTrigger
          value="notifications"
          class="h-full gap-1.5 rounded-none border-0 border-b-2 border-transparent px-2 data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none"
        >
          <Bell class="h-4 w-4" />
          通知
          <Badge
            v-if="notificationStore.unreadCount > 0"
            variant="secondary"
            class="h-5 min-w-5 justify-center rounded-full px-1.5 text-[11px]"
          >
            {{ notificationStore.unreadCount > 99 ? '99+' : notificationStore.unreadCount }}
          </Badge>
        </TabsTrigger>
      </TabsList>
    </div>

    <TabsContent value="messages" class="mt-0 min-h-0 flex-1 overflow-hidden">
      <ChatPanel />
    </TabsContent>

    <TabsContent value="notifications" class="mt-0 flex min-h-0 flex-1 flex-col overflow-hidden">
      <div class="shrink-0 flex flex-wrap items-center justify-between gap-3 border-b px-4 py-3">
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative">
            <Search
              class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="notifyKeyword"
              placeholder="搜索通知标题或内容"
              class="h-8 w-60 pl-8 text-xs"
            />
          </div>
          <div class="flex items-center gap-1">
            <Button
              size="sm"
              class="h-8 text-xs"
              :variant="notifyFilter === 'all' ? 'default' : 'outline'"
              @click="notifyFilter = 'all'"
            >
              全部
            </Button>
            <Button
              size="sm"
              class="h-8 text-xs"
              :variant="notifyFilter === 'unread' ? 'default' : 'outline'"
              @click="notifyFilter = 'unread'"
            >
              未读
            </Button>
            <Button
              size="sm"
              class="h-8 text-xs"
              :variant="notifyFilter === 'read' ? 'default' : 'outline'"
              @click="notifyFilter = 'read'"
            >
              已读
            </Button>
          </div>
        </div>
        <Button
          variant="outline"
          size="sm"
          class="h-8 text-xs"
          :disabled="notificationStore.isLoading"
          @click="notificationStore.fetchNotifications(true)"
        >
          <RefreshCw class="mr-1.5 h-3.5 w-3.5" :class="{ 'animate-spin': notificationStore.isLoading }" />
          刷新
        </Button>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto">
        <NotificationList
          :items="filteredNotifications"
          :loading="notificationStore.isLoading"
          :unread-count="notificationStore.unreadCount"
          empty-text="当前筛选下没有通知"
          @delete="notificationStore.deleteNotificationById($event.id)"
          @read-all="notificationStore.markAllAsRead()"
          @select="openNotification"
        />
      </div>
    </TabsContent>
  </Tabs>
</template>
