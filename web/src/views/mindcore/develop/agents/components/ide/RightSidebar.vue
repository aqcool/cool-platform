<script setup lang="ts">
import { ref, inject, type ComputedRef } from 'vue';
import { ChevronRight, Settings, Database, MessageSquare, Lightbulb } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import ModelSelector from '../ModelSelector.vue';
import SuggestedQuestionsEditor from '../SuggestedQuestionsEditor.vue';
import MemoryPanel from '../MemoryPanel.vue';

const agentId = inject<ComputedRef<string>>('agentId');
const rightSidebarVisible = inject<ref<boolean>>('rightSidebarVisible');

const props = defineProps<{
  form: {
    opening_message: string;
    suggested_questions_json: string;
    model: string;
  };
}>();

const emit = defineEmits<{
  'update:form': [value: typeof props.form];
}>();

function toggleSidebar() {
  if (rightSidebarVisible) {
    rightSidebarVisible.value = !rightSidebarVisible.value;
  }
}
</script>

<template>
  <div class="flex h-full flex-col">
    <!-- Header (56px) -->
    <div class="flex h-14 shrink-0 items-center justify-between border-b border-gray-200 px-4">
      <span class="text-sm font-semibold text-gray-800">工具</span>
      <Button variant="ghost" size="icon" class="size-7 text-gray-400 hover:text-gray-600" @click="toggleSidebar">
        <ChevronRight class="size-4" />
      </Button>
    </div>

    <!-- Content -->
    <div class="flex-1 overflow-y-auto p-4">
      <!-- 预设与知识 -->
      <div class="mb-6">
        <h3 class="mb-3 text-sm font-semibold text-gray-800">预设与知识</h3>
        
        <!-- 开场白 -->
        <div class="mb-4">
          <div class="mb-2 flex items-center gap-2">
            <MessageSquare class="size-3.5 text-gray-400" />
            <Label class="text-xs font-medium text-gray-600">开场白</Label>
          </div>
          <Textarea
            :value="form.opening_message"
            placeholder="智能体发送的第一条消息"
            class="min-h-20 resize-y text-xs"
            @input="emit('update:form', { ...form, opening_message: ($event.target as HTMLTextAreaElement).value })"
          />
        </div>

        <!-- 推荐问题 -->
        <div>
          <div class="mb-2 flex items-center gap-2">
            <Lightbulb class="size-3.5 text-gray-400" />
            <Label class="text-xs font-medium text-gray-600">推荐问题</Label>
          </div>
          <SuggestedQuestionsEditor
            :model-value="form.suggested_questions_json"
            @update:model-value="(v) => emit('update:form', { ...form, suggested_questions_json: v })"
          />
        </div>
      </div>

      <Separator class="my-4" />

      <!-- 设置 -->
      <div class="mb-6">
        <h3 class="mb-3 text-sm font-semibold text-gray-800">设置</h3>
        
        <!-- 模型选择 -->
        <div>
          <div class="mb-2 flex items-center gap-2">
            <Label class="text-xs font-medium text-gray-600">模型</Label>
          </div>
          <ModelSelector
            :model-value="form.model"
            @update:model-value="(v) => emit('update:form', { ...form, model: v })"
          />
        </div>
      </div>

      <Separator class="my-4" />

      <!-- 记忆 -->
      <div>
        <h3 class="mb-3 text-sm font-semibold text-gray-800">记忆</h3>
        <MemoryPanel :agent-id="agentId?.value || ''" />
      </div>
    </div>
  </div>
</template>