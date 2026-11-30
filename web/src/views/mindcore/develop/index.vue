<template>
  <div class="h-full min-h-0 overflow-hidden flex flex-col bg-gray-50/50">
    <!-- Header -->
    <div class="bg-white px-6 py-4">
      <div class="flex items-center justify-between">
        <!-- Left: Breadcrumb + Title -->
        <div class="flex items-center gap-2">
          <h1 class="text-xl font-semibold text-gray-900">项目开发</h1>
          <Breadcrumb :items="breadcrumbItems" @navigate="handleBreadcrumbNavigate" />
        </div>

        <!-- Right: Filters + Search + Actions -->
        <div class="flex items-center gap-3">
          <!-- Type Filter -->
          <div class="flex items-center gap-2">
            <span class="text-sm text-gray-500 whitespace-nowrap">类型</span>
            <Select v-model="selectedType" @update:model-value="handleFilterChange">
              <SelectTrigger class="w-24 h-9 bg-white">
                <SelectValue placeholder="全部" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部</SelectItem>
                <SelectItem value="app">应用</SelectItem>
                <SelectItem value="agent">智能体</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <!-- Status Filter -->
          <div class="flex items-center gap-2">
            <span class="text-sm text-gray-500 whitespace-nowrap">状态</span>
            <Select v-model="selectedStatus" @update:model-value="handleFilterChange">
              <SelectTrigger class="w-24 h-9 bg-white">
                <SelectValue placeholder="全部" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部</SelectItem>
                <SelectItem value="1">草稿</SelectItem>
                <SelectItem value="2">已发布</SelectItem>
                <SelectItem value="3">已下线</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <!-- Clear Filter Button -->
          <Button v-if="hasActiveFilters" variant="ghost" size="sm" class="text-purple-600 h-9" @click="handleClearFilter">
            清空
          </Button>

          <div class="w-px h-5 bg-gray-200" />

          <SearchBar v-model="searchName" placeholder="搜索..." class="w-50" @search="handleSearch" />
          <Button v-if="currentFolderId === 0" variant="outline" class="gap-2 h-9" @click="openFolderDialog">
            <Plus class="h-4 w-4" />
            目录
          </Button>
          <Button v-else variant="outline" class="gap-2 h-9" @click="openFolderDialog">
            <Plus class="h-4 w-4" />
            子目录
          </Button>

          <Button class="gap-2 h-9 bg-gray-900 hover:bg-gray-800" @click="openCreateDialog">
            <Plus class="h-4 w-4" />
            项目
          </Button>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="flex-1 overflow-hidden p-6">
      <div class="h-full flex flex-col">
        <!-- Content Area -->
        <div class="flex-1 overflow-auto">
          <!-- Loading -->
          <div v-if="loading" class="flex items-center justify-center h-64">
            <Spinner class="h-8 w-8" />
          </div>

          <!-- Cards Grid -->
          <div v-else-if="displayItems.length > 0"
            class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
            <div v-for="item in displayItems" :key="`${item.type}-${item.id}`">
              <Card
                class="group rounded-xl! border border-gray-200 hover:border-blue-300 hover:shadow-md transition-all duration-200 cursor-pointer h-full flex flex-col"
                @click="handleCardClick(item)">
                <CardHeader class="pb-2 pt-4 px-4">
                  <div class="flex items-start justify-between gap-2">
                    <div class="flex items-center gap-3 min-w-0">
                      <div class="flex items-center justify-center w-10 h-10 rounded-xl shrink-0 overflow-hidden"
                        :class="getItemConfig(item.type).bgColor">
                        <img v-if="item.icon_uri" :src="item.icon_uri" :alt="item.name"
                          class="w-full h-full object-cover" />
                        <component v-else :is="getItemConfig(item.type).icon"
                          :class="['h-5 w-5', getItemConfig(item.type).textColor]" />
                      </div>
                      <div class="min-w-0">
                        <CardTitle class="text-[15px] font-semibold truncate" :title="item.name">
                          {{ item.name }}
                        </CardTitle>
                        <p class="text-xs text-gray-400 mt-0.5">{{ formatTime(item.updated_at) }}</p>
                      </div>
                    </div>
                    <div class="flex items-center gap-2 shrink-0">
                      <Badge v-if="item.type !== 'folder'"
                        :class="statusMap[item.status]?.color || 'bg-gray-100 text-gray-600'"
                        class="text-xs px-2 py-0.5">
                        {{ statusMap[item.status]?.label || '未知' }}
                      </Badge>
                      <Badge v-else class="text-xs px-2 py-0.5 bg-amber-100 text-amber-700">
                        文件夹
                      </Badge>
                      <!-- Action Menu -->
                      <DropdownMenu @click.stop>
                        <DropdownMenuTrigger as-child>
                          <button
                            class="flex items-center justify-center w-6 h-6 rounded hover:bg-gray-100 transition-colors opacity-0 group-hover:opacity-100"
                            @click.stop>
                            <MoreVertical class="h-4 w-4 text-gray-500" />
                          </button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" class="w-40">
                          <DropdownMenuItem
                            v-if="item.type !== 'folder'"
                            class="cursor-pointer"
                            @click="handleRunItem(item)"
                          >
                            <MessageCircle class="h-4 w-4 mr-2" />
                            运行
                          </DropdownMenuItem>
                          <DropdownMenuItem class="cursor-pointer" @click="openRenameDialog(item)">
                            <Pencil class="h-4 w-4 mr-2" />
                            重命名
                          </DropdownMenuItem>
                          <DropdownMenuItem class="cursor-pointer text-red-600" @click="openDeleteDialog(item)">
                            <Trash2 class="h-4 w-4 mr-2" />
                            删除
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </div>
                  </div>
                </CardHeader>
                <CardContent class="flex-1 flex flex-col px-4 pb-4 pt-0 gap-2">
                  <p v-if="item.description" class="text-sm text-gray-500 line-clamp-2 leading-relaxed group-hover:hidden">
                    {{ item.description }}
                  </p>
                  <p v-else class="text-sm text-gray-400 group-hover:hidden">暂无描述</p>
                  <div v-if="item.type !== 'folder'" class="hidden group-hover:flex items-center justify-center py-1">
                    <Button size="sm" variant="outline" class="w-full text-purple-600 border-purple-200 hover:bg-purple-50 hover:text-purple-700" @click.stop="handleRunItem(item)">
                      运行
                    </Button>
                  </div>
                </CardContent>
              </Card>
            </div>
          </div>

          <!-- Empty State -->
          <EmptyState v-else :icon="FolderOpen" message="当前筛选状态下未能找到相关结果" action-label="清空筛选"
            @action="handleClearFilter" />
        </div>

        <!-- Pagination -->
        <div class="mt-4 flex items-center justify-between">
          <span class="text-sm text-gray-500">共 {{ pagination.total }} 条</span>
          <Select v-model="pagination.pageSize" @update:model-value="handlePageSizeChange">
            <SelectTrigger class="w-30 h-8">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="10">10 条/页</SelectItem>
              <SelectItem :value="20">20 条/页</SelectItem>
              <SelectItem :value="50">50 条/页</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
    </div>

    <!-- Create Folder Dialog -->
    <Dialog v-model:open="isFolderDialogOpen">
      <DialogContent class="sm:max-w-120">
        <DialogHeader>
          <DialogTitle>{{ currentFolderId === 0 ? '新建目录' : '新建子目录' }}</DialogTitle>
        </DialogHeader>

        <div class="space-y-4 py-2">
          <!-- Current Location -->
          <div class="space-y-2">
            <Label>当前位置</Label>
            <div class="flex items-center gap-2 px-3 py-2 bg-gray-50 rounded-lg text-sm text-gray-600">
              <FolderOpen class="h-4 w-4 text-amber-500" />
              <span>{{ currentFolderName || '根目录' }}</span>
            </div>
          </div>

          <!-- Name Input -->
          <div class="space-y-2">
            <Label for="folder-name">目录名称 <span class="text-red-500">*</span></Label>
            <Input id="folder-name" v-model="folderForm.name" placeholder="输入目录名称" class="h-10"
              @keyup.enter="handleCreateFolder" />
          </div>

          <!-- Description Input -->
          <div class="space-y-2">
            <Label for="folder-desc">描述</Label>
            <Input id="folder-desc" v-model="folderForm.description" placeholder="输入描述（可选）" class="h-10" />
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" @click="isFolderDialogOpen = false">取消</Button>
          <Button :disabled="!folderForm.name.trim() || isCreatingFolder" @click="handleCreateFolder">
            <Spinner v-if="isCreatingFolder" class="h-4 w-4 mr-1" />
            创建
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Create Dialog -->
    <Dialog v-model:open="isCreateDialogOpen">
      <DialogContent class="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>创建</DialogTitle>
        </DialogHeader>

        <div class="grid grid-cols-2 gap-4 py-2">
          <!-- 创建智能体卡片 -->
          <div
            class="group cursor-pointer rounded-2xl border border-gray-200 p-5 transition-all hover:border-purple-300 hover:shadow-md bg-white"
            @click="handleCreateType('agent')"
          >
            <!-- 图片区域 -->
            <div class="aspect-4/3 rounded-xl bg-linear-to-br from-purple-50/80 to-blue-50/80 mb-4 flex items-center justify-center overflow-hidden relative">
              <div class="absolute inset-0 flex flex-col items-center justify-center gap-2 p-3">
                <div class="flex items-start gap-1.5 w-full max-w-40">
                  <div class="bg-white rounded-lg px-2 py-1.5 shadow-sm text-[10px] text-gray-400">你好，介绍一下自己</div>
                  <div class="w-6 h-6 rounded-full bg-purple-200 flex items-center justify-center">
                    <Bot class="h-3 w-3 text-purple-600" />
                  </div>
                </div>
                <div class="bg-white rounded-lg px-3 py-2 shadow-sm w-full max-w-30">
                  <div class="h-1.5 bg-gray-100 rounded w-full mb-1.5"></div>
                  <div class="h-1.5 bg-gray-100 rounded w-3/4"></div>
                </div>
                <div class="flex items-center gap-1.5 self-start ml-3">
                  <div class="w-6 h-6 rounded-full bg-blue-500 flex items-center justify-center">
                    <Bot class="h-3 w-3 text-white" />
                  </div>
                  <div class="bg-white rounded-lg px-3 py-2 shadow-sm w-24">
                    <div class="h-1.5 bg-gray-100 rounded w-full mb-1.5"></div>
                    <div class="h-1.5 bg-gray-100 rounded w-2/3"></div>
                  </div>
                </div>
              </div>
            </div>
            <!-- 文字区域 -->
            <div class="text-center">
              <h3 class="text-base font-medium text-gray-900 mb-1">创建智能体</h3>
              <p class="text-xs text-gray-500 group-hover:hidden">配置智能体的行为和能力，与用户进行智能对话交互</p>
              <div class="hidden group-hover:block mt-1">
                <Button size="sm" variant="outline" class="text-purple-600 border-purple-200 hover:bg-purple-50 hover:text-purple-700">
                  + 创建
                </Button>
              </div>
            </div>
          </div>

          <!-- 创建应用卡片 -->
          <div
            class="group cursor-pointer rounded-2xl border border-gray-200 p-5 transition-all hover:border-purple-300 hover:shadow-md bg-white"
            @click="handleCreateType('app')"
          >
            <!-- 图片区域 -->
            <div class="aspect-4/3 rounded-xl bg-linear-to-br from-blue-50/80 to-indigo-50/80 mb-4 flex items-center justify-center overflow-hidden relative">
              <div class="absolute inset-0 flex items-center justify-center">
                <div class="bg-white rounded-lg shadow-md p-3 w-28 scale-90">
                  <div class="flex items-center gap-1 mb-2">
                    <span class="text-[10px] text-gray-400">10:09</span>
                    <div class="flex gap-0.5 ml-auto">
                      <div class="w-2 h-2 rounded-full bg-gray-200"></div>
                      <div class="w-2 h-2 rounded-full bg-gray-200"></div>
                      <div class="w-2 h-2 rounded-full bg-gray-200"></div>
                    </div>
                  </div>
                  <h4 class="text-xs font-medium text-gray-900 mb-1.5">数据分析助手</h4>
                  <div class="flex items-center gap-1 mb-2">
                    <div class="h-0.5 bg-gray-100 rounded w-8"></div>
                    <div class="h-0.5 bg-gray-100 rounded w-5"></div>
                  </div>
                  <div class="bg-gray-50 rounded p-1.5 mb-1.5">
                    <div class="flex items-center gap-1.5">
                      <div class="w-5 h-5 bg-blue-100 rounded flex items-center justify-center">
                        <AppWindow class="h-2.5 w-2.5 text-blue-600" />
                      </div>
                      <div>
                        <div class="text-[10px] font-medium">数据分析助手</div>
                        <div class="h-0.5 bg-gray-200 rounded w-5 mt-0.5"></div>
                      </div>
                    </div>
                  </div>
                  <div class="text-[10px] text-gray-400">智能分析业务数据</div>
                </div>
              </div>
            </div>
            <!-- 文字区域 -->
            <div class="text-center">
              <div class="flex items-center justify-center gap-1.5 mb-1">
                <h3 class="text-base font-medium text-gray-900">创建应用</h3>
                <span class="px-1.5 py-0.5 text-[10px] font-medium text-purple-700 bg-purple-100 rounded">Beta</span>
              </div>
              <p class="text-xs text-gray-500 group-hover:hidden">构建具备完整界面和默认工作流的业务应用</p>
              <div class="hidden group-hover:block mt-1">
                <Button size="sm" variant="outline" class="text-purple-600 border-purple-200 hover:bg-purple-50 hover:text-purple-700">
                  + 创建
                </Button>
              </div>
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>

    <!-- Create Name Dialog -->
    <Dialog v-model:open="isCreateNameDialogOpen">
      <DialogContent class="sm:max-w-120">
        <DialogHeader>
          <DialogTitle>创建{{ createForm.type === 'agent' ? '智能体' : '应用' }}</DialogTitle>
        </DialogHeader>

        <!-- Tabs -->
        <div v-if="createForm.type === 'agent'" class="flex p-1 bg-gray-100 rounded-lg mb-4">
          <button
            class="flex-1 py-2 text-sm font-medium rounded-md bg-white text-gray-900 shadow-sm transition-all"
          >
            标准创建
          </button>
          <button
            class="flex-1 py-2 text-sm font-medium rounded-md text-gray-400 cursor-not-allowed transition-all"
            disabled
            title="功能开发中"
          >
            AI 创建
          </button>
        </div>

        <div class="space-y-4 py-2">
          <!-- 智能体名称 -->
          <div class="space-y-2">
            <Label for="create-name">{{ createForm.type === 'agent' ? '智能体名称' : '名称' }} <span class="text-red-500">*</span></Label>
            <div class="relative">
              <Input id="create-name" v-model="createForm.name" :placeholder="createForm.type === 'agent' ? '给智能体起一个独一无二的名字' : '输入名称'" class="h-10 pr-12"
                @keyup.enter="handleCreateItem" maxlength="50" />
              <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-gray-400">{{ createForm.name.length }}/50</span>
            </div>
          </div>

          <!-- 智能体功能介绍 -->
          <div v-if="createForm.type === 'agent'" class="space-y-2">
            <Label for="create-desc">智能体功能介绍</Label>
            <div class="relative">
              <Textarea id="create-desc" v-model="createForm.description" placeholder="介绍智能体的功能，将会展示给智能体的用户" class="min-h-[100px] resize-none pr-12" maxlength="500" />
              <span class="absolute right-3 bottom-3 text-xs text-gray-400">{{ (createForm.description || '').length }}/500</span>
            </div>
          </div>

          <!-- 图标 -->
          <div v-if="createForm.type === 'agent'" class="space-y-2">
            <Label>图标 <span class="text-red-500">*</span></Label>
            <div class="flex items-center gap-3">
              <!-- 默认图标 -->
              <div class="w-14 h-14 rounded-xl bg-gradient-to-br from-orange-400 to-amber-500 flex items-center justify-center">
                <svg class="w-8 h-8 text-white" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 18c-4.41 0-8-3.59-8-8s3.59-8 8-8 8 3.59 8 8-3.59 8-8 8z"/>
                  <circle cx="12" cy="12" r="3"/>
                </svg>
              </div>
              <!-- AI生成图标 -->
              <button
                class="w-14 h-14 rounded-xl border-2 border-dashed border-purple-300 bg-purple-50 flex items-center justify-center hover:bg-purple-100 transition-colors"
                title="AI生成图标（功能开发中）"
                disabled
              >
                <Sparkles class="w-5 h-5 text-purple-400" />
              </button>
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" @click="isCreateNameDialogOpen = false">取消</Button>
          <Button :disabled="!createForm.name.trim() || isCreating" @click="handleCreateItem">
            <Spinner v-if="isCreating" class="h-4 w-4 mr-1" />
            确认
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Rename Dialog -->
    <Dialog v-model:open="isRenameDialogOpen">
      <DialogContent class="sm:max-w-105">
        <DialogHeader>
          <DialogTitle>重命名{{ renameItem ? typeConfig[renameItem.type]?.label : '' }}</DialogTitle>
        </DialogHeader>

        <div class="space-y-4 py-2">
          <div class="space-y-2">
            <Label for="rename-input">新名称 <span class="text-red-500">*</span></Label>
            <Input id="rename-input" v-model="renameForm.name" placeholder="输入新名称" class="h-10"
              @keyup.enter="handleRename" />
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" @click="isRenameDialogOpen = false">取消</Button>
          <Button :disabled="!renameForm.name.trim() || isRenaming" @click="handleRename">
            <Spinner v-if="isRenaming" class="h-4 w-4 mr-1" />
            保存
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Delete Confirmation Dialog -->
    <AlertDialog v-model:open="isDeleteDialogOpen">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>确认删除</AlertDialogTitle>
          <AlertDialogDescription>
            您确定要删除"{{ deleteItem?.name }}"吗？
            <span v-if="deleteItem?.type === 'folder'" class="text-red-600 font-medium">
              此操作将同时删除该文件夹下的所有子文件夹和项目，且不可恢复。
            </span>
            <span v-else class="text-red-600 font-medium">
              此操作不可恢复。
            </span>
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>取消</AlertDialogCancel>
          <AlertDialogAction class="bg-red-600 hover:bg-red-700" :disabled="isDeleting" @click="handleDelete">
            <Spinner v-if="isDeleting" class="h-4 w-4 mr-1" />
            删除
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { toast } from 'vue-sonner';
import { ListFolder, CreateFolder, UpdateFolder, DeleteFolder, type ListFolderResponse } from '@/api/mindcore/v1/folder';
import { DeleteDraftBot, CreateDraftBot } from '@/api/mindcore/v1/draftbot';
import {
  CreateDraftProject,
  DeleteDraftProject,
} from '@/api/mindcore/v1/draft-project';
import { EmptyState, SearchBar } from '@/views/mindcore/shared/components';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';
import Breadcrumb from './components/breadcrumb.vue';

