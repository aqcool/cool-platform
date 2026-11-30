<script setup lang="ts">
/**
 * 批量导入数据弹窗
 * 对标 coze-studio 的 BatchImportModal
 * 支持测试数据导入、线上数据导入（带 connector 选择）
 */
import { computed, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import { Upload, FileText, Loader2, Check, X } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { CONNECTOR_OPTIONS } from '../../constants/database-field';
import type { DatabaseField, DatabaseRecord } from '@/api/mindcore/v1/database';

interface Props {
  open: boolean;
  databaseId: string;
  tableType: 'draft' | 'online';
  tableFields: DatabaseField[];
  connectorId?: string;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void;
  (e: 'complete'): void;
}>();


const loading = shallowRef(false);
const step = shallowRef<'upload' | 'preview'>('upload');
const fileName = shallowRef('');
const fileData = shallowRef<Record<string, string>[]>([]);
const selectedConnector = shallowRef(props.connectorId || '');
const previewData = shallowRef<DatabaseRecord[]>([]);

const showConnectorSelect = computed(() => props.tableType === 'online');
const canSubmit = computed(() => fileData.value.length > 0 && (!showConnectorSelect.value || selectedConnector.value));
const previewRows = computed(() => previewData.value.slice(0, 5));

/**
 * 处理文件上传
 * TODO: 接入 xlsx 库解析 Excel/CSV
 */
async function handleFileUpload(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  
  if (!file) return;
  
  // 检查文件类型
  const validTypes = ['text/csv', 'application/vnd.ms-excel', 'application/json'];
  if (!validTypes.includes(file.type) && !file.name.endsWith('.csv') && !file.name.endsWith('.json')) {
    toast.error('请上传 CSV 或 JSON 文件');
    return;
  }
  
  loading.value = true;
  fileName.value = file.name;
  
  try {
    // TODO: 使用 xlsx 库解析文件
    // 模拟解析结果
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // 模拟数据
    fileData.value = [
      { name: '三体', section: '第一章', note: '宇宙很大' },
      { name: '人类简史', section: '第二章', note: '历史有趣' },
      { name: '深度工作', section: '第三章', note: '专注重要' },
    ];
    
    // 转换为 DatabaseRecord 格式
    previewData.value = fileData.value.map((row, i) => ({
      id: `preview_${i}`,
      values: row,
    }));
    
    step.value = 'preview';
    toast.success('文件已解析');
  } catch (error: any) {
    toast.error(`解析失败: ${error.message || '未知错误'}`);
    fileName.value = '';
  } finally {
    loading.value = false;
  }
}

/**
 * 提交导入
 */
async function handleSubmit() {
  if (!canSubmit.value) {
    toast.warning('请上传文件并选择平台来源');
    return;
  }
  
  loading.value = true;
  try {
    // TODO: 调用后端 API 导入数据
    // await UpdateDatabaseRecords(props.databaseId, {
    //   record_data_add: previewData.value,
    // });
    
    await new Promise(resolve => setTimeout(resolve, 1500));
    
    toast.success(`已导入 ${previewData.value.length} 条记录`);
    emit('complete');
    handleClose();
  } catch (error: any) {
    toast.error(`导入失败: ${error.message || '未知错误'}`);
  } finally {
    loading.value = false;
  }
}

function handleClose() {
  emit('update:open', false);
  step.value = 'upload';
  fileName.value = '';
  fileData.value = [];
  previewData.value = [];
}

function resetUpload() {
  step.value = 'upload';
  fileName.value = '';
  fileData.value = [];
  previewData.value = [];
}
</script>

<template>
  <Dialog :open="open" @update:open="$emit('update:open', $event)">
    <DialogContent class="w-[600px] max-w-[calc(100vw-48px)]">
      <DialogHeader>
        <DialogTitle class="text-lg">
          {{ tableType === 'draft' ? '导入测试数据' : '导入线上数据' }}
        </DialogTitle>
      </DialogHeader>
      
      <!-- Upload Step -->
      <div v-if="step === 'upload'" class="flex min-h-[320px] flex-col items-center justify-center gap-4">
        <div class="flex h-16 w-16 items-center justify-center rounded-2xl bg-indigo-100">
          <Upload class="size-8 text-indigo-600" />
        </div>
        
        <div class="text-center">
          <h3 class="text-base font-semibold">上传数据文件</h3>
          <p class="text-sm text-muted-foreground">支持 CSV、JSON 格式</p>
        </div>
        
        <div class="w-full max-w-sm">
          <Label class="sr-only">数据文件</Label>
          <Input
            type="file"
            accept=".csv,.json"
            class="cursor-pointer"
            :disabled="loading"
            @change="handleFileUpload"
          />
        </div>
        
        <div v-if="loading" class="flex items-center gap-2 text-sm text-muted-foreground">
          <Loader2 class="size-4 animate-spin" />
          <span>正在解析...</span>
        </div>
      </div>
      
      <!-- Preview Step -->
      <div v-else class="space-y-4">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <FileText class="size-4 text-indigo-600" />
            <span class="text-sm font-medium">{{ fileName }}</span>
            <span class="text-xs text-muted-foreground">({{ fileData.length }} 条记录)</span>
          </div>
          <Button variant="ghost" size="sm" class="h-7 text-xs" @click="resetUpload">
            重新上传
          </Button>
        </div>
        
        <Separator />
        
        <!-- Connector Select (线上数据) -->
        <div v-if="showConnectorSelect" class="space-y-1.5">
          <Label class="text-xs">平台来源 <span class="text-red-500">*</span></Label>
          <Select v-model="selectedConnector">
            <SelectTrigger class="h-9">
              <SelectValue placeholder="选择平台来源" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="opt in CONNECTOR_OPTIONS" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </SelectItem>
            </SelectContent>
          </Select>
          <p class="text-xs text-muted-foreground">线上数据需标记来源平台</p>
        </div>
        
        <Separator />
        
        <div class="space-y-2">
          <h4 class="text-sm font-semibold">数据预览（前 5 条）</h4>
          <div class="rounded-lg border overflow-auto max-h-48">
            <Table>
              <TableHeader>
                <TableRow class="bg-gray-50">
                  <TableHead v-for="field in tableFields" :key="field.id || field.name" class="text-xs font-medium">
                    {{ field.desc || field.name }}
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="(row, i) in previewRows" :key="i">
                  <TableCell v-for="field in tableFields" :key="field.id || field.name" class="text-xs">
                    {{ row.values[field.name] || '-' }}
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </div>
      </div>
      
      <DialogFooter class="gap-2">
        <Button variant="outline" size="sm" @click="handleClose">
          取消
        </Button>
        <Button
          v-if="step === 'preview'"
          size="sm"
          class="gap-1.5 bg-indigo-600 hover:bg-indigo-700"
          :disabled="!canSubmit || loading"
          @click="handleSubmit"
        >
          <Loader2 v-if="loading" class="size-3.5 animate-spin" />
          <Check v-else class="size-3.5" />
          <span>确认导入</span>
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>