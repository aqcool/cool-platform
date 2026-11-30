<template>
  <div class="relative overflow-hidden rounded-xl bg-linear-to-br from-gray-50 to-gray-100 dark:from-gray-800 dark:to-gray-900 p-5 border border-gray-200/50 dark:border-gray-700/50">
    <div class="relative flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <!-- 左侧：欢迎信息 + 头像 -->
      <div class="flex items-center gap-4">
        <!-- 用户头像 -->
        <div class="relative">
          <div class="w-12 h-12 rounded-full bg-linear-to-br from-primary to-blue-500 p-0.5 shadow-lg shadow-primary/20">
            <div class="w-full h-full rounded-full bg-white dark:bg-gray-800 flex items-center justify-center text-primary font-semibold text-lg">
              {{ userInitials }}
            </div>
          </div>
          <!-- 在线状态指示器 -->
          <div class="absolute -bottom-0.5 -right-0.5 w-3.5 h-3.5 rounded-full bg-emerald-500 ring-2 ring-white dark:ring-gray-800"></div>
        </div>

        <div>
          <p class="text-sm text-gray-500 dark:text-gray-400 font-medium">{{ greeting }}</p>
          <h1 class="text-xl sm:text-2xl font-bold text-gray-900 dark:text-gray-100 tracking-tight">
            {{ userStore.info?.username || '用户' }}
          </h1>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">
            今天是 {{ currentDate }}，开始构建你的 AI 智能体
          </p>
        </div>
      </div>

      <!-- 右侧：快速操作 -->
      <div class="flex items-center gap-2.5">
        <Button
          variant="outline"
          class="gap-2 h-9 px-4 border-gray-300 dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-700 text-gray-700 dark:text-gray-300 transition-all duration-200 font-medium"
          aria-label="创建新的智能体"
          @click="handleCreateAgent"
        >
          <Bot class="h-4 w-4" aria-hidden="true" />
          创建智能体
        </Button>
        <Button
          class="gap-2 h-9 px-4 bg-primary hover:bg-primary/90 text-white shadow-md hover:shadow-lg hover:scale-[1.02] active:scale-[0.98] transition-all duration-200 font-medium"
          aria-label="开始新的对话"
          @click="handleStartChat"
        >
          <MessageCircle class="h-4 w-4" aria-hidden="true" />
          开始对话
        </Button>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import { useUserStore } from '@/store/modules/user';
import { Button } from '@/components/ui/button';
import { Bot, MessageCircle } from 'lucide-vue-next';

const router = useRouter();
const userStore = useUserStore();

const userInitials = computed(() => {
  const name = userStore.info?.username || '用户';
  return name.slice(0, 1).toUpperCase();
});

const greeting = computed(() => {
  const hour = new Date().getHours();
  if (hour < 6) return '夜深了，注意休息';
  if (hour < 12) return '早上好';
  if (hour < 14) return '中午好';
  if (hour < 18) return '下午好';
  return '晚上好';
});

const currentDate = computed(() => {
  return new Date().toLocaleDateString('zh-CN', { month: 'long', day: 'numeric', weekday: 'long' });
});

function handleCreateAgent() {
  router.push('/mindcore/develop');
}

function handleStartChat() {
  router.push('/mindcore/develop');
}
</script>
