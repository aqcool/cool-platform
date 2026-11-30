<script setup lang="ts">
/**
 * AI 生成表结构组件
 * 对标 coze-studio 的 NL2DB 功能
 * 通过自然语言描述自动生成数据表字段结构
 */
import { computed, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import { Sparkles, ChevronDown, ChevronUp, Loader2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import type { DatabaseField } from '@/api/mindcore/v1/database';

const emit = defineEmits<{
  (e: 'generate', fields: DatabaseField[]): void;
}>();


const popoverOpen = shallowRef(false);
const loading = shallowRef(false);
const description = shallowRef('');

const hasDescription = computed(() => description.value.trim().length > 0);

/**
 * 生成表结构
 * TODO: 接入后端 AI 接口
 */
async function handleGenerate() {
  if (!hasDescription.value) {
    toast.warning('请输入表结构描述');
    return;
  }

  loading.value = true;
  try {
    // TODO: 调用后端 AI 接口生成字段
    // const result = await GenerateDatabaseSchema({ prompt: description.value });
    
    // 模拟 AI 生成结果
    await new Promise(resolve => setTimeout(resolve, 1500));
    
    const generatedFields: DatabaseField[] = [
      { id: Date.now().toString(), name: 'title', desc: '标题', type: 1, must_required: true, is_system_field: false },
      { id: (Date.now() + 1).toString(), name: 'content', desc: '内容', type: 1, must_required: false, is_system_field: false },
      { id: (Date.now() + 2).toString(), name: 'created_at', desc: '创建时间', type: 3, must_required: false, is_system_field: false },
    ];
    
    emit('generate', generatedFields);
    popoverOpen.value = false;
    description.value = '';
    toast.success('表结构已生成');
  } catch (error: any) {
    toast.error(`生成失败: ${error.message || '未知错误'}`);
  } finally {
    loading.value = false;
  }
}

function togglePopover() {
  popoverOpen.value = !popoverOpen.value;
}
</script>

<template>
  <Popover v-model:open="popoverOpen">
    <PopoverTrigger as-child>
      <Button
        variant="ghost"
        size="sm"
        class="h-8 gap-1.5 text-indigo-600 hover:bg-indigo-50 hover:text-indigo-700"
      >
        <Sparkles class="size-3.5" />
        <span>AI 生成</span>
        <component :is="popoverOpen ? ChevronUp : ChevronDown" class="size-3" />
      </Button>
    </PopoverTrigger>
    <PopoverContent
      class="w-80 p-4"
      align="end"
      :side-offset="8"
    >
      <div class="space-y-3">
        <div class="flex items-center gap-2">
          <Sparkles class="size-4 text-indigo-500" />
          <h4 class="text-sm font-semibold">AI 生成表结构</h4>
        </div>
        
        <p class="text-xs text-muted-foreground">
          用自然语言描述数据表的用途，AI 将自动生成字段结构建议。
        </p>
        
        <Textarea
          v-model="description"
          :rows="4"
          placeholder="例如：用于存储用户读书笔记的数据表，包含书名、章节、笔记内容等字段"
          class="resize-none text-sm"
        />
        
        <div class="flex justify-end">
          <Button
            size="sm"
            class="gap-1.5 bg-indigo-600 hover:bg-indigo-700"
            :disabled="!hasDescription || loading"
            @click="handleGenerate"
          >
            <Loader2 v-if="loading" class="size-3.5 animate-spin" />
            <Sparkles v-else class="size-3.5" />
            <span>{{ loading ? '生成中...' : '生成' }}</span>
          </Button>
        </div>
      </div>
    </PopoverContent>
  </Popover>
</template>
