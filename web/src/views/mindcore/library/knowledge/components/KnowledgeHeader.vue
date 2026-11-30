<template>
  <div class="px-6 py-4 border-b border-gray-100 shrink-0 bg-white z-10">
    <div class="flex items-center justify-between gap-4">
      <div class="flex items-center gap-3">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="rounded-full hover:bg-gray-100 text-gray-500 hover:text-gray-700"
              @click="$emit('back')"
            >
              <ArrowLeft :size="16" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>返回</TooltipContent>
        </Tooltip>

        <div class="flex items-center gap-2">
          <div class="text-lg font-bold text-gray-800 tracking-tight">
            {{ kbInfo?.name || '知识库' }}
          </div>
          <Badge
            v-if="knowledgeBaseType === 'faq'"
            variant="outline"
            class="px-2 font-medium bg-amber-50 text-amber-700 border-amber-200"
          >
            问答
          </Badge>
          <Badge v-else variant="default" class="px-2 font-medium"> 文档 </Badge>
        </div>

        <div class="h-6 w-px bg-gray-200 mx-3"></div>

        <!-- Actions Group -->
        <div class="flex items-center gap-2">
          <template v-if="knowledgeBaseType === 'faq'">
            <Tooltip>
              <TooltipTrigger as-child>
                <Button
                  variant="default"
                  size="icon"
                  class="rounded-full"
                  @click="$emit('add-faq')"
                >
                  <Plus :size="16" />
                </Button>
              </TooltipTrigger>
              <TooltipContent>添加条目</TooltipContent>
            </Tooltip>
            <Tooltip>
              <TooltipTrigger as-child>
                <Button
                  variant="destructive"
                  size="icon"
                  class="rounded-full"
                  :disabled="batchDeleteDisabled"
                  @click="$emit('batch-delete-faq')"
                >
                  <Trash2 :size="16" />
                </Button>
              </TooltipTrigger>
              <TooltipContent>批量删除</TooltipContent>
            </Tooltip>
          </template>
          <template v-else>
            <!-- Primary Actions -->
            <Tooltip>
              <TooltipTrigger as-child>
                <Button
                  variant="default"
                  size="icon"
                  class="rounded-full shadow-sm hover:shadow-md transition-shadow"
                  @click="$emit('add')"
                >
                  <Plus :size="16" />
                </Button>
              </TooltipTrigger>
              <TooltipContent>添加知识</TooltipContent>
            </Tooltip>

            <!-- Secondary Actions Group -->
            <div
              class="flex items-center bg-gray-50 rounded-full p-0.5 border border-gray-100 shadow-sm"
            >
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="rounded-full hover:bg-white hover:text-primary transition-all"
                    @click="$emit('upload')"
                  >
                    <Upload :size="16" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>上传文件</TooltipContent>
              </Tooltip>
              <div class="w-px h-4 bg-gray-200 mx-0.5"></div>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="rounded-full hover:bg-white hover:text-primary transition-all"
                    @click="$emit('import')"
                  >
                    <FolderOpen :size="16" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>导入预解析数据</TooltipContent>
              </Tooltip>
            </div>

            <!-- Advanced Actions -->
            <div class="flex items-center gap-1 ml-2">
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="outline"
                    size="icon"
                    class="rounded-full border-gray-200 text-gray-500 hover:border-primary hover:text-primary hover:bg-primary-50 transition-colors"
                    @click="$emit('graph')"
                  >
                    <Share2 :size="16" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>知识图谱</TooltipContent>
              </Tooltip>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="outline"
                    size="icon"
                    class="rounded-full border-gray-200 text-gray-500 hover:border-primary hover:text-primary hover:bg-primary-50 transition-colors"
                    @click="$emit('parse')"
                  >
                    <Zap :size="16" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>解析</TooltipContent>
              </Tooltip>

              <div class="w-px h-4 bg-gray-200 mx-1"></div>

              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="rounded-full text-gray-400 hover:text-red-500 hover:bg-red-50 disabled:bg-transparent disabled:text-gray-300 transition-colors"
                    :disabled="batchDeleteDisabled"
                    @click="$emit('batchDelete')"
                  >
                    <Trash2 :size="16" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>批量删除</TooltipContent>
              </Tooltip>
            </div>
          </template>
        </div>
      </div>

      <!-- Search -->
      <div class="flex items-center gap-3">
        <!-- Search Input -->
        <div class="relative w-64">
          <Search :size="16" class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
          <Input
            :model-value="searchKeyword"
            :placeholder="knowledgeBaseType === 'faq' ? '搜索问题...' : '搜索标题...'"
            class="pl-9 pr-8 rounded-full bg-gray-50 border-transparent hover:bg-white hover:border-gray-200 focus:bg-white focus:border-primary"
            @update:model-value="handleSearchKeywordChange"
            @keyup.enter="$emit('search')"
          />
          <button
            v-if="searchKeyword"
            class="absolute right-2.5 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600 transition-colors"
            @click="$emit('update:search-keyword', '')"
          >
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <line x1="18" y1="6" x2="6" y2="18" />
              <line x1="6" y1="6" x2="18" y2="18" />
            </svg>
          </button>
        </div>

        <!-- Type Select -->
        <div v-if="knowledgeBaseType !== 'faq'" class="w-32">
          <Select :model-value="searchType" @update:model-value="handleSearchTypeChange">
            <SelectTrigger
              class="rounded-full bg-gray-50 border-transparent hover:bg-white hover:border-gray-200 data-[state=open]:bg-white data-[state=open]:border-primary"
            >
              <SelectValue placeholder="类型" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="file">文件</SelectItem>
              <SelectItem value="url">网址</SelectItem>
              <SelectItem value="text">文本</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { Plus, Upload, Trash2, Search, ArrowLeft, FolderOpen, Share2, Zap } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

defineProps<{
  kbInfo: any;
  knowledgeBaseType: string;
  batchDeleteDisabled: boolean;
  searchKeyword: string;
  searchType?: string;
}>();

const emit = defineEmits<{
  (e: 'back'): void;
  (e: 'add'): void;
  (e: 'add-faq'): void;
  (e: 'upload'): void;
  (e: 'import'): void;
  (e: 'graph'): void;
  (e: 'parse'): void;
  (e: 'batchDelete'): void;
  (e: 'batch-delete-faq'): void;
  (e: 'search'): void;
  (e: 'update:search-keyword', value: string): void;
  (e: 'update:search-type', value: string | undefined): void;
}>();

function handleSearchKeywordChange(value: string | number) {
  emit('update:search-keyword', String(value));
}

function handleSearchTypeChange(value: unknown) {
  emit('update:search-type', value as string | undefined);
  emit('search');
}
</script>
