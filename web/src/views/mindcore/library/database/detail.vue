<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, shallowRef, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { ArrowLeft, Database, Pencil, Plus, RefreshCw, Save, Trash2, SquarePen, Upload, Trash } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Spinner } from '@/components/ui/spinner';
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import {
  GetDatabase,
  UpdateDatabase,
  ListDatabaseRecords,
  UpdateDatabaseRecords,
  ResetDatabaseRecords,
  type Database as DatabaseInfo,
  type DatabaseField,
  type DatabaseRecord,
} from '@/api/mindcore/v1/database';
import DatabaseEditDialog from '../components/DatabaseEditDialog.vue';
import DismissibleBanner from './components/DismissibleBanner.vue';
import BatchImportModal from './components/BatchImportModal.vue';

const route = useRoute();
const router = useRouter();

const databaseId = computed(() => String(route.query.id || route.params.id || ''));
const loading = shallowRef(false);
const recordsLoading = shallowRef(false);
const rowDialogOpen = shallowRef(false);
const rowSaving = shallowRef(false);
const editingRowId = shallowRef('');
const databaseInfo = shallowRef<DatabaseInfo | null>(null);
const records = shallowRef<DatabaseRecord[]>([]);
const rowForm = reactive<Record<string, string>>({});
const activeTab = shallowRef<'structure' | 'draft' | 'online'>('structure');
const editDialogRef = shallowRef<InstanceType<typeof DatabaseEditDialog> | null>(null);
const selectedRowIds = shallowRef<Set<string>>(new Set());
const rwModeChanging = shallowRef(false);
const importModalOpen = shallowRef(false);

// ResizeObserver for table height auto-adaptation
const tableContainerRef = shallowRef<HTMLDivElement | null>(null);
const tableScrollHeight = shallowRef<number>(400);
let resizeObserver: ResizeObserver | null = null;

// Read-only mode: creator_id !== userId || !!version
// TODO: Replace with actual user ID from auth system
const currentUserId = shallowRef<string>('');
const isReadOnlyMode = computed(() => {
  if (!databaseInfo.value) return false;
  // If viewing a specific version, it's read-only
  if (databaseInfo.value.version) return true;
  // If not the creator, it's read-only
  if (databaseInfo.value.creator_id && currentUserId.value && databaseInfo.value.creator_id !== currentUserId.value) {
    return true;
  }
  return false;
});

// Pagination
const currentPage = shallowRef(1);
const pageSize = shallowRef(20);
const totalRecords = shallowRef(0);

const fieldTypeLabel: Record<number, string> = {
  1: '文本',
  2: '整数',
  3: '日期',
  4: '小数',
  5: '布尔',
};

const rwModeOptions = [
  { value: 1, label: '单用户读写' },
  { value: 2, label: '只读' },
  { value: 3, label: '多人读写' },
];

const fields = computed<DatabaseField[]>(() => databaseInfo.value?.field_list || []);
const editableFields = computed(() => fields.value.filter(field => !field.is_system_field));
const requiredFields = computed(() => editableFields.value.filter(field => field.must_required));
const dialogTitle = computed(() => editingRowId.value ? '编辑记录' : '新增记录');
const currentRwMode = computed(() => databaseInfo.value?.rw_mode || 3);
const selectedCount = computed(() => selectedRowIds.value.size);
const recordCount = computed(() => databaseInfo.value?.record_count || records.value.length);

// Watch tab changes to reload data
watch(activeTab, (newTab) => {
  if (newTab === 'draft' || newTab === 'online') {
    loadRecords();
  }
});

// Watch pagination changes
watch([currentPage, pageSize], () => {
  if (activeTab.value === 'draft' || activeTab.value === 'online') {
    loadRecords();
  }
});

