<template>
  <div class="w-full h-full relative flex flex-col items-center justify-center p-8">
    <!-- 主容器（灰色包裹层） -->
    <div
      class="w-full max-w-[864px] h-[640px] bg-muted dark:bg-card rounded-2xl border border-border shadow-sm flex flex-col overflow-hidden"
    >
      <AIThinkingView
        :view-status="status"
        :content="polishedContent"
        :show-insert="false"
        @accept="$emit('accept', polishedContent)"
        @insert="$emit('insert', polishedContent)"
        @reject="$emit('reject')"
        @cancel="$emit('cancel')"
        @regenerate="startPolish"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import AIThinkingView from './AIThinkingView.vue';

const props = defineProps<{
  originalContent: string;
}>();

const emit = defineEmits(['accept', 'reject', 'cancel', 'insert']);

const status = ref<'thinking' | 'done'>('thinking');
const polishedContent = ref('');

// 模拟润色功能
const startPolish = () => {
  status.value = 'thinking';
  polishedContent.value = '';
  // 模拟 AI 延迟
  setTimeout(() => {
    status.value = 'done';
    polishedContent.value = `
      <div class="text-gray-500 mb-4 text-sm">
        2025年春节假期安排已由国务院办公厅正式发布，具体时间为：
      </div>
      <p class="font-bold mb-4 text-gray-900 dark:text-gray-100">
        1月28日（农历除夕，星期二）至2月4日（农历正月初七，星期二）放假调休，共8天。
      </p>
      <p class="mb-4 text-gray-700">
        节后需于<span class="font-bold">1月26日（星期日）</span>和<span class="font-bold">2月8日（星期六）</span>补班。
        <a href="#" class="text-blue-600 font-bold">[2]</a>
      </p>
      <p class="mb-6 text-gray-700">
        针对用户提到的“春节假期延长至2月18日”这一说法，经核实，属信息误解。国务院官方通知中<span class="font-bold">未将春节法定假期延长至2月18日</span>。
      </p>
      <div class="rounded-xl overflow-hidden mb-6 shadow-sm">
         <img src="https://images.unsplash.com/photo-1635422895782-b7d606709873?q=80&w=2070&auto=format&fit=crop" alt="AI Girl" class="w-full h-auto object-cover" />
      </div>
    `;
  }, 2500);
};

onMounted(() => {
  startPolish();
});
</script>
