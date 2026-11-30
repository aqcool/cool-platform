<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-all duration-200 ease-out"
      enter-from-class="opacity-0 scale-95 -translate-y-2"
      enter-to-class="opacity-100 scale-100 translate-y-0"
      leave-active-class="transition-all duration-150 ease-in"
      leave-from-class="opacity-100 scale-100 translate-y-0"
      leave-to-class="opacity-0 scale-95 -translate-y-2"
    >
      <div
        v-if="editor && visible"
        ref="menuEl"
        class="fixed z-50 w-80 bg-white dark:bg-slate-800 rounded-2xl shadow-xl shadow-slate-200/50 dark:shadow-slate-900/50 border border-slate-200 dark:border-slate-700 overflow-hidden"
        :style="{ top: position.top + 'px', left: position.left + 'px' }"
      >
        <!-- AI 入口 -->
        <div class="p-2">
          <button
            class="w-full flex items-center gap-3 px-3 py-3 rounded-xl bg-gradient-to-r from-blue-50 to-indigo-50 dark:from-blue-900/20 dark:to-indigo-900/20 hover:from-blue-100 hover:to-indigo-100 dark:hover:from-blue-900/30 dark:hover:to-indigo-900/30 transition-colors group"
            @click="execCommand('ask-ai')"
          >
            <div
              class="w-11 h-11 rounded-xl bg-gradient-to-r from-blue-500 to-indigo-500 flex items-center justify-center shadow-sm"
            >
              <Sparkles class="w-6 h-6 text-white" />
            </div>
            <div class="flex-1 text-left">
              <div class="text-sm font-semibold text-slate-800 dark:text-white">ARC-GPT</div>
              <div class="text-xs text-slate-500 dark:text-slate-400">让 AI 帮你创作</div>
            </div>
            <ChevronRight
              class="w-5 h-5 text-slate-400 group-hover:text-blue-500 transition-colors"
            />
          </button>
        </div>

        <Separator class="mx-3" />

        <!-- 命令列表 -->
        <div class="p-2 max-h-[360px] overflow-y-auto">
          <div class="px-2 py-1.5">
            <span
              class="text-xs font-medium text-slate-400 dark:text-slate-500 uppercase tracking-wider"
              >基础块</span
            >
          </div>

          <div class="space-y-0.5">
            <button
              v-for="item in basicBlocks"
              :key="item.type"
              class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-700/50 transition-colors group"
              @click="execCommand(item.type)"
            >
              <div
                class="w-10 h-10 rounded-xl flex items-center justify-center transition-colors"
                :class="item.bgClass"
              >
                <component :is="item.icon" :class="item.iconClass" />
              </div>
              <div class="flex-1 text-left">
                <div class="text-sm font-medium text-slate-700 dark:text-slate-200">{{
                  item.title
                }}</div>
                <div class="text-xs text-slate-400 dark:text-slate-500">{{ item.description }}</div>
              </div>
              <kbd
                v-if="item.shortcut"
                class="px-1.5 py-0.5 text-[10px] font-medium text-slate-400 dark:text-slate-500 bg-slate-100 dark:bg-slate-700 rounded"
              >
                {{ item.shortcut }}
              </kbd>
            </button>
          </div>

          <div class="px-2 py-1.5 mt-2">
            <span
              class="text-xs font-medium text-slate-400 dark:text-slate-500 uppercase tracking-wider"
              >媒体</span
            >
          </div>

          <div class="space-y-0.5">
            <button
              v-for="item in mediaBlocks"
              :key="item.type"
              class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-700/50 transition-colors group"
              @click="execCommand(item.type)"
            >
              <div
                class="w-10 h-10 rounded-xl flex items-center justify-center transition-colors"
                :class="item.bgClass"
              >
                <component :is="item.icon" :class="item.iconClass" />
              </div>
              <div class="flex-1 text-left">
                <div class="text-sm font-medium text-slate-700 dark:text-slate-200">{{
                  item.title
                }}</div>
                <div class="text-xs text-slate-400 dark:text-slate-500">{{ item.description }}</div>
              </div>
              <kbd
                v-if="item.shortcut"
                class="px-1.5 py-0.5 text-[10px] font-medium text-slate-400 dark:text-slate-500 bg-slate-100 dark:bg-slate-700 rounded"
              >
                {{ item.shortcut }}
              </kbd>
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import {
  ChevronRight,
  Code,
  Highlighter,
  Image,
  List,
  Sparkles,
  SquareCheck,
  Table,
} from 'lucide-vue-next';

import { ref, markRaw } from 'vue';
import { Editor } from '@tiptap/core';
import { Separator } from '@/components/ui/separator';

const props = defineProps<{
  editor: Editor;
  visible: boolean;
  position: { top: number; left: number };
}>();

const emit = defineEmits(['exec-command']);

const menuEl = ref<HTMLElement | null>(null);

