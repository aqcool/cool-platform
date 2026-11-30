<template>
  <div class="flex items-center gap-2">
    <!-- 上传记录按钮 -->
    <div class="relative group">
      <TooltipProvider>
        <Tooltip :delay-duration="200">
          <TooltipTrigger as-child>
            <button
              class="w-9 h-9 rounded-lg flex items-center justify-center text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors cursor-pointer"
              aria-label="上传记录"
            >
              <svg
                class="w-5 h-5"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <circle cx="12" cy="12" r="9" />
                <path d="M12 8v8" />
                <path d="M8 12l4-4" />
                <path d="M16 12l-4 4" />
              </svg>
            </button>
          </TooltipTrigger>
          <TooltipContent>
            <p>上传记录</p>
          </TooltipContent>
        </Tooltip>
      </TooltipProvider>

      <!-- 上传记录弹出面板 -->
      <div
        class="absolute right-0 top-full mt-2 w-[400px] max-h-[600px] bg-white dark:bg-gray-900 rounded-2xl shadow-2xl border border-gray-200/60 dark:border-gray-700/60 overflow-hidden z-50 opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all duration-200"
        role="dialog"
        aria-label="上传记录面板"
      >
        <!-- 头部 -->
        <div
          class="px-4 py-3.5 border-b border-gray-100 dark:border-gray-800 bg-white dark:bg-gray-900 flex items-center justify-between"
        >
          <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100 tracking-tight">
            上传记录
          </h3>
        </div>

        <!-- 内容区域 -->
        <div class="p-12 flex flex-col items-center justify-center min-h-[400px]">
          <div class="flex flex-col items-center justify-center text-center">
            <!-- 空状态图标 -->
            <div
              class="w-20 h-20 rounded-2xl bg-gray-50 dark:bg-gray-800/50 flex items-center justify-center mb-5"
            >
              <svg
                class="w-10 h-10 text-gray-300 dark:text-gray-600"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <path
                  d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"
                  opacity="0.4"
                />
                <polyline points="14 2 14 8 20 8" opacity="0.4" />
                <line x1="9" y1="15" x2="15" y2="15" opacity="0.3" />
                <line x1="9" y1="11" x2="15" y2="11" opacity="0.3" />
                <rect x="16" y="17" width="5" height="4" rx="1" opacity="0.3" />
              </svg>
            </div>

            <!-- 空状态文本 -->
            <div class="flex flex-col items-center gap-1.5">
              <h4 class="text-sm font-medium text-gray-900 dark:text-gray-100">
                暂无上传记录
              </h4>
              <p class="text-xs text-gray-500 dark:text-gray-400 max-w-[240px]">
                您还没有上传任何文件，点击上传按钮开始上传
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 深色模式切换按钮 -->
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="w-9 h-9 rounded-lg text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
            aria-label="切换深色模式"
            @click="$emit('toggle-dark-mode')"
          >
            <!-- 月亮图标 (深色模式) -->
            <svg
              v-if="!isDarkMode"
              class="w-5 h-5"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
            </svg>
            <!-- 太阳图标 (浅色模式) -->
            <svg
              v-else
              class="w-5 h-5"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <circle cx="12" cy="12" r="5" />
              <line x1="12" y1="1" x2="12" y2="3" />
              <line x1="12" y1="21" x2="12" y2="23" />
              <line x1="4.22" y1="4.22" x2="5.64" y2="5.64" />
              <line x1="18.36" y1="18.36" x2="19.78" y2="19.78" />
              <line x1="1" y1="12" x2="3" y2="12" />
              <line x1="21" y1="12" x2="23" y2="12" />
              <line x1="4.22" y1="19.78" x2="5.64" y2="18.36" />
              <line x1="18.36" y1="5.64" x2="19.78" y2="4.22" />
            </svg>
          </Button>
        </TooltipTrigger>
        <TooltipContent>
          <p>{{ isDarkMode ? '切换浅色模式' : '切换深色模式' }}</p>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  </div>
</template>

<script setup lang="ts">
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { Button } from '@/components/ui/button';

defineProps<{
  isDarkMode: boolean;
}>();

defineEmits<{
  'toggle-dark-mode': [];
}>();
</script>
