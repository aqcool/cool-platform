<template>
  <Teleport to="body">
    <div
      v-if="editor && visible"
      class="fixed z-50 bg-white dark:bg-gray-800 shadow-lg border border-gray-100 dark:border-gray-700 rounded-lg flex items-center p-1 gap-1"
      :style="{
        top: position.top + 'px',
        left: position.left + 'px',
        transform: 'translateX(-100%)',
      }"
    >
      <div class="flex items-center gap-0.5">
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="sm"
                @click="editor.chain().focus().addColumnBefore().run()"
              >
                <Plus class="w-3 h-3" />
                <span class="text-[10px] ml-1">列前</span>
              </Button>
            </TooltipTrigger>
            <TooltipContent>在左侧插入列</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="sm"
                @click="editor.chain().focus().addColumnAfter().run()"
              >
                <Plus class="w-3 h-3" />
                <span class="text-[10px] ml-1">列后</span>
              </Button>
            </TooltipTrigger>
            <TooltipContent>在右侧插入列</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="sm"
                @click="editor.chain().focus().deleteColumn().run()"
              >
                <Trash2 class="w-3 h-3" />
                <span class="text-[10px] ml-1">删列</span>
              </Button>
            </TooltipTrigger>
            <TooltipContent>删除当前列</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>

      <div class="w-[1px] h-4 bg-gray-200 dark:bg-gray-700 mx-1"></div>

      <div class="flex items-center gap-0.5">
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="sm"
                @click="editor.chain().focus().addRowBefore().run()"
              >
                <Plus class="w-3 h-3" />
                <span class="text-[10px] ml-1">行前</span>
              </Button>
            </TooltipTrigger>
            <TooltipContent>在上方插入行</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="sm" @click="editor.chain().focus().addRowAfter().run()">
                <Plus class="w-3 h-3" />
                <span class="text-[10px] ml-1">行后</span>
              </Button>
            </TooltipTrigger>
            <TooltipContent>在下方插入行</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="sm" @click="editor.chain().focus().deleteRow().run()">
                <Trash2 class="w-3 h-3" />
                <span class="text-[10px] ml-1">删行</span>
              </Button>
            </TooltipTrigger>
            <TooltipContent>删除当前行</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>

      <div class="w-[1px] h-4 bg-gray-200 dark:bg-gray-700 mx-1"></div>

      <div class="flex items-center gap-0.5">
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="sm" @click="editor.chain().focus().mergeCells().run()">
                <GitMerge class="w-3 h-3" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>合并单元格</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="sm" @click="editor.chain().focus().splitCell().run()">
                <GitBranch class="w-3 h-3" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>拆分单元格</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="sm"
                class="text-red-500 hover:text-red-600"
                @click="editor.chain().focus().deleteTable().run()"
              >
                <Trash2 class="w-3 h-3" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>删除表格</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import {
  GitBranch,
  GitMerge,
  Plus,
  Trash2,
} from 'lucide-vue-next';

import { Editor } from '@tiptap/core';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';

defineProps<{
  editor: Editor;
  visible: boolean;
  position: { top: number; left: number };
}>();
</script>
