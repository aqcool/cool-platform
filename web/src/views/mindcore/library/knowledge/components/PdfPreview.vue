<template>
  <div class="w-full h-full relative bg-gray-100 overflow-hidden">
    <!-- Loading State -->
    <div
      v-if="isLoading || !engine"
      class="absolute inset-0 flex items-center justify-center bg-white z-50"
    >
      <div class="text-center">
        <div
          class="animate-spin rounded-full h-10 w-10 border-b-2 border-primary-500 mx-auto mb-2"
        ></div>
        <div class="text-gray-500">Loading PDF Engine...</div>
      </div>
    </div>

    <div v-else class="w-full h-full relative">
      <EmbedPDF
        :key="pdfUrl"
        :engine="engine"
        :plugins="plugins"
        :on-initialized="onViewerInitialized"
        class="w-full h-full"
        v-slot="{ activeDocumentId }"
      >
        <div
          v-if="!activeDocumentId"
          class="absolute inset-0 flex items-center justify-center text-gray-500 z-40 bg-gray-50"
        >
          <div>Loading Document...</div>
        </div>
        <DocumentContent
          v-if="activeDocumentId"
          :document-id="activeDocumentId"
          v-slot="{ isLoaded }"
        >
          <Viewport v-if="isLoaded" :document-id="activeDocumentId" class="w-full h-full">
            <Scroller :document-id="activeDocumentId">
              <template #default="{ page }">
                <!-- Debug Page Info (hidden) -->
                <!-- <div class="hidden">{{ console.log('Page Info:', page) }}</div> -->

                <div
                  :style="{ width: page.width + 'px', height: page.height + 'px' }"
                  class="relative bg-white shadow-sm mb-4 mx-auto"
                >
                  <!-- 1. PDF Canvas Layer -->
                  <RenderLayer :document-id="activeDocumentId" :page-index="page.pageIndex" />

                  <!-- 2. Overlay Layer (DIV based with percentages) -->
                  <div class="absolute inset-0 z-10 w-full h-full pointer-events-none">
                    <div
                      v-for="block in getBlocksForPage(page.pageIndex)"
                      :key="block.block_id"
                      class="absolute transition-all duration-200 cursor-pointer pointer-events-auto"
                      :style="{
                        ...getBlockStyle(block),
                        ...getBoxPosition(block.block_bbox, page.width, page.height, page.scale),
                      }"
                      @click.stop="onBlockClick(block)"
                      @mouseenter="onBlockHover(block)"
                      @mouseleave="onBlockLeave()"
                    >
                      <!-- Toolbar UI -->
                      <template v-if="block.block_id === hoveredBlockId && hoverSource === 'left'">
                        <!-- Header Tag (Top Left) -->
                        <div
                          class="absolute -top-7 left-0 bg-blue-600 text-white text-xs px-2 py-1 rounded-sm shadow-sm z-50 whitespace-nowrap"
                        >
                          {{ block.block_label || 'Block' }}
                        </div>

                        <!-- Action Bar (Bottom Center) -->
                        <div
                          class="absolute left-1/2 -bottom-10 -translate-x-1/2 flex items-center gap-1 bg-white shadow-lg rounded-full px-3 py-1.5 z-50 border border-gray-100"
                          @click.stop
                        >
                          <Tooltip>
                            <TooltipTrigger as-child>
                              <Button
                                variant="ghost"
                                size="icon"
                                class="!w-7 !h-7 rounded-full"
                                @click.stop="emit('copy-block', block)"
                              >
                                <Copy :size="18" />
                              </Button>
                            </TooltipTrigger>
                            <TooltipContent>
                              <p>复制</p>
                            </TooltipContent>
                          </Tooltip>
                          <div class="w-px h-4 bg-gray-200 mx-1"></div>
                          <Tooltip>
                            <TooltipTrigger as-child>
                              <Button
                                variant="ghost"
                                size="icon"
                                class="!w-7 !h-7 rounded-full"
                                @click.stop="emit('favorite-block', block)"
                              >
                                <Star :size="18" />
                              </Button>
                            </TooltipTrigger>
                            <TooltipContent>
                              <p>收藏</p>
                            </TooltipContent>
                          </Tooltip>
                          <div class="w-px h-4 bg-gray-200 mx-1"></div>
                          <Tooltip>
                            <TooltipTrigger as-child>
                              <Button
                                variant="ghost"
                                size="icon"
                                class="!w-7 !h-7 rounded-full"
                                @click.stop="emit('bad-parsing-block', block)"
                              >
                                <AlertCircle :size="18" />
                              </Button>
                            </TooltipTrigger>
                            <TooltipContent>
                              <p>解析效果不佳</p>
                            </TooltipContent>
                          </Tooltip>
                        </div>
                      </template>
                    </div>
                  </div>
                </div>
              </template>
            </Scroller>
          </Viewport>
        </DocumentContent>
      </EmbedPDF>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, watch, ref } from 'vue';
