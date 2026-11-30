<template>
  <div v-if="editor && isEditorReady">
    <drag-handle :editor="editor" :nested="false">
      <button
        class="w-7 h-7 flex items-center justify-center rounded-lg opacity-0 group-hover:opacity-100 hover:bg-slate-100 dark:hover:bg-slate-700 transition-all duration-150 cursor-grab active:cursor-grabbing"
        @click.stop="handleDragHandleClick"
        @mousedown="handleMouseDown"
        aria-label="拖拽手柄"
      >
        <svg class="w-4 h-4 text-slate-400" viewBox="0 0 24 24" fill="currentColor">
          <circle cx="9" cy="6" r="1.5" />
          <circle cx="15" cy="6" r="1.5" />
          <circle cx="9" cy="12" r="1.5" />
          <circle cx="15" cy="12" r="1.5" />
          <circle cx="9" cy="18" r="1.5" />
          <circle cx="15" cy="18" r="1.5" />
        </svg>
      </button>
    </drag-handle>

    <Popover v-model:open="dragMenuVisible" :modal="false">
      <PopoverTrigger as-child>
        <div
          ref="triggerRef"
          class="fixed"
          :style="{ left: menuX + 'px', top: menuY + 'px' }"
          style="visibility: hidden; pointer-events: none"
        ></div>
      </PopoverTrigger>
      <PopoverContent
        class="w-36 p-1.5 rounded-xl"
        align="start"
        :side="'bottom'"
        @interact-outside="dragMenuVisible = false"
      >
        <div class="flex flex-col gap-0.5">
          <button
            class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-sm text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700 transition-colors"
            @click="handleCopyBlock"
          >
            <Copy class="w-4 h-4" />
            复制
          </button>
          <button
            class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-sm text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 transition-colors"
            @click="handleDeleteBlock"
          >
            <Trash2 class="w-4 h-4" />
            删除
          </button>
        </div>
      </PopoverContent>
    </Popover>
  </div>
</template>

<script setup lang="ts">
import {
  Copy,
  Trash2,
} from 'lucide-vue-next';

import { ref } from 'vue';
import DragHandle from '@tiptap/extension-drag-handle-vue-3';
import { Editor } from '@tiptap/core';
import { DOMSerializer } from '@tiptap/pm/model';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';

const props = defineProps<{
  editor: Editor;
  isEditorReady: boolean;
}>();

const emit = defineEmits(['menu-open', 'menu-close', 'drag-start', 'drag-end']);

const dragMenuVisible = ref(false);
const currentDragNodePos = ref<number | null>(null);
const menuX = ref(0);
const menuY = ref(0);
const triggerRef = ref<HTMLElement | null>(null);

function handleMouseDown() {
  emit('drag-start');
  window.addEventListener('mouseup', handleMouseUp, { once: true });
}

function handleMouseUp() {
  emit('drag-end');
}

function handleDragHandleClick(e: MouseEvent) {
  e.preventDefault();
  e.stopPropagation();

  emit('menu-open');

  if (dragMenuVisible.value) {
    dragMenuVisible.value = false;
    emit('menu-close');
    return;
  }

  const target = e.currentTarget as HTMLElement;
  const rect = target.getBoundingClientRect();

  const x = rect.right + 20;
  const y = rect.top + rect.height / 2;

  const result = props.editor.view.posAtCoords({ left: x, top: y });
  if (result) {
    currentDragNodePos.value = result.pos;
    menuX.value = rect.left;
    menuY.value = rect.bottom + 8;
    dragMenuVisible.value = true;
  }
}

function getBlockRange($pos: any) {
  let depth = $pos.depth;
  let node = $pos.node(depth);

  for (let d = depth; d > 0; d--) {
    const n = $pos.node(d);
    if (['listItem', 'taskItem', 'table'].includes(n.type.name)) {
      depth = d;
      node = n;
      break;
    }
  }

  if (depth === 0) {
    const nodeAfter = $pos.nodeAfter;
    if (nodeAfter) {
      return {
        node: nodeAfter,
        from: $pos.pos,
        to: $pos.pos + nodeAfter.nodeSize,
      };
    }
    const nodeBefore = $pos.nodeBefore;
    if (nodeBefore) {
      return {
        node: nodeBefore,
        from: $pos.pos - nodeBefore.nodeSize,
        to: $pos.pos,
      };
    }
  }

  const from = $pos.before(depth);
  const to = $pos.after(depth);
  return { node, from, to };
}

async function handleCopyBlock() {
  if (currentDragNodePos.value === null || !props.editor) return;
  const $pos = props.editor.state.doc.resolve(currentDragNodePos.value);
  const { from, to } = getBlockRange($pos);

  const slice = props.editor.state.doc.slice(from, to);
  const serializer = DOMSerializer.fromSchema(props.editor.schema);
  const fragment = serializer.serializeFragment(slice.content);

  const div = document.createElement('div');
  div.appendChild(fragment);

  const html = div.innerHTML;
  const text = slice.content.textBetween(0, slice.content.size, '\n\n');

  try {
    const clipboardItem = new ClipboardItem({
      'text/html': new Blob([html], { type: 'text/html' }),
      'text/plain': new Blob([text], { type: 'text/plain' }),
    });
    await navigator.clipboard.write([clipboardItem]);
    (window as any).$message?.success('复制成功');
  } catch (err) {
    console.error('Failed to copy: ', err);
    (window as any).$message?.error('复制失败');
  }

  dragMenuVisible.value = false;
  emit('menu-close');
}

function handleDeleteBlock() {
  if (currentDragNodePos.value === null || !props.editor) return;
  const $pos = props.editor.state.doc.resolve(currentDragNodePos.value);
  const { from, to } = getBlockRange($pos);
  props.editor.chain().deleteRange({ from, to }).run();
  dragMenuVisible.value = false;
  emit('menu-close');
}

defineExpose({
  dragMenuVisible,
});
</script>
