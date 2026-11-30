<template>
  <bubble-menu
    v-if="editor"
    :editor="editor"
    :options="menuOptions"
    :append-to="appendTo"
    :should-show="shouldShow"
    class="bg-white dark:bg-slate-800 rounded-2xl shadow-lg shadow-slate-200/50 dark:shadow-slate-900/50 border border-slate-200 dark:border-slate-700 flex items-center p-1.5 gap-1"
  >
    <!-- AI 组 -->
    <div class="flex items-center gap-0.5">
      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8 rounded-xl bg-gradient-to-r from-blue-500 to-indigo-500 text-white hover:from-blue-600 hover:to-indigo-600"
            @click="() => $emit('ask-ai', 'bubble')"
          >
            <MessageSquare class="w-4 h-4" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top" class="rounded-lg">询问 AI</TooltipContent>
      </Tooltip>

      <Tooltip>
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8 rounded-xl text-slate-500 hover:text-amber-600 hover:bg-amber-50 dark:hover:bg-amber-900/20"
            @click="() => $emit('polish', 'bubble')"
          >
            <Sparkles class="w-4 h-4" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top" class="rounded-lg">润色写作</TooltipContent>
      </Tooltip>
    </div>

    <Separator orientation="vertical" class="h-5 mx-0.5 bg-slate-200 dark:bg-slate-700" />

    <!-- 文本样式组 -->
    <div class="flex items-center gap-0.5">
      <Popover v-model:open="showTextStylePopover">
        <PopoverTrigger as-child>
          <Button
            variant="ghost"
            size="sm"
            class="h-8 px-2.5 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700"
          >
            T <ChevronDown class="w-3 h-3 ml-1" />
          </Button>
        </PopoverTrigger>
        <PopoverContent class="w-40 p-1.5 rounded-xl" align="start">
          <div class="flex flex-col gap-0.5">
            <button
              class="w-full flex items-center px-3 py-2 rounded-lg text-sm text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700 transition-colors"
              @click="
                handleBubbleAction(() => {
                  editor?.chain().focus().setParagraph().run();
                  showTextStylePopover = false;
                })
              "
            >
              正文
            </button>
            <button
              v-for="heading in headingOptions"
              :key="heading.level"
              class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-sm text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700 transition-colors"
              @click="
                handleBubbleAction(() => {
                  editor?.chain().focus().toggleHeading({ level: heading.level }).run();
                  showTextStylePopover = false;
                })
              "
            >
              <span :class="heading.class">{{ heading.label }}</span>
              <span class="text-slate-400">{{ heading.text }}</span>
            </button>
          </div>
        </PopoverContent>
      </Popover>

      <Popover v-model:open="showColorPicker">
        <PopoverTrigger as-child>
          <Button
            variant="ghost"
            size="sm"
            class="h-8 px-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-700"
          >
            <div class="flex flex-col items-center justify-center leading-none">
              <span
                class="font-bold text-sm"
                :style="{ color: editor.getAttributes('textStyle').color || 'inherit' }"
                >A</span
              >
              <span
                class="w-3 h-0.5 mt-0.5 rounded-full"
                :style="{ backgroundColor: editor.getAttributes('textStyle').color || '#94a3b8' }"
              ></span>
            </div>
            <ChevronDown class="w-3 h-3 ml-1 text-slate-400" />
          </Button>
        </PopoverTrigger>
        <PopoverContent class="w-52 p-2 rounded-xl" align="start">
          <div class="mb-2">
            <button
              class="w-full px-3 py-2 rounded-lg text-sm text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700 transition-colors"
              @click="
                handleBubbleAction(() => {
                  editor?.chain().focus().unsetColor().run();
                  showColorPicker = false;
                })
              "
            >
              默认颜色
            </button>
          </div>
          <div class="grid grid-cols-6 gap-1.5">
            <button
              v-for="color in TEXT_COLORS"
              :key="color"
              class="w-7 h-7 rounded-lg border-2 border-transparent hover:border-slate-300 dark:hover:border-slate-600 transition-all hover:scale-110"
              :style="{ backgroundColor: color }"
              @click="
                handleBubbleAction(() => {
                  editor?.chain().focus().setColor(color).run();
                  showColorPicker = false;
                })
              "
              :title="color"
            ></button>
          </div>
        </PopoverContent>
      </Popover>
    </div>

    <Separator orientation="vertical" class="h-5 mx-0.5 bg-slate-200 dark:bg-slate-700" />

    <!-- 格式化组 -->
    <div class="flex items-center gap-0.5">
      <Tooltip v-for="format in formatOptions" :key="format.name">
        <TooltipTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8 rounded-xl transition-colors"
            :class="
              format.isActive && format.isActive()
                ? 'bg-blue-100 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400'
                : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700'
            "
            @click="handleBubbleAction(format.action)"
          >
            <component :is="format.icon" class="w-4 h-4" />
          </Button>
        </TooltipTrigger>
        <TooltipContent side="top" class="rounded-lg">{{ format.label }}</TooltipContent>
      </Tooltip>
    </div>
  </bubble-menu>
