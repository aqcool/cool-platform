<template>
  <div class="w-full h-full flex flex-col overflow-hidden">
    <!-- 内部白色卡片（可滚动内容） -->
    <div
      class="flex-1 m-3 mb-0 bg-white dark:bg-gray-900 rounded-xl overflow-hidden relative border border-gray-50 dark:border-gray-800 shadow-sm"
    >
      <!-- 思考中骨架屏 -->
      <div v-if="viewStatus === 'thinking' && !content" class="w-full h-full p-6 fade-in-animation">
        <t-skeleton animation="gradient" :row-col="thinkingSkeletonCols" />
      </div>

      <!-- 完成后的内容 -->
      <div v-else class="w-full h-full overflow-y-auto custom-scrollbar p-8">
        <div class="prose dark:prose-invert max-w-none">
          <div v-html="safeContent"></div>
        </div>
      </div>
    </div>

    <!-- 底部栏 -->
    <div class="h-14 px-6 flex items-center justify-between shrink-0">
      <!-- 思考中底部 -->
      <template v-if="viewStatus === 'thinking'">
        <div class="flex items-center gap-3 text-blue-600 dark:text-blue-400">
          <Loader2 class="w-4 h-4 animate-spin" />
          <span class="font-medium text-sm">正在思考中...</span>
        </div>
        <Button
          variant="ghost"
          size="icon"
          class="h-8 w-8 text-blue-600 hover:bg-blue-100"
          @click="$emit('cancel')"
        >
          <CircleStop class="w-4 h-4" />
        </Button>
      </template>

      <!-- 完成后底部 -->
      <template v-else>
        <div class="flex items-center gap-4">
          <Button
            variant="ghost"
            class="text-gray-900 dark:text-gray-100 font-medium hover:text-blue-600"
            @click="$emit('accept')"
          >
            <ArrowRight class="w-4 h-4 mr-1" />
            接受
          </Button>
          <Button
            variant="ghost"
            class="text-gray-500 hover:text-gray-900"
            @click="$emit('reject')"
          >
            <X class="w-4 h-4 mr-1" />
            弃用
          </Button>
          <Button
            v-if="showInsert"
            variant="ghost"
            class="text-gray-500 hover:text-gray-900"
            @click="$emit('insert')"
          >
            <Plus class="w-4 h-4 mr-1" />
            在原文后插入
          </Button>
        </div>

        <Button
          variant="ghost"
          class="text-gray-500 hover:text-gray-900"
          @click="$emit('regenerate')"
        >
          <RefreshCw class="w-4 h-4 mr-1" />
          重新生成
        </Button>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { sanitizeMarkdown } from '@/utils/xss';
import { Button } from '@/components/ui/button';
import {
  ArrowRight,
  CircleStop,
  Loader2,
  Plus,
  RefreshCw,
  X,
} from 'lucide-vue-next';

const thinkingSkeletonCols = [
  { width: '100%', height: '24px', type: 'text', margin: '0 0 12px 0' },
  { width: '100%', height: '24px', type: 'text', margin: '0 0 12px 0' },
  { width: '83%', height: '24px', type: 'text', margin: '0 0 12px 0' },
  { width: '100%', height: '24px', type: 'text', margin: '0 0 12px 0' },
  { width: '75%', height: '24px', type: 'text', margin: '0 0 12px 0' },
];

const props = withDefaults(
  defineProps<{
    viewStatus: 'thinking' | 'done';
    content: string;
    showInsert?: boolean;
  }>(),
  {
    showInsert: true,
  }
);

// 安全的 content 渲染
const safeContent = computed(() => sanitizeMarkdown(props.content));

defineEmits<{
  (e: 'accept'): void;
  (e: 'reject'): void;
  (e: 'insert'): void;
  (e: 'cancel'): void;
  (e: 'regenerate'): void;
}>();
</script>

<style scoped>
  .fade-in-animation {
    animation: fadeIn 0.4s cubic-bezier(0.16, 1, 0.3, 1);
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
      transform: translateY(10px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  /* 自定义滚动条 */
  .custom-scrollbar::-webkit-scrollbar {
    width: 6px;
  }
  .custom-scrollbar::-webkit-scrollbar-track {
    background: transparent;
  }
  .custom-scrollbar::-webkit-scrollbar-thumb {
    background-color: rgba(156, 163, 175, 0.2);
    border-radius: 3px;
  }
  .custom-scrollbar::-webkit-scrollbar-thumb:hover {
    background-color: rgba(156, 163, 175, 0.4);
  }
</style>
