<template>
  <div class="flex h-full flex-col gap-4">
    <!-- 参考 File Manager 顶栏：标题 + 新建文件夹 / 上传 -->
    <div class="flex shrink-0 items-center justify-between gap-4">
      <div class="min-w-0">
        <h1 class="text-2xl font-semibold tracking-tight">附件管理</h1>
        <p class="mt-1 text-sm text-muted-foreground">管理和组织系统中的所有文件资源</p>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <FileOverviewPopover />
        <Button variant="outline" class="h-8 gap-2" @click="handleShowUploadModal">
          <Upload class="h-4 w-4" />
          上传
        </Button>
      </div>
    </div>

    <StorageUsageCards :loading="storageUsageLoading" :cards="storageUsageCards" />

    <div class="flex shrink-0 items-center gap-3">
      <Button
        variant="ghost"
        size="icon"
        class="size-9 shrink-0"
        aria-label="创建目录"
        @click="handleAddFolder"
      >
        <FolderPlus class="h-4 w-4" />
      </Button>

      <!-- 面包屑导航 + 返回上级 -->
      <div class="flex min-w-0 items-center gap-2">
        <Button variant="ghost" class="h-9 w-9 shrink-0 p-0" @click="goUpOne" :disabled="currentPid === 0" aria-label="返回上级">
          <ChevronLeft class="h-4 w-4" />
        </Button>
        <Breadcrumb>
          <BreadcrumbList>
            <BreadcrumbItem>
              <BreadcrumbLink as-child>
                <Button variant="link" size="sm" class="h-auto cursor-pointer p-0 text-muted-foreground" @click="goToBreadcrumb(0)" aria-label="首页">
                  <Home class="h-4 w-4" />
                </Button>
              </BreadcrumbLink>
            </BreadcrumbItem>
            <template v-for="(item, index) in breadcrumbs" :key="item.id">
              <BreadcrumbSeparator />
              <BreadcrumbItem>
                <BreadcrumbLink v-if="index < breadcrumbs.length - 1" as-child>
                  <Button variant="link" size="sm" class="h-auto p-0 text-muted-foreground" @click="goToBreadcrumb(item.id)">
                    {{ item.name }}
                  </Button>
                </BreadcrumbLink>
                <BreadcrumbPage v-else class="max-w-40 truncate">
                  {{ item.name }}
                </BreadcrumbPage>
              </BreadcrumbItem>
            </template>
          </BreadcrumbList>
        </Breadcrumb>
      </div>

      <!-- 批量操作 + 搜索 + 视图切换 -->
      <div class="ml-auto flex items-center gap-2">
        <Button v-if="checkedIds.length > 0" variant="outline" class="h-9 gap-1.5" @click="batchMove">
          <FolderOpen class="h-4 w-4" />
          <span class="hidden sm:inline">批量移动</span>
        </Button>
        <Button v-if="checkedIds.length > 0" variant="destructive" class="h-9 gap-1.5" @click="batchDelete">
          <Trash2 class="h-4 w-4" />
          <span class="hidden sm:inline">批量删除</span>
          <span class="sm:hidden">{{ checkedIds.length }}</span>
        </Button>

        <div v-if="checkedIds.length > 0" class="hidden h-6 w-px bg-border sm:block" />

        <div class="relative w-44 xl:w-56">
          <Search class="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground/60" />
          <Input
            v-model="searchParams.name"
            placeholder="搜索文件名..."
            class="h-9 w-full rounded-md pl-8 pr-3 text-sm"
            @keyup.enter="handleSearch"
          />
        </div>
        <div class="flex items-center rounded-md border bg-background">
          <Button
            variant="ghost"
            size="icon-sm"
            class="rounded-r-none"
            :class="viewMode === 'list' ? 'bg-muted text-foreground' : 'text-muted-foreground'"
            @click="viewMode = 'list'"
            aria-label="列表视图"
          >
            <ListIcon class="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon-sm"
            class="rounded-l-none"
            :class="viewMode === 'grid' ? 'bg-muted text-foreground' : 'text-muted-foreground'"
            @click="viewMode = 'grid'"
            aria-label="宫格视图"
          >
            <LayoutGrid class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div v-if="loading" class="flex h-full items-center justify-center">
        <div class="flex flex-col items-center gap-2 text-muted-foreground">
          <Spinner class="h-8 w-8" />
          <span class="text-sm">加载中...</span>
        </div>
      </div>

      <template v-else>
        <div v-if="listData.length > 0" class="min-h-0 h-full overflow-y-auto overflow-x-hidden">
          <div v-show="viewMode === 'list'" class="min-w-0">
            <div class="sticky top-0 z-10 flex items-center rounded-lg bg-background/80 backdrop-blur-sm px-4 py-2.5 text-sm font-medium text-muted-foreground">
              <div class="flex w-12 shrink-0 items-center">
                <Checkbox
                  :model-value="isAllChecked"
                  :indeterminate="indeterminate"
                  @update:model-value="handleCheckAll"
                />
              </div>
              <div class="min-w-0 flex-1 flex items-center gap-1 text-foreground">
                名称 <ArrowUp class="h-4 w-4 text-muted-foreground" />
              </div>
              <div class="hidden w-28 shrink-0 md:block">大小</div>
              <div class="hidden w-28 shrink-0 lg:block">类型</div>
              <div class="hidden w-40 shrink-0 xl:block">上传时间</div>
              <div class="hidden w-28 shrink-0 xl:block">协作</div>
              <div class="w-24 shrink-0 text-right">操作</div>
            </div>

            <div
              v-for="item in listData"
              :key="item.id"
              class="group mt-3 flex min-h-16 cursor-pointer items-center rounded-xl border bg-card px-4 py-2.5 transition-colors duration-200 hover:bg-muted/30"
              :class="{
                'border-primary/50 bg-primary/5': checkedIds.includes(item.id),
                'ring-2 ring-primary bg-primary/10': dragOverId === item.id,
                'opacity-50': draggingId === item.id,
              }"
              draggable="true"
              @dragstart="onDragStart($event, item)"
              @dragover="onDragOver($event, item)"
              @dragleave="onDragLeave($event, item)"
              @drop="onDrop($event, item)"
              @click="handleItemOpen(item)"
            >
              <div class="flex w-12 shrink-0 items-center" @click.stop>
                <Checkbox
                  :model-value="checkedIds.includes(item.id) ? true : false"
                  @update:model-value="(val: boolean) => handleGridCheck(val, item.id)"
                />
              </div>

              <div class="min-w-0 flex-1 flex items-center gap-4 pr-4">
                <img :src="getFileSvgIcon(item)" :alt="`${getKindLabel(getFileCategory(item))}图标`" class="h-10 w-10 shrink-0" />
                <Button
                  variant="link"
                  class="h-auto min-w-0 truncate p-0 text-left text-sm text-muted-foreground"
                  :title="item.name"
                  @click.stop="handleItemOpen(item)"
                >
                  {{ item.name }}
                </Button>
              </div>

              <div class="hidden w-28 shrink-0 text-sm text-muted-foreground md:block">{{ item.sizeFormat || '0 B' }}</div>
              <div class="hidden w-28 shrink-0 text-sm text-muted-foreground lg:block">{{ getKindLabel(getFileCategory(item)) }}</div>
              <div class="hidden w-40 shrink-0 text-sm xl:block">
                <div class="font-medium text-foreground">{{ formatTime(item.created_at).split(' ')[0] || '-' }}</div>
                <div class="text-muted-foreground">{{ formatTime(item.created_at).split(' ')[1] || '' }}</div>
              </div>
              <div class="hidden w-28 shrink-0 xl:block">
                <div v-if="item.sharedUsers?.length" class="flex -space-x-2">
                  <Avatar
                    v-for="(user, index) in item.sharedUsers.slice(0, 3)"
                    :key="index"
                    class="h-7 w-7 border-2 border-background"
                  >
                    <AvatarImage :src="user.avatar" />
                    <AvatarFallback>{{ user.name?.charAt(0) || 'U' }}</AvatarFallback>
                  </Avatar>
                  <div
                    v-if="item.sharedUsers.length > 3"
                    class="flex h-7 w-7 items-center justify-center rounded-full border-2 border-background bg-emerald-100 text-xs font-medium text-emerald-700"
                  >
                    +{{ item.sharedUsers.length - 3 }}
                  </div>
                </div>
              </div>
              <div class="flex w-24 shrink-0 items-center justify-end gap-1">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button variant="ghost" size="icon" class="size-10 text-muted-foreground hover:text-amber-500" aria-label="收藏" @click.stop>
                      <Star class="h-5 w-5" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>收藏</TooltipContent>
                </Tooltip>
                <DropdownMenu>
                  <DropdownMenuTrigger as-child>
                    <Button variant="ghost" size="icon" class="size-10 text-muted-foreground hover:text-foreground" aria-label="更多操作" @click.stop>
                      <MoreVertical class="h-5 w-5" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem v-if="getFileCategory(item) !== 'folder'" @click="handleActionSelect('preview', item)">
                      <Eye class="mr-2 h-4 w-4" />
                      预览
                    </DropdownMenuItem>
                    <DropdownMenuItem v-if="getFileCategory(item) !== 'folder'" @click="handleActionSelect('copy_link', item)">
                      <Link class="mr-2 h-4 w-4" />
                      复制链接
                    </DropdownMenuItem>
                    <DropdownMenuItem v-if="getFileCategory(item) !== 'folder'" @click="handleActionSelect('download', item)">
                      <Download class="mr-2 h-4 w-4" />
                      下载文件
                    </DropdownMenuItem>
                    <DropdownMenuItem v-if="getFileCategory(item) === 'folder'" @click="handleActionSelect('rename', item)">
                      <Pencil class="mr-2 h-4 w-4" />
                      重命名
                    </DropdownMenuItem>
                    <DropdownMenuItem @click="handleActionSelect('move', item)">
                      <FolderOpen class="mr-2 h-4 w-4" />
                      移动
                    </DropdownMenuItem>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem class="text-destructive focus:text-destructive" @click="handleActionSelect('delete', item)">
                      <Trash2 class="mr-2 h-4 w-4" />
                      删除
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </div>
          </div>

          <div v-show="viewMode === 'grid'">
            <div v-if="listData.length === 0" class="flex flex-col items-center justify-center py-12">
              <div class="flex flex-col items-center gap-4 text-muted-foreground">
                <img :src="filesIcon" alt="空文件夹" class="h-16 w-16 opacity-60" />
                <div class="text-center">
                  <p class="text-lg font-medium text-foreground">暂无文件</p>
                  <p class="mt-1 text-sm text-muted-foreground">点击上方按钮上传文件或创建文件夹</p>
                </div>
              </div>
            </div>
            <div v-else>
              <!-- 全选工具栏 -->
              <div v-if="checkedIds.length > 0" class="mb-4 flex items-center gap-3">
                <div class="flex w-12 shrink-0 items-center">
                  <Checkbox
                    :model-value="isAllChecked"
                    :indeterminate="indeterminate"
                    @update:model-value="handleCheckAll"
                  />
                </div>
                <span class="text-sm text-muted-foreground">
                  已选中 {{ checkedIds.length }} 项
                </span>
              </div>
              <!-- 网格列表 -->
              <div class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
                <div
                  v-for="item in listData"
                  :key="item.id"
                  class="group rounded-lg border bg-card py-0 shadow-xs transition-colors duration-200"
                  :class="{
                    'cursor-pointer hover:bg-muted/30': getFileCategory(item) === 'folder',
                    'border-primary/50 bg-primary/5': checkedIds.includes(item.id),
                    'ring-2 ring-primary bg-primary/10': dragOverId === item.id,
                    'opacity-50': draggingId === item.id,
                  }"
                  draggable="true"
                  @click="handleItemOpen(item)"
                  @dragstart="onDragStart($event, item)"
                  @dragover="onDragOver($event, item)"
                  @dragleave="onDragLeave($event, item)"
                  @drop="onDrop($event, item)"
                >
                  <div class="p-4">
                    <!-- 复选框 + 图标 + 操作 -->
                    <div class="mb-3 flex items-start justify-between">
                      <div class="flex items-center gap-2">
                        <div
                          class="flex h-5 w-5 items-center justify-center transition-opacity duration-200"
                          :class="checkedIds.includes(item.id) ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'"
                        >
                          <Checkbox
                            :model-value="checkedIds.includes(item.id) ? true : false"
                            @update:model-value="(val: boolean) => handleGridCheck(val, item.id)"
                            @click.stop
                          />
                        </div>
                        <img :src="getFileSvgIcon(item)" :alt="`${getKindLabel(getFileCategory(item))}图标`" class="h-10 w-10" />
                      </div>
                      <div class="flex items-center gap-1">
                        <Button variant="ghost" size="icon" class="size-8 text-muted-foreground hover:text-amber-500" aria-label="收藏" @click.stop>
                          <Star class="h-4 w-4" />
                        </Button>
                        <DropdownMenu>
                          <DropdownMenuTrigger as-child @click.stop>
                            <Button variant="ghost" size="icon" class="size-8 text-muted-foreground hover:text-foreground" aria-label="更多操作">
                              <MoreVertical class="h-4 w-4" />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <template v-if="getFileCategory(item) === 'folder'">
                              <DropdownMenuItem @click="handleActionSelect('rename', item)">
                                <Pencil class="mr-2 h-4 w-4" />
                                重命名
                              </DropdownMenuItem>
                              <DropdownMenuItem @click="handleActionSelect('move', item)">
                                <FolderOpen class="mr-2 h-4 w-4" />
                                移动
                              </DropdownMenuItem>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem class="text-destructive focus:text-destructive" @click="handleActionSelect('delete', item)">
                                <Trash2 class="mr-2 h-4 w-4" />
                                删除
                              </DropdownMenuItem>
                            </template>
                            <template v-else>
                              <DropdownMenuItem @click="handleActionSelect('preview', item)">
                                <Eye class="mr-2 h-4 w-4" />
                                预览
                              </DropdownMenuItem>
                              <DropdownMenuItem @click="handleActionSelect('copy_link', item)">
                                <Link class="mr-2 h-4 w-4" />
                                复制链接
                              </DropdownMenuItem>
                              <DropdownMenuItem @click="handleActionSelect('download', item)">
                                <Download class="mr-2 h-4 w-4" />
                                下载文件
                              </DropdownMenuItem>
                              <DropdownMenuItem @click="handleActionSelect('move', item)">
                                <FolderOpen class="mr-2 h-4 w-4" />
                                移动
                              </DropdownMenuItem>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem class="text-destructive focus:text-destructive" @click="handleActionSelect('delete', item)">
                                <Trash2 class="mr-2 h-4 w-4" />
                                删除
                              </DropdownMenuItem>
                            </template>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </div>
                    </div>
                    <!-- 名称 -->
                    <span
                      v-if="getFileCategory(item) === 'folder'"
                      class="block max-w-full truncate text-left text-sm text-muted-foreground"
                      :title="item.name"
                    >
                      {{ item.name }}
                    </span>
                    <p v-else class="truncate text-sm text-muted-foreground" :title="item.name">{{ item.name }}</p>
                    <!-- 描述 -->
                    <p
                      v-if="getFileCategory(item) === 'folder'"
                      class="mt-1 text-xs text-muted-foreground"
                    >
                      {{ item.sizeFormat || '0 B' }} · {{ item.fileCount || 0 }} 个文件
                    </p>
                    <p v-else class="mt-1 text-xs text-muted-foreground">
                      {{ item.sizeFormat }} · {{ formatTime(item.created_at) || '-' }}
                    </p>
                    <!-- 协作用户 -->
                    <div v-if="item.sharedUsers?.length" class="mt-3 flex -space-x-2">
                      <Avatar
                        v-for="(user, index) in item.sharedUsers.slice(0, 3)"
                        :key="index"
                        class="h-6 w-6 border-2 border-background text-xs"
                      >
                        <AvatarImage :src="user.avatar" />
                        <AvatarFallback>{{ user.name?.charAt(0) || 'U' }}</AvatarFallback>
                      </Avatar>
                      <div
                        v-if="item.sharedUsers.length > 3"
                        class="flex h-6 w-6 items-center justify-center rounded-full border-2 border-background bg-emerald-100 text-xs font-medium text-emerald-700"
                      >
                        +{{ item.sharedUsers.length - 3 }}
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div v-else class="flex h-full flex-col items-center justify-center py-12">
          <div class="flex flex-col items-center gap-4 text-muted-foreground">
            <img :src="filesIcon" alt="空文件夹" class="h-16 w-16 opacity-60" />
            <div class="text-center">
              <p class="text-lg font-medium text-foreground">暂无文件</p>
              <p class="mt-1 text-sm text-muted-foreground">点击上方按钮上传文件或创建文件夹</p>
            </div>
          </div>
        </div>
      </template>
    </div>

    <div v-if="listData.length > 0" class="shrink-0 flex flex-col gap-3 md:flex-row md:items-center md:justify-between py-3">
      <div class="flex items-center gap-3">
        <span class="text-sm text-muted-foreground">共 {{ pagination.itemCount }} 条</span>
        <div class="flex items-center gap-2">
            <Select v-model="pagination.pageSize" @update:model-value="handlePageSizeChange">
              <SelectTrigger class="h-8 w-20">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem :value="10">10</SelectItem>
                <SelectItem :value="20">20</SelectItem>
                <SelectItem :value="50">50</SelectItem>
                <SelectItem :value="100">100</SelectItem>
              </SelectContent>
            </Select>
            <span class="text-sm text-muted-foreground">条/页</span>
          </div>
      </div>

      <div class="flex items-center gap-4">
          <Pagination
            v-model:page="pagination.page"
            :total="pagination.itemCount"
            :items-per-page="pagination.pageSize"
            :sibling-count="1"
            show-edges
          >
            <PaginationContent v-slot="{ items }" class="flex items-center gap-1">
              <PaginationPrevious class="h-8 w-8 p-0">
                <ChevronLeft class="h-4 w-4" />
              </PaginationPrevious>
              <template v-for="(item, index) in items" :key="index">
                <PaginationItem
                  v-if="item.type === 'page'"
                  :value="item.value"
                  :is-active="item.value === pagination.page"
                  class="h-8 min-w-8 text-sm font-medium"
                >
                  {{ item.value }}
                </PaginationItem>
                <PaginationEllipsis v-else class="h-8 min-w-8" />
              </template>
              <PaginationNext class="h-8 w-8 p-0">
                <ChevronRight class="h-4 w-4" />
              </PaginationNext>
            </PaginationContent>
          </Pagination>

          <div class="flex items-center gap-2">
            <span class="whitespace-nowrap text-sm text-muted-foreground">跳至</span>
            <NumberField
              v-model="jumpPage"
              :min="1"
              :max="totalPages"
              class="h-8 w-16"
            >
              <NumberFieldInput class="text-center" @keyup.enter="handleJumpPage" />
            </NumberField>
            <span class="whitespace-nowrap text-sm text-muted-foreground">页</span>
          </div>
        </div>
      </div>

    <UploadModal ref="uploadModalRef" :pid="currentPid" @reload-table="reloadTable" />
    <FolderModal ref="folderModalRef" @reload="reloadTable" />
    <MoveModal ref="moveModalRef" @success="reloadTable" />
    <FilePreviewModal
      :open="previewState.isOpen"
      :file-url="previewState.fileUrl"
      :file-name="previewState.fileName"
      :mime-type="previewState.mimeType"
      :file-size="previewState.fileSize"
      :loading="previewState.loading"
      :error="previewState.error"
      @update:open="closePreview"
      @download="downloadFile"
      @retry="retryLoad"
    />
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Checkbox } from '@/components/ui/checkbox';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { useConfirm } from '@/composables/useConfirm';
import {
  listFiles,
  batchDeleteFiles,
  deleteFile,
  deleteFolder,
  moveFile as moveFileApi,
  moveFolder,
  getDownloadUrl,
  type File as StorageFile,
} from '@/api/storage';
import UploadModal from './UploadModal.vue';
import FolderModal from './FolderModal.vue';
import MoveModal from './MoveModal.vue';
import StorageUsageCards from './StorageUsageCards.vue';
import FileOverviewPopover from './FileOverviewPopover.vue';
import FilePreviewModal from './FilePreviewModal.vue';
import { useStorageUsage } from './useStorageUsage';
import { useFilePreview } from './useFilePreview';
import { formatToDateTime } from '@/utils/date';
import codeIcon from '@/assets/svg/file/code.svg';
import cssIcon from '@/assets/svg/file/css.svg';
import exeIcon from '@/assets/svg/file/exe.svg';
import fileIcon from '@/assets/svg/file/file.svg';
import filesIcon from '@/assets/svg/file/files.svg';
import folderIcon from '@/assets/svg/file/folder.svg';
import gifIcon from '@/assets/svg/file/gif.svg';
import jpegIcon from '@/assets/svg/file/jpeg.svg';
import jsIcon from '@/assets/svg/file/js.svg';
import jsonIcon from '@/assets/svg/file/json.svg';
import mdIcon from '@/assets/svg/file/md.svg';
import excelIcon from '@/assets/svg/file/microsoft-excel.svg';
import officeIcon from '@/assets/svg/file/microsoft-office.svg';
import powerpointIcon from '@/assets/svg/file/microsoft-powerpoint.svg';
import wordIcon from '@/assets/svg/file/microsoft-word.svg';
import mp3Icon from '@/assets/svg/file/mp3.svg';
import mp4Icon from '@/assets/svg/file/mp4.svg';
import pdfIcon from '@/assets/svg/file/pdf.svg';
import pngIcon from '@/assets/svg/file/png.svg';
import pptIcon from '@/assets/svg/file/ppt.svg';
import rarIcon from '@/assets/svg/file/rar.svg';
import svgIcon from '@/assets/svg/file/svg.svg';
import txtIcon from '@/assets/svg/file/txt.svg';
import videoIcon from '@/assets/svg/file/video.svg';
import zipIcon from '@/assets/svg/file/zip.svg';

