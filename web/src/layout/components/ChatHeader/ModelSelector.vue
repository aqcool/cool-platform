<template>
  <div ref="dropdownRef" class="relative">
    <!-- 模型选择触发按钮 -->
    <div
      role="button"
      tabindex="0"
      aria-label="选择 AI 模型"
      :aria-expanded="isDropdownOpen"
      class="flex items-center gap-2.5 px-3 py-2 rounded-xl cursor-pointer transition-all duration-200 hover:bg-gray-50 dark:hover:bg-gray-800/60 active:scale-[0.98] text-gray-900 dark:text-gray-100"
      @click="toggleDropdown"
      @keydown.enter="toggleDropdown"
      @keydown.space.prevent="toggleDropdown"
    >
      <img
        v-if="currentModelIcon"
        :src="currentModelIcon"
        class="w-5 h-5 rounded-md object-cover"
        alt=""
        aria-hidden="true"
      />
      <span class="text-sm font-semibold tracking-tight">{{ currentModelLabel }}</span>
      <div
        class="text-gray-400 transition-transform duration-200"
        :class="{ 'rotate-180': isDropdownOpen }"
      >
        <ChevronDown class="w-4 h-4" />
      </div>
    </div>

    <!-- 自定义下拉菜单 -->
    <transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="transform scale-95 opacity-0 -translate-y-1"
      enter-to-class="transform scale-100 opacity-100 translate-y-0"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="transform scale-100 opacity-100 translate-y-0"
      leave-to-class="transform scale-95 opacity-0 -translate-y-1"
    >
      <div
        v-if="isDropdownOpen"
        class="absolute left-0 top-full mt-2 w-[300px] z-50 p-1.5 flex flex-col gap-1 bg-white dark:bg-gray-900 rounded-xl shadow-2xl border border-gray-200/60 dark:border-gray-700/60 max-h-[560px] overflow-y-auto backdrop-blur-sm"
        role="listbox"
        aria-label="模型列表"
      >
        <!-- 列表头部提示 -->
        <div class="px-3 py-2 mb-0.5">
          <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
            选择 AI 模型
          </span>
        </div>

        <!-- 模型选项列表 -->
        <div
          v-for="opt in modelOptions"
          :key="opt.value"
          role="option"
          :aria-selected="currentModel === opt.value"
          class="relative flex items-center justify-between px-3 py-2.5 rounded-lg cursor-pointer transition-all duration-200 group"
          :class="[
            currentModel === opt.value
              ? 'bg-blue-50/80 dark:bg-blue-900/20 ring-1 ring-blue-500/20 dark:ring-blue-400/30'
              : 'hover:bg-gray-50 dark:hover:bg-gray-800/60',
          ]"
          @click="handleModelSelect(opt)"
          @keydown.enter="handleModelSelect(opt)"
        >
          <div class="flex items-center gap-3 flex-1 min-w-0 z-10">
            <!-- 模型图标 -->
            <div
              class="flex-shrink-0 w-9 h-9 rounded-lg overflow-hidden bg-gray-50 dark:bg-gray-800/50 flex items-center justify-center"
            >
              <img
                v-if="opt.icon"
                :src="opt.icon"
                class="w-5 h-5 object-cover"
                alt=""
                aria-hidden="true"
              />
            </div>

            <!-- 模型信息 -->
            <div class="flex-1 min-w-0 flex flex-col gap-0.5">
              <span
                class="text-sm font-semibold truncate"
                :class="
                  currentModel === opt.value
                    ? 'text-blue-700 dark:text-blue-300'
                    : 'text-gray-900 dark:text-gray-100'
                "
              >
                {{ opt.label }}
              </span>
              <span
                class="text-xs truncate leading-tight"
                :class="
                  currentModel === opt.value
                    ? 'text-blue-600/70 dark:text-blue-400/70'
                    : 'text-gray-500 dark:text-gray-400'
                "
              >
                {{ opt.description }}
              </span>
            </div>
          </div>

          <!-- 选中状态指示器 -->
          <div
            v-if="currentModel === opt.value"
            class="flex-shrink-0 z-10 ml-2 text-blue-600 dark:text-blue-400"
            aria-hidden="true"
          >
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                d="M5 13L9 17L19 7"
                stroke="currentColor"
                stroke-width="2.5"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </div>
          <!-- 未选中时显示空心圆作为视觉占位 -->
          <div
            v-else
            class="flex-shrink-0 z-10 ml-2 w-[18px] h-[18px] rounded-full border-2 border-gray-200 dark:border-gray-700 group-hover:border-gray-300 dark:group-hover:border-gray-600 transition-colors"
            aria-hidden="true"
          ></div>
        </div>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import {
  ChevronDown,
} from 'lucide-vue-next';

import { ref, computed } from 'vue';
import { onClickOutside } from '@vueuse/core';

interface ModelOption {
  label: string;
  value: string;
  description: string;
  icon?: string;
}

const props = defineProps<{
  modelOptions: ModelOption[];
  currentModel: string;
}>();

const emit = defineEmits<{
  'update:currentModel': [model: string];
  'model-change': [model: string];
}>();

const isDropdownOpen = ref(false);
const dropdownRef = ref(null);

const currentModelLabel = computed(() => {
  const option = props.modelOptions.find((opt) => opt.value === props.currentModel);
  return option ? option.label : '选择模型';
});

const currentModelIcon = computed(() => {
  const option = props.modelOptions.find((opt) => opt.value === props.currentModel);
  return option ? option.icon : '';
});

function toggleDropdown() {
  isDropdownOpen.value = !isDropdownOpen.value;
}

function handleModelSelect(option: ModelOption) {
  emit('update:currentModel', option.value);
  emit('model-change', option.value);
  isDropdownOpen.value = false;
}

// 点击外部关闭下拉菜单
onClickOutside(dropdownRef, () => {
  isDropdownOpen.value = false;
});
</script>
