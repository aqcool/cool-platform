<template>
  <node-view-wrapper
    as="span"
    class="image-view"
    :class="{ 'is-selected': selected }"
    style="display: inline-block; vertical-align: text-bottom"
  >
    <span class="image-container relative group" :style="{ width: width, display: 'inline-block' }">
      <img
        :src="node.attrs.src"
        :alt="node.attrs.alt"
        :title="node.attrs.title"
        class="block w-full h-auto rounded-lg shadow-sm transition-all duration-200"
        :class="{ 'ring-2 ring-blue-500': selected }"
      />

      <!-- 调整大小手柄 -->
      <span
        v-if="editor.isEditable"
        class="resize-handle absolute right-0 bottom-0 w-4 h-4 bg-blue-500 rounded-tl cursor-nwse-resize opacity-0 group-hover:opacity-100 transition-opacity"
        :class="{ 'opacity-100': isResizing || selected }"
        @mousedown.prevent="startResize"
      ></span>

      <!-- 图片操作菜单 -->
      <span
        v-if="selected && editor.isEditable && !isResizing"
        class="absolute top-2 right-2 flex gap-1 bg-white dark:bg-gray-800 shadow rounded p-1"
      >
        <button
          @click="updateWidth('100%')"
          class="p-1 hover:bg-gray-100 dark:hover:bg-gray-700 rounded text-xs"
          title="Full Width"
        >
          100%
        </button>
        <button
          @click="updateWidth('50%')"
          class="p-1 hover:bg-gray-100 dark:hover:bg-gray-700 rounded text-xs"
          title="50% Width"
        >
          50%
        </button>
        <button
          @click="updateWidth('25%')"
          class="p-1 hover:bg-gray-100 dark:hover:bg-gray-700 rounded text-xs"
          title="25% Width"
        >
          25%
        </button>
      </span>
    </span>
  </node-view-wrapper>
</template>

<script setup lang="ts">
import { nodeViewProps, NodeViewWrapper } from '@tiptap/vue-3';
import { computed, ref, onUnmounted } from 'vue';

const props = defineProps(nodeViewProps);

const width = computed(() => {
  return props.node.attrs.width || '100%';
});

const isResizing = ref(false);
const startX = ref(0);
const startWidth = ref(0);

function updateWidth(w: string) {
  props.updateAttributes({ width: w });
}

function startResize(event: MouseEvent) {
  isResizing.value = true;
  startX.value = event.clientX;

  // 获取当前宽度（像素）
  const container = (event.target as HTMLElement).closest('.image-container');
  if (container) {
    startWidth.value = container.clientWidth;
  }

  document.addEventListener('mousemove', handleMouseMove);
  document.addEventListener('mouseup', stopResize);
}

function handleMouseMove(event: MouseEvent) {
  if (!isResizing.value) return;

  const diff = event.clientX - startX.value;
  const newWidth = Math.max(100, startWidth.value + diff);

  props.updateAttributes({
    width: `${newWidth}px`,
  });
}

function stopResize() {
  isResizing.value = false;
  document.removeEventListener('mousemove', handleMouseMove);
  document.removeEventListener('mouseup', stopResize);
}

// 确保组件卸载时清理事件监听器
onUnmounted(() => {
  if (isResizing.value) {
    stopResize();
  }
});
</script>

<style scoped>
  .image-view {
    /* margin: 1.5rem 0; 为了内联行为移除 */
  }
  .image-container {
    max-width: 100%;
  }
</style>
