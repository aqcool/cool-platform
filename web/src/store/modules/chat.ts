import { defineStore } from 'pinia';
import { GetConversation, UpdateConversation } from '@/api/mindcore/v1/conversation';
import { debounce } from 'lodash-es';

export interface ChatConfig {
  model: string;
  enableThinking: boolean;
  enableSearch: boolean;
  enableDeepResearch: boolean;
  knowledgeBases: string[];
  chatMode: 'normal' | 'agent'; // 对话模式: normal-普通模式(RAG检索), agent-Agent模式(工具调用)
}

export interface ChatState {
  currentSessionId: string | null;
  config: ChatConfig;
}

const DEFAULT_CONFIG: ChatConfig = {
  model: 'gpt-4-turbo',
  enableThinking: false,
  enableSearch: false,
  enableDeepResearch: false,
  knowledgeBases: [],
  chatMode: 'agent', // 默认使用 Agent 模式
};

function mapSessionConfigToChatConfig(
  sessionConfig: Record<string, any> | null | undefined
): ChatConfig {
  return {
    model: sessionConfig?.model || DEFAULT_CONFIG.model,
    enableThinking:
      sessionConfig?.thinking_enabled ?? DEFAULT_CONFIG.enableThinking,
    enableSearch:
      sessionConfig?.web_search_enabled ?? DEFAULT_CONFIG.enableSearch,
    enableDeepResearch:
      sessionConfig?.deep_research_enabled ?? DEFAULT_CONFIG.enableDeepResearch,
    knowledgeBases:
      sessionConfig?.knowledge_base_ids ||
      sessionConfig?.knowledge_bases ||
      DEFAULT_CONFIG.knowledgeBases,
    chatMode: sessionConfig?.chat_mode || sessionConfig?.type || DEFAULT_CONFIG.chatMode,
  };
}

// Debounced update function to sync config to backend
const debouncedUpdate = debounce(async (id: string, contextJson: string) => {
  try {
    await UpdateConversation(id, { context_json: contextJson });
  } catch (error) {
    console.error('Failed to sync chat config:', error);
  }
}, 1000);

export const useChatStore = defineStore('chat', {
  state: (): ChatState => ({
    currentSessionId: null,
    config: { ...DEFAULT_CONFIG },
  }),
  getters: {
    getConfig(): ChatConfig {
      return this.config;
    },
  },
  actions: {
    loadSystemDefaults() {
      this.config = { ...DEFAULT_CONFIG };
    },

    // Load session and parse config
    async loadSession(id: string) {
      // Flush any pending updates from previous session
      debouncedUpdate.flush();

      this.currentSessionId = id;
      this.loadSystemDefaults();
      try {
        const res: any = await GetConversation(id);
        if (res) {
          let sessionConfig = res.context_json;
          // Handle stringified JSON if necessary
          if (typeof sessionConfig === 'string') {
            try {
              sessionConfig = JSON.parse(sessionConfig);
            } catch (e) {
              console.error('Failed to parse context_json:', e);
              sessionConfig = {};
            }
          }

          this.config = {
            ...this.config,
            ...mapSessionConfigToChatConfig(sessionConfig),
          };
        }
      } catch (error) {
        console.error('Failed to load session:', error);
      }
    },

    // Update config and sync to backend
    updateConfig(partialConfig: Partial<ChatConfig>) {
      this.config = { ...this.config, ...partialConfig };

      if (this.currentSessionId) {
        const contextJson = JSON.stringify({
          model: this.config.model,
          thinking_enabled: this.config.enableThinking,
          web_search_enabled: this.config.enableSearch,
          deep_research_enabled: this.config.enableDeepResearch,
          knowledge_base_ids: this.config.knowledgeBases,
          chat_mode: this.config.chatMode,
        });
        debouncedUpdate(this.currentSessionId, contextJson);
      }
    },

    resetConfig() {
      // Cancel any pending updates since we are resetting
      debouncedUpdate.cancel();
      this.currentSessionId = null;
      this.config = { ...DEFAULT_CONFIG };
    },
  },
});

export function useChatStoreWidthOut() {
  return useChatStore();
}
