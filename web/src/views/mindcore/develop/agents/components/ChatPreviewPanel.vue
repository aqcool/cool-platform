<script setup lang="ts">
import { ref, watch, inject, computed } from 'vue';
import type { AgentFormModel } from '@/api/mindcore/v1/agent';
import { parseToolsConfig } from './ide/orchestration/toolsConfig';
import { getAgentModeFromForm } from './ide/agentMode';
import type { UIMessage } from 'ai';
import { toast } from 'vue-sonner';
import { Send, Square, MessageSquare, Mic, Keyboard } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { CreateConversation } from '@/api/mindcore/v1/conversation';
import { useChatStream } from '@/views/mindcore/chat/composables/useChatStream';
import ChatMessageList from '@/views/mindcore/chat/components/ChatMessageList.vue';

const props = defineProps<{
  agentId: string;
}>();

const form = inject<AgentFormModel>('agentForm');

const isChatflowMode = computed(
  () => getAgentModeFromForm(form ?? {}) === 'single_chatflow',
);
const voiceInputMode = computed(
  () =>
    isChatflowMode.value &&
    parseToolsConfig(form?.tools_config ?? '').user_input_mode === 'voice',
);

const {
  messages,
  isStreaming,
  streamingMessage,
  sendMessage,
  stop,
  clearMessages,
} = useChatStream();

const inputText = ref('');
const sessionId = ref('');
const initializing = ref(false);
const messageLikes = ref<Record<string, 'up' | 'down' | null>>({});

async function ensureSession() {
  if (sessionId.value) return sessionId.value;
  if (!props.agentId) {
    toast.error('请先保存智能体');
    return '';
  }
  initializing.value = true;
  try {
    const res = await CreateConversation({
      title: '调试对话',
      context_json: JSON.stringify({}),
      agent_id: Number(props.agentId),
    });
    sessionId.value = String(res?.id || '');
    return sessionId.value;
  } catch (e: any) {
    toast.error(e?.message || '创建对话失败');
    return '';
  } finally {
    initializing.value = false;
  }
}

async function handleSubmit() {
  const text = inputText.value.trim();
  if (!text || isStreaming.value) return;
  const sid = await ensureSession();
  if (!sid) return;
  inputText.value = '';
  await sendMessage({
    sessionId: sid,
    text,
    token: '',
  });
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault();
    handleSubmit();
  }
}

function handleStop() {
  stop();
}

function handleCopy(text: string) {
  navigator.clipboard.writeText(text);
  toast.success('已复制');
}

function handleRetry(message: UIMessage) {
  // Find the user message before this assistant message
  const idx = messages.value.findIndex((m) => m.id === message.id);
  if (idx > 0) {
    const userMsg = messages.value[idx - 1];
    if (userMsg.role === 'user') {
      const text = userMsg.parts?.filter((p) => p.type === 'text').map((p: any) => p.text).join('');
      if (text) {
        // Remove last assistant message and resend
        messages.value = messages.value.slice(0, idx);
        sendMessage({ sessionId: sessionId.value, text, token: '' });
      }
    }
  }
}

watch(() => props.agentId, () => {
  sessionId.value = '';
  clearMessages();
});
</script>

<template>
  <div class="flex h-full flex-col bg-white">
    <!-- Messages -->
    <div class="flex-1 overflow-y-auto">
      <div v-if="messages.length === 0 && !initializing" class="flex h-full flex-col items-center justify-center text-gray-300">
        <MessageSquare class="mb-3 size-10" />
        <p class="text-sm">发送消息开始调试</p>
      </div>
      <ChatMessageList
        v-else
        :messages="messages"
        :streaming-message="streamingMessage"
        :message-likes="messageLikes"
        @copy="handleCopy"
        @retry="handleRetry"
      />
    </div>

    <!-- Input -->
    <div class="shrink-0 border-t border-gray-100 p-3">
      <div v-if="voiceInputMode" class="flex flex-col items-center gap-2 px-2 pb-1">
        <button
          type="button"
          class="flex w-full items-center justify-center gap-2 rounded-full border border-[#e5e6eb] bg-[#f7f8fa] py-3.5 text-sm text-[#4e5969]"
        >
          <Mic class="size-4 text-[#6b5cff]" />
          按住此处或空格说话
          <Keyboard class="size-4 text-[#86909c]" />
        </button>
        <p class="text-center text-xs text-[#86909c]">
          内容由 AI 生成，无法确保真实准确，仅供参考。
        </p>
      </div>
      <div v-else class="relative">
        <Textarea
          v-model="inputText"
          placeholder="输入消息..."
          class="min-h-[40px] max-h-[120px] resize-none pr-10 text-sm"
          @keydown="handleKeydown"
        />
        <div class="absolute bottom-2 right-2">
          <Button
            v-if="isStreaming"
            variant="ghost"
            size="icon"
            class="size-6"
            @click="handleStop"
          >
            <Square class="size-3.5 fill-gray-400 text-gray-400" />
          </Button>
          <Button
            v-else
            variant="ghost"
            size="icon"
            class="size-6"
            :disabled="!inputText.trim()"
            @click="handleSubmit"
          >
            <Send class="size-3.5 text-gray-400" />
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
