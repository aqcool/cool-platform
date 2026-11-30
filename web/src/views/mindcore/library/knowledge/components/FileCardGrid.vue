<template>
  <div class="flex-1 overflow-y-auto p-6 scroll-smooth bg-gray-50/30">
    <div v-if="dataList.length > 0">
      <div
        class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-4 2xl:grid-cols-5 gap-4"
      >
        <div
          v-for="item in dataList"
          :key="item.id"
          class="group rounded-xl shadow-sm hover:shadow-lg hover:-translate-y-1 transition-all duration-300 h-full flex flex-col border border-gray-100 bg-white cursor-pointer"
          @click="$emit('click', item)"
        >
          <!-- Card Header -->
          <div class="p-3 border-b border-gray-50">
            <div class="flex items-start justify-between gap-3 mb-2">
              <div
                class="flex items-center justify-center w-10 h-10 rounded-lg bg-gray-50 shrink-0"
              >
                <img :src="getFileIcon(item.fileType || item.type)" class="w-6 h-6" />
              </div>
              <div class="flex-1 min-w-0 pt-1">
                <div class="font-bold text-gray-800 truncate leading-tight" :title="item.title">
                  {{ item.title }}
                </div>
                <div class="text-xs text-gray-400 mt-1">
                  {{ formatToDateTime(item.processedAt).split(' ')[0] }}
                </div>
              </div>
              <Checkbox
                :checked="checkedIds.includes(item.id)"
                @update:checked="(val) => $emit('check', val, item.id)"
                @click.stop
                class="transition-opacity duration-200 shrink-0"
                :class="{
                  'opacity-0 group-hover:opacity-100': !checkedIds.includes(item.id),
                }"
              />
            </div>
          </div>

          <!-- Card Body -->
          <div class="flex flex-col gap-3 flex-1 p-3">
            <!-- Tags Row -->
            <div class="flex flex-wrap gap-1.5">
              <Badge
                variant="secondary"
                class="px-1.5 h-5 text-[10px] bg-blue-50 text-blue-700 hover:bg-blue-100"
              >
                {{ typeLabelMap[item.type] || item.type }}
              </Badge>
              <Tooltip v-if="item.parseStatus === 'failed' && item.errorMessage">
                <TooltipTrigger as-child>
                  <Badge
                    :class="getStatusBadgeClass(item.parseStatus)"
                    class="px-1.5 h-5 text-[10px]"
                  >
                    {{ getStatusLabel(item.parseStatus) }}
                  </Badge>
                </TooltipTrigger>
                <TooltipContent>{{ item.errorMessage }}</TooltipContent>
              </Tooltip>
              <Badge
                v-else
                :class="getStatusBadgeClass(item.parseStatus)"
                class="px-1.5 h-5 text-[10px]"
              >
                {{ getStatusLabel(item.parseStatus) }}
              </Badge>
              <Badge
                v-if="item.fileSize"
                variant="outline"
                class="px-1.5 h-5 text-[10px] text-gray-500"
              >
                {{ formatFileSize(item.fileSize) }}
              </Badge>
            </div>

            <!-- Desc -->
            <div class="text-gray-500 text-xs line-clamp-2 h-8 leading-relaxed">
              {{ item.description || '暂无描述' }}
            </div>

            <!-- Footer Actions -->
            <div class="mt-auto pt-3 border-t border-gray-50 flex items-center justify-between">
              <!-- Tag Display/Add -->
              <div class="flex-1 mr-2 overflow-hidden" @click.stop>
                <template v-if="getKnowledgeTag(item)">
                  <div
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-medium max-w-full truncate cursor-pointer"
                    :style="getKnowledgeTagStyle(item)"
                    @mouseenter="hoveredTagItemId = item.id"
                    @mouseleave="hoveredTagItemId = ''"
                  >
                    <span class="truncate">{{ getKnowledgeTag(item)?.name }}</span>
                    <button
                      v-if="hoveredTagItemId === item.id"
                      class="ml-1 hover:opacity-70"
                      @click.stop="$emit('clearItemTag', item)"
                    >
                      <X class="w-3 h-3" />
                    </button>
                  </div>
                </template>
                <template v-else>
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <div
                        class="text-xs text-gray-400 hover:text-primary cursor-pointer flex items-center transition-colors"
                      >
                        <Plus class="w-3 h-3 mr-1" />标签
                      </div>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent>
                      <DropdownMenuItem
                        v-for="tag in tagList"
                        :key="tag.id"
                        @click="$emit('tagDropdownSelect', tag.id, item)"
                      >
                        {{ tag.name }}
                      </DropdownMenuItem>
                      <DropdownMenuSeparator v-if="tagList.length > 0" />
                      <DropdownMenuItem @click="$emit('tagDropdownSelect', 'create_new_tag', item)">
                        <Plus class="w-4 h-4 mr-2" />新建标签
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </template>
              </div>

              <!-- Action Buttons -->
              <div
                class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity duration-200"
              >
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="h-7 w-7 text-gray-400 hover:text-primary"
                      @click.stop="$emit('edit', item)"
                    >
                      <Edit2 class="w-4 h-4" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>编辑</TooltipContent>
                </Tooltip>
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="h-7 w-7 text-gray-400 hover:text-destructive"
                      @click.stop="$emit('delete', item)"
                    >
                      <Trash2 class="w-4 h-4" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>删除</TooltipContent>
                </Tooltip>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
    <div v-else class="py-20 flex flex-col items-center justify-center text-gray-400">
      <Inbox class="w-16 h-16 mb-4 opacity-50" />
      <p class="text-sm">暂无数据</p>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue';