import { usePdfiumEngine } from '@embedpdf/engines/vue';
import { EmbedPDF } from '@embedpdf/core/vue';
import { createPluginRegistration, PluginRegistry } from '@embedpdf/core';
import {
  DocumentManagerPluginPackage,
  DocumentContent,
} from '@embedpdf/plugin-document-manager/vue';
import { ViewportPluginPackage, Viewport } from '@embedpdf/plugin-viewport/vue';
import { ScrollPluginPackage, Scroller } from '@embedpdf/plugin-scroll/vue';
import { RenderPluginPackage, RenderLayer } from '@embedpdf/plugin-render/vue';
import { normalizeBBox, adaptBBox } from './utils/coordinate';
import { Copy, Star, AlertCircle } from 'lucide-vue-next';
import type { OCRBlock } from '../model';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';

const props = defineProps<{
  pdfUrl: string;
  ocrPages: OCRBlock[][];
  selectedBlockId: number | null;
  hoveredBlockId: number | null;
  hoverSource: 'left' | 'right' | null;
  provider?: string;
}>();

const emit = defineEmits<{
  (e: 'loaded', registry: PluginRegistry): void;
  (e: 'error', error: any): void;
  (e: 'overlay-click', block: OCRBlock): void;
  (e: 'block-hover', block: OCRBlock, source: 'left'): void;
  (e: 'block-leave'): void;
  (e: 'copy-block', block: OCRBlock): void;
  (e: 'favorite-block', block: OCRBlock): void;
  (e: 'bad-parsing-block', block: OCRBlock): void;
}>();

// 1. Initialize Engine
const { engine, isLoading } = usePdfiumEngine({
  wasmUrl: `${import.meta.env.BASE_URL}pdfium.wasm`,
});
const pluginRegistry = ref<PluginRegistry | null>(null);

// 2. Register Plugins
const plugins = computed(() => [
  createPluginRegistration(DocumentManagerPluginPackage, {
    initialDocuments: [
      {
        url: props.pdfUrl,
        documentId: 'main-doc',
      },
    ],
  }),
  createPluginRegistration(ViewportPluginPackage),
  createPluginRegistration(ScrollPluginPackage),
  createPluginRegistration(RenderPluginPackage),
]);

const onViewerInitialized = async (registry: PluginRegistry) => {
  pluginRegistry.value = registry;
  console.log('Viewer initialized for URL:', props.pdfUrl);

  emit('loaded', registry);
};

// Watch for PDF URL changes
// With key on EmbedPDF, we don't need to manually update config anymore,
// but let's keep a log or cleanup if needed.
watch(
  () => props.pdfUrl,
  (newUrl) => {
    console.log('PDF URL changed to:', newUrl);
  }
);

// 3. Helper for Blocks
const getBlocksForPage = (pageIndex: number): OCRBlock[] => {
  if (!props.ocrPages || !props.ocrPages[pageIndex]) return [];
  return props.ocrPages[pageIndex];
};

const getBlockStyle = (block: OCRBlock) => {
  const isSelected = block.block_id === props.selectedBlockId;
  const isHovered = block.block_id === props.hoveredBlockId;

  if (isSelected) {
    return {
      backgroundColor: 'rgba(24, 144, 255, 0.12)',
      border: '2px solid var(--td-brand-color)',
      zIndex: 50, // Elevate above other blocks
    };
  }

  if (isHovered) {
    return {
      backgroundColor: 'rgba(24, 144, 255, 0.12)',
      border: '2px solid var(--td-brand-color)',
      zIndex: 50, // Elevate above other blocks
    };
  }

  return {
    backgroundColor: 'transparent',
    border: 'none',
  };
};

const getBoxPosition = (
  bbox: number[],
  viewportWidth: number,
  viewportHeight: number,
  scale: number = 1
) => {
  // page.width/height are scaled. normalizeBBox expects raw page dimensions if bbox is raw.
  // Assuming bbox is raw PDF coordinates but from a source with higher DPI (e.g. 96 DPI).
  // Standard PDF is 72 DPI.
  const rawWidth = viewportWidth / scale;
  const rawHeight = viewportHeight / scale;

  // Use centralized coordinate adapter for MinerU / PaddleOCR
  return adaptBBox(bbox, rawWidth, rawHeight, props.provider as any);
};

// 4. Event Handlers
const onBlockClick = (block: OCRBlock) => {
  emit('overlay-click', block);
};

const onBlockHover = (block: OCRBlock) => {
  emit('block-hover', block, 'left');
};

const onBlockLeave = () => {
  emit('block-leave');
};

// 5. Expose Methods
const scrollToBlock = async (block: OCRBlock) => {
  if (!pluginRegistry.value) return;

  const scrollPlugin = pluginRegistry.value.getPlugin('scroll') as any; // Type casting might be needed if generic inference fails or exact type isn't imported
  if (scrollPlugin) {
    // block.group_id usually corresponds to page index (0-based)
    // The scroll plugin's goToPage is usually 1-based, need to verify or try both.
    // Standard PDF convention is 1-based.
    const pageIndex = block.group_id || 0;

    if (typeof scrollPlugin.scrollToPage === 'function') {
      scrollPlugin.scrollToPage({ pageNumber: pageIndex + 1 });
    } else {
      console.warn('Scroll plugin does not have scrollToPage method');
    }
  }
};

defineExpose({
  scrollToBlock,
});
</script>

<style scoped>
  /* No extra styles needed for headless mode! */
</style>
