<script setup lang="ts">
import { ArrowLeft, Bot, MessageCircle, Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';

defineProps<{
  sessionId?: string;
  appId?: number;
  agentId?: number;
  contextName?: string;
  loadingHistory?: boolean;
}>();

const emit = defineEmits<{
  back: [];
  clear: [];
  newConversation: [];
}>();
</script>

<template>
  <header
    class="flex h-14 shrink-0 items-center justify-between border-b border-gray-100 bg-white/95 px-4 dark:border-gray-800 dark:bg-gray-900/95"
  >
    <div class="flex min-w-0 items-center gap-3">
      <Button variant="ghost" size="icon" title="返回项目开发" @click="emit('back')">
        <ArrowLeft class="size-4" />
      </Button>
      <div class="flex size-8 items-center justify-center rounded-lg bg-blue-50 text-blue-600 dark:bg-blue-950/50 dark:text-blue-300">
        <Bot v-if="agentId" class="size-4" />
        <MessageCircle v-else class="size-4" />
      </div>
      <div class="min-w-0">
        <div class="truncate text-sm font-semibold text-gray-900 dark:text-gray-100">
          {{ contextName || (agentId ? `Agent #${agentId}` : appId ? `App #${appId}` : '未选择运行对象') }}
        </div>
        <div class="truncate text-xs text-gray-500 dark:text-gray-400">
          <span v-if="loadingHistory">加载历史中</span>
          <span v-else-if="agentId">Agent 运行态</span>
          <span v-else-if="appId">App 运行态</span>
          <span v-else>请从项目开发中的 App 或 Agent 进入</span>
        </div>
      </div>
    </div>

    <div class="flex items-center gap-2">
      <Button
        variant="ghost"
        size="icon"
        title="开启新的运行会话"
        :disabled="!appId && !agentId"
        @click="emit('newConversation')"
      >
        <Plus class="size-4" />
      </Button>
      <Button
        variant="ghost"
        size="icon"
        title="清空当前会话"
        :disabled="!sessionId"
        @click="emit('clear')"
      >
        <Trash2 class="size-4" />
      </Button>
    </div>
  </header>
</template>