import { Badge } from '@/components/ui/badge';
import { Checkbox } from '@/components/ui/checkbox';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Plus, X, Edit2, Trash2, Inbox } from 'lucide-vue-next';
import { formatToDateTime } from '@/utils/date';
import excelSvg from '@/assets/svg/file/microsoft-excel.svg';
import wordSvg from '@/assets/svg/file/microsoft-word.svg';
import pptSvg from '@/assets/svg/file/microsoft-powerpoint.svg';
import defaultFileSvg from '@/assets/svg/file/microsoft-office.svg';
import pdfSvg from '@/assets/svg/file/pdf.svg';
import txtSvg from '@/assets/svg/file/txt.svg';
import imageSvg from '@/assets/svg/file/jpeg.svg';
import markdownSvg from '@/assets/svg/file/md.svg';
import type { KnowledgeItem } from '../model';
import type { KnowledgeTag } from './composables/useKnowledgeTags';

const props = defineProps<{
  dataList: KnowledgeItem[];
  checkedIds: string[];
  tagList: KnowledgeTag[];
  tagMap: Record<string, KnowledgeTag>;
}>();

defineEmits<{
  (e: 'click', item: KnowledgeItem): void;
  (e: 'check', checked: boolean, id: string): void;
  (e: 'edit', item: KnowledgeItem): void;
  (e: 'delete', item: KnowledgeItem): void;
  (e: 'clearItemTag', item: KnowledgeItem): void;
  (e: 'tagDropdownSelect', key: string, item: KnowledgeItem): void;
}>();

const hoveredTagItemId = ref<string>('');

const typeLabelMap: Record<string, string> = {
  file: '文件',
  url: '网址',
  text: '文本',
};

function getFileIcon(type: string) {
  const t = type?.toLowerCase() || '';
  if (t.includes('pdf')) return pdfSvg;
  if (t.includes('txt') || t.includes('text/plain')) return txtSvg;
  if (t.includes('markdown') || t.endsWith('.md')) return markdownSvg;
  if (t.startsWith('image/') || t.includes('jpg') || t.includes('jpeg') || t.includes('png')) {
    return imageSvg;
  }
  if (t.includes('excel') || t.includes('xls')) return excelSvg;
  if (t.includes('word') || t.includes('doc')) return wordSvg;
  if (t.includes('ppt') || t.includes('powerpoint')) return pptSvg;
  return defaultFileSvg;
}

function formatFileSize(size: number) {
  if (!size) return '0 B';
  if (size < 1024) return size + ' B';
  if (size < 1024 * 1024) return (size / 1024).toFixed(2) + ' KB';
  return (size / (1024 * 1024)).toFixed(2) + ' MB';
}

function getStatusBadgeClass(status: string) {
  switch (status) {
    case 'completed':
      return 'bg-green-50 text-green-700 hover:bg-green-100';
    case 'processing':
      return 'bg-blue-50 text-blue-700 hover:bg-blue-100';
    case 'failed':
      return 'bg-red-50 text-red-700 hover:bg-red-100';
    case 'pending':
      return 'bg-amber-50 text-amber-700 hover:bg-amber-100';
    default:
      return 'bg-gray-50 text-gray-700 hover:bg-gray-100';
  }
}

function getStatusLabel(status: string) {
  switch (status) {
    case 'completed':
      return '解析完成';
    case 'processing':
      return '解析中';
    case 'failed':
      return '解析失败';
    case 'pending':
      return '待解析';
    default:
      return '未知状态';
  }
}

function getKnowledgeTag(item: KnowledgeItem) {
  const tagID = item.tagId || item.tagIds?.[0] || '';
  if (!tagID) return null;
  return props.tagMap[tagID] || null;
}

function getKnowledgeTagStyle(item: KnowledgeItem) {
  const tag = getKnowledgeTag(item);
  if (!tag || !tag.color) return {};
  return {
    backgroundColor: tag.color,
    color: '#fff',
    borderColor: tag.color,
  };
}
</script>
