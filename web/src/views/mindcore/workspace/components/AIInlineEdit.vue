<template>
  <Teleport to="body">
    <div
      v-if="visible"
      ref="containerRef"
      class="fixed z-[9999] w-[600px] bg-white dark:bg-gray-800 shadow-2xl rounded-xl border dark:border-gray-700 flex flex-col overflow-hidden transition-all duration-200 font-sans"
      :style="{ top: adjustedPosition.top + 'px', left: adjustedPosition.left + 'px' }"
    >
      <!-- 模式：输入 -->
      <div v-if="mode === 'input'" class="flex flex-col">
        <!-- 上下文预览 -->
        <div
          v-if="contextText"
          class="px-4 py-3 bg-gray-50 dark:bg-gray-900/50 border-b border-gray-100 dark:border-gray-700"
        >
          <div class="text-xs text-gray-500 dark:text-gray-400 flex items-center gap-2 mb-1">
            <Type class="w-4 h-4 text-blue-500" />
            <span>选中内容</span>
          </div>
          <div
            class="text-sm text-gray-700 dark:text-gray-300 line-clamp-3 border-l-2 border-blue-500 pl-2 italic"
          >
            {{ contextText }}
          </div>
        </div>

        <!-- 输入区域 -->
        <div class="p-3">
          <t-chat-sender
            v-model="inputValue"
            :loading="false"
            :textarea-props="{ placeholder: '想让 AI 做什么？' }"
            @send="handleSend"
          >
            <template #input-prefix>
              <img src="@/assets/images/logo.png" alt="Logo" class="h-5 w-5 rounded-lg mr-2" />
            </template>
          </t-chat-sender>
        </div>
      </div>

      <!-- 模式：思考中 & 结果展示 -->
      <div v-else class="h-[200px] flex flex-col bg-muted dark:bg-card">
        <AIThinkingView
          :view-status="mode === 'thinking' ? 'thinking' : 'done'"
          :content="generatedText"
          @accept="handleAccept"
          @insert="handleInsert"
          @reject="handleClose"
          @cancel="handleStop"
          @regenerate="handleRegenerate"
        />
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import {
  Type,
} from 'lucide-vue-next';

import { ref, watch, nextTick } from 'vue';
import { onClickOutside, useResizeObserver } from '@vueuse/core';
import AIThinkingView from './AIThinkingView.vue';

// 定义组件属性

const props = defineProps<{
  visible: boolean; // 控制弹窗是否可见
  position: { top: number; left: number }; // 弹窗位置
  selectionRect?: {
    top: number;
    bottom: number;
    left: number;
    right: number;
    height: number;
    width: number;
  }; // 选区位置（用于碰撞检测）
  contextText: string; // 上下文文本（选中的文本）
  initialInput?: string; // 初始输入内容
  autoRun?: boolean; // 是否自动运行
}>();

// 定义事件发射器
const emit = defineEmits<{
  (e: 'close'): void; // 关闭事件
  (e: 'accept', text: string): void; // 接受替换事件
  (e: 'insert', text: string): void; // 插入事件
}>();

const containerRef = ref<HTMLElement | null>(null);
const adjustedPosition = ref({ top: 0, left: 0 });

onClickOutside(containerRef, () => {
  if (props.visible) {
    emit('close');
  }
});

// 更新位置逻辑
const updatePosition = () => {
  if (!containerRef.value || !props.visible) return;

  const rect = containerRef.value.getBoundingClientRect();
  const { innerWidth, innerHeight } = window;
  let { top, left } = props.position;

  // 1. 水平方向检测 (防止右侧溢出)
  if (left + rect.width > innerWidth) {
    left = innerWidth - rect.width - 20; // 距离右边保留 20px
  }
  if (left < 20) left = 20; // 防止左侧溢出

  // 2. 垂直方向检测 (防止底部溢出)
  if (top + rect.height > innerHeight) {
    // 尝试放置在选区上方
    if (props.selectionRect) {
      const aboveTop = props.selectionRect.top - rect.height - 10;
      // 如果上方空间足够（至少留20px），则放在上方
      if (aboveTop > 20) {
        top = aboveTop;
      } else {
        // 上方也不够，只能强制贴底
        top = innerHeight - rect.height - 20;
      }
    } else {
      // 没有选区信息，强制贴底
      top = innerHeight - rect.height - 20;
    }
  }
  // 防止顶部溢出
  if (top < 20) top = 20;

  adjustedPosition.value = { top, left };
};

