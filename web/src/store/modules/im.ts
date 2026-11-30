import { defineStore } from 'pinia';
import { computed, ref } from 'vue';
import type { Account } from '@/api/types/core/v1/account';
import type {
  Conversation,
  ImMessage,
  MessageReadStatus,
  UserPresence,
} from '@/api/message/v1/im';
import { listContacts } from '@/api/core/v1/account';
import {
  createConversation,
  editMessage,
  getConversations,
  getHistory,
  getMessageReadStatus,
  getPinnedMessages,
  joinConversation,
  leaveConversation,
  markMessagesAsRead,
  pinMessage,
  recallMessage,
  searchMessages,
} from '@/api/message/v1/im';
import { useSocketIO } from '@/composables/useSocketIO';
import { useNotificationStore } from '@/store/modules/notification';
import { useUserStore } from '@/store/modules/user';
import { toast } from 'vue-sonner';

const HISTORY_PAGE_SIZE = 30;
const ACCOUNT_PAGE_SIZE = 200;

function normalizeMessages(items: ImMessage[]) {
  return items.toSorted((a, b) => a.id - b.id);
}

function findLastConversationMessage(messages: ImMessage[], conversationId: number) {
  for (let index = messages.length - 1; index >= 0; index -= 1) {
    if (messages[index].conversation_id === conversationId) {
      return messages[index];
    }
  }

  return undefined;
}

export interface TypingUser {
  userId: number;
  timestamp: string;
}

export interface ConversationDisplayMeta {
  title: string;
  subtitle: string;
  avatar: string;
  participantLabel: string;
  peerUserId?: number;
}

export interface ConversationViewModel extends ConversationDisplayMeta {
  id: number;
  conversation: Conversation;
  type: number;
  unreadCount: number;
  memberCount: number;
  lastMessageAt?: string;
  lastMessageLabel: string;
  isActive: boolean;
  isOnline: boolean;
}

export interface DraftAttachment {
  id: string;
  file: File;
  name: string;
  size: number;
  mime_type: string;
  status: 'pending' | 'uploading' | 'uploaded' | 'failed';
  progress: number;
  storage_file_id?: number;
  url?: string;
  error?: string;
}

export interface ReadReceiptState {
  conversation_id: number;
  message_id: number;
  user_id: number;
  read_at: string;
}

function getLastMessageLabel(conversation: Conversation) {
  const preview = conversation.last_message_preview?.trim();

  if (!preview) {
    return '暂无消息';
  }

  if (preview === '消息已撤回') {
    return preview;
  }

  if (preview.startsWith('http') && /\.(png|jpe?g|gif|webp|avif)(\?.*)?$/i.test(preview)) {
    return '[图片]';
  }

  return preview;
}

function createDraftAttachment(file: File): DraftAttachment {
  return {
    id: `${Date.now()}-${Math.random().toString(36).slice(2)}`,
    file,
    name: file.name,
    size: file.size,
    mime_type: file.type || 'application/octet-stream',
    status: 'pending',
    progress: 0,
  };
}