// 统一显示项类型 - 用于前端卡片展示
interface DisplayItem {
  id: number;
  name: string;
  description: string;
  status: number;
  icon_uri: string;
  created_at: string;
  updated_at: string;
  type: 'folder' | 'agent' | 'app';
  ref_id?: number; // agent/app 的原始 ID（用于删除和跳转）
}

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Badge } from '@/components/ui/badge';
import { Spinner } from '@/components/ui/spinner';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { FolderOpen, Plus, Bot, AppWindow, MoreVertical, Pencil, Trash2, Sparkles, MessageCircle } from 'lucide-vue-next';

const statusMap: Record<number, { label: string; color: string }> = {
  1: { label: '草稿', color: 'bg-gray-100 text-gray-600' },
  2: { label: '已发布', color: 'bg-green-100 text-green-600' },
  3: { label: '已下线', color: 'bg-yellow-100 text-yellow-600' },
  4: { label: '已删除', color: 'bg-red-100 text-red-600' },
};

const typeConfig: Record<string, { label: string; icon: any; bgColor: string; textColor: string }> = {
  folder: { label: '文件夹', icon: FolderOpen, bgColor: 'bg-amber-50', textColor: 'text-amber-500' },
  app: { label: '应用', icon: AppWindow, bgColor: 'bg-blue-50', textColor: 'text-blue-600' },
  agent: { label: '智能体', icon: Bot, bgColor: 'bg-green-50', textColor: 'text-green-600' },
};

