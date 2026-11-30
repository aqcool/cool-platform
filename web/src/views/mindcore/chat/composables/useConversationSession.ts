import type { UIMessage } from 'ai';
import { computed, ref, watch } from 'vue';
import type { RouteLocationNormalizedLoaded, Router } from 'vue-router';
import { CreateConversation, ListMessages as ListConversationMessages } from '@/api/mindcore/v1/conversation';
import { useChatStore } from '@/store/modules/chat';
import { convertHistoryMessage } from '@/utils/chat/messageNormalizer';
import type { ConversationContext } from '../types';

export interface UseConversationSessionOptions {
  route: RouteLocationNormalizedLoaded;
  router: Router;
  applyHistoryMessages: (messages: UIMessage[]) => void;
}

export function normalizeSessionId(value?: string | string[]): string {
  if (!value) return '';
  const sessionId = Array.isArray(value) ? value[0] : String(value);
  if (sessionId === 'index') return '';
  return /^([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|\d+)$/i.test(
    sessionId
  )
    ? sessionId
    : '';
}

function numberQuery(value: unknown): number | undefined {
  if (Array.isArray(value)) return numberQuery(value[0]);
  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : undefined;
}

export function buildConversationContext(chatStore: ReturnType<typeof useChatStore>): ConversationContext {
  return {
    model: chatStore.config.model,
    thinking_enabled: chatStore.config.enableThinking,
    web_search_enabled: chatStore.config.enableSearch,
    deep_research_enabled: chatStore.config.enableDeepResearch,
    knowledge_base_ids: chatStore.config.knowledgeBases,
    chat_mode: chatStore.config.chatMode,
  };
}

export function useConversationSession(options: UseConversationSessionOptions) {
  const chatStore = useChatStore();
  const currentSessionId = ref<string>(normalizeSessionId(options.route.params.id as string));
  const skipHistorySessionId = ref('');
  const loadingHistory = ref(false);

  const routeAppId = computed(() => numberQuery(options.route.query.app_id));
  const routeAgentId = computed(() => numberQuery(options.route.query.agent_id));
  const routeWorkflowId = computed(() => numberQuery(options.route.query.workflow_id));
  const hasRuntimeContext = computed(() => !!routeAppId.value || !!routeAgentId.value || !!routeWorkflowId.value);

  async function ensureSessionId(): Promise<string> {
    if (currentSessionId.value) return currentSessionId.value;
    if (!hasRuntimeContext.value) return '';

    const res = await CreateConversation({
      title: '新对话',
      context_json: JSON.stringify(buildConversationContext(chatStore)),
      app_id: routeAppId.value,
      agent_id: routeAgentId.value,
      workflow_id: routeWorkflowId.value,
    });
    const sessionId = normalizeSessionId(String(res?.id || ''));
    if (!sessionId) return '';

    currentSessionId.value = sessionId;
    skipHistorySessionId.value = sessionId;
    await options.router.push({
      name: 'ChatPage',
      params: { id: sessionId },
      query: options.route.query,
    });
    return sessionId;
  }

  async function loadHistory(sessionId: string): Promise<void> {
    const normalizedId = normalizeSessionId(sessionId);
    if (!normalizedId) {
      chatStore.resetConfig();
      options.applyHistoryMessages([]);
      return;
    }

    loadingHistory.value = true;
    try {
      currentSessionId.value = normalizedId;
      await chatStore.loadSession(normalizedId);
      const res = await ListConversationMessages(normalizedId, {
        page_size: 100,
        order_by: 'created_at',
      });
      const historyMessages = (res.items || []).map(convertHistoryMessage);
      options.applyHistoryMessages(historyMessages);
    } finally {
      loadingHistory.value = false;
    }
  }

  function resetSession(): void {
    currentSessionId.value = '';
    chatStore.resetConfig();
    options.applyHistoryMessages([]);
  }

  watch(
    () => options.route.params.id,
    (newId) => {
      const normalizedId = normalizeSessionId(newId as string);
      if (!normalizedId) {
        resetSession();
        return;
      }

      currentSessionId.value = normalizedId;
      if (normalizedId === skipHistorySessionId.value) {
        skipHistorySessionId.value = '';
        return;
      }

      void loadHistory(normalizedId);
    },
    { immediate: true }
  );

  return {
    currentSessionId,
    loadingHistory,
    hasRuntimeContext,
    routeAgentId,
    routeAppId,
    routeWorkflowId,
    ensureSessionId,
    loadHistory,
    resetSession,
  };
}