export const useImStore = defineStore('im', () => {
  const userStore = useUserStore();

  const conversations = ref<Conversation[]>([]);
  const currentConversation = ref<Conversation | null>(null);
  const messages = ref<ImMessage[]>([]);
  const pinnedMessages = ref<ImMessage[]>([]);
  const replyingTo = ref<ImMessage | null>(null);
  const forwardingMessage = ref<ImMessage | null>(null);
  const typingUsers = ref<Map<number, TypingUser>>(new Map());
  const presence = ref<Map<number, UserPresence>>(new Map());
  const unreadCount = ref(0);
  const isMessageCenterActive = ref(false);
  const isLoading = ref(false);
  const isLoadingHistory = ref(false);
  const isSending = ref(false);
  const hasMoreHistory = ref(true);
  const isConnected = ref(false);
  const historyPage = ref(1);
  const historyTotal = ref(0);
  const currentHistoryConversationId = ref<number | null>(null);
  const accountDirectory = ref<Map<string, Account>>(new Map());
  const isLoadingAccounts = ref(false);
  const draftAttachments = ref<DraftAttachment[]>([]);
  const readReceipts = ref<Map<number, ReadReceiptState[]>>(new Map());

  const sortedConversations = computed(() =>
    conversations.value.toSorted((a, b) => {
      const left = a.last_message_at ? new Date(a.last_message_at).getTime() : 0;
      const right = b.last_message_at ? new Date(b.last_message_at).getTime() : 0;
      return right - left;
    })
  );

  const currentTypingUsers = computed(() => {
    if (!currentConversation.value) {
      return [];
    }

    return Array.from(typingUsers.value.values()).filter((user) => {
      return Date.now() - new Date(user.timestamp).getTime() < 5000;
    });
  });

  const conversationViewModels = computed<ConversationViewModel[]>(() =>
    sortedConversations.value.map((conversation) => {
      const meta = getConversationDisplayMeta(conversation);
      const participantCount = Math.max(
        conversation.participant_ids?.length || getConversationParticipants(conversation).length,
        0
      );

      return {
        ...meta,
        id: conversation.id,
        conversation,
        type: conversation.type,
        unreadCount: Math.max(conversation.unread_count || 0, 0),
        memberCount: participantCount,
        lastMessageAt: conversation.last_message_at,
        lastMessageLabel: getLastMessageLabel(conversation),
        isActive: currentConversation.value?.id === conversation.id,
        isOnline: Boolean(
          meta.peerUserId && presence.value.get(meta.peerUserId)?.status === 'online'
        ),
      };
    })
  );

  const currentConversationParticipants = computed(() => {
    if (!currentConversation.value) {
      return [];
    }

    return getConversationParticipants(currentConversation.value);
  });

  const currentConversationMeta = computed(() => {
    if (!currentConversation.value) {
      return null;
    }

    return (
      conversationViewModels.value.find((item) => item.id === currentConversation.value?.id) || null
    );
  });

  let historyRequestToken = 0;
  let realtime: ReturnType<typeof useSocketIO> | null = null;

  function syncUnreadCount() {
    unreadCount.value = conversations.value.reduce((sum, conversation) => {
      return sum + Math.max(conversation.unread_count || 0, 0);
    }, 0);
  }

  async function ensureAccountDirectory(force = false) {
    if (isLoadingAccounts.value || (!force && accountDirectory.value.size > 0)) {
      return;
    }

    isLoadingAccounts.value = true;
    try {
      const directory = new Map<string, Account>();
      const firstPage = await listContacts({ page: 1, page_size: ACCOUNT_PAGE_SIZE }).send();
      const firstItems = firstPage.items || [];
      for (const item of firstItems) {
        directory.set(String(item.id), {
          id: String(item.id),
          username: item.username,
          name: item.name || '',
          real_name: item.real_name || '',
          avatar: item.avatar || '',
        } as Account);
      }

      const total = firstPage.total || firstItems.length;
      const totalPages = Math.ceil(total / ACCOUNT_PAGE_SIZE);

      if (totalPages > 1) {
        const requests = Array.from({ length: totalPages - 1 }, (_, index) => {
          return listContacts({ page: index + 2, page_size: ACCOUNT_PAGE_SIZE }).send();
        });
        const pages = await Promise.all(requests);
        for (const page of pages) {
          for (const item of page.items || []) {
            directory.set(String(item.id), {
              id: String(item.id),
              username: item.username,
              name: item.name || '',
              real_name: item.real_name || '',
              avatar: item.avatar || '',
            } as Account);
          }
        }
      }

      accountDirectory.value = directory;
    } catch {
      // 忽略通讯录加载异常，保留已有缓存
    } finally {
      isLoadingAccounts.value = false;
    }
  }

  function getConversationParticipants(conversation: Conversation) {
    return (conversation.participant_ids || [])
      .map((id) => accountDirectory.value.get(String(id)))
      .filter((item): item is Account => Boolean(item));
  }

  function getConversationDisplayMeta(conversation: Conversation): ConversationDisplayMeta {
    const currentUserId = userStore.info?.id;
    const participants = getConversationParticipants(conversation);
    const peers = participants.filter((item) => item.id !== currentUserId);
    const titleFromApi = conversation.display_name || conversation.name?.trim();

    if (conversation.type === 1) {
      const peer = peers[0] || participants[0];
      return {
        title: titleFromApi || peer?.real_name || peer?.name || peer?.username || '未命名单聊',
        subtitle:
          conversation.last_message_preview?.trim() ||
          peer?.email ||
          peer?.mobile ||
          '开始一段新的对话',
        avatar: conversation.display_avatar || conversation.avatar || peer?.avatar || '',
        participantLabel:
          peers.map((item) => item.real_name || item.name || item.username).join('、') || '单聊',
        peerUserId: conversation.participant_ids.find((id) => String(id) === peer?.id),
      };
    }

    const participantNames = peers
      .map((item) => item.real_name || item.name || item.username)
      .filter(Boolean);

    return {
      title: titleFromApi || `群聊 ${participantNames.slice(0, 2).join('、') || '未命名'}`,
      subtitle:
        conversation.last_message_preview?.trim() ||
        conversation.participant_summary?.trim() ||
        `${Math.max(conversation.participant_ids?.length || participants.length, 0)} 位成员`,
      avatar: conversation.display_avatar || conversation.avatar || participants[0]?.avatar || '',
      participantLabel: participantNames.join('、') || '群聊',
    };
  }

  function updateConversation(conversationId: number, patch: Partial<Conversation>) {
    const target = conversations.value.find((item) => item.id === conversationId);
    if (!target) {
      return;
    }

    Object.assign(target, patch);
  }

  function updateConversationLastMessage(conversationId: number, message: ImMessage) {
    updateConversation(conversationId, {
      last_message_id: message.id,
      last_message_at: message.created_at,
      last_message_preview: message.recalled_at ? '消息已撤回' : message.content,
    });
  }

  async function fetchConversations() {
    try {
      isLoading.value = true;
      const response = await getConversations({
        page: 1,
        page_size: 50,
      }).send();

      conversations.value = response.items || [];
      syncUnreadCount();
      await ensureAccountDirectory();
    } catch (error) {
      toast.error('获取会话列表失败');
    } finally {
      isLoading.value = false;
    }
  }

  async function loadHistory(
    conversationId: number,
    options: {
      reset?: boolean;
    } = {}
  ) {
    const { reset = false } = options;
    if (isLoadingHistory.value) {
      return;
    }

    if (
      !reset &&
      (!hasMoreHistory.value || currentHistoryConversationId.value !== conversationId)
    ) {
      return;
    }

    const requestToken = ++historyRequestToken;
    const targetPage =
      reset || currentHistoryConversationId.value !== conversationId ? 1 : historyPage.value;

    try {
      isLoadingHistory.value = true;
      if (reset) {
        hasMoreHistory.value = true;
      }

      const response = await getHistory({
        conversation_id: conversationId,
        page: targetPage,
        page_size: HISTORY_PAGE_SIZE,
      }).send();

      if (
        requestToken !== historyRequestToken ||
        currentConversation.value?.id !== conversationId
      ) {
        return;
      }

      const incoming = normalizeMessages(response.items || []);
      historyTotal.value = response.total || incoming.length;
      currentHistoryConversationId.value = conversationId;

      if (reset) {
        messages.value = incoming;
      } else {
        const seen = new Set(messages.value.map((item) => item.id));
        const prepended = incoming.filter((item) => !seen.has(item.id));
        messages.value = [...prepended, ...messages.value];
      }

      historyPage.value = targetPage + 1;
      hasMoreHistory.value = messages.value.length < historyTotal.value && incoming.length > 0;

      if (!reset && incoming.length === 0) {
        hasMoreHistory.value = false;
      }
    } catch (error) {
      toast.error('加载历史消息失败');
    } finally {
      isLoadingHistory.value = false;
    }
  }

  async function markAsRead(conversationId: number, lastMessageId?: number) {
    const resolvedLastMessageId =
      lastMessageId || findLastConversationMessage(messages.value, conversationId)?.id || 0;

    if (!resolvedLastMessageId) {
      return;
    }

    try {
      await markMessagesAsRead({
        conversation_id: conversationId,
        last_message_id: resolvedLastMessageId,
      }).send();

      updateConversation(conversationId, { unread_count: 0 });
      syncUnreadCount();
    } catch (error) {}
  }

  async function selectConversation(conversation: Conversation) {
    const previousConversationId = currentConversation.value?.id;
    if (previousConversationId && realtime) {
      realtime.sendTypingStatus(previousConversationId, false);
      realtime.unsubscribeConversation(previousConversationId);
    }

    currentConversation.value = conversation;
    typingUsers.value.clear();
    draftAttachments.value = [];
    messages.value = [];
    historyPage.value = 1;
    historyTotal.value = 0;
    hasMoreHistory.value = true;
    currentHistoryConversationId.value = conversation.id;

    if (realtime) {
      await realtime.subscribeConversation(conversation.id);
    }

    await loadHistory(conversation.id, { reset: true });

    if (conversation.unread_count > 0) {
      const lastMessageId = messages.value.at(-1)?.id || conversation.last_message_id;
      await markAsRead(conversation.id, lastMessageId);
    }
  }

  async function selectConversationById(conversationId: number) {
    const existing = conversations.value.find((item) => item.id === conversationId);
    if (existing) {
      await selectConversation(existing);
      return;
    }

    await fetchConversations();
    const refreshed = conversations.value.find((item) => item.id === conversationId);
    if (refreshed) {
      await selectConversation(refreshed);
    }
  }

  async function sendNewMessage(
    content: string,
    type = 1,
    extra?: string,
    replyToId?: number,
    targetConversationId?: number
  ) {
    const conversationId = targetConversationId || currentConversation.value?.id;
    if (!conversationId || !realtime) {
      return null;
    }

    if (isSending.value) {
      return null;
    }

    try {
      isSending.value = true;
      const serverMessage = await Promise.race([
        realtime.sendMessage(conversationId, {
          content,
          type,
          extra,
          reply_to_id: replyToId,
        }),
        new Promise<never>((_, reject) =>
          setTimeout(() => reject(new Error('send timeout')), 5000)
        ),
      ]);

      // 仅在当前打开会话中追加消息，转发到其他会话时只刷新目标会话摘要
      if (serverMessage.conversation_id === currentConversation.value?.id) {
        if (!messages.value.some((item) => item.id === serverMessage.id)) {
          messages.value = [...messages.value, serverMessage];
        }
      }
      updateConversationLastMessage(conversationId, serverMessage);

      return serverMessage;
    } catch (error) {
      toast.error('发送消息失败');
      return null;
    } finally {
      isSending.value = false;
    }
  }

  async function recallMessageById(messageId: number) {
    try {
      await recallMessage({ message_id: messageId }).send();

      const message = messages.value.find((item) => item.id === messageId);
      if (message) {
        message.recalled_at = new Date().toISOString();
        updateConversationLastMessage(message.conversation_id, message);
      }
    } catch (error) {
      toast.error('撤回消息失败');
    }
  }

  async function editMessageById(messageId: number, content: string) {
    try {
      const updated = await editMessage({ message_id: messageId, content }).send();
      const target = messages.value.find((item) => item.id === messageId);
      if (target) {
        target.content = updated.content;
        target.edited_at = updated.edited_at || new Date().toISOString();
        updateConversationLastMessage(target.conversation_id, target);
      }
      const pinnedTarget = pinnedMessages.value.find((item) => item.id === messageId);
      if (pinnedTarget) {
        pinnedTarget.content = updated.content;
        pinnedTarget.edited_at = updated.edited_at || new Date().toISOString();
      }
      toast.success('消息已更新');
      return updated;
    } catch (error: any) {
      toast.error(error?.message || '编辑消息失败');
      return null;
    }
  }

  async function fetchPinnedMessages(conversationId: number) {
    try {
      const res = await getPinnedMessages({ conversation_id: conversationId }).send();
      pinnedMessages.value = res?.items || [];
    } catch {
      pinnedMessages.value = [];
    }
  }

  async function pinMessageById(messageId: number, pin: boolean) {
    try {
      await pinMessage({ message_id: messageId, pin }).send();
      if (currentConversation.value) {
        await fetchPinnedMessages(currentConversation.value.id);
      }
      toast.success(pin ? '已置顶消息' : '已取消置顶');
    } catch (error: any) {
      toast.error(error?.message || (pin ? '置顶消息失败' : '取消置顶失败'));
    }
  }

  async function searchConversationMessages(
    query: string,
    conversationId?: number,
    messageType?: number
  ) {
    const trimmed = query.trim();
    if (!trimmed && !messageType) return [];
    const res = await searchMessages({
      query: trimmed,
      conversation_id: conversationId,
      message_type: messageType || undefined,
      page: 1,
      page_size: 30,
    }).send();
    return res?.items || [];
  }

  async function fetchMessageReadStatus(messageId: number): Promise<MessageReadStatus | null> {
    try {
      return await getMessageReadStatus({ message_id: messageId }).send();
    } catch (error: any) {
      toast.error(error?.message || '获取已读回执失败');
      return null;
    }
  }

  async function createNewConversation(
    type: number,
    name: string,
    participantIds: Array<string | number>
  ) {
    try {
      const currentUserId = userStore.info?.id;
      const uniqueParticipantIds = Array.from(
        new Set([...(currentUserId ? [currentUserId] : []), ...participantIds])
      );

      const response = await createConversation({
        type,
        name: name || undefined,
        participant_ids: uniqueParticipantIds,
      }).send();

      conversations.value = [
        response,
        ...conversations.value.filter((item) => item.id !== response.id),
      ];
      syncUnreadCount();
      await ensureAccountDirectory();
      return response;
    } catch (error) {
      toast.error('创建会话失败');
      throw error;
    }
  }

  async function joinConv(conversationId: number) {
    try {
      await joinConversation({ conversation_id: conversationId }).send();
      toast.success('已加入会话');
    } catch (error) {
      toast.error('加入会话失败');
    }
  }

  async function leaveConv(conversationId: number) {
    try {
      await leaveConversation({ conversation_id: conversationId }).send();
      conversations.value = conversations.value.filter((item) => item.id !== conversationId);
      syncUnreadCount();

      if (currentConversation.value?.id === conversationId) {
        currentConversation.value = null;
        messages.value = [];
        typingUsers.value.clear();
      }

      realtime?.unsubscribeConversation(conversationId);
      toast.success('已离开会话');
    } catch (error) {
      toast.error('离开会话失败');
    }
  }

  function handleNewMessage(message: ImMessage) {
    if (message.conversation_id === currentConversation.value?.id) {
      if (!messages.value.some((item) => item.id === message.id)) {
        messages.value = [...messages.value, message];
      }
      updateConversationLastMessage(message.conversation_id, message);
      if (isMessageCenterActive.value) {
        void markAsRead(message.conversation_id, message.id);
      }
      return;
    }

    const target = conversations.value.find((item) => item.id === message.conversation_id);
    if (target) {
      target.unread_count = (target.unread_count || 0) + 1;
      updateConversationLastMessage(message.conversation_id, message);
      syncUnreadCount();
      return;
    }

    void fetchConversations();
  }

  function handleTyping(indicator: {
    conversation_id: number;
    user_id: number;
    is_typing: boolean;
    timestamp: string;
  }) {
    if (indicator.conversation_id !== currentConversation.value?.id) {
      return;
    }

    if (indicator.is_typing) {
      typingUsers.value.set(indicator.user_id, {
        userId: indicator.user_id,
        timestamp: indicator.timestamp,
      });
      return;
    }

    typingUsers.value.delete(indicator.user_id);
  }

  function handlePresenceUpdate(payload: UserPresence) {
    presence.value.set(payload.user_id, payload);
  }

  function handleMessageRecalled(messageId: number) {
    const target = messages.value.find((item) => item.id === messageId);
    if (!target) {
      return;
    }

    target.recalled_at = new Date().toISOString();
    updateConversationLastMessage(target.conversation_id, target);
  }

  function handleMessageEdited(message: ImMessage) {
    const index = messages.value.findIndex((item) => item.id === message.id);
    if (index === -1) {
      return;
    }

    messages.value[index] = message;
    updateConversationLastMessage(message.conversation_id, message);
  }

  function handleReadReceipt(receipt: ReadReceiptState) {
    const existing = readReceipts.value.get(receipt.conversation_id) || [];
    const next = existing.filter((item) => {
      return !(item.user_id === receipt.user_id && item.message_id <= receipt.message_id);
    });
    next.push(receipt);
    readReceipts.value.set(receipt.conversation_id, next);
  }

  function addDraftFiles(files: File[]) {
    const incoming = files.map(createDraftAttachment);
    draftAttachments.value = [...draftAttachments.value, ...incoming];
    return incoming;
  }

  function updateDraftAttachment(id: string, patch: Partial<DraftAttachment>) {
    const target = draftAttachments.value.find((item) => item.id === id);
    if (!target) {
      return;
    }

    Object.assign(target, patch);
  }

  function removeDraftAttachment(id: string) {
    draftAttachments.value = draftAttachments.value.filter((item) => item.id !== id);
  }

  function clearDraftAttachments() {
    draftAttachments.value = [];
  }

  function initWebSocket() {
    if (realtime) {
      return;
    }

    const notificationStore = useNotificationStore();
    realtime = useSocketIO({
      onMessage: handleNewMessage,
      onNotification: (payload) => {
        void notificationStore.fetchUnreadCount();
        void notificationStore.fetchNotifications(true);
        if (payload?.title) {
          toast.info(`新通知：${payload.title}`);
        }
      },
      onTypingStart: (indicator) => handleTyping({ ...indicator, is_typing: true }),
      onTypingStop: (indicator) => handleTyping({ ...indicator, is_typing: false }),
      onPresenceUpdate: handlePresenceUpdate,
      onMessageRecalled: handleMessageRecalled,
      onMessageEdited: handleMessageEdited,
      onReadReceipt: handleReadReceipt,
      onConnect: () => {
        isConnected.value = true;
        realtime?.updatePresence('online');
        if (currentConversation.value) {
          void realtime?.subscribeConversation(currentConversation.value.id);
        }
      },
      onDisconnect: () => {
        isConnected.value = false;
      },
    });

    void realtime.init();
  }

  function disposeRealtime() {
    realtime?.dispose();
    realtime = null;
    isConnected.value = false;
  }

  function sendTypingStatus(conversationId: number, isTyping: boolean) {
    realtime?.sendTypingStatus(conversationId, isTyping);
  }

  function updatePresence(status: string) {
    realtime?.updatePresence(status);
  }

  function setMessageCenterActive(active: boolean) {
    isMessageCenterActive.value = active;
  }

  return {
    conversations,
    currentConversation,
    messages,
    pinnedMessages,
    replyingTo,
    forwardingMessage,
    typingUsers,
    presence,
    unreadCount,
    isMessageCenterActive,
    isLoading,
    isLoadingHistory,
    isSending,
    hasMoreHistory,
    isConnected,
    accountDirectory,
    draftAttachments,
    readReceipts,

    sortedConversations,
    currentTypingUsers,
    conversationViewModels,
    currentConversationParticipants,
    currentConversationMeta,

    ensureAccountDirectory,
    fetchConversations,
    selectConversation,
    selectConversationById,
    loadHistory,
    sendNewMessage,
    markAsRead,
    recallMessageById,
    editMessageById,
    fetchPinnedMessages,
    pinMessageById,
    searchConversationMessages,
    fetchMessageReadStatus,
    createNewConversation,
    joinConv,
    leaveConv,
    initWebSocket,
    disposeRealtime,
    sendTypingStatus,
    updatePresence,
    setMessageCenterActive,
    addDraftFiles,
    updateDraftAttachment,
    removeDraftAttachment,
    clearDraftAttachments,
    getConversationParticipants,
    getConversationDisplayMeta,
  };
});
