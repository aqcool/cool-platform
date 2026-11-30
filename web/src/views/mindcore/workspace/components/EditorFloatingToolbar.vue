<template>
  <div
    v-if="editor"
    :class="[
      mode === 'absolute' ? 'absolute' : 'fixed',
      'bottom-8 left-1/2 transform -translate-x-1/2 z-50',
      'bg-white dark:bg-slate-800 rounded-2xl shadow-lg shadow-slate-200/50 dark:shadow-slate-900/50',
      'border border-slate-200 dark:border-slate-700',
      'flex items-center px-2 py-1.5 gap-1',
      'transition-all duration-300',
    ]"
  >
    <!-- 撤销/重做组 -->
    <div class="flex items-center gap-0.5">
      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-9 w-9 rounded-xl text-slate-500 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700 disabled:opacity-40"
            :disabled="!editor.can().chain().focus().undo().run()"
            @click="editor.chain().focus().undo().run()"
          >
            <Undo2 class="w-5 h-5" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top" class="rounded-lg">撤销</TooltipContent>
      </Tooltip>

      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-9 w-9 rounded-xl text-slate-500 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700 disabled:opacity-40"
            :disabled="!editor.can().chain().focus().redo().run()"
            @click="editor.chain().focus().redo().run()"
          >
            <Redo2 class="w-5 h-5" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top" class="rounded-lg">重做</TooltipContent>
      </Tooltip>
    </div>

    <Separator orientation="vertical" class="h-5 mx-1 bg-slate-200 dark:bg-slate-700" />

    <!-- AI 功能组 -->
    <div class="flex items-center gap-0.5">
      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-9 w-9 rounded-xl text-slate-500 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700"
            @click="$emit('full-polish')"
          >
            <Wand2 class="w-5 h-5" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top" class="rounded-lg">全文润色</TooltipContent>
      </Tooltip>

      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-9 w-9 rounded-xl text-slate-500 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700"
            @click="$emit('writing-master')"
          >
            <GraduationCap class="w-5 h-5" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top" class="rounded-lg">写作大师</TooltipContent>
      </Tooltip>

      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-9 w-9 rounded-xl bg-gradient-to-r from-blue-500 to-indigo-500 text-white hover:from-blue-600 hover:to-indigo-600 shadow-sm"
            @click="$emit('ai-chat')"
          >
            <Sparkles class="w-5 h-5" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top" class="rounded-lg">AI 助手</TooltipContent>
      </Tooltip>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  GraduationCap,
  Redo2,
  Sparkles,
  Undo2,
  Wand2,
} from 'lucide-vue-next';

import { Editor } from '@tiptap/core';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { Separator } from '@/components/ui/separator';

withDefaults(
  defineProps<{
    editor: Editor;
    mode?: 'fixed' | 'absolute';
  }>(),
  {
    mode: 'fixed',
  }
);

defineEmits(['ai-chat', 'full-polish', 'writing-master']);
</script>
