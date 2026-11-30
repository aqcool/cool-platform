<template>
  <div
    class="flex-1 flex flex-col items-center justify-center h-full bg-slate-50 dark:bg-slate-900 p-8"
  >
    <div class="flex flex-col items-center gap-6 max-w-md text-center">
      <!-- 图标容器 -->
      <div
        class="w-24 h-24 rounded-2xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center"
      >
        <component :is="iconComponent" class="w-12 h-12 text-slate-400 dark:text-slate-500" />
      </div>

      <!-- 文本内容 -->
      <div class="space-y-2">
        <h3 class="text-xl font-semibold text-slate-700 dark:text-slate-200">
          {{ title }}
        </h3>
        <p class="text-slate-500 dark:text-slate-400">
          {{ description }}
        </p>
      </div>

      <!-- 操作按钮 -->
      <Button
        v-if="showAction"
        class="mt-2 h-11 px-6 rounded-xl bg-blue-600 hover:bg-blue-700 text-white font-medium transition-all duration-200 hover:scale-[1.02] active:scale-[0.98]"
        @click="$emit('action')"
      >
        <Plus class="w-5 h-5 mr-2" />
        {{ actionText }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  Box,
  FileText,
  Plus,
  Share2,
  Sparkles,
  Star,
} from 'lucide-vue-next';

import { computed, markRaw } from 'vue';
import { Button } from '@/components/ui/button';

const props = withDefaults(
  defineProps<{
    type?: string;
    showAction?: boolean;
    actionText?: string;
  }>(),
  {
    type: 'default',
    showAction: false,
    actionText: '创建文档',
  }
);

defineEmits(['action']);

const stateConfig: Record<string, { icon: any; title: string; description: string }> = {
  default: {
    icon: markRaw(Box),
    title: '暂无内容',
    description: '这里还没有任何内容',
  },
  records: {
    icon: markRaw(FileText),
    title: '暂无文档',
    description: '开始创建您的第一篇文档吧',
  },
  agents: {
    icon: markRaw(Sparkles),
    title: '暂无智能体',
    description: '创建专属智能体，提升工作效率',
  },
  favorites: {
    icon: markRaw(Star),
    title: '暂无收藏',
    description: '收藏重要内容，方便快速访问',
  },
  shares: {
    icon: markRaw(Share2),
    title: '暂无分享',
    description: '分享您的知识，与团队协作',
  },
};

const currentConfig = computed(() => stateConfig[props.type] || stateConfig.default);

const iconComponent = computed(() => currentConfig.value.icon);
const title = computed(() => currentConfig.value.title);
const description = computed(() => currentConfig.value.description);
</script>