import {
  Upload,
  FolderPlus,
  Search,
  Trash2,
  ArrowUp,
  Star,
  Download,
  FolderOpen,
  List as ListIcon,
  LayoutGrid,
  Pencil,
  Link,
  MoreVertical,
  ChevronLeft,
  ChevronRight,
  Home,
  Eye,
} from 'lucide-vue-next';

const extIconMap: Record<string, string> = {
  jpg: jpegIcon,
  jpeg: jpegIcon,
  png: pngIcon,
  gif: gifIcon,
  svg: svgIcon,
  pdf: pdfIcon,
  doc: wordIcon,
  docx: wordIcon,
  word: wordIcon,
  xls: excelIcon,
  xlsx: excelIcon,
  excel: excelIcon,
  ppt: pptIcon,
  pptx: pptIcon,
  powerpoint: powerpointIcon,
  mp3: mp3Icon,
  mp4: mp4Icon,
  zip: zipIcon,
  rar: rarIcon,
  txt: txtIcon,
  md: mdIcon,
  js: jsIcon,
  json: jsonIcon,
  css: cssIcon,
  code: codeIcon,
  exe: exeIcon,
  video: videoIcon,
};

function getFileExt(item: any) {
  let ext = (item?.ext || '').toLowerCase().replace(/^\./, '');
  if (!ext && item?.name?.includes('.')) {
    ext = item.name.split('.').pop()?.toLowerCase() || '';
  }
  return ext;
}