function getItemConfig(type: string) {
  return typeConfig[type] || { label: type, icon: FolderOpen, bgColor: 'bg-gray-50', textColor: 'text-gray-600' };
}

function formatTime(timeStr: string): string {
  if (!timeStr) return '';
  const date = new Date(timeStr);
  const now = new Date();
  const diff = now.getTime() - date.getTime();
  const days = Math.floor(diff / (1000 * 60 * 60 * 24));

  if (days === 0) return '今天';
  if (days === 1) return '昨天';
  if (days < 7) return `${days}天前`;
  return date.toLocaleDateString('zh-CN');
}

const router = useRouter();
const route = useRoute();
const searchName = ref('');
const selectedType = ref('all');
const selectedStatus = ref('all');

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
});

const currentFolderId = ref<number>(0);
const currentFolderName = ref('');
const breadcrumbHistory = ref<Array<{ id: number; name: string }>>([]);

function buildDisplayItems(res?: ListFolderResponse | null): DisplayItem[] {
  if (!res) return [];

  const items: DisplayItem[] = [];
  const shouldShowFolders = selectedType.value === 'all' || selectedType.value === 'folder';
  const shouldShowAgents = selectedType.value === 'all' || selectedType.value === 'agent';
  const shouldShowApps = selectedType.value === 'all' || selectedType.value === 'app';

  if (shouldShowFolders && res.folders) {
    for (const f of res.folders) {
      items.push({
        id: f.id,
        name: f.name,
        description: f.description || '',
        status: f.status,
        icon_uri: f.icon_uri || '',
        created_at: f.created_at,
        updated_at: f.updated_at,
        type: 'folder',
      });
    }
  }

  if (shouldShowAgents && res.agents) {
    for (const a of res.agents) {
      items.push({
        id: a.id,
        name: a.name,
        description: a.description || '',
        status: a.status,
        icon_uri: a.avatar_uri || '',
        created_at: a.created_at,
        updated_at: a.updated_at,
        type: 'agent',
        ref_id: a.id,
      });
    }
  }

  if (shouldShowApps && res.apps) {
    for (const a of res.apps) {
      items.push({
        id: a.id,
        name: a.name,
        description: a.description || '',
        status: a.status,
        icon_uri: a.icon_uri || '',
        created_at: a.created_at,
        updated_at: a.updated_at,
        type: 'app',
        ref_id: a.id,
      });
    }
  }

  return items;
}

