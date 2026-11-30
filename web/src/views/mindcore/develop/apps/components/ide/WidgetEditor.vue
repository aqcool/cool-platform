<script setup lang="ts">
import { ref, computed, provide } from 'vue';
import { Maximize2, Minimize2, RefreshCw, X } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';

const props = defineProps<{
  appId: string;
  widgetId?: string;
}>();

const activeWidget = ref<string | null>(null);
const isFullscreen = ref(false);
const isLoading = ref(false);

// Widget 状态
provide('activeWidget', activeWidget);
provide('isFullscreen', isFullscreen);

function handleRefresh() {
  isLoading.value = true;
  setTimeout(() => {
    isLoading.value = false;
  }, 500);
}

function toggleFullscreen() {
  isFullscreen.value = !isFullscreen.value;
}

function closeWidget() {
  activeWidget.value = null;
}
</script>

<template>
  <div
    :class="[
      'flex h-full flex-col bg-white',
      isFullscreen ? 'fixed inset-0 z-50' : ''
    ]"
  >
    <!-- Toolbar -->
    <div class="flex h-10 shrink-0 items-center justify-between border-b px-3">
      <div class="flex items-center gap-2">
        <span class="text-sm font-medium text-gray-700">
          {{ activeWidget || '编辑器' }}
        </span>
      </div>
      <div class="flex items-center gap-1">
        <Button
          variant="ghost"
          size="icon"
          class="size-7"
          :disabled="isLoading"
          @click="handleRefresh"
        >
          <RefreshCw :class="['size-3.5', isLoading ? 'animate-spin' : '']" />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          class="size-7"
          @click="toggleFullscreen"
        >
          <Maximize2 v-if="!isFullscreen" class="size-3.5" />
          <Minimize2 v-else class="size-3.5" />
        </Button>
        <Button
          v-if="activeWidget"
          variant="ghost"
          size="icon"
          class="size-7"
          @click="closeWidget"
        >
          <X class="size-3.5" />
        </Button>
      </div>
    </div>

    <!-- Editor Content -->
    <div class="flex-1 overflow-hidden">
      <slot>
        <!-- Default: Empty State -->
        <div class="flex h-full items-center justify-center">
          <div class="text-center">
            <div class="mb-2 text-gray-300">
              <svg class="mx-auto size-16" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
              </svg>
            </div>
            <p class="text-sm text-gray-400">选择一个资源开始编辑</p>
            <p class="mt-1 text-xs text-gray-300">从左侧选择工作流、插件或数据</p>
          </div>
        </div>
      </slot>
    </div>
  </div>
</template>
