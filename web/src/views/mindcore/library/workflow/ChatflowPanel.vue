<script setup lang="ts">
import type { TextUIPart, UIMessage } from 'ai';
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import {
  AlertCircle,
  Bot,
  History,
  MessageSquare,
  Plus,
  Trash2,
  X,
} from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  CreateConversation,
  DeleteConversation,
  ListConversations,
  ListMessages,
} from '@/api/mindcore/v1/conversation';
import { GetChatFlowRole } from '@/api/mindcore/v1/folder';
import { ListAgents, type Agent } from '@/api/mindcore/v1/agent';
import { useUserStore } from '@/store/modules/user';
import { useChatStore } from '@/store/modules/chat';
import { convertHistoryMessage } from '@/utils/chat/messageNormalizer';
import type { ChatSubmitPayload } from '../../chat/types';
import { useChatStream } from '../../chat/composables/useChatStream';
import ChatInput from '../../chat/components/ChatInput.vue';
import ChatMessageList from '../../chat/components/ChatMessageList.vue';

const props = defineProps<{
  workflowId: string;
  workflowName: string;
}>();

const emit = defineEmits<{
  close: [];
}>();

const userStore = useUserStore();
const chatStore = useChatStore();

const {
  messages,
  isStreaming,
  streamingMessage,
  error,
  hasError,
  sendMessage,
  stop,
  clearMessages,
} = useChatStream();

// Agent selector state
const agents = ref<Agent[]>([]);
const selectedAgentId = ref<string>('');
const loadingAgents = ref(false);

// Conversation list state
interface ConversationItem {
  id: string;
  title: string;
  created_at: string;
  updated_at: string;
}

const conversations = ref<ConversationItem[]>([]);
const activeConversationId = ref<string>('');
const loadingConversations = ref(false);
const loadingMessages = ref(false);
const creatingConversation = ref(false);

const messageLikes = reactive<Record<string, 'up' | 'down' | null>>({});
const openingMessage = ref('');
const suggestedQuestions = ref<string[]>([]);

const activeConversation = computed(() =>
  conversations.value.find((c) => c.id === activeConversationId.value)
);

const selectedAgent = computed(() =>
  agents.value.find((a) => a.id === selectedAgentId.value)
);

function getMessageText(message: UIMessage | null): string {
  if (!message) return '';
  return (message.parts.filter((part) => part.type === 'text') as TextUIPart[])
    .map((part) => part.text)
    .join('');
}

async function fetchAgents(): Promise<void> {
  loadingAgents.value = true;
  try {
    const res = await ListAgents({ page_size: 100 });
    agents.value = res?.items || [];
    // Auto-select first agent with matching workflow
    const matchingAgent = agents.value.find(
      (a) => String(a.workflow_id) === props.workflowId
    );
    if (matchingAgent) {
      selectedAgentId.value = matchingAgent.id;
    }
  } catch {
    agents.value = [];
  } finally {
    loadingAgents.value = false;
  }
}

async function fetchConversations(): Promise<void> {
  loadingConversations.value = true;
  try {
    const filter = selectedAgentId.value
      ? `agent_id = ${selectedAgentId.value}`
      : `workflow_id = ${props.workflowId}`;
    const res = await ListConversations({
      page_size: 100,
      order_by: 'updated_at',
      filter,
    });
    conversations.value = (res?.items || []).map((item: any) => ({
      id: String(item.id),
      title: item.title || '新对话',
      created_at: item.created_at,
      updated_at: item.updated_at,
    }));
  } catch {
    conversations.value = [];
  } finally {
    loadingConversations.value = false;
  }
}

async function loadOpeningMessage(): Promise<void> {
  try {
    // Load from Agent if selected
    if (selectedAgent.value) {
      openingMessage.value = selectedAgent.value.opening_message || '';
      if (selectedAgent.value.suggested_questions_json) {
        try {
          suggestedQuestions.value = JSON.parse(
            selectedAgent.value.suggested_questions_json
          );
        } catch {
          suggestedQuestions.value = [];
        }
      }
      return;
    }

    // Fallback to ChatFlowRole
    const role = await GetChatFlowRole(Number(props.workflowId));
    if (role?.opening_message) {
      openingMessage.value = role.opening_message;
    }
    if (role?.suggested_questions_json) {
      try {
        suggestedQuestions.value = JSON.parse(role.suggested_questions_json);
      } catch {
        suggestedQuestions.value = [];
      }
    }
  } catch {
    openingMessage.value = '';
    suggestedQuestions.value = [];
  }
}

async function selectConversation(id: string): Promise<void> {
  if (id === activeConversationId.value) return;
  activeConversationId.value = id;
  clearMessages();
  messageLikes[id] = null;

  loadingMessages.value = true;
  try {
    const res = await ListMessages(id, {
      page_size: 100,
      order_by: 'created_at',
    });
    const historyMessages = (res?.items || []).map(convertHistoryMessage);
    messages.value = historyMessages;
  } catch {
    messages.value = [];
  } finally {
    loadingMessages.value = false;
  }
}