// 监听容器尺寸变化
useResizeObserver(containerRef, () => {
  updatePosition();
});

// 监听 visible 属性和 position 属性，进行边界检测和位置调整
watch(
  () => [props.visible, props.position],
  async () => {
    if (props.visible) {
      // 先重置为传入的位置
      adjustedPosition.value = { ...props.position };

      await nextTick();
      updatePosition();
    }
  },
  { immediate: true }
);

// 当前模式：输入、思考中、完成
const mode = ref<'input' | 'thinking' | 'done'>('input');
const inputValue = ref(''); // 用户输入的指令
const generatedText = ref(''); // AI 生成的文本
let timer: any = null; // 用于模拟打字的定时器

// 模拟流式生成的内容
const mockResponse = `根据您提供的信息，文档中只提到“假期结束后需在1月26日(周日)和2月8日(周六)补班”，但并未说明补班的具体原因。通常情况下，补班是为了调整法定节假日调休，确保工作日总数符合规定。建议查阅相关的节假日安排通知或向人事部门咨询以获取准确原因。`;

// 发送指令，开始生成
function handleSend() {
  if (!inputValue.value.trim()) return;

  mode.value = 'thinking';
  generatedText.value = '';

  // 模拟思考延迟，然后开始打字
  setTimeout(() => {
    // 如果状态不再是 thinking（例如用户已取消），则不开始打字
    if (mode.value !== 'thinking') return;

    // 模拟打字效果
    let index = 0;
    timer = setInterval(() => {
      if (index < mockResponse.length) {
        generatedText.value += mockResponse[index];
        index++;

        // 自动滚动到底部（如果在长文本情况下）
        // 由于 AIThinkingView 使用了 overflow-y-auto，这里无法直接控制滚动，
        // 但因为是追加内容，浏览器通常会自动处理，或者需要 AIThinkingView 内部处理。
      } else {
        clearInterval(timer);
        mode.value = 'done';
      }
    }, 30); // 稍微加快打字速度到 30ms，体验更流畅
  }, 1000); // 1秒的思考时间
}

// 停止生成
function handleStop() {
  if (timer) clearInterval(timer);
  mode.value = 'done';
}

// 接受 AI 生成的内容（替换原文）
function handleAccept() {
  emit('accept', generatedText.value);
  reset();
}

// 插入 AI 生成的内容（在原文后）
function handleInsert() {
  emit('insert', generatedText.value);
  reset();
}

// 关闭弹窗
function handleClose() {
  emit('close');
  reset();
}

// 重新生成
function handleRegenerate() {
  handleSend();
}

// 重置状态
function reset() {
  mode.value = 'input';
  inputValue.value = '';
  generatedText.value = '';
  if (timer) clearInterval(timer);
}

// 监听 visible 属性，当可见性变为 true 时重置状态
watch(
  () => props.visible,
  (newVal) => {
    if (newVal) {
      inputValue.value = '';
      generatedText.value = '';

      if (props.initialInput) {
        inputValue.value = props.initialInput;
        if (props.autoRun) {
          // 使用 nextTick 确保 inputValue 更新后再触发发送
          nextTick(() => {
            handleSend();
          });
          return;
        }
      }

      mode.value = 'input';
    } else {
      handleStop();
    }
  }
);
</script>

<style scoped>
  /* 可选：添加自定义动画或覆盖样式 */
</style>
