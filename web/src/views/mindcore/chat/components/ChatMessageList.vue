<script setup lang="ts">
import type { UIMessage } from 'ai';
import Conversation from '@/components/ai-elements/conversation/Conversation.vue';
import type { ParsedCitation } from '../types';
import AssistantMessage from './AssistantMessage.vue';
import UserMessage from './UserMessage.vue';

defineProps<{
  messages: UIMessage[];
  streamingMessage: UIMessage | null;
  messageLikes: Record<string, 'up' | 'down' | null>;
}>();

const emit = defineEmits<{
  copy: [text: string];
  editUserMessage: [message: UIMessage];
  like: [messageId: string, type: 'up' | 'down'];
  openCitation: [citation: ParsedCitation];
  openReferences: [message: UIMessage];
  retry: [message: UIMessage];
  suggestQuestion: [text: string];
}>();
</script>

<template>
  <Conversation class="flex-1">
    <div class="mx-auto w-full max-w-3xl px-4 py-6">
      <div class="flex flex-col gap-6">
        <template v-for="message in messages" :key="message.id">
          <AssistantMessage
            v-if="message.role === 'assistant'"
            :message="message"
            :liked="messageLikes[message.id]"
            @copy="emit('copy', $event)"
            @retry="emit('retry', $event)"
            @like="(messageId, type) => emit('like', messageId, type)"
            @open-references="emit('openReferences', $event)"
            @open-citation="emit('openCitation', $event)"
            @suggest-question="emit('suggestQuestion', $event)"
          />
          <UserMessage
            v-else
            :message="message"
            @copy="emit('copy', $event)"
            @edit="emit('editUserMessage', $event)"
          />
        </template>

        <AssistantMessage
          v-if="streamingMessage"
          :message="streamingMessage"
          @copy="emit('copy', $event)"
          @retry="emit('retry', $event)"
          @like="(messageId, type) => emit('like', messageId, type)"
          @open-references="emit('openReferences', $event)"
          @open-citation="emit('openCitation', $event)"
        />
      </div>
    </div>
  </Conversation>
</template>