const {
  loading,
  data: folderRes,
  error: folderError,
  send: loadData,
} = useMindcoreRequest(
  () =>
    ListFolder({
      folder_id: currentFolderId.value || undefined,
      status: selectedStatus.value !== 'all' ? parseInt(selectedStatus.value) : undefined,
      name: searchName.value || undefined,
      page: pagination.page,
      page_size: pagination.pageSize,
      order_by: 'updated_at desc',
    }),
  {
    immediate: false,
    watchingStates: [
      currentFolderId,
      searchName,
      selectedType,
      selectedStatus,
      () => pagination.page,
      () => pagination.pageSize,
    ],
  }
);

const displayItems = computed(() => buildDisplayItems(folderRes.value));

watch(folderRes, (res) => {
  if (!res) return;
  pagination.total = res.total || buildDisplayItems(res).length;
});

watch(folderError, (error) => {
  if (!error) return;
  console.error('加载数据失败', error);
  toast.error('加载数据失败');
});

// Breadcrumb items - 只显示子文件夹路径，不包含"根目录"
const breadcrumbItems = computed(() => {
  return breadcrumbHistory.value;
});

function handleBreadcrumbNavigate(item: { id: number, name: string }) {
  currentFolderId.value = item.id;
  currentFolderName.value = item.name;

  // Update breadcrumb history - 截断到点击的位置
  const index = breadcrumbHistory.value.findIndex(h => h.id === item.id);
  if (index >= 0) {
    breadcrumbHistory.value = breadcrumbHistory.value.slice(0, index + 1);
  }

  loadData();
}

