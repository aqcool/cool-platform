<script setup lang="ts">
import type { DynamicToolUIPart, ReasoningUIPart, TextUIPart, UIMessage } from 'ai';
import { Copy, Link, RotateCcw, ThumbsDown, ThumbsUp } from 'lucide-vue-next';
import MessageResponse from '@/components/ai-elements/message/MessageResponse.vue';
import { MessageAction, MessageActions, MessageToolbar } from '@/components/ai-elements/message';
import { Tool, ToolContent, ToolHeader, ToolInput, ToolOutput } from '@/components/ai-elements/tool';
import chatAvatarImg from '@/assets/avatar/chat-avatar.png';
import type { ParsedCitation, ReferenceItem } from '../types';
import { isMessageCompleted, parseCitations } from '../composables/useMessageReferences';
import CitationCard from './CitationCard.vue';

const props = defineProps<{
  message: UIMessage;
  liked?: 'up' | 'down' | null;
}>();

const emit = defineEmits<{
  copy: [text: string];
  retry: [message: UIMessage];
  like: [messageId: string, type: 'up' | 'down'];
  openReferences: [message: UIMessage];
  openCitation: [citation: ParsedCitation];
  suggestQuestion: [text: string];
}>();

function getText(message: UIMessage): string {
  return (message.parts.filter((part) => part.type === 'text') as TextUIPart[])
    .map((part) => part.text)
    .join('');
}

function getReasoning(message: UIMessage): string {
  return (message.parts.filter((part) => part.type === 'reasoning') as ReasoningUIPart[])
    .map((part) => part.text)
    .join('');
}

function getTools(message: UIMessage): DynamicToolUIPart[] {
  return message.parts.filter((part) => part.type === 'dynamic-tool') as DynamicToolUIPart[];
}

function references(message: UIMessage): ReferenceItem[] {
  const refs = (message as any).metadata?.references;
  return Array.isArray(refs) ? refs : [];
}

function suggestedQuestions(message: UIMessage): string[] {
  const qs = (message as any).metadata?.suggested_questions;
  return Array.isArray(qs) ? qs : [];
}
</script>

<template>
  <div class="group/msg flex items-start gap-3">
    <div class="size-9 shrink-0 overflow-hidden rounded-full ring-2 ring-gray-100 dark:ring-gray-800">
      <img :src="chatAvatarImg" alt="ARC-GPT" class="size-full object-cover" />
    </div>

    <div class="flex min-w-0 flex-1 flex-col pt-0.5">
      <div class="mb-2 flex items-center gap-2">
        <span class="text-sm font-semibold text-gray-900 dark:text-gray-100">ARC-GPT</span>
        <span v-if="!isMessageCompleted(message)" class="text-xs text-amber-600 dark:text-amber-400">
          已中止
        </span>
      </div>

      <details
        v-if="getReasoning(message)"
        class="group/details mb-3 overflow-hidden rounded-lg border border-gray-200 bg-gray-50 dark:border-gray-700/50 dark:bg-gray-800/50"
      >
        <summary
          class="flex cursor-pointer select-none items-center gap-2 px-3 py-2 text-xs text-gray-500 transition-colors hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700/30"
        >
          <span class="transition-transform duration-200 group-open/details:rotate-90">›</span>
          <span>已深度思考</span>
        </summary>
        <div
          class="border-t border-gray-200 px-3 py-2 font-mono text-xs whitespace-pre-wrap text-gray-600 dark:border-gray-700/50 dark:text-gray-400"
        >
          {{ getReasoning(message) }}
        </div>
      </details>

      <Tool v-for="(toolPart, toolIndex) in getTools(message)" :key="`tool-${message.id}-${toolIndex}`" :default-open="toolPart.state === 'input-available'">
        <ToolHeader type="dynamic-tool" :state="toolPart.state" :tool-name="toolPart.toolName" />
        <ToolContent>
          <ToolInput :input="toolPart.input" />
          <ToolOutput
            v-if="toolPart.output || toolPart.errorText"
            :output="toolPart.output"
            :error-text="toolPart.errorText"
          />
        </ToolContent>
      </Tool>

      <div class="leading-relaxed text-gray-800 dark:text-gray-200">
        <div v-if="getText(message)" class="prose prose-sm max-w-none dark:prose-invert">
          <template
            v-for="(segment, segIdx) in parseCitations(getText(message))"
            :key="`segment-${message.id}-${segIdx}`"
          >
            <MessageResponse
              v-if="segment.type === 'text'"
              :content="segment.content"
            />
            <CitationCard
              v-else
              :citation="segment.citation"
              @open="emit('openCitation', $event)"
            />
          </template>
        </div>
      </div>

      <MessageToolbar
        v-if="isMessageCompleted(message) && getText(message)"
        class="opacity-0 transition-opacity duration-200 group-hover/msg:opacity-100"
      >
        <MessageActions>
          <MessageAction tooltip="复制" @click="emit('copy', getText(message))">
            <Copy class="size-4" />
          </MessageAction>
          <MessageAction tooltip="重新生成" @click="emit('retry', message)">
            <RotateCcw class="size-4" />
          </MessageAction>
          <MessageAction
            tooltip="有帮助"
            :class="props.liked === 'up' ? 'text-blue-500' : ''"
            @click="emit('like', message.id, 'up')"
          >
            <ThumbsUp class="size-4" />
          </MessageAction>
          <MessageAction
            tooltip="没帮助"
            :class="props.liked === 'down' ? 'text-red-500' : ''"
            @click="emit('like', message.id, 'down')"
          >
            <ThumbsDown class="size-4" />
          </MessageAction>
        </MessageActions>
        <MessageActions v-if="references(message).length > 0">
          <MessageAction
            tooltip="查看引用"
            class="!w-auto gap-1.5 px-2 text-xs font-medium text-gray-500"
            @click="emit('openReferences', message)"
          >
            <Link class="size-3.5" />
            <span>引用 ({{ references(message).length }})</span>
          </MessageAction>
        </MessageActions>
      </MessageToolbar>

      <div
        v-if="suggestedQuestions(message).length > 0"
        class="mt-3 flex flex-wrap gap-2"
      >
        <button
          v-for="(q, qi) in suggestedQuestions(message)"
          :key="qi"
          class="rounded-full border border-gray-200 bg-white px-3 py-1.5 text-xs text-gray-600 transition-colors hover:border-blue-300 hover:bg-blue-50 hover:text-blue-600 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-400 dark:hover:border-blue-600 dark:hover:bg-blue-950/40 dark:hover:text-blue-400"
          @click="emit('suggestQuestion', q)"
        >
          {{ q }}
        </button>
      </div>
    </div>
  </div>
</template>
