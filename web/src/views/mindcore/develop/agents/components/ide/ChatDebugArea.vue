<script setup lang="ts">
import { ref, inject, computed, type ComputedRef } from 'vue';
import { Send, RotateCcw, Copy, Bot, User } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import { toast } from 'vue-sonner';

const agentId = inject<ComputedRef<string>>('agentId');

interface Message {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  timestamp: Date;
}

const messages = ref<Message[]>([]);
const inputMessage = ref('');
const isLoading = ref(false);

// 模拟发送消息
async function handleSend() {
  if (!inputMessage.value.trim() || isLoading.value) return;

  const userMessage: Message = {
    id: Date.now().toString(),
    role: 'user',
    content: inputMessage.value,
    timestamp: new Date(),
  };

  messages.value.push(userMessage);
  const userInput = inputMessage.value;
  inputMessage.value = '';
  isLoading.value = true;

  try {
    // TODO: 调用实际的聊天 API
    await new Promise(resolve => setTimeout(resolve, 1000));

    const assistantMessage: Message = {
      id: (Date.now() + 1).toString(),
      role: 'assistant',
      content: `这是一个模拟回复。您说："${userInput}"`,
      timestamp: new Date(),
    };

    messages.value.push(assistantMessage);
  } catch (error) {
    toast.error('发送失败');
  } finally {
    isLoading.value = false;
  }
}

function handleClear() {
  if (messages.value.length === 0) return;
  if (confirm('确定要清空所有对话吗？')) {
    messages.value = [];
    toast.success('已清空对话');
  }
}

function handleCopy(message: Message) {
  navigator.clipboard.writeText(message.content);
  toast.success('已复制到剪贴板');
}

function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault();
    handleSend();
  }
}
</script>

<template>
  <div class="flex h-full flex-col bg-gray-50">
    <!-- Header (24px) -->
    <div class="flex h-6 shrink-0 items-center justify-center text-xs text-gray-400">
      预览对话未保存
    </div>

    <!-- Messages -->
    <ScrollArea class="flex-1">
      <div v-if="messages.length === 0" class="flex h-full items-center justify-center">
        <div class="text-center">
          <Bot class="mx-auto mb-3 size-12 text-gray-300" />
          <p class="text-sm text-gray-400">开始与智能体对话</p>
          <p class="mt-1 text-xs text-gray-300">测试智能体的回复效果</p>
        </div>
      </div>

      <div v-else class="space-y-4 p-4">
        <div
          v-for="message in messages"
          :key="message.id"
          :class="[
            'group flex gap-3',
            message.role === 'user' ? 'justify-end' : 'justify-start'
          ]"
        >
          <!-- Assistant Message -->
          <div v-if="message.role === 'assistant'" class="flex max-w-[80%] gap-2">
            <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-orange-100">
              <Bot class="size-4 text-orange-600" />
            </div>
            <div class="flex-1">
              <div class="rounded-lg rounded-tl-none bg-white p-3 text-sm text-gray-700 shadow-sm">
                {{ message.content }}
              </div>
              <div class="mt-1 flex items-center gap-2 opacity-0 group-hover:opacity-100">
                <Button
                  variant="ghost"
                  size="icon"
                  class="size-6 hover:bg-gray-100"
                  @click="handleCopy(message)"
                >
                  <Copy class="size-3" />
                </Button>
              </div>
            </div>
          </div>

          <!-- User Message -->
          <div v-else class="flex max-w-[80%] gap-2">
            <div class="flex-1">
              <div class="rounded-lg rounded-tr-none bg-blue-500 p-3 text-sm text-white">
                {{ message.content }}
              </div>
            </div>
            <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-blue-100">
              <User class="size-4 text-blue-600" />
            </div>
          </div>
        </div>
      </div>
    </ScrollArea>

    <!-- Input Area -->
    <div class="shrink-0 border-t bg-white p-4">
      <div class="flex gap-2">
        <Input
          v-model="inputMessage"
          placeholder="输入消息测试智能体..."
          class="flex-1 h-9"
          :disabled="isLoading"
          @keydown="handleKeyDown"
        />
        <Button
          size="icon"
          class="size-9"
          :disabled="!inputMessage.trim() || isLoading"
          @click="handleSend"
        >
          <Send class="size-4" />
        </Button>
      </div>
      <p class="mt-2 text-center text-xs text-gray-400">
        按 Enter 发送，Shift + Enter 换行
      </p>
    </div>
  </div>
</template>