// Create folder dialog state
const isFolderDialogOpen = ref(false);
const isCreatingFolder = ref(false);
const folderForm = reactive({
  name: '',
  description: '',
});

// Create agent/app dialog state
const isCreateDialogOpen = ref(false);
const isCreateNameDialogOpen = ref(false);
const isCreating = ref(false);
const createForm = reactive({
  type: 'agent' as 'agent' | 'app',
  name: '',
  description: '',
});

// Rename dialog state
const isRenameDialogOpen = ref(false);
const isRenaming = ref(false);
const renameItem = ref<DisplayItem | null>(null);
const renameForm = reactive({
  name: '',
});

// Delete dialog state
const isDeleteDialogOpen = ref(false);
const isDeleting = ref(false);
const deleteItem = ref<DisplayItem | null>(null);

const createTypes = [
  { value: 'agent' as const, label: '智能体', icon: Bot, bgColor: 'bg-green-50', textColor: 'text-green-500' },
  { value: 'app' as const, label: '应用', icon: AppWindow, bgColor: 'bg-blue-50', textColor: 'text-blue-500' },
];

function openFolderDialog() {
  folderForm.name = '';
  folderForm.description = '';
  isFolderDialogOpen.value = true;
}

function openCreateDialog() {
  isCreateDialogOpen.value = true;
}

