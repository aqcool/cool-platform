<template>
  <div class="h-full flex flex-col relative">
    <div
      v-if="!ocrPages || ocrPages.length === 0"
      class="absolute inset-0 flex items-center justify-center text-gray-400 text-sm"
    >
      暂无解析详情数据
    </div>
    <div
      v-else
      class="flex-1 h-full overflow-auto [&::-webkit-scrollbar]:hidden [-ms-overflow-style:none] [scrollbar-width:none]"
      ref="containerRef"
      @scroll="onScroll"
    >
      <div class="py-3 px-4">
        <div v-for="(pageBlocks, pageIndex) in ocrPages" :key="pageIndex">
          <div v-for="block in pageBlocks" :key="block.block_id" class="mb-3 relative group">
            <!-- Editor Mode -->
            <div
              v-if="editingBlockId === block.block_id"
              class="border border-gray-200 rounded-md bg-white shadow-sm overflow-hidden"
            >
              <!-- Toolbar -->
              <div
                class="flex items-center px-2 py-1.5 border-b border-gray-100 bg-gray-50/50 gap-2 overflow-x-auto"
              >
                <div class="flex items-center bg-gray-100 rounded p-0.5 shrink-0">
                  <button
                    class="px-2 py-0.5 text-xs rounded transition-all duration-200"
                    :class="
                      editMode === 'preview'
                        ? 'bg-white text-blue-600 shadow-sm font-medium'
                        : 'text-gray-500 hover:text-gray-700'
                    "
                    @click="editMode = 'preview'"
                  >
                    预览
                  </button>
                  <button
                    class="px-2 py-0.5 text-xs rounded transition-all duration-200"
                    :class="
                      editMode === 'code'
                        ? 'bg-white text-blue-600 shadow-sm font-medium'
                        : 'text-gray-500 hover:text-gray-700'
                    "
                    @click="editMode = 'code'"
                  >
                    code
                  </button>
                </div>
                <div class="w-px h-3 bg-gray-200 mx-1 shrink-0"></div>
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-6 w-6 text-gray-500 hover:text-gray-700"
                >
                  <Undo2 :size="16" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-6 w-6 text-gray-500 hover:text-gray-700"
                >
                  <Undo2 :size="16" class="transform scale-x-[-1]" />
                </Button>
                <div class="w-px h-3 bg-gray-200 mx-1 shrink-0"></div>
                <div
                  class="flex items-center gap-1 cursor-pointer hover:bg-gray-100 px-1.5 py-0.5 rounded text-xs text-gray-600 font-medium shrink-0"
                >
                  正文
                  <ChevronDown :size="12" />
                </div>
                <div class="w-px h-3 bg-gray-200 mx-1 shrink-0"></div>
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-6 w-6 font-bold text-gray-600 hover:bg-gray-100"
                  >B</Button
                >
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-6 w-6 italic text-gray-600 hover:bg-gray-100 font-serif"
                  >I</Button
                >
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-6 w-6 line-through text-gray-600 hover:bg-gray-100"
                  >S</Button
                >
              </div>

              <!-- Textarea or Preview -->
              <div class="p-0">
                <Textarea
                  v-if="editMode === 'code'"
                  v-model="editContent"
                  placeholder="请输入内容"
                  class="border-0 shadow-none focus:ring-0 resize-none min-h-[80px]"
                  :rows="5"
                />
                <div v-else class="p-3 min-h-[80px] prose prose-sm max-w-none">
                  <MessageResponse :content="editContent" />
                </div>
              </div>

              <!-- Footer -->
              <div class="flex items-center justify-end gap-2 px-3 py-2 border-t border-gray-50">
                <Button
                  size="sm"
                  class="bg-black text-white hover:bg-gray-800 border-0"
                  @click="handleSave(block)"
                  >保存</Button
                >
                <Button
                  size="sm"
                  variant="outline"
                  class="bg-gray-100 border-0 text-gray-600 hover:bg-gray-200"
                  @click="handleCancel"
                  >取消</Button
                >
              </div>
            </div>

            <!-- Display Mode -->
            <div
              v-else
              :id="`ocr-block-${block.block_id}`"
              class="px-2 py-1 rounded transition-colors duration-200 relative"
              :class="[
                {
                  'border-2 border-solid border-blue-500 bg-blue-50':
                    selectedBlockId === block.block_id || hoveredBlockId === block.block_id,
                  'border border-solid border-transparent bg-transparent':
                    selectedBlockId !== block.block_id && hoveredBlockId !== block.block_id,
                },
              ]"
              @click="handleBlockSelect(block)"
              @mouseenter="handleBlockHover(block, 'right')"
              @mouseleave="handleBlockLeave"
            >
              {{ block.block_content }}

              <!-- Hover Toolbar -->
              <div
                v-if="hoveredBlockId === block.block_id && hoverSource === 'right'"
                class="absolute left-1/2 -bottom-9 -translate-x-1/2 flex items-center gap-1 bg-white shadow-lg rounded-full px-3 py-1.5 z-10 border border-gray-100"
                @click.stop
              >
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="h-7 w-7"
                      @click="$emit('copy-block', block)"
                    >
                      <Copy :size="16" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>复制</TooltipContent>
                </Tooltip>
                <div class="w-px h-4 bg-gray-200 mx-1"></div>
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button variant="ghost" size="icon" class="h-7 w-7" @click="handleEdit(block)">
                      <Pencil :size="16" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>编辑</TooltipContent>
                </Tooltip>
                <div class="w-px h-4 bg-gray-200 mx-1"></div>
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="h-7 w-7"
                      @click="$emit('favorite-block', block)"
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
                      @click="$emit('bad-parsing-block', block)"
                    >
                      <AlertCircle :size="16" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>解析效果不佳</TooltipContent>
                </Tooltip>
              </div>
            </div>
          </div>

          <!-- Page Divider (Bottom of Page) -->
          <div
            v-if="pageIndex < ocrPages.length - 1"
            class="flex items-center justify-center gap-4 text-gray-400 text-sm my-6 before:h-px before:bg-gray-200 before:flex-1 after:h-px after:bg-gray-200 after:flex-1"
          >
            第 {{ pageIndex + 1 }} 页
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { ChevronDown, Undo2, Copy, Pencil, Star, AlertCircle } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { Textarea } from '@/components/ui/textarea';
import { MessageResponse } from '@/components/ai-elements/message';
import type { OCRBlock } from '../model';