function resolveImageIcon(mimeType: string, ext: string) {
  if (ext === 'png' || mimeType.includes('png')) return pngIcon;
  if (ext === 'gif' || mimeType.includes('gif')) return gifIcon;
  if (ext === 'svg' || mimeType.includes('svg')) return svgIcon;
  if (['jpg', 'jpeg', 'webp', 'bmp', 'ico'].includes(ext) || mimeType.includes('jpeg') || mimeType.includes('jpg')) {
    return jpegIcon;
  }
  return pngIcon;
}

const confirm = useConfirm();

const { loading: storageUsageLoading, cards: storageUsageCards, loadUsage: loadStorageUsage } = useStorageUsage();
const { state: previewState, openPreview, closePreview, retryLoad, downloadFile } = useFilePreview();

const uploadModalRef = ref();
const folderModalRef = ref();
const moveModalRef = ref();

const viewMode = ref<'list' | 'grid'>('list');
const loading = ref(false);
const listData = ref<any[]>([]);
const checkedIds = ref<any[]>([]);
const jumpPage = ref(1);

const isAllChecked = computed(
  () => listData.value.length > 0 && checkedIds.value.length === listData.value.length
);
const indeterminate = computed(
  () => checkedIds.value.length > 0 && checkedIds.value.length < listData.value.length
);
const totalPages = computed(() => Math.ceil(pagination.itemCount / pagination.pageSize) || 1);

