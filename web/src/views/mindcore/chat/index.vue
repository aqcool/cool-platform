<script setup lang="ts">
import type { TextUIPart, UIMessage } from 'ai';
import { computed, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { AlertCircle, X } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { GetAgent, mapAgentToForm } from '@/api/mindcore/v1/agent';
import { GetApp } from '@/api/mindcore/v1/app';
import { ClearConversation } from '@/api/mindcore/v1/conversation';
import { GetChatFlowRole } from '@/api/mindcore/v1/folder';
import { useUserStore } from '@/store/modules/user';
import { useChatStore } from '@/store/modules/chat';
import type { ChatSubmitPayload, ParsedCitation, ReferenceItem } from './types';
import { useChatStream } from './composables/useChatStream';
import { useConversationSession } from './composables/useConversationSession';
import {
  extractReferencesFromMessage,
} from './composables/useMessageReferences';
import ChatHeader from './components/ChatHeader.vue';
import ChatInput from './components/ChatInput.vue';
import ChatMessageList from './components/ChatMessageList.vue';
import KnowledgeBaseSelector from './components/KnowledgeBaseSelector.vue';
import ReferenceDrawer from './components/ReferenceDrawer.vue';

const route = useRoute();
const router = useRouter();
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

function applyHistoryMessages(historyMessages: UIMessage[]): void {
  clearMessages();
  messages.value = historyMessages;
}

const {
  currentSessionId,
  hasRuntimeContext,
  loadingHistory,
  routeAgentId,
  routeAppId,
  routeWorkflowId,
  ensureSessionId,
  resetSession,
} = useConversationSession({
  route,
  router,
  applyHistoryMessages,
});

const knowledgeBaseModalVisible = ref(false);
const referenceDrawerVisible = ref(false);
const activeReferences = ref<ReferenceItem[]>([]);
const messageLikes = reactive<Record<string, 'up' | 'down' | null>>({});
const contextName = ref('');

const selectedKnowledgeBaseItems = computed(() =>
  chatStore.config.knowledgeBases.map((id) => ({
    id,
    name: '',
    type: 'document',
  }))
);

const activeReferencesCount = computed(() => activeReferences.value.length);

function getMessageText(message: UIMessage | null): string {
  if (!message) return '';
  return (message.parts.filter((part) => part.type === 'text') as TextUIPart[])
    .map((part) => part.text)
    .join('');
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

async function loadRuntimeContextName(): Promise<void> {
  contextName.value = '';
  try {
    if (routeAgentId.value) {
      const agent = await GetAgent(routeAgentId.value);
      contextName.value = agent?.name || `Agent #${routeAgentId.value}`;
      return;
    }
    if (routeAppId.value) {
      const app = await GetApp(routeAppId.value);
      contextName.value = app?.name || `App #${routeAppId.value}`;
    }
  } catch {
    contextName.value = routeAgentId.value
      ? `Agent #${routeAgentId.value}`
      : routeAppId.value
        ? `App #${routeAppId.value}`
        : '';
  }
}

async function loadOpeningMessage(): Promise<void> {
  if (messages.value.length > 0) return;
  try {
    let workflowId: number | undefined;
    if (routeWorkflowId.value) {
      workflowId = routeWorkflowId.value;
    } else if (routeAgentId.value) {
      const agent = await GetAgent(routeAgentId.value);
      const agentForm = agent ? mapAgentToForm(agent) : null;
      workflowId = agentForm?.workflow_id ? Number(agentForm.workflow_id) : undefined;
      if (agentForm?.opening_message && messages.value.length === 0) {
        let suggestedQuestions: string[] = [];
        try {
          suggestedQuestions = JSON.parse(agentForm.suggested_questions_json || '[]');
        } catch {
          suggestedQuestions = [];
        }
        messages.value.push({
          id: `opening-${Date.now()}`,
          role: 'assistant',
          content: agentForm.opening_message,
          parts: [{ type: 'text', text: agentForm.opening_message }],
          createdAt: new Date(),
          ...(suggestedQuestions.length > 0 && {
            metadata: { suggested_questions: suggestedQuestions },
          }),
        } as UIMessage);
        return;
      }
    } else if (routeAppId.value) {
      const app = await GetApp(routeAppId.value);
      workflowId = app?.default_workflow_id ? Number(app.default_workflow_id) : undefined;
    }
    if (!workflowId) return;
    const role = await GetChatFlowRole(workflowId);
    if (role?.opening_message) {
      const suggestedQuestions = role.suggested_questions_json
        ? JSON.parse(role.suggested_questions_json)
        : [];
      messages.value.push({
        id: `opening-${Date.now()}`,
        role: 'assistant',
        content: role.opening_message,
        parts: [{ type: 'text', text: role.opening_message }],
        createdAt: new Date(),
        ...(suggestedQuestions.length > 0 && {
          metadata: { suggested_questions: suggestedQuestions },
        }),
      } as UIMessage);
    }
  } catch {
    // No chatflow role configured — silent
  }
}

function closeReferenceDrawer(): void {
  referenceDrawerVisible.value = false;
  activeReferences.value = [];
}

function openReferenceDrawerForMessage(message: UIMessage): void {
  const refs = extractReferencesFromMessage(message);
  if (refs.length === 0) return;
  activeReferences.value = refs;
  referenceDrawerVisible.value = true;
}

function openKnowledgeReference(knowledgeId: string, title?: string): void {
  router.push({
    path: '/preview',
    query: {
      knowledgeId,
      name: title || '文档',
    },
  });
}

function handleCitationClick(citation: ParsedCitation): void {
  if (citation.knowledge_id) {
    openKnowledgeReference(citation.knowledge_id, citation.title);
    return;
  }
  if (citation.url?.startsWith('http://') || citation.url?.startsWith('https://')) {
    window.open(citation.url, '_blank');
  }
}

function handleReferenceOpen(item: ReferenceItem): void {
  const knowledgeId = item.knowledge_id || item.knowledgeId;
  if (knowledgeId) {
    openKnowledgeReference(String(knowledgeId), item.title);
    return;
  }
  if (item.url?.startsWith('http://') || item.url?.startsWith('https://')) {
    window.open(item.url, '_blank');
  }
}

function handleLike(messageId: string, type: 'up' | 'down'): void {
  messageLikes[messageId] = messageLikes[messageId] === type ? null : type;
  toast.success(type === 'up' ? '已标记为有帮助' : '已标记为没帮助');
}

async function handleRetry(message: UIMessage): Promise<void> {
  const idx = messages.value.findIndex((item) => item.id === message.id);
  if (idx === -1) return;
  const userMsg = messages.value
    .slice(0, idx)
    .toReversed()
    .find((item) => item.role === 'user');
  const promptText = getMessageText(userMsg || null);
  if (!promptText || !currentSessionId.value) return;

  messages.value = messages.value.slice(0, idx);
  await sendMessage({
    text: promptText,
    sessionId: currentSessionId.value,
    model: chatStore.config.model,
    think: chatStore.config.enableThinking,
    search: chatStore.config.enableSearch,
    knowledgeBases: chatStore.config.knowledgeBases.map(Number),
    token: userStore.token,
    type: chatStore.config.chatMode,
  });
}

function handleEditUserMessage(message: UIMessage): void {
  const text = getMessageText(message);
  const idx = messages.value.findIndex((item) => item.id === message.id);
  if (idx !== -1) {
    messages.value = messages.value.slice(0, idx);
  }
  toast.info(`已清除该消息及之后记录，请重新输入：${text.slice(0, 60)}${text.length > 60 ? '...' : ''}`);
}

async function handleStop(): Promise<void> {
  stop();
}

function handleKnowledgeBaseSelect(rows: Array<{ id: string | number }>): void {
  chatStore.updateConfig({
    knowledgeBases: rows.map((row) => String(row.id)),
  });
}

async function handleChatSubmit(payload: ChatSubmitPayload): Promise<void> {
  if (!hasRuntimeContext.value) {
    toast.warning('请先从项目开发中的 App 或 Agent 进入运行页');
    return;
  }
  const prompt = payload.text.trim();
  if (payload.attachments.length > 0) {
    toast.warning('暂不支持附件问答');
  }
  if (!prompt) return;

  const sessionId = await ensureSessionId();
  if (!sessionId) {
    toast.error('创建会话失败');
    return;
  }

  await loadOpeningMessage();

  await sendMessage({
    text: prompt,
    sessionId,
    model: chatStore.config.model,
    think: chatStore.config.enableThinking,
    search: chatStore.config.enableSearch,
    knowledgeBases: chatStore.config.knowledgeBases.map(Number),
    token: userStore.token,
    type: chatStore.config.chatMode,
  });
}

async function handleClearConversation(): Promise<void> {
  if (!currentSessionId.value) return;
  try {
    await ClearConversation(currentSessionId.value);
    clearMessages();
    closeReferenceDrawer();
    toast.success('会话已清空');
  } catch {
    toast.error('清空会话失败');
  }
}

async function handleNewConversation(): Promise<void> {
  stop();
  clearMessages();
  closeReferenceDrawer();
  resetSession();
  await router.push({ path: '/chat/index', query: route.query });
}

function handleBackToDevelop(): void {
  router.push('/mindcore/develop');
}

watch(
  () => [routeAppId.value, routeAgentId.value],
  async () => {
    await loadRuntimeContextName();
    await loadOpeningMessage();
  },
  { immediate: true }
);
</script>

<template>
  <div class="relative flex h-full overflow-hidden">
    <div class="relative flex h-full flex-1 flex-col bg-white transition-all duration-300 dark:bg-gray-900">
      <ChatHeader
        :session-id="currentSessionId"
        :app-id="routeAppId"
        :agent-id="routeAgentId"
        :context-name="contextName"
        :loading-history="loadingHistory"
        @back="handleBackToDevelop"
        @clear="handleClearConversation"
        @new-conversation="handleNewConversation"
      />

      <div
        v-if="!hasRuntimeContext"
        class="mx-auto mt-10 flex w-[calc(100%-2rem)] max-w-2xl flex-col items-center rounded-xl border border-dashed border-gray-200 bg-gray-50 px-6 py-10 text-center dark:border-gray-800 dark:bg-gray-900"
      >
        <div class="text-base font-semibold text-gray-900 dark:text-gray-100">请选择 App 或 Agent 后再运行</div>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
          对话不再作为独立页面使用，请从项目开发中的应用或智能体进入运行态。
        </p>
        <Button class="mt-5" @click="handleBackToDevelop">返回项目开发</Button>
      </div>

      <div
        v-if="hasRuntimeContext && hasError"
        class="mx-auto mt-4 flex w-[calc(100%-2rem)] max-w-3xl items-start gap-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700 dark:border-red-900/60 dark:bg-red-950/40 dark:text-red-300"
      >
        <AlertCircle class="mt-0.5 size-4 shrink-0" />
        <div class="min-w-0 flex-1 break-words">
          {{ error }}
        </div>
        <Button variant="ghost" size="icon" class="size-7 shrink-0" @click="clearError">
          <X class="size-4" />
        </Button>
      </div>

      <ChatMessageList
        v-if="hasRuntimeContext"
        :messages="messages"
        :streaming-message="streamingMessage"
        :message-likes="messageLikes"
        @copy="copyText"
        @retry="handleRetry"
        @like="handleLike"
        @edit-user-message="handleEditUserMessage"
        @open-references="openReferenceDrawerForMessage"
        @open-citation="handleCitationClick"
        @suggest-question="(q) => handleChatSubmit({ text: q, attachments: [] })"
      />

      <div
        v-if="hasRuntimeContext"
        class="shrink-0 border-t border-gray-100 bg-white/95 px-4 py-4 dark:border-gray-800 dark:bg-gray-900/95"
      >
        <div class="mx-auto max-w-3xl">
          <ChatInput
            :is-streaming="isStreaming"
            :has-references="activeReferencesCount > 0"
            :references-count="activeReferencesCount"
            @submit="handleChatSubmit"
            @stop="handleStop"
            @knowledge-base-click="knowledgeBaseModalVisible = true"
            @reference-click="referenceDrawerVisible = true"
          />
        </div>
      </div>
    </div>

    <KnowledgeBaseSelector
      v-model="knowledgeBaseModalVisible"
      :default-selected="selectedKnowledgeBaseItems"
      @confirm="handleKnowledgeBaseSelect"
    />
    <ReferenceDrawer
      :visible="referenceDrawerVisible"
      :list="activeReferences"
      @close="closeReferenceDrawer"
      @open="handleReferenceOpen"
    />
  </div>
</template>