function handleCreateType(type: 'agent' | 'app') {
  createForm.type = type;
  createForm.name = '';
  isCreateDialogOpen.value = false;
  isCreateNameDialogOpen.value = true;
}

const hasActiveFilters = computed(() => {
  return searchName.value !== '' || selectedType.value !== 'all' || selectedStatus.value !== 'all';
});

async function handleCreateFolder() {
  if (!folderForm.name.trim() || isCreatingFolder.value) return;
  isCreatingFolder.value = true;
  try {
    await CreateFolder({
      parent_id: currentFolderId.value,
      name: folderForm.name.trim(),
      description: folderForm.description.trim() || undefined,
    });
    toast.success('目录创建成功');
    isFolderDialogOpen.value = false;
    loadData();
  } catch (err: any) {
    toast.error(err?.message || '创建失败，请重试');
  } finally {
    isCreatingFolder.value = false;
  }
}

async function handleCreateItem() {
  if (!createForm.name.trim() || isCreating.value) return;
  isCreating.value = true;
  try {
    if (createForm.type === 'agent') {
      const res = await CreateDraftBot({
        name: createForm.name.trim(),
        description: createForm.description?.trim(),
        space_id: currentFolderId.value || undefined,
      });
      if (!res?.bot_id) {
        toast.error('创建失败：未返回智能体 ID');
        return;
      }
      toast.success('智能体已创建');
      isCreateNameDialogOpen.value = false;
      router.push({ path: '/mindcore/agents/edit', query: { id: String(res.bot_id) } });
    } else {
      const res = await CreateDraftProject({
        name: createForm.name.trim(),
        description: createForm.description?.trim(),
      });
      if (!res?.project_id) {
        toast.error('创建失败：未返回应用 ID');
        return;
      }
      toast.success('应用已创建');
      isCreateNameDialogOpen.value = false;
      router.push({ path: '/mindcore/apps/edit', query: { id: String(res.project_id) } });
    }
  } catch (err: any) {
    toast.error(err?.message || '创建失败，请重试');
  } finally {
    isCreating.value = false;
  }
}

