<template>
  <div class="absolute inset-0 pointer-events-none z-10 overflow-hidden">
    <div
      v-for="block in blocks"
      :key="block.block_id"
      class="absolute transition-all duration-200 cursor-pointer pointer-events-auto"
      :class="[
        {
          'border-2 border-solid border-[var(--td-brand-color)] bg-[rgba(24,144,255,0.12)] z-50':
            selectedBlockId === block.block_id || hoveredBlockId === block.block_id,
          'border border-transparent bg-transparent':
            selectedBlockId !== block.block_id && hoveredBlockId !== block.block_id,
        },
      ]"
      :style="getStyle(block)"
      @click.stop="$emit('click', block)"
      @mouseenter="$emit('hover', block)"
      @mouseleave="$emit('leave', block)"
    >
      <!-- Toolbar UI -->
      <template v-if="block.block_id === hoveredBlockId">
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
                class="h-7 w-7"
                @click.stop="$emit('copy-block', block)"
              >
                <Copy :size="16" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>复制</TooltipContent>
          </Tooltip>
          <div class="w-px h-4 bg-gray-200 mx-1"></div>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="icon"
                class="h-7 w-7"
                @click.stop="$emit('favorite-block', block)"
              >
                <Star :size="16" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>收藏</TooltipContent>
          </Tooltip>
          <div class="w-px h-4 bg-gray-200 mx-1"></div>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="icon"
                class="h-7 w-7"
                @click.stop="$emit('bad-parsing-block', block)"
              >
                <AlertCircle :size="16" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>解析效果不佳</TooltipContent>
          </Tooltip>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Copy, Star, AlertCircle } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import type { OCRBlock } from '../../model';
import { adaptBBox } from './utils/coordinate';

const props = defineProps<{
  blocks: OCRBlock[];
  pageWidth: number;
  pageHeight: number;
  selectedBlockId: number | null;
  hoveredBlockId: number | null;
  backend?: 'mineru' | 'paddle' | 'general';
}>();

const emit = defineEmits<{
  (e: 'click', block: OCRBlock): void;
  (e: 'hover', block: OCRBlock): void;
  (e: 'leave', block: OCRBlock): void;
  (e: 'copy-block', block: OCRBlock): void;
  (e: 'favorite-block', block: OCRBlock): void;
  (e: 'bad-parsing-block', block: OCRBlock): void;
}>();

const getStyle = (block: OCRBlock) => {
  return adaptBBox(block.block_bbox, props.pageWidth, props.pageHeight, props.backend);
};
</script>

<style scoped>
  /* Ensure overlay doesn't block interactions with underlying content if no block is hovered */
  /* But we set pointer-events-none on container and pointer-events-auto on blocks */
</style>
