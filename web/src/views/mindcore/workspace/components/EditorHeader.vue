<template>
  <header
    class="h-14 border-b border-slate-200 dark:border-slate-700 flex items-center px-4 justify-between bg-white dark:bg-slate-800 z-10"
  >
    <div class="flex items-center gap-4">
      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-9 w-9 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-700"
            @click="$emit('back')"
          >
            <ArrowLeft class="w-5 h-5 text-slate-600 dark:text-slate-300" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="bottom" class="rounded-lg">返回列表</TooltipContent>
      </Tooltip>

      <div class="flex items-center gap-3">
        <h2 class="text-base font-semibold text-slate-800 dark:text-white truncate max-w-md">
          {{ title || '未命名文档' }}
        </h2>
        <div
          class="flex items-center gap-1.5 px-2.5 py-1 bg-emerald-50 dark:bg-emerald-900/30 rounded-lg"
        >
          <CheckCircle class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
          <span class="text-xs text-emerald-600 dark:text-emerald-400 font-medium"> 已保存 </span>
        </div>
      </div>
    </div>

    <div class="flex items-center gap-2">
      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-9 w-9 rounded-xl text-slate-500 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20"
          >
            <Trash2 class="w-4 h-4" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="bottom" class="rounded-lg">删除文档</TooltipContent>
      </Tooltip>

      <Button
        variant="ghost"
        size="sm"
        class="h-9 px-4 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700"
      >
        <Sparkles class="w-4 h-4 mr-2 text-amber-500" />
        写作建议
      </Button>

      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-9 w-9 rounded-xl text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-700"
          >
            <Save class="w-4 h-4" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="bottom" class="rounded-lg">保存</TooltipContent>
      </Tooltip>

      <Button
        size="sm"
        class="h-9 px-4 rounded-xl bg-blue-600 hover:bg-blue-700 text-white font-medium transition-all duration-200 hover:scale-[1.02] active:scale-[0.98]"
        :disabled="exporting"
        @click="handleExport"
      >
        <Share class="w-4 h-4 mr-2" />
        {{ exporting ? '导出中...' : '导出' }}
      </Button>
    </div>
  </header>
</template>

<script setup lang="ts">
import {
  ArrowLeft,
  CheckCircle,
  Save,
  Share,
  Sparkles,
  Trash2,
} from 'lucide-vue-next';

import { ref } from 'vue';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import html2pdf from 'html2pdf.js';

const props = defineProps<{
  title?: string;
}>();

defineEmits(['back']);

const exporting = ref(false);

const handleExport = async () => {
  const element = document.querySelector('.ProseMirror');
  if (!element) {
    toast.error('未找到文档内容');
    return;
  }

  exporting.value = true;
  try {
    const opt = {
      margin: [10, 10, 10, 10],
      filename: `${props.title || '文档'}.pdf`,
      image: { type: 'jpeg', quality: 0.98 },
      html2canvas: {
        scale: 2,
        useCORS: true,
        logging: false,
        letterRendering: true,
      },
      pagebreak: { mode: ['avoid-all', 'css', 'legacy'] },
      jsPDF: { unit: 'mm', format: 'a4', orientation: 'portrait' },
    } as any;

    await html2pdf()
      .set(opt)
      .from(element as HTMLElement)
      .save();
    toast.success('导出成功');
  } catch (error) {
    console.error('导出PDF失败:', error);
    toast.error('导出失败，请重试');
  } finally {
    exporting.value = false;
  }
};
</script>