const props = defineProps<{
  ocrPages: OCRBlock[][];
  selectedBlockId: number | null;
  hoveredBlockId: number | null;
  hoverSource: 'left' | 'right' | null;
}>();

const emit = defineEmits<{
  (e: 'update:selectedBlockId', id: number | null): void;
  (e: 'update:hoveredBlockId', id: number | null): void;
  (e: 'update:hoverSource', source: 'left' | 'right' | null): void;
  (e: 'scroll', event: Event): void;
  (e: 'save', blockId: number, content: string): void;
  (e: 'select', block: OCRBlock): void;
  (e: 'copy-block', block: OCRBlock): void;
  (e: 'favorite-block', block: OCRBlock): void;
  (e: 'bad-parsing-block', block: OCRBlock): void;
  (e: 'block-hover', block: OCRBlock, source: 'left' | 'right'): void;
  (e: 'block-leave'): void;
}>();

const containerRef = ref<HTMLElement | null>(null);
const editingBlockId = ref<number | null>(null);
const editContent = ref('');
const editMode = ref<'preview' | 'code'>('preview');

const onScroll = (e: Event) => {
  emit('scroll', e);
};

const handleBlockSelect = (block: OCRBlock) => {
  emit('update:selectedBlockId', block.block_id);
  emit('select', block);
};

const handleBlockHover = (block: OCRBlock, source: 'left' | 'right') => {
  emit('update:hoveredBlockId', block.block_id);
  emit('update:hoverSource', source);
  emit('block-hover', block, source);
};

const handleBlockLeave = () => {
  emit('update:hoveredBlockId', null);
  emit('update:hoverSource', null);
  emit('block-leave');
};

const handleEdit = (block: OCRBlock) => {
  editingBlockId.value = block.block_id;
  editContent.value = block.block_content;
  editMode.value = 'preview';
};

const handleSave = (block: OCRBlock) => {
  emit('save', block.block_id, editContent.value);
  editingBlockId.value = null;
};

const handleCancel = () => {
  editingBlockId.value = null;
  editContent.value = '';
};

defineExpose({
  containerRef,
});
</script>