const searchParams = reactive({ name: '', account_id: null as any });
const currentPid = ref(0);
const breadcrumbs = ref<{ id: number; name: string }[]>([]);

const pagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0,
  pageSizes: [10, 20, 50, 100],
});

watch(
  () => pagination.page,
  () => loadData()
);
watch(
  () => pagination.pageSize,
  () => {
    pagination.page = 1;
    loadData();
  }
);

function getFileCategory(item: any) {
  if (!item) return 'other';
  if (item.type === 'folder') return 'folder';
  const ext = getFileExt(item);
  if (item.mime_type?.startsWith('image/') || ['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp', 'svg', 'ico'].includes(ext)) {
    return 'image';
  }
  if (item.mime_type?.startsWith('video/')) return 'video';
  if (item.mime_type?.startsWith('audio/')) return 'audio';
  if (['doc', 'docx'].includes(ext)) return 'doc';
  if (['xls', 'xlsx'].includes(ext)) return 'excel';
  if (['ppt', 'pptx'].includes(ext)) return 'ppt';
  if (ext === 'pdf') return 'pdf';
  if (['zip', 'rar', '7z'].includes(ext)) return 'zip';
  if (['txt', 'md'].includes(ext)) return 'txt';
  return 'other';
}

async function loadData() {
  loading.value = true;
  try {
    const res = await listFiles({
      parent_id: currentPid.value || undefined,
      page: pagination.page,
      page_size: pagination.pageSize,
    });

    listData.value = (res.items || []).map((file: StorageFile) => ({
      ...file,
      id: file.id,
      name: file.name,
      type: file.type,
      ext: file.ext || '',
      mime_type: file.mime_type || '',
      size: file.size || 0,
      object_key: file.object_key || '',
      bucket: file.bucket || '',
      sizeFormat: file.type === 'folder' ? '' : formatFileSize(file.size || 0),
      updated_at: file.updated_at || '',
      created_at: file.created_at || '',
    }));
    pagination.itemCount = res.total || 0;
  } catch (error) {
    toast.error('加载数据失败');
  } finally {
    loading.value = false;
  }
}