</template>

<script setup lang="ts">
import {
  Bold,
  ChevronDown,
  Code,
  Italic,
  Link,
  MessageSquare,
  Sparkles,
  Strikethrough,
  Underline,
} from 'lucide-vue-next';

import { ref, computed } from 'vue';
import { BubbleMenu } from '@tiptap/vue-3/menus';
import { Editor } from '@tiptap/core';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Separator } from '@/components/ui/separator';

const props = defineProps<{
  editor: Editor;
  shouldShow: any;
  menuOptions?: any;
  appendTo?: any;
}>();

const emit = defineEmits(['ask-ai', 'polish', 'action-performed']);

const showTextStylePopover = ref(false);
const showColorPicker = ref(false);

const headingOptions = [
  { level: 1, label: 'H1', text: '一级标题', class: 'font-bold text-lg' },
  { level: 2, label: 'H2', text: '二级标题', class: 'font-bold text-base' },
  { level: 3, label: 'H3', text: '三级标题', class: 'font-bold text-sm' },
];

const TEXT_COLORS = [
  '#1e293b',
  '#475569',
  '#64748b',
  '#94a3b8',
  '#cbd5e1',
  '#f1f5f9',
  '#ef4444',
  '#f97316',
  '#f59e0b',
  '#22c55e',
  '#14b8a6',
  '#3b82f6',
  '#6366f1',
  '#8b5cf6',
  '#a855f7',
  '#d946ef',
  '#ec4899',
  '#f43f5e',
];

const formatOptions = computed(() => [
  {
    name: 'bold',
    label: '粗体',
    icon: Bold,
    isActive: () => props.editor.isActive('bold'),
    action: () => props.editor?.chain().focus().toggleBold().run(),
  },
  {
    name: 'italic',
    label: '斜体',
    icon: Italic,
    isActive: () => props.editor.isActive('italic'),
    action: () => props.editor?.chain().focus().toggleItalic().run(),
  },
  {
    name: 'underline',
    label: '下划线',
    icon: Underline,
    isActive: () => props.editor.isActive('underline'),
    action: () => props.editor?.chain().focus().toggleUnderline().run(),
  },
  {
    name: 'strike',
    label: '删除线',
    icon: Strikethrough,
    isActive: () => props.editor.isActive('strike'),
    action: () => props.editor?.chain().focus().toggleStrike().run(),
  },
  {
    name: 'code',
    label: '代码',
    icon: Code,
    isActive: () => props.editor.isActive('code'),
    action: () => props.editor?.chain().focus().toggleCode().run(),
  },
  {
    name: 'link',
    label: '链接',
    icon: Link,
    isActive: () => props.editor.isActive('link'),
    action: setLink,
  },
]);

function handleBubbleAction(action: () => void) {
  action();
  emit('action-performed');
}

function setLink() {
  const previousUrl = props.editor.getAttributes('link').href;
  const url = window.prompt('URL', previousUrl);

  if (url === null) return;

  if (url === '') {
    props.editor.chain().focus().extendMarkRange('link').unsetLink().run();
  } else {
    props.editor.chain().focus().extendMarkRange('link').setLink({ href: url }).run();
  }
  emit('action-performed');
}
</script>
