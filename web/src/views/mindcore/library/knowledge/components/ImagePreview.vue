<template>
  <div class="relative w-full h-full flex flex-col bg-gray-100 overflow-hidden">
    <div
      class="flex-1 overflow-auto flex justify-center p-4 relative"
      ref="containerRef"
      @scroll="onScroll"
    >
      <div class="relative shadow-lg" :style="{ width: imageWidth ? `${imageWidth}px` : 'auto' }">
        <img
          ref="imageRef"
          :src="url"
          class="block max-w-full h-auto"
          @load="onImageLoad"
          @error="onImageError"
          alt="Document Image"
        />

        <!-- Overlay -->
        <ParsingOverlay
          v-if="originalWidth && originalHeight && blocks.length > 0"
          :blocks="blocks"
          :page-width="originalWidth"
          :page-height="originalHeight"
          :selected-block-id="selectedBlockId"
          :hovered-block-id="hoveredBlockId"
          backend="mineru-image"
          @click="$emit('overlay-click', $event)"
          @hover="$emit('block-hover', $event)"
          @leave="$emit('block-leave')"
          @copy-block="$emit('copy-block', $event)"
          @favorite-block="$emit('favorite-block', $event)"
          @bad-parsing-block="$emit('bad-parsing-block', $event)"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import type { OCRBlock } from '../model';
import ParsingOverlay from './ParsingOverlay.vue';

const props = defineProps<{
  url: string;
  ocrPages: OCRBlock[][];
  currentPage: number; // 1-based index
  selectedBlockId: number | null;
  hoveredBlockId: number | null;
}>();

const emit = defineEmits<{
  (e: 'loaded'): void;
  (e: 'error', err: any): void;
  (e: 'overlay-click', block: OCRBlock): void;
  (e: 'block-hover', block: OCRBlock): void;
  (e: 'block-leave'): void;
  (e: 'scroll', event: any): void;
  (e: 'copy-block', block: OCRBlock): void;
  (e: 'favorite-block', block: OCRBlock): void;
  (e: 'bad-parsing-block', block: OCRBlock): void;
}>();

const containerRef = ref<HTMLElement | null>(null);
const imageRef = ref<HTMLImageElement | null>(null);
const originalWidth = ref(0);
const originalHeight = ref(0);
const imageWidth = ref(0); // Display width

// Get blocks for current page
const blocks = computed(() => {
  if (!props.ocrPages || props.ocrPages.length < props.currentPage) return [];
  return props.ocrPages[props.currentPage - 1] || [];
});

const onImageLoad = (e: Event) => {
  const img = e.target as HTMLImageElement;
  originalWidth.value = img.naturalWidth;
  originalHeight.value = img.naturalHeight;
  emit('loaded');
};

const onImageError = (e: Event) => {
  emit('error', e);
};

const onScroll = (e: Event) => {
  const target = e.target as HTMLElement;
  emit('scroll', {
    scrollTop: target.scrollTop,
    scrollHeight: target.scrollHeight,
    clientHeight: target.clientHeight,
  });
};

const setScrollTop = (top: number) => {
  if (containerRef.value) {
    containerRef.value.scrollTop = top;
  }
};

const scrollToBlock = (block: OCRBlock) => {
  if (!containerRef.value || !imageRef.value || !originalHeight.value) return;

  // Check if block is on the current page (assuming 0-indexed group_id matches 1-indexed currentPage)
  // For single image files, group_id is typically 0 and currentPage is 1.
  if (block.group_id !== undefined && block.group_id + 1 !== props.currentPage) {
    // If we supported multi-page images, we would emit page-change here.
    return;
  }

  const bbox = block.block_bbox;
  if (bbox && bbox.length >= 2) {
    // bbox is [x1, y1, x2, y2] relative to original image dimensions
    const y0 = bbox[1];

    // Calculate vertical position percentage
    const percentY = y0 / originalHeight.value;

    // Get current displayed image height
    const currentImgHeight = imageRef.value.clientHeight;

    // Calculate target scroll position (center the block if possible, or top with padding)
    // Using top with padding is usually better for reading flow
    const targetScroll = percentY * currentImgHeight - 50; // 50px top padding

    containerRef.value.scrollTo({
      top: Math.max(0, targetScroll),
      behavior: 'smooth',
    });
  }
};

defineExpose({
  setScrollTop,
  scrollToBlock,
  containerRef, // Expose for parent if needed
});
</script>