function handleCardClick(item: DisplayItem) {
  if (item.type === 'folder') {
    // Navigate into folder
    currentFolderId.value = item.id;
    currentFolderName.value = item.name;
    breadcrumbHistory.value.push({ id: item.id, name: item.name });
    loadData();
  } else if (item.type === 'agent') {
    router.push({ path: '/mindcore/agents/edit', query: { id: item.ref_id || item.id } });
  } else if (item.type === 'app') {
    router.push({ path: '/mindcore/apps/edit', query: { id: item.ref_id || item.id } });
  }
}

function handleRunItem(item: DisplayItem) {
  if (item.type === 'app') {
    router.push({ path: '/chat/index', query: { app_id: item.ref_id || item.id } });
    return;
  }
  if (item.type === 'agent') {
    router.push({ path: '/chat/index', query: { agent_id: item.ref_id || item.id } });
  }
}

function handleNavigateToRoot() {
  currentFolderId.value = 0;
  currentFolderName.value = '';
  breadcrumbHistory.value = [];
  loadData();
}

function handleSearch() {
  pagination.page = 1;
  loadData();
}

function handleFilterChange() {
  pagination.page = 1;
  loadData();
}

function handleClearFilter() {
  searchName.value = '';
  selectedType.value = 'all';
  selectedStatus.value = 'all';
  pagination.page = 1;
  loadData();
}