async function createConversation(): Promise<void> {
  creatingConversation.value = true;
  try {
    const conv = await CreateConversation({
      workflow_id: Number(props.workflowId),
      agent_id: selectedAgentId.value ? Number(selectedAgentId.value) : undefined,
      title: '新对话',
    });
    if (conv?.id) {
      await fetchConversations();
      selectConversation(String(conv.id));
    }
  } catch {
    toast.error('创建对话失败');
  } finally {
    creatingConversation.value = false;
  }
}

async function deleteConversation(id: string, event: Event): Promise<void> {
  event.stopPropagation();
  try {
    await DeleteConversation(id);
    conversations.value = conversations.value.filter((c) => c.id !== id);
    if (activeConversationId.value === id) {
      activeConversationId.value = '';
      clearMessages();
    }
    toast.success('对话已删除');
  } catch {
    toast.error('删除对话失败');
  }
}

async function handleChatSubmit(payload: ChatSubmitPayload): Promise<void> {
  if (!activeConversationId.value) return;
  const prompt = payload.text.trim();
  if (!prompt) return;

  await sendMessage({
    text: prompt,
    sessionId: activeConversationId.value,
    model: chatStore.config.model,
    think: chatStore.config.enableThinking,
    search: chatStore.config.enableSearch,
    knowledgeBases: chatStore.config.knowledgeBases.map(Number),
    token: userStore.token,
    type: chatStore.config.chatMode,
  });
}

async function handleRetry(message: UIMessage): Promise<void> {
  const idx = messages.value.findIndex((item) => item.id === message.id);
  if (idx === -1) return;
  const userMsg = messages.value
    .slice(0, idx)
    .toReversed()
    .find((item) => item.role === 'user');
  const promptText = getMessageText(userMsg || null);
  if (!promptText || !activeConversationId.value) return;

  messages.value = messages.value.slice(0, idx);
  await sendMessage({
    text: promptText,
    sessionId: activeConversationId.value,
    model: chatStore.config.model,
    think: chatStore.config.enableThinking,
    search: chatStore.config.enableSearch,
    knowledgeBases: chatStore.config.knowledgeBases.map(Number),
    token: userStore.token,
    type: chatStore.config.chatMode,
  });
}

function handleLike(messageId: string, type: 'up' | 'down'): void {
  messageLikes[messageId] = messageLikes[messageId] === type ? null : type;
  toast.success(type === 'up' ? '已标记为有帮助' : '已标记为没帮助');
}

async function copyText(text: string): Promise<void> {
  if (!text) return;
  try {
    await navigator.clipboard.writeText(text);
    toast.success('已复制到剪贴板');
  } catch {
    toast.error('复制失败');
  }
}

function clearError(): void {
  error.value = null;
}

// Watch agent selection changes
watch(selectedAgentId, async () => {
  activeConversationId.value = '';
  clearMessages();
  await Promise.all([fetchConversations(), loadOpeningMessage()]);
});

onMounted(async () => {
  await Promise.all([fetchAgents(), fetchConversations(), loadOpeningMessage()]);
});
</script>

