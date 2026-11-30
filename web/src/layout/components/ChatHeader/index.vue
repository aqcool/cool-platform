<template>
  <header
    class="h-16 flex-none flex items-center px-6 justify-between bg-white dark:bg-gray-800 border-b border-gray-200 dark:border-gray-700"
  >
    <div class="flex items-center gap-2">
      <!-- 展开按钮 (仅当侧边栏折叠时显示) -->
      <TooltipProvider v-if="sidebarCollapsed">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="w-10 h-10 hover:text-primary"
              @click="$emit('toggle-sidebar')"
            >
              <PanelLeftOpen class="w-6 h-6" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>
            <p>展开侧边栏</p>
          </TooltipContent>
        </Tooltip>
      </TooltipProvider>

      <!-- 新会话按钮 (仅当侧边栏折叠时显示) -->
      <TooltipProvider v-if="sidebarCollapsed">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="w-10 h-10 hover:text-primary"
              @click="$emit('create-session')"
            >
              <MessageSquarePlus class="w-6 h-6" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>
            <p>新对话</p>
          </TooltipContent>
        </Tooltip>
      </TooltipProvider>

      <!-- 模型切换区域 -->
      <ModelSelector
        :model-options="modelOptions"
        :current-model="currentModel"
        @model-change="$emit('model-change', $event)"
      />
    </div>

    <!-- 右侧工具按钮 -->
    <HeaderActions
      :is-dark-mode="isDarkMode"
      @toggle-dark-mode="$emit('toggle-dark-mode')"
    />
  </header>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { PanelLeftOpen, MessageSquarePlus } from 'lucide-vue-next';
import ModelSelector from './ModelSelector.vue';
import HeaderActions from './HeaderActions.vue';

interface ModelOption {
  label: string;
  value: string;
  description: string;
  icon?: string;
}

defineProps<{
  sidebarCollapsed: boolean;
  modelOptions: ModelOption[];
  currentModel: string;
  isDarkMode: boolean;
}>();

defineEmits<{
  'toggle-sidebar': [];
  'create-session': [];
  'model-change': [model: string];
  'toggle-dark-mode': [];
}>();
</script>
