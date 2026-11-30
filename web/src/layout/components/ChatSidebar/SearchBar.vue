<template>
  <div class="px-5 py-2">
    <!-- 新对话按钮 -->
    <TooltipProvider v-if="!isSearchMode">
      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            class="w-full h-11 rounded-xl bg-blue-50/80 hover:bg-blue-100 dark:bg-blue-950/20 dark:hover:bg-blue-900/30 text-blue-600 dark:text-blue-400 font-medium transition-colors duration-200 active:scale-[0.98] active:bg-blue-100"
            @click="$emit('create-session')"
          >
            <MessageSquarePlus class="w-5 h-5 mr-2" />
            <span class="tracking-wide">新对话</span>
          </Button>
        </TooltipTrigger>
        <TooltipContent>
          <p>开始新对话</p>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>

    <!-- 搜索输入框 -->
    <div v-else ref="searchInputRef" class="relative h-11">
      <Input
        v-model="searchKeyword"
        type="text"
        placeholder="搜索历史记录..."
        class="h-full w-full pl-10 pr-10 rounded-xl border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-200 placeholder:text-gray-400 focus-visible:border-blue-500 focus-visible:ring-2 focus-visible:ring-blue-500/20 transition-all duration-200 shadow-sm hover:border-gray-300 dark:hover:border-gray-600"
        @keydown="handleSearchKeydown"
      />
      <!-- 搜索图标 -->
      <div class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 pointer-events-none">
        <Search class="w-5 h-5" />
      </div>
      <!-- 关闭按钮 -->
      <Button
        variant="ghost"
        size="icon"
        class="absolute right-2 top-1/2 -translate-y-1/2 w-7 h-7 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 rounded-md transition-colors duration-200"
        @click="closeSearch"
      >
        <X class="w-4 h-4" />
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick } from 'vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { MessageSquarePlus, Search, X } from 'lucide-vue-next';
import { onClickOutside } from '@vueuse/core';

const props = defineProps<{
  isSearchMode: boolean;
}>();

const emit = defineEmits<{
  'create-session': [];
  'search': [keyword: string];
  'close-search': [];
}>();

const searchKeyword = ref('');
const searchInputRef = ref<HTMLElement | null>(null);

function toggleSearch() {
  if (props.isSearchMode) {
    closeSearch();
  } else {
    emit('close-search');
    nextTick(() => {
      const input = searchInputRef.value?.querySelector('input');
      input?.focus();
    });
  }
}

function handleSearchKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    closeSearch();
  }
  if (e.key === 'Enter') {
    emit('search', searchKeyword.value);
  }
}

function closeSearch() {
  searchKeyword.value = '';
  emit('close-search');
}

// 点击外部关闭搜索
onClickOutside(searchInputRef, () => {
  if (props.isSearchMode) {
    closeSearch();
  }
});

defineExpose({
  toggleSearch,
  closeSearch,
});
</script>