<template>
  <div class="flex h-full flex-col border-l border-slate-200 bg-white">
    <!-- Header -->
    <div class="flex shrink-0 items-center justify-between border-b border-slate-200 px-4 py-3">
      <div class="flex items-center gap-2">
        <MessageSquare class="h-4 w-4 text-slate-500" />
        <span class="text-sm font-semibold text-slate-700">对话测试</span>
      </div>
      <Button variant="ghost" size="icon" class="h-7 w-7" @click="emit('close')">
        <X class="h-4 w-4" />
      </Button>
    </div>

    <!-- Agent Selector -->
    <div class="shrink-0 border-b border-slate-200 px-4 py-3">
      <div class="flex items-center gap-2">
        <span class="text-xs font-medium text-slate-500">测试目标</span>
        <Select v-model="selectedAgentId">
          <SelectTrigger class="h-8 flex-1">
            <SelectValue placeholder="选择 Agent 或使用工作流">
              <div v-if="selectedAgent" class="flex items-center gap-2">
                <Avatar class="h-5 w-5">
                  <AvatarImage :src="selectedAgent.avatar_uri" />
                  <AvatarFallback class="text-xs">{{ selectedAgent.name?.charAt(0) || 'A' }}</AvatarFallback>
                </Avatar>
                <span class="truncate">{{ selectedAgent.name }}</span>
              </div>
              <span v-else class="text-slate-500">{{ workflowName }}</span>
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">
              <div class="flex items-center gap-2">
                <Bot class="h-4 w-4 text-slate-400" />
                <span>{{ workflowName }} (工作流)</span>
              </div>
            </SelectItem>
            <SelectItem
              v-for="agent in agents"
              :key="agent.id"
              :value="agent.id"
            >
              <div class="flex items-center gap-2">
                <Avatar class="h-5 w-5">
                  <AvatarImage :src="agent.avatar_uri" />
                  <AvatarFallback class="text-xs">{{ agent.name?.charAt(0) || 'A' }}</AvatarFallback>
                </Avatar>
                <span>{{ agent.name }}</span>
              </div>
            </SelectItem>
          </SelectContent>
        </Select>
      </div>
    </div>

    <!-- Conversation List -->
    <div class="shrink-0 border-b border-slate-200">
      <div class="flex items-center justify-between px-4 py-2">
        <span class="text-xs font-medium text-slate-500">对话列表</span>
        <Button
          variant="ghost"
          size="sm"
          class="h-6 gap-1 px-2 text-xs text-slate-500 hover:text-slate-700"
          :disabled="creatingConversation"
          @click="createConversation"
        >
          <Plus class="h-3 w-3" />
          新建
        </Button>
      </div>
      <ScrollArea class="h-28">
        <div v-if="loadingConversations" class="px-4 py-3 text-center text-xs text-slate-400">
          加载中...
        </div>
        <div v-else-if="conversations.length === 0" class="px-4 py-3 text-center text-xs text-slate-400">
          暂无对话，点击"新建"开始
        </div>
        <div v-else class="space-y-0.5 px-2 pb-2">
          <div
            v-for="conv in conversations"
            :key="conv.id"
            class="group flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-sm transition-colors hover:bg-slate-100"
            :class="{ 'bg-slate-100 font-medium text-slate-900': conv.id === activeConversationId, 'text-slate-600': conv.id !== activeConversationId }"
            @click="selectConversation(conv.id)"
          >
            <MessageSquare class="h-3.5 w-3.5 shrink-0 text-slate-400" />
            <span class="truncate flex-1">{{ conv.title }}</span>
            <Button
              variant="ghost"
              size="icon"
              class="h-5 w-5 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity"
              @click="deleteConversation(conv.id, $event)"
            >
              <Trash2 class="h-3 w-3 text-slate-400 hover:text-red-500" />
            </Button>
          </div>
        </div>
      </ScrollArea>
    </div>

    <!-- Error Banner -->
    <div
      v-if="hasError"
      class="mx-3 mt-2 flex items-start gap-2 rounded-md border border-red-200 bg-red-50 px-2.5 py-1.5 text-xs text-red-700"
    >
      <AlertCircle class="mt-0.5 h-3.5 w-3.5 shrink-0" />
      <span class="min-w-0 flex-1 break-words">{{ error }}</span>
      <Button variant="ghost" size="icon" class="h-5 w-5 shrink-0" @click="clearError">
        <X class="h-3 w-3" />
      </Button>
    </div>

    <!-- Chat Area -->
    <div v-if="!activeConversationId" class="flex flex-1 flex-col items-center justify-center">
      <Avatar class="h-16 w-16">
        <AvatarImage :src="selectedAgent?.avatar_uri" />
        <AvatarFallback class="text-2xl">{{ selectedAgent?.name?.charAt(0) || workflowName?.charAt(0) || 'W' }}</AvatarFallback>
      </Avatar>
      <p class="mt-3 text-sm font-medium text-slate-700">{{ selectedAgent?.name || workflowName }}</p>
      <p class="mt-1 text-xs text-slate-400">选择或新建对话开始聊天</p>

      <!-- Opening Message -->
      <div v-if="openingMessage" class="mt-4 max-w-[90%] rounded-lg bg-slate-100 px-3 py-2 text-sm text-slate-700">
        {{ openingMessage }}
      </div>

      <!-- Suggested Questions -->
      <div v-if="suggestedQuestions.length > 0" class="mt-4 flex flex-wrap justify-center gap-2">
        <Button
          v-for="(q, idx) in suggestedQuestions.slice(0, 3)"
          :key="idx"
          variant="outline"
          size="sm"
          class="h-7 max-w-[200px] truncate text-xs"
          @click="createConversation().then(() => handleChatSubmit({ text: q, attachments: [] }))"
        >
          {{ q }}
        </Button>
      </div>
    </div>

    <template v-else>
      <!-- Messages -->
      <div class="flex-1 overflow-hidden">
        <div v-if="loadingMessages" class="flex h-full items-center justify-center">
          <div class="h-6 w-6 animate-spin rounded-full border-2 border-slate-200 border-t-indigo-600" />
        </div>
        <ChatMessageList
          v-else
          :messages="messages"
          :streaming-message="streamingMessage"
          :message-likes="messageLikes"
          @copy="copyText"
          @retry="handleRetry"
          @like="handleLike"
          @open-citation="() => {}"
          @open-references="() => {}"
          @suggest-question="(q) => handleChatSubmit({ text: q, attachments: [] })"
        />
      </div>

      <!-- Input -->
      <div class="shrink-0 border-t border-slate-200 px-3 py-3">
        <ChatInput
          :is-streaming="isStreaming"
          :has-references="false"
          :references-count="0"
          @submit="handleChatSubmit"
          @stop="stop"
          @knowledge-base-click="() => {}"
          @reference-click="() => {}"
        />
      </div>
    </template>
  </div>
</template>