function handlePageSizeChange(pageSize: number) {
  pagination.pageSize = pageSize;
  pagination.page = 1;
  loadData();
}

// Rename handlers
function openRenameDialog(item: DisplayItem) {
  if (item.type !== 'folder') {
    toast.warning('暂不支持重命名');
    return;
  }
  renameItem.value = item;
  renameForm.name = item.name;
  isRenameDialogOpen.value = true;
}

async function handleRename() {
  if (!renameForm.name.trim() || !renameItem.value || isRenaming.value) return;
  isRenaming.value = true;
  try {
    await UpdateFolder(renameItem.value.id, {
      name: renameForm.name.trim(),
    });
    toast.success('重命名成功');
    isRenameDialogOpen.value = false;
    renameItem.value = null;
    loadData();
  } catch (err: any) {
    toast.error(err?.message || '重命名失败，请重试');
  } finally {
    isRenaming.value = false;
  }
}

// Delete handlers
function openDeleteDialog(item: DisplayItem) {
  deleteItem.value = item;
  isDeleteDialogOpen.value = true;
}

async function handleDelete() {
  if (!deleteItem.value || isDeleting.value) return;
  isDeleting.value = true;
  try {
    const item = deleteItem.value;
    if (item.type === 'folder') {
      await DeleteFolder(item.id);
      toast.success('文件夹删除成功');
    } else if (item.type === 'agent') {
      await DeleteDraftBot(item.ref_id || item.id);
      toast.success('智能体删除成功');
    } else if (item.type === 'app') {
      await DeleteDraftProject(item.ref_id || item.id);
      toast.success('应用删除成功');
    }
    isDeleteDialogOpen.value = false;
    deleteItem.value = null;
    loadData();
  } catch (err: any) {
    toast.error(err?.message || '删除失败，请重试');
  } finally {
    isDeleting.value = false;
  }
}

onMounted(() => {
  const folderId = route.query.folder_id as string | undefined;
  if (folderId) {
    currentFolderId.value = parseInt(folderId);
  }
  loadData();
});

watch(() => route.query.folder_id, (newId) => {
  if (newId) {
    currentFolderId.value = parseInt(newId as string);
  } else {
    currentFolderId.value = 0;
  }
  pagination.page = 1;
  loadData();
});
</script>