function formatFileSize(size: number): string {
  if (size === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(size) / Math.log(1024));
  return `${(size / Math.pow(1024, i)).toFixed(2)} ${units[i]}`;
}

function handleSearch() {
  pagination.page = 1;
  loadData();
}

function reloadTable() {
  loadData();
  checkedIds.value = [];
}

function enterFolder(item: any) {
  if (getFileCategory(item) === 'folder') {
    breadcrumbs.value.push({ id: item.id, name: item.name });
    currentPid.value = item.id;
    pagination.page = 1;
    loadData();
  }
}

function handleItemOpen(item: any) {
  if (getFileCategory(item) === 'folder') {
    enterFolder(item);
    return;
  }
  handleActionSelect('preview', item);
}

function goToBreadcrumb(id: number) {
  if (id === 0) breadcrumbs.value = [];
  else {
    const idx = breadcrumbs.value.findIndex((b) => b.id === id);
    if (idx >= 0) breadcrumbs.value = breadcrumbs.value.slice(0, idx + 1);
  }
  currentPid.value = id;
  pagination.page = 1;
  loadData();
}

function goUpOne() {
  breadcrumbs.value.pop();
  currentPid.value = breadcrumbs.value.at(-1)?.id ?? 0;
  pagination.page = 1;
  loadData();
}