function formatDate(dateStr?: string) {
  if (!dateStr) return '-';
  return new Date(dateStr).toLocaleString('zh-CN').replace(/\//g, '-');
}

function getCell(record: DatabaseRecord, field: DatabaseField) {
  return record.values?.[field.name] || '';
}

async function loadDatabase() {
  if (!databaseId.value) {
    toast.error('缺少数据库 ID');
    router.push('/mindcore/library?tab=database');
    return;
  }
  loading.value = true;
  try {
    databaseInfo.value = await GetDatabase(databaseId.value);
  } catch (error: any) {
    toast.error(`加载数据表失败: ${error.message || '未知错误'}`);
  } finally {
    loading.value = false;
  }
}

function recordTableType(): 'draft' | 'online' {
  return activeTab.value === 'online' ? 'online' : 'draft';
}

async function loadRecords() {
  if (!databaseId.value) return;
  recordsLoading.value = true;
  try {
    const res = await ListDatabaseRecords(databaseId.value, {
      page: currentPage.value,
      page_size: pageSize.value,
      table_type: recordTableType(),
    });
    records.value = res.items || [];
    totalRecords.value = res.total || 0;
  } catch (error: any) {
    toast.error(`加载记录失败: ${error.message || '未知错误'}`);
  } finally {
    recordsLoading.value = false;
  }
}

function resetRowForm() {
  Object.keys(rowForm).forEach(key => delete rowForm[key]);
  editableFields.value.forEach(field => {
    rowForm[field.name] = '';
  });
}

function openCreateRow() {
  editingRowId.value = '';
  resetRowForm();
  rowDialogOpen.value = true;
}

function openImportModal() {
  importModalOpen.value = true;
}

function openEditRow(record: DatabaseRecord) {
  editingRowId.value = record.id || '';
  resetRowForm();
  editableFields.value.forEach(field => {
    rowForm[field.name] = record.values?.[field.name] || '';
  });
  rowDialogOpen.value = true;
}

function validateRow() {
  const missing = requiredFields.value.find(field => !rowForm[field.name]?.trim());
  if (missing) {
    toast.warning(`请填写必填字段：${missing.desc || missing.name}`);
    return false;
  }
  return true;
}

async function saveRow() {
  if (!validateRow()) return;
  rowSaving.value = true;
  try {
    const payload = {
      id: editingRowId.value || undefined,
      values: Object.fromEntries(editableFields.value.map(field => [field.name, rowForm[field.name] || ''])),
    };
    const tableType = recordTableType();
    if (editingRowId.value) {
      await UpdateDatabaseRecords(databaseId.value, { record_data_alter: [payload], table_type: tableType });
      toast.success('记录已更新');
    } else {
      await UpdateDatabaseRecords(databaseId.value, { record_data_add: [payload], table_type: tableType });
      toast.success('记录已新增');
    }
    rowDialogOpen.value = false;
    await reloadAll();
  } catch (error: any) {
    toast.error(`保存失败: ${error.message || '未知错误'}`);
  } finally {
    rowSaving.value = false;
  }
}

async function deleteRow(record: DatabaseRecord) {
  if (!record.id) return;
  if (!confirm('确定要删除此条记录吗？')) return;
  try {
    await UpdateDatabaseRecords(databaseId.value, {
      record_data_delete: [{ id: record.id, values: {} }],
      table_type: recordTableType(),
    });
    toast.success('记录已删除');
    await reloadAll();
  } catch (error: any) {
    toast.error(`删除失败: ${error.message || '未知错误'}`);
  }
}

function handleEditBasicInfo() {
  if (!databaseInfo.value) return;
  editDialogRef.value?.openModal({
    id: databaseInfo.value.id,
    refId: databaseInfo.value.id,
    ref_id: databaseInfo.value.id,
  });
}

async function handleRwModeChange(mode: number) {
  if (!databaseInfo.value || rwModeChanging.value) return;
  rwModeChanging.value = true;
  try {
    await UpdateDatabase(databaseInfo.value.id, { rw_mode: mode });
    await loadDatabase();
    toast.success('读写模式已更新');
  } catch (error: any) {
    toast.error(`更新失败: ${error.message || '未知错误'}`);
  } finally {
    rwModeChanging.value = false;
  }
}

function toggleRowSelect(id: string) {
  const next = new Set(selectedRowIds.value);
  if (next.has(id)) next.delete(id); else next.add(id);
  selectedRowIds.value = next;
}

function toggleAllSelect() {
  if (selectedRowIds.value.size === records.value.length) {
    selectedRowIds.value = new Set();
  } else {
    selectedRowIds.value = new Set(records.value.map(r => r.id).filter(Boolean) as string[]);
  }
}

async function batchDeleteRows() {
  if (selectedRowIds.value.size === 0) return;
  if (!confirm(`确定要删除选中的 ${selectedRowIds.value.size} 条记录吗？`)) return;
  try {
    const deletes = Array.from(selectedRowIds.value).map(id => ({ id, values: {} }));
    await UpdateDatabaseRecords(databaseId.value, { record_data_delete: deletes, table_type: recordTableType() });
    toast.success(`已删除 ${deletes.length} 条记录`);
    selectedRowIds.value = new Set();
    await reloadAll();
  } catch (error: any) {
    toast.error(`批量删除失败: ${error.message || '未知错误'}`);
  }
}

async function clearAllRecords() {
  if (!confirm('确定要清空所有记录吗？此操作不可恢复。')) return;
  try {
    await ResetDatabaseRecords(databaseId.value, recordTableType());
    toast.success('已清空所有记录');
    await reloadAll();
  } catch (error: any) {
    toast.error(`清空失败: ${error.message || '未知错误'}`);
  }
}

function handleEditDialogReload() {
  reloadAll();
}

async function reloadAll() {
  selectedRowIds.value = new Set();
  currentPage.value = 1;
  await Promise.all([loadDatabase(), loadRecords()]);
}

function handleBack() {
  router.push('/mindcore/library?tab=database');
}

function handlePageChange(page: number) {
  currentPage.value = page;
}

function handlePageSizeChange(size: number) {
  pageSize.value = size;
  currentPage.value = 1;
}

// Initialize ResizeObserver for dynamic table height
function initResizeObserver() {
  if (!tableContainerRef.value) return;
  
  resizeObserver = new ResizeObserver((entries) => {
    for (const entry of entries) {
      const height = entry.contentRect.height;
      // Calculate scroll height: container height - header (40px) - pagination (48px) - padding
      tableScrollHeight.value = Math.max(200, height - 40 - 48 - 16);
    }
  });
  
  resizeObserver.observe(tableContainerRef.value);
}

onMounted(() => {
  reloadAll();
  // Initialize ResizeObserver after DOM is ready
  setTimeout(initResizeObserver, 100);
});

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect();
    resizeObserver = null;
  }
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col bg-gray-50">
    <!-- Header (64px) -->
    <div class="flex h-16 shrink-0 items-center justify-between border-b border-gray-200 bg-white px-4 py-3">
      <div class="flex min-w-0 items-center gap-2">
        <Button variant="ghost" size="icon" class="size-8" @click="handleBack">
          <ArrowLeft class="size-4" />
        </Button>
        
        <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-linear-to-br from-indigo-400 to-purple-500 text-white">
          <Database class="size-4" />
        </div>
        
        <div class="min-w-0 flex flex-col">
          <div class="flex items-center gap-1">
            <h1 class="truncate text-sm font-medium text-gray-900">
              {{ databaseInfo?.name || '数据表' }}
            </h1>
            <Button variant="ghost" size="icon" class="size-6" @click="handleEditBasicInfo">
              <Pencil class="size-3 text-gray-400" />
            </Button>
          </div>
          <p class="truncate text-xs text-gray-500">
            {{ databaseInfo?.table_desc || '暂无描述' }}
          </p>
        </div>
      </div>
      
      <div class="flex items-center gap-2">
        <Select :model-value="currentRwMode" :disabled="rwModeChanging" @update:model-value="handleRwModeChange">
          <SelectTrigger class="h-8 w-32">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="item in rwModeOptions" :key="item.value" :value="item.value">
              {{ item.label }}
            </SelectItem>
          </SelectContent>
        </Select>
        
        <Button variant="outline" size="sm" class="h-8 gap-1.5" @click="reloadAll">
          <RefreshCw class="size-3.5" />
          刷新
        </Button>
        
        <Button 
          size="sm" 
          class="h-8 gap-1.5 bg-gray-900 hover:bg-gray-800" 
          :disabled="isReadOnlyMode"
          @click="openCreateRow"
        >
          <Plus class="size-3.5" />
          新增记录
        </Button>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="flex flex-1 items-center justify-center">
      <Spinner class="size-8" />
    </div>

    <!-- Tabs -->
    <div v-else class="flex min-h-0 flex-1 flex-col overflow-hidden px-4 pt-4">
      <Tabs v-model="activeTab" class="flex min-h-0 flex-1 flex-col">
        <div class="flex items-center justify-between">
          <TabsList class="h-9 w-fit">
            <TabsTrigger value="structure" class="h-8 px-4 text-sm">表结构</TabsTrigger>
            <TabsTrigger value="draft" class="h-8 px-4 text-sm">测试数据</TabsTrigger>
            <TabsTrigger value="online" class="h-8 px-4 text-sm">线上数据</TabsTrigger>
          </TabsList>
          
          <div class="flex items-center gap-3">
            <Badge variant="secondary" class="text-xs">
              {{ recordCount }} 行
            </Badge>
            
            <Button
              v-if="activeTab === 'structure'"
              variant="outline"
              size="sm"
              class="h-8 gap-1.5"
              :disabled="isReadOnlyMode"
              @click="handleEditBasicInfo"
            >
              <SquarePen class="size-3.5" />
              编辑表结构
            </Button>
          </div>
        </div>

        <!-- Structure Tab -->
        <TabsContent value="structure" class="flex-1 overflow-auto pt-4">
          <div class="rounded-lg border border-gray-200 bg-white">
            <Table>
              <TableHeader class="sticky top-0 z-10 bg-gray-50">
                <TableRow>
                  <TableHead class="w-48 font-medium text-gray-600">字段名</TableHead>
                  <TableHead class="w-28 font-medium text-gray-600">类型</TableHead>
                  <TableHead class="font-medium text-gray-600">说明</TableHead>
                  <TableHead class="w-24 text-center font-medium text-gray-600">必填</TableHead>
                  <TableHead class="w-20 text-center font-medium text-gray-600">系统</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="fields.length === 0">
                  <TableCell colspan="5" class="h-24 text-center text-gray-400">
                    暂无字段
                  </TableCell>
                </TableRow>
                <TableRow v-for="field in fields" :key="field.id || field.name" class="hover:bg-gray-50">
                  <TableCell class="font-medium text-gray-900">{{ field.name }}</TableCell>
                  <TableCell>
                    <Badge variant="outline" class="text-xs">
                      {{ fieldTypeLabel[field.type] || '文本' }}
                    </Badge>
                  </TableCell>
                  <TableCell class="text-gray-500">{{ field.desc || '-' }}</TableCell>
                  <TableCell class="text-center">
                    <Badge v-if="field.must_required" variant="destructive" class="text-xs">
                      必填
                    </Badge>
                    <span v-else class="text-gray-300">-</span>
                  </TableCell>
                  <TableCell class="text-center">
                    <Badge v-if="field.is_system_field" variant="secondary" class="text-xs bg-indigo-50 text-indigo-600">
                      系统
                    </Badge>
                    <span v-else class="text-gray-300">-</span>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </TabsContent>

        <!-- Draft Data Tab -->
        <TabsContent value="draft" class="flex min-h-0 flex-1 flex-col pt-4">
          <DismissibleBanner
            type="info"
            persistent-key="database-draft-banner"
          >
            测试数据仅在 Bot 调试时使用，发布后不会影响线上数据。
          </DismissibleBanner>
          
          <!-- Tool buttons bar -->
          <div class="mb-3 flex items-center gap-2">
            <Button 
              variant="outline" 
              size="sm" 
              class="h-8 gap-1.5" 
              :disabled="isReadOnlyMode"
              @click="openCreateRow"
            >
              <Plus class="size-3.5" />
              新增记录
            </Button>
            <Button 
              variant="outline" 
              size="sm" 
              class="h-8 gap-1.5" 
              :disabled="isReadOnlyMode"
              @click="openImportModal"
            >
              <Upload class="size-3.5" />
              导入
            </Button>
            <Button 
              variant="outline" 
              size="sm" 
              class="h-8 gap-1.5 text-red-600 hover:bg-red-50" 
              :disabled="isReadOnlyMode"
              @click="clearAllRecords"
            >
              <Trash class="size-3.5" />
              清空
            </Button>
            <Button variant="ghost" size="sm" class="h-8 gap-1.5 ml-auto" @click="loadRecords">
              <RefreshCw class="size-3.5" />
              刷新
            </Button>
          </div>
          
          <!-- Batch delete toolbar -->
          <div v-if="selectedCount > 0" class="mb-3 flex items-center gap-3 rounded-lg bg-blue-50 px-4 py-2.5 text-sm">
            <span class="font-medium text-blue-700">已选 {{ selectedCount }} 条</span>
            <Button 
              variant="destructive" 
              size="sm" 
              class="h-7 gap-1" 
              :disabled="isReadOnlyMode"
              @click="batchDeleteRows"
            >
              <Trash2 class="size-3.5" />
              批量删除
            </Button>
            <Button variant="ghost" size="sm" class="h-7 text-blue-600 hover:bg-blue-100" @click="selectedRowIds = new Set()">
              取消选择
            </Button>
          </div>
          
          <div ref="tableContainerRef" class="flex-1 overflow-hidden rounded-lg border border-gray-200 bg-white">
            <div class="overflow-auto" :style="{ maxHeight: `${tableScrollHeight}px` }">
            <Table>
              <TableHeader class="sticky top-0 z-10 bg-gray-50">
                <TableRow>
                  <TableHead class="w-10">
                    <input
                      type="checkbox"
                      class="size-4 rounded border-gray-300"
                      :checked="selectedCount === records.length && records.length > 0"
                      @change="toggleAllSelect"
                    />
                  </TableHead>
                  <TableHead v-for="field in fields" :key="field.id || field.name" class="min-w-36 font-medium text-gray-600">
                    {{ field.desc || field.name }}
                  </TableHead>
                  <TableHead class="sticky right-0 w-28 bg-gray-50 text-right font-medium text-gray-600">
                    操作
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="recordsLoading">
                  <TableCell :colspan="fields.length + 2" class="h-32 text-center text-gray-400">
                    正在加载...
                  </TableCell>
                </TableRow>
                <TableRow v-else-if="records.length === 0">
                  <TableCell :colspan="fields.length + 2" class="h-32 text-center text-gray-400">
                    暂无记录，点击上方「新增记录」添加数据
                  </TableCell>
                </TableRow>
                <TableRow v-for="record in records" v-else :key="record.id" class="hover:bg-gray-50">
                  <TableCell>
                    <input
                      type="checkbox"
                      class="size-4 rounded border-gray-300"
                      :checked="selectedRowIds.has(record.id!)"
                      @change="toggleRowSelect(record.id!)"
                    />
                  </TableCell>
                  <TableCell v-for="field in fields" :key="field.id || field.name" class="max-w-56 truncate text-gray-700">
                    {{ getCell(record, field) || '-' }}
                  </TableCell>
                  <TableCell class="sticky right-0 bg-white text-right">
                    <Button 
                      variant="ghost" 
                      size="icon" 
                      class="size-7 hover:bg-gray-100" 
                      :disabled="isReadOnlyMode"
                      @click="openEditRow(record)"
                    >
                      <Pencil class="size-3.5 text-gray-500" />
                    </Button>
                    <Button 
                      variant="ghost" 
                      size="icon" 
                      class="size-7 hover:bg-red-50" 
                      :disabled="isReadOnlyMode"
                      @click="deleteRow(record)"
                    >
                      <Trash2 class="size-3.5 text-red-500" />
                    </Button>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
            </div>
          </div>
          
          <!-- Pagination -->
          <div v-if="totalRecords > 0" class="mt-3 flex items-center justify-between text-sm text-gray-500">
            <div class="flex items-center gap-2">
              <span>每页</span>
              <Select :model-value="pageSize" @update:model-value="handlePageSizeChange">
                <SelectTrigger class="h-7 w-16">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem :value="20">20</SelectItem>
                  <SelectItem :value="50">50</SelectItem>
                  <SelectItem :value="100">100</SelectItem>
                </SelectContent>
              </Select>
              <span>条</span>
            </div>
            <div class="flex items-center gap-1">
              <Button
                variant="outline"
                size="sm"
                class="h-7 w-7 p-0"
                :disabled="currentPage <= 1"
                @click="handlePageChange(currentPage - 1)"
              >
                ‹
              </Button>
              <span class="px-2">{{ currentPage }} / {{ Math.ceil(totalRecords / pageSize) || 1 }}</span>
              <Button
                variant="outline"
                size="sm"
                class="h-7 w-7 p-0"
                :disabled="currentPage >= Math.ceil(totalRecords / pageSize)"
                @click="handlePageChange(currentPage + 1)"
              >
                ›
              </Button>
            </div>
          </div>
        </TabsContent>

        <!-- Online Data Tab -->
        <TabsContent value="online" class="flex min-h-0 flex-1 flex-col pt-4">
          <DismissibleBanner
            type="warning"
            persistent-key="database-online-banner"
          >
            线上数据为正式环境数据，修改将直接影响已发布的 Bot，请谨慎操作。
          </DismissibleBanner>
          
          <!-- Tool buttons bar -->
          <div class="mb-3 flex items-center gap-2">
            <Button variant="outline" size="sm" class="h-8 gap-1.5" disabled>
              <Plus class="size-3.5" />
              新增记录
            </Button>
            <Button variant="outline" size="sm" class="h-8 gap-1.5" disabled>
              <Upload class="size-3.5" />
              导入
            </Button>
            <Button variant="ghost" size="sm" class="h-8 gap-1.5 ml-auto" @click="loadRecords">
              <RefreshCw class="size-3.5" />
              刷新
            </Button>
          </div>
          
          <div class="flex-1 overflow-hidden rounded-lg border border-gray-200 bg-white">
            <div class="overflow-auto" :style="{ maxHeight: `${tableScrollHeight}px` }">
            <Table>
              <TableHeader class="sticky top-0 z-10 bg-gray-50">
                <TableRow>
                  <TableHead v-for="field in fields" :key="field.id || field.name" class="min-w-36 font-medium text-gray-600">
                    {{ field.desc || field.name }}
                  </TableHead>
                  <TableHead class="sticky right-0 w-28 bg-gray-50 text-right font-medium text-gray-600">
                    操作
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="recordsLoading">
                  <TableCell :colspan="fields.length + 1" class="h-32 text-center text-gray-400">
                    正在加载...
                  </TableCell>
                </TableRow>
                <TableRow v-else-if="records.length === 0">
                  <TableCell :colspan="fields.length + 1" class="h-32 text-center text-gray-400">
                    暂无线上数据
                  </TableCell>
                </TableRow>
                <TableRow v-for="record in records" v-else :key="record.id" class="hover:bg-gray-50">
                  <TableCell v-for="field in fields" :key="field.id || field.name" class="max-w-56 truncate text-gray-700">
                    {{ getCell(record, field) || '-' }}
                  </TableCell>
                  <TableCell class="sticky right-0 bg-white text-right">
                    <Button variant="ghost" size="icon" class="size-7 hover:bg-gray-100" disabled>
                      <Pencil class="size-3.5 text-gray-400" />
                    </Button>
                    <Button variant="ghost" size="icon" class="size-7 hover:bg-red-50" disabled>
                      <Trash2 class="size-3.5 text-gray-400" />
                    </Button>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
            </div>
          </div>
          
          <!-- Pagination -->
          <div v-if="totalRecords > 0" class="mt-3 flex items-center justify-between text-sm text-gray-500">
            <div class="flex items-center gap-2">
              <span>每页</span>
              <Select :model-value="pageSize" @update:model-value="handlePageSizeChange">
                <SelectTrigger class="h-7 w-16">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem :value="20">20</SelectItem>
                  <SelectItem :value="50">50</SelectItem>
                  <SelectItem :value="100">100</SelectItem>
                </SelectContent>
              </Select>
              <span>条</span>
            </div>
            <div class="flex items-center gap-1">
              <Button
                variant="outline"
                size="sm"
                class="h-7 w-7 p-0"
                :disabled="currentPage <= 1"
                @click="handlePageChange(currentPage - 1)"
              >
                ‹
              </Button>
              <span class="px-2">{{ currentPage }} / {{ Math.ceil(totalRecords / pageSize) || 1 }}</span>
              <Button
                variant="outline"
                size="sm"
                class="h-7 w-7 p-0"
                :disabled="currentPage >= Math.ceil(totalRecords / pageSize)"
                @click="handlePageChange(currentPage + 1)"
              >
                ›
              </Button>
            </div>
          </div>
        </TabsContent>
      </Tabs>
    </div>

    <!-- Row Edit Dialog -->
    <Dialog :open="rowDialogOpen" @update:open="rowDialogOpen = $event">
      <DialogScrollContent class="w-140 max-w-140">
        <DialogHeader>
          <DialogTitle class="text-lg">{{ dialogTitle }}</DialogTitle>
        </DialogHeader>
        
        <div class="max-h-[50vh] space-y-4 overflow-y-auto py-2">
          <div v-for="field in editableFields" :key="field.id || field.name" class="space-y-1.5">
            <label class="text-sm font-medium text-gray-700">
              {{ field.desc || field.name }}
              <span v-if="field.must_required" class="text-red-500">*</span>
            </label>
            <Textarea
              v-if="field.type === 1"
              :value="rowForm[field.name]"
              rows="2"
              :placeholder="`请输入${field.desc || field.name}`"
              class="resize-none"
              @input="rowForm[field.name] = ($event.target as HTMLTextAreaElement).value"
            />
            <Input
              v-else
              :value="rowForm[field.name]"
              :type="field.type === 2 || field.type === 4 ? 'number' : field.type === 3 ? 'date' : 'text'"
              :placeholder="`请输入${field.desc || field.name}`"
              @input="rowForm[field.name] = ($event.target as HTMLInputElement).value"
            />
          </div>
        </div>
        
        <DialogFooter class="gap-2">
          <Button type="button" variant="outline" size="sm" @click="rowDialogOpen = false">
            取消
          </Button>
          <Button type="button" size="sm" class="gap-1.5" :disabled="rowSaving" @click="saveRow">
            <Save class="size-4" />
            保存
          </Button>
        </DialogFooter>
      </DialogScrollContent>
    </Dialog>

    <!-- Edit Basic Info Dialog -->
    <DatabaseEditDialog ref="editDialogRef" @reload-table="handleEditDialogReload" />

    <!-- Batch Import Modal -->
    <BatchImportModal
      v-model:open="importModalOpen"
      :database-id="databaseId"
      :fields="fields"
      :table-type="activeTab === 'online' ? 'online' : 'draft'"
      @success="reloadAll"
    />
  </div>
</template>
