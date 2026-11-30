<template>
  <aside class="flex flex-col h-full bg-slate-50 dark:bg-slate-900">
    <!-- 头部 -->
    <header
      class="flex items-center justify-between px-4 py-3 bg-white dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700"
    >
      <div class="flex items-center gap-2">
        <div
          class="w-7 h-7 rounded-lg bg-gradient-to-r from-blue-500 to-indigo-500 flex items-center justify-center"
        >
          <Sparkles class="w-4 h-4 text-white" />
        </div>
        <span class="font-semibold text-slate-800 dark:text-white">AI 助手</span>
      </div>
      <Button
        variant="ghost"
        size="icon"
        class="h-8 w-8 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700"
        @click="$emit('close')"
      >
        <X class="w-5 h-5" />
      </Button>
    </header>

    <!-- 聊天区域 -->
    <div class="flex-1 overflow-y-auto p-4 scroll-smooth">
      <!-- 欢迎信息 -->
      <div v-if="messages.length === 0" class="flex flex-col items-center pt-6 px-4">
        <div class="mb-6">
          <div
            class="w-16 h-16 rounded-2xl bg-gradient-to-r from-blue-500 to-indigo-500 flex items-center justify-center shadow-lg shadow-blue-500/25"
          >
            <img src="@/assets/images/logo.png" alt="Logo" class="w-10 h-10 rounded-xl" />
          </div>
        </div>

        <h2 class="text-lg font-semibold text-slate-800 dark:text-white mb-1"
          >你好，我是 ARC-GPT</h2
        >
        <p class="text-slate-500 dark:text-slate-400 mb-8 text-sm text-center"
          >有什么可以帮到你的？</p
        >

        <div class="grid grid-cols-1 gap-3 w-full">
          <button
            v-for="suggestion in suggestions"
            :key="suggestion.text"
            class="w-full p-4 bg-white dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 hover:border-blue-300 dark:hover:border-blue-600 hover:shadow-md transition-all text-left group"
            @click="handleSuggestion(suggestion.text)"
          >
            <div class="flex items-center gap-3">
              <div
                class="w-10 h-10 rounded-xl flex items-center justify-center"
                :class="suggestion.bgClass"
              >
                <component :is="suggestion.icon" class="w-5 h-5" :class="suggestion.iconClass" />
              </div>
              <div>
                <div class="text-sm font-medium text-slate-700 dark:text-slate-200">{{
                  suggestion.title
                }}</div>
                <div class="text-xs text-slate-400 dark:text-slate-500">{{
                  suggestion.description
                }}</div>
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- 消息列表 -->
      <t-chat-list v-else>
        <t-chat-message
          v-for="msg in messages"
          :key="msg.id"
          :placement="msg.role === 'user' ? 'right' : 'left'"
          :variant="msg.role === 'user' ? 'base' : undefined"
          :message="msg"
          :avatar="msg.role === 'user' ? userAvatar : aiAvatar"
        />
      </t-chat-list>
    </div>

    <!-- 输入区域 -->
    <div class="p-4 bg-white dark:bg-slate-800 border-t border-slate-200 dark:border-slate-700">
      <t-chat-sender
        v-model="inputValue"
        placeholder="有问题尽管问我..."
        @send="handleSend"
        class="custom-chat-sender"
      />
    </div>
  </aside>
</template>

<script setup lang="ts">
import {
  FileText,
  Lightbulb,
  Sparkles,
  X,
} from 'lucide-vue-next';

import { ref, markRaw } from 'vue';
import { Button } from '@/components/ui/button';
import logoImg from '@/assets/images/logo.png';

const emit = defineEmits(['close']);

const inputValue = ref('');
const messages = ref<any[]>([]);

const suggestions = [
  {
    title: '内容总结',
    description: '帮我总结这篇笔记的主要内容',
    text: '帮我总结这篇笔记的主要内容',
    icon: markRaw(FileText),
    iconClass: 'text-blue-600 dark:text-blue-400',
    bgClass: 'bg-blue-50 dark:bg-blue-900/20',
  },
  {
    title: '灵感激发',
    description: '基于笔记内容提出启发性观点',
    text: '基于笔记内容提出启发性观点',
    icon: markRaw(Lightbulb),
    iconClass: 'text-amber-600 dark:text-amber-400',
    bgClass: 'bg-amber-50 dark:bg-amber-900/20',
  },
];

const handleSuggestion = (text: string) => {
  inputValue.value = text;
  handleSend();
};

const userAvatar = 'https://tdesign.gtimg.com/site/avatar.jpg';
const aiAvatar = logoImg;

const handleSend = () => {
  if (!inputValue.value.trim()) return;

  messages.value.push({
    id: Date.now(),
    role: 'user',
    content: [{ type: 'text', data: inputValue.value, status: 'complete' }],
  });

  const question = inputValue.value;
  inputValue.value = '';

  setTimeout(() => {
    messages.value.push({
      id: Date.now() + 1,
      role: 'assistant',
      content: [
        {
          type: 'text',
          data: `我已收到您的问题："${question}"。\n\n这是一个模拟的 AI 回复。`,
          status: 'complete',
        },
      ],
    });
  }, 800);
};
</script>

<style scoped>
  :deep(.t-chat__message-content) {
    text-align: left;
  }

  :deep(.custom-chat-sender .t-input) {
    border-radius: 12px;
    padding-left: 16px;
    padding-right: 16px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
    border: 1px solid var(--border);
    background: var(--background);
  }

  :deep(.dark .custom-chat-sender .t-input) {
    background-color: var(--card);
    border-color: var(--border);
  }

  :deep(.custom-chat-sender .t-input:focus-within) {
    border-color: var(--primary);
    box-shadow: 0 0 0 3px color-mix(in oklab, var(--primary) 10%, transparent);
  }
</style>