function handleCheckAll(checked: boolean) {
  checkedIds.value = checked ? listData.value.map((item) => item.id) : [];
}

function handleGridCheck(checked: boolean, id: any) {
  checkedIds.value = checked
    ? [...checkedIds.value, id]
    : checkedIds.value.filter((item) => item !== id);
}

function handleShowUploadModal() {
  uploadModalRef.value?.showModal();
}

function handleAddFolder() {
  folderModalRef.value.open('add', { parent_id: currentPid.value });
}

const draggingId = ref<number | null>(null);
const dragOverId = ref<number | null>(null);

function onDragStart(event: DragEvent, item: any) {
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData(
      'application/json',
      JSON.stringify({ id: item.id, name: item.name, type: item.type, ext: item.ext })
    );
  }
  draggingId.value = item.id;
}

function onDragOver(event: DragEvent, item: any) {
  if (getFileCategory(item) === 'folder' && item.id !== draggingId.value) {
    event.preventDefault();
    dragOverId.value = item.id;
  }
}

function onDragLeave(_event: DragEvent, item: any) {
  if (dragOverId.value === item.id) dragOverId.value = null;
}

async function onDrop(event: DragEvent, targetFolder: any) {
  event.preventDefault();
  dragOverId.value = null;
  draggingId.value = null;
  if (getFileCategory(targetFolder) !== 'folder') return;

  const data = event.dataTransfer?.getData('application/json');
  if (!data) return;

  try {
    const source = JSON.parse(data);
    if (source.id === targetFolder.id) return;

    const result = await confirm.show({
      title: '移动文件',
      content: `确定将 "${source.name}" 移动到 "${targetFolder.name}" 吗？`,
    });
    if (result) {
      loading.value = true;
      // 根据类型选择不同的移动方法
      const movePromise =
        getFileCategory(source) === 'folder'
          ? moveFolder(source.id, targetFolder.id)
          : moveFileApi(source.id, targetFolder.id);
      movePromise
        .then(() => {
          toast.success('移动成功');
          reloadTable();
        })
        .catch(() => toast.error('移动失败'))
        .finally(() => (loading.value = false));
    }
  } catch (e) {
  }
}