const basicBlocks = [
  {
    type: 'paragraph',
    title: '文本',
    description: '从纯文本开始',
    icon: markRaw('span'),
    iconClass: 'text-sm font-serif font-bold text-slate-600 dark:text-slate-300',
    bgClass: 'bg-slate-100 dark:bg-slate-700',
    shortcut: '/wb',
  },
  {
    type: 'h1',
    title: '一级标题',
    description: '大标题',
    icon: markRaw('span'),
    iconClass: 'text-xs font-bold text-slate-600 dark:text-slate-300',
    bgClass: 'bg-slate-100 dark:bg-slate-700',
    shortcut: '/h1',
  },
  {
    type: 'h2',
    title: '二级标题',
    description: '中标题',
    icon: markRaw('span'),
    iconClass: 'text-xs font-bold text-slate-600 dark:text-slate-300',
    bgClass: 'bg-slate-100 dark:bg-slate-700',
    shortcut: '/h2',
  },
  {
    type: 'h3',
    title: '三级标题',
    description: '小标题',
    icon: markRaw('span'),
    iconClass: 'text-xs font-bold text-slate-600 dark:text-slate-300',
    bgClass: 'bg-slate-100 dark:bg-slate-700',
    shortcut: '/h3',
  },
  {
    type: 'bullet-list',
    title: '无序列表',
    description: '常用点符号列表',
    icon: markRaw(List),
    iconClass: 'w-[18px] h-[18px] text-slate-600 dark:text-slate-300',
    bgClass: 'bg-slate-100 dark:bg-slate-700',
    shortcut: '/ul',
  },
  {
    type: 'task-list',
    title: '任务列表',
    description: '勾选式待办项目',
    icon: markRaw(SquareCheck),
    iconClass: 'w-[18px] h-[18px] text-slate-600 dark:text-slate-300',
    bgClass: 'bg-slate-100 dark:bg-slate-700',
    shortcut: '/tl',
  },
  {
    type: 'callout',
    title: '高亮块',
    description: '用于提示或重点说明',
    icon: markRaw(Highlighter),
    iconClass: 'w-[18px] h-[18px] text-amber-600 dark:text-amber-400',
    bgClass: 'bg-amber-50 dark:bg-amber-900/20',
    shortcut: '',
  },
];

const mediaBlocks = [
  {
    type: 'table',
    title: '插入表格',
    description: '整理信息的表格',
    icon: markRaw(Table),
    iconClass: 'w-[18px] h-[18px] text-blue-600 dark:text-blue-400',
    bgClass: 'bg-blue-50 dark:bg-blue-900/20',
    shortcut: '',
  },
  {
    type: 'image',
    title: '插入图片',
    description: '上传本地图片',
    icon: markRaw(Image),
    iconClass: 'w-[18px] h-[18px] text-emerald-600 dark:text-emerald-400',
    bgClass: 'bg-emerald-50 dark:bg-emerald-900/20',
    shortcut: '/tp',
  },
  {
    type: 'code-block',
    title: '代码块',
    description: '插入可高亮的代码段',
    icon: markRaw(Code),
    iconClass: 'w-[18px] h-[18px] text-violet-600 dark:text-violet-400',
    bgClass: 'bg-violet-50 dark:bg-violet-900/20',
    shortcut: '/code',
  },
];

function execCommand(type: string) {
  if (!props.editor) return;

  // 删除触发菜单的 '/'
  const { $from } = props.editor.state.selection;
  const textBefore = $from.parent.textContent.slice(0, $from.parentOffset);
  if (textBefore.endsWith('/')) {
    props.editor.commands.deleteRange({ from: $from.pos - 1, to: $from.pos });
  }

  let command: (() => void) | null = null;

  switch (type) {
    case 'ask-ai':
      emit('exec-command', 'ask-ai');
      return;
    case 'paragraph':
      command = () => props.editor.chain().focus().setParagraph().run();
      break;
    case 'h1':
      command = () => props.editor.chain().focus().toggleHeading({ level: 1 }).run();
      break;
    case 'h2':
      command = () => props.editor.chain().focus().toggleHeading({ level: 2 }).run();
      break;
    case 'h3':
      command = () => props.editor.chain().focus().toggleHeading({ level: 3 }).run();
      break;
    case 'bullet-list':
      command = () => props.editor.chain().focus().toggleBulletList().run();
      break;
    case 'task-list':
      command = () => props.editor.chain().focus().toggleTaskList().run();
      break;
    case 'table':
      emit('exec-command', 'table');
      return;
    case 'image':
      emit('exec-command', 'image');
      return;
    case 'code-block':
      command = () => props.editor.chain().focus().toggleCodeBlock().run();
      break;
    case 'callout':
      command = () => props.editor.chain().focus().setCallout().run();
      break;
  }

  if (command) {
    command();
    emit('exec-command', 'done');
  }
}

defineExpose({
  menuEl,
});
</script>
