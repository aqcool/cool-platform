<template>
  <ScrollArea class="flex-1 px-3 pb-2">
    <div class="space-y-0.5">
      <div
        v-for="item in sessions"
        :key="item.id"
        :class="[
          'group relative px-3 h-10 rounded-lg mb-1 flex items-center cursor-pointer transition-all duration-200 border',
          String(currentSessionId) === String(item.id)
            ? 'bg-white dark:bg-gray-800 text-gray-900 dark:text-white shadow-sm border-gray-100 dark:border-gray-700 font-medium'
            : 'text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800 hover:text-gray-900 dark:hover:text-gray-200 border-transparent',
        ]"
        @click="handleSessionClick(item)"
      >
        <!-- 选中态左侧指示条 -->
        <div
          v-if="String(currentSessionId) === String(item.id)"
          class="absolute left-0 top-1/2 -translate-y-1/2 w-1 h-5 bg-primary rounded-r-full"
        ></div>

        <div class="flex items-center justify-between w-full overflow-hidden pl-1 h-full">
          <!-- 左侧内容：单行布局 -->
          <div class="flex-1 min-w-0 mr-1 flex items-center h-full gap-2">
            <MessageSquare
              class="w-4 h-4 flex-shrink-0 transition-colors"
              :class="
                String(currentSessionId) === String(item.id)
                  ? 'text-primary'
                  : 'text-gray-400 group-hover:text-gray-600'
              "
            />
            <div class="flex-1 min-w-0 flex flex-col justify-center gap-0.5">
              <span
                class="text-sm truncate block leading-tight"
                :class="[
                  String(currentSessionId) === String(item.id)
                    ? 'text-gray-900 dark:text-white'
                    : '',
                ]"
              >
                {{ item.title || '无标题会话' }}
              </span>
            </div>
          </div>

          <!-- 右侧信息：时间与操作按钮互斥显示 -->
          <div class="flex-shrink-0 flex items-center h-full pl-2">
            <!-- 默认显示时间 -->
            <span
              class="text-[10px] text-gray-300 dark:text-gray-600 group-hover:hidden transition-opacity duration-200 whitespace-nowrap"
              :class="[
                String(currentSessionId) === String(item.id) ? '!text-gray-400' : '',
                activeDropdownId === String(item.id) ? '!hidden' : '',
              ]"
            >
              {{ formatToDateTime(item.updatedAt, 'MM-dd') }}
            </span>

            <!-- 悬停/选中/Dropdown展开时显示更多操作 -->
            <div
              class="flex items-center justify-center transition-all duration-200 transform"
              :class="[
                activeDropdownId === String(item.id)
                  ? 'flex opacity-100'
                  : 'hidden group-hover:flex',
              ]"
              @click.stop
            >
              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <div
                    class="p-1 rounded-md hover:bg-gray-200 dark:hover:bg-gray-600 cursor-pointer transition-colors"
                    :class="
                      activeDropdownId === String(item.id)
                        ? 'bg-gray-200 dark:bg-gray-600 text-gray-700'
                        : 'text-gray-400 hover:text-gray-700'
                    "
                    @click="activeDropdownId = String(item.id)"
                  >
                    <Ellipsis class="w-4 h-4" />
                  </div>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="w-48 z-50">
                  <DropdownMenuItem @click="handleDropdownSelect('rename', item)">
                    <Pencil class="w-4 h-4 mr-2" />重命名
                  </DropdownMenuItem>
                  <DropdownMenuItem @click="handleDropdownSelect('pin', item)">
                    <Pin class="w-4 h-4 mr-2" />置顶此对话
                  </DropdownMenuItem>
                  <DropdownMenuItem @click="handleDropdownSelect('share', item)">
                    <Share2 class="w-4 h-4 mr-2" />分享此对话
                  </DropdownMenuItem>
                  <DropdownMenuItem @click="handleDropdownSelect('batch', item)">
                    <Layers class="w-4 h-4 mr-2" />批量管理
                  </DropdownMenuItem>
                  <DropdownMenuItem @click="handleDropdownSelect('move', item)">
                    <FolderOpen class="w-4 h-4 mr-2" />移动到分组
                  </DropdownMenuItem>
                  <DropdownMenuItem @click="handleDropdownSelect('export', item)">
                    <Download class="w-4 h-4 mr-2" />导出会话
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    class="text-red-600 focus:text-red-600"
                    @click="handleDropdownSelect('delete', item)"
                  >
                    <Trash2 class="w-4 h-4 mr-2" />删除此对话
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ScrollArea>
</template>

<script setup lang="ts">
import {
  Download,
  Ellipsis,
  FolderOpen,
  Layers,
  MessageSquare,
  Pencil,
  Pin,
  Share2,
  Trash2,
} from 'lucide-vue-next';

import { ref } from 'vue';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { formatToDateTime } from '@/utils/date';
import { toast } from 'vue-sonner';

interface Session {
  id: string | number;
  title: string;
  updatedAt: string;
}

const props = defineProps<{
  sessions: Session[];
  currentSessionId: string | number;
}>();

const emit = defineEmits<{
  'session-click': [item: Session];
  'delete-session': [item: Session];
}>();

const activeDropdownId = ref('');

function handleSessionClick(item: Session) {
  emit('session-click', item);
}

function handleDropdownSelect(key: string, item: Session) {
  activeDropdownId.value = '';
  switch (key) {
    case 'delete':
      emit('delete-session', item);
      break;
    case 'rename':
    case 'pin':
    case 'share':
    case 'batch':
    case 'move':
    case 'export':
      toast.info('功能开发中');
      break;
  }
}
</script>