async function resolveDownloadUrl(record: Recordable) {
  if (record.fileUrl) {
    return record.fileUrl;
  }

  if (!record.object_key) {
    throw new Error('文件缺少 object_key');
  }

  const urlRes = await getDownloadUrl(record.object_key);
  record.fileUrl = urlRes.download_url;
  return record.fileUrl;
}

async function handleDown(record: Recordable) {
  if (getFileCategory(record) === 'folder') {
    toast.error('文件夹不支持下载');
    return;
  }
  try {
    const url = await resolveDownloadUrl(record);
    window.open(url);
  } catch (error) {
    toast.error('获取下载链接失败');
  }
}

async function handleDelete(record: Recordable) {
  const isFolder = getFileCategory(record) === 'folder';
  const result = await confirm.show({
    title: '警告',
    content: isFolder ? '删除该文件夹将同时删除其所有子级，确定继续？' : '你确定要删除此文件吗？',
    confirmVariant: 'destructive',
  });
  if (result) {
    try {
      if (isFolder) {
        await deleteFolder(record.id);
      } else {
        await deleteFile(record.id);
      }
      toast.success('删除成功');
      reloadTable();
    } catch (error) {
      toast.error('删除失败');
    }
  }
}

async function batchMove() {
  const selectedItems = listData.value.filter(item => checkedIds.value.includes(item.id));
  if (selectedItems.length === 0) return;
  moveModalRef.value.openBatch(
    selectedItems.map(item => ({
      id: item.id,
      name: item.name,
      parent_id: currentPid.value,
      type: getFileCategory(item) === 'folder' ? 'folder' : 'file',
    })),
    currentPid.value
  );
}

