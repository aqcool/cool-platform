<script setup lang="ts">
import { ref, inject } from 'vue';
import { ChevronRight, Settings, Variable } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import ConversationTemplatesPanel from './ConversationTemplatesPanel.vue';
import VariablesConfig from './VariablesConfig.vue';

const secondarySidebarVisible = inject<ref<boolean>>('secondarySidebarVisible');

const activeTab = ref<'session' | 'variables'>('session');
const expanded = ref(true);

function toggleExpand() {
  expanded.value = !expanded.value;
}

function toggleSidebar() {
  if (secondarySidebarVisible) {
    secondarySidebarVisible.value = !secondarySidebarVisible.value;
  }
}
</script>

<template>
  <div class="flex h-full flex-col">
    <!-- Header -->
    <div class="flex h-12 shrink-0 items-center justify-between border-b px-3">
      <span class="text-sm font-semibold text-gray-800">配置</span>
      <Button variant="ghost" size="icon" class="size-7" @click="toggleSidebar">
        <ChevronRight class="size-4" />
      </Button>
    </div>

    <!-- Config Tabs -->
    <div class="flex shrink-0 border-b">
      <button
        :class="[
          'flex flex-1 items-center justify-center gap-1.5 py-2.5 text-xs font-medium transition-colors',
          activeTab === 'session'
            ? 'border-b-2 border-blue-500 text-blue-600'
            : 'text-gray-500 hover:text-gray-700'
        ]"
        @click="activeTab = 'session'"
      >
        <Settings class="size-3.5" />
        会话设置
      </button>
      <button
        :class="[
          'flex flex-1 items-center justify-center gap-1.5 py-2.5 text-xs font-medium transition-colors',
          activeTab === 'variables'
            ? 'border-b-2 border-blue-500 text-blue-600'
            : 'text-gray-500 hover:text-gray-700'
        ]"
        @click="activeTab = 'variables'"
      >
        <Variable class="size-3.5" />
        变量
      </button>
    </div>

    <!-- Config Content -->
    <div class="flex-1 overflow-y-auto">
      <ConversationTemplatesPanel v-if="activeTab === 'session'" />
      <VariablesConfig v-else-if="activeTab === 'variables'" />
    </div>
  </div>
</template>