async function batchDelete() {
  const result = await confirm.show({
    title: '警告',
    content: `你确定要删除选中的 ${checkedIds.value.length} 项吗？`,
    confirmVariant: 'destructive',
  });
  if (result) {
    try {
      // 分离文件和文件夹
      const selectedItems = listData.value.filter(item => checkedIds.value.includes(item.id));
      const folderIds = selectedItems.filter(item => getFileCategory(item) === 'folder').map(item => item.id);
      const fileIds = selectedItems.filter(item => getFileCategory(item) !== 'folder').map(item => item.id);

      // 并发删除
      const deletePromises = [
        ...folderIds.map(id => deleteFolder(id)),
        ...(fileIds.length > 0 ? [batchDeleteFiles(fileIds)] : []),
      ];

      await Promise.all(deletePromises);
      toast.success('删除成功');
      reloadTable();
    } catch (error) {
      toast.error('删除失败');
    }
  }
}

function getFileSvgIcon(item: any) {
  if (getFileCategory(item) === 'folder') return folderIcon;

  const ext = getFileExt(item);
  const mimeType = (item?.mime_type || '').toLowerCase();

  if (extIconMap[ext]) return extIconMap[ext];

  if (mimeType.startsWith('image/')) return resolveImageIcon(mimeType, ext);
  if (mimeType.startsWith('video/')) return videoIcon;
  if (mimeType.startsWith('audio/')) return mp3Icon;
  if (mimeType.includes('spreadsheet')) return excelIcon;
  if (mimeType.includes('presentation')) return powerpointIcon;
  if (mimeType.includes('word')) return wordIcon;
  if (mimeType.includes('pdf')) return pdfIcon;
  if (['doc', 'excel', 'ppt'].includes(getFileCategory(item))) return officeIcon;
  return fileIcon;
}

function formatTime(timeStr?: string) {
  if (!timeStr) return '';
  return formatToDateTime(timeStr);
}

function getKindLabel(kind: string) {
  const labels: Record<string, string> = {
    folder: '文件夹',
    image: '图片',
    doc: '文档',
    video: '视频',
    audio: '音频',
    excel: 'Excel',
    pdf: 'PDF',
    ppt: 'PPT',
    zip: '压缩包',
    txt: '文本',
    other: '文件',
  };
  return labels[kind] || '文件';
}

function handleActionSelect(key: string, record: any) {
  if (key === 'preview') {
    if (getFileCategory(record) === 'folder') {
      toast.error('文件夹不支持预览');
      return;
    }
    openPreview(record.object_key, record.name, record.mime_type, record.sizeFormat);
  }
  if (key === 'rename') {
    if (getFileCategory(record) !== 'folder') {
      toast.error('仅支持文件夹重命名');
      return;
    }
    folderModalRef.value.open('edit', record);
  }
  if (key === 'move') {
    moveModalRef.value.open({
      id: record.id,
      name: record.name,
      parent_id: currentPid.value,
      type: getFileCategory(record) === 'folder' ? 'folder' : 'file',
    });
  }
  if (key === 'copy_link') {
    if (getFileCategory(record) === 'folder') {
      toast.error('文件夹不支持复制链接');
      return;
    }
    if (!navigator.clipboard) {
      toast.error('当前浏览器不支持复制');
      return;
    }

    resolveDownloadUrl(record)
      .then(url => navigator.clipboard.writeText(url))
      .then(() => toast.success('链接已复制到剪贴板'))
      .catch(() => {
        toast.error('复制失败');
      });
  }
  if (key === 'download') handleDown(record);
  if (key === 'delete') handleDelete(record);
}

function handlePageSizeChange(pageSize: number) {
  pagination.pageSize = pageSize;
  pagination.page = 1;
  loadData();
}

function handleJumpPage() {
  if (jumpPage.value < 1) {
    jumpPage.value = 1;
  } else if (jumpPage.value > totalPages.value) {
    jumpPage.value = totalPages.value;
  }
  pagination.page = jumpPage.value;
  loadData();
}

onMounted(() => {
  loadData();
  loadStorageUsage();
});
</script>
