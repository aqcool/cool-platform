<script setup lang="ts">
/**
 * Excel 导入创建数据表组件
 * 对标 coze-studio 的 DatabaseCreateFromExcel
 * 从 Excel 文件导入数据并创建数据表
 */
import { computed, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import { FileSpreadsheet, Upload, Loader2, Check, X } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { DatabaseField, DatabaseFieldType } from '@/api/mindcore/v1/database';

const emit = defineEmits<{
  (e: 'cancel'): void;
  (e: 'submit', data: { name: string; desc: string; field_list: DatabaseField[] }): void;
}>();


const loading = shallowRef(false);
const step = shallowRef<'upload' | 'preview'>('upload');
const fileName = shallowRef('');
const fileData = shallowRef<string[][]>([]);
const headers = shallowRef<string[]>([]);
const tableName = shallowRef('');
const tableDesc = shallowRef('');
const fieldMappings = shallowRef<{ excelColumn: string; fieldName: string; fieldType: DatabaseFieldType }[]>([]);

const fieldTypeOptions = [
  { value: 1, label: '文本' },
  { value: 2, label: '整数' },
  { value: 4, label: '小数' },
  { value: 3, label: '日期' },
  { value: 5, label: '布尔' },
];

const previewRows = computed(() => fileData.value.slice(0, 5));
const canSubmit = computed(() => tableName.value.trim() && fieldMappings.value.every(m => m.fieldName.trim()));

/**
 * 处理文件上传
 * TODO: 接入 xlsx 库解析 Excel
 */
async function handleFileUpload(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  
  if (!file) return;
  
  // 检查文件类型
  const validTypes = ['application/vnd.ms-excel', 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'];
  if (!validTypes.includes(file.type) && !file.name.endsWith('.xlsx') && !file.name.endsWith('.xls')) {
    toast.error('请上传 Excel 文件 (.xlsx 或 .xls)');
    return;
  }
  
  loading.value = true;
  fileName.value = file.name;
  
  try {
    // TODO: 使用 xlsx 库解析 Excel
    // 模拟解析结果
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // 模拟数据
    headers.value = ['书名', '章节', '笔记', '创建时间'];
    fileData.value = [
      ['三体', '第一章', '宇宙很大', '2024-01-01'],
      ['人类简史', '第二章', '历史有趣', '2024-01-02'],
      ['深度工作', '第三章', '专注重要', '2024-01-03'],
    ];
    
    // 自动生成字段映射
    fieldMappings.value = headers.value.map((h, i) => ({
      excelColumn: h,
      fieldName: h.toLowerCase().replace(/\s+/g, '_'),
      fieldType: i === headers.value.length - 1 ? 3 : 1, // 最后一个设为日期
    }));
    
    tableName.value = file.name.replace(/\.(xlsx|xls)$/, '');
    step.value = 'preview';
    toast.success('文件已解析');
  } catch (error: any) {
    toast.error(`解析失败: ${error.message || '未知错误'}`);
    fileName.value = '';
  } finally {
    loading.value = false;
  }
}

function handleCancel() {
  emit('cancel');
}

async function handleSubmit() {
  if (!canSubmit.value) {
    toast.warning('请填写表名和字段映射');
    return;
  }
  
  loading.value = true;
  try {
    const fieldList: DatabaseField[] = fieldMappings.value.map((m, i) => ({
      id: Date.now() + i,
      name: m.fieldName.trim(),
      desc: m.excelColumn,
      type: m.fieldType,
      must_required: i === 0, // 第一列默认必填
      is_system_field: false,
    }));
    
    emit('submit', {
      name: tableName.value.trim(),
      desc: tableDesc.value.trim() || `从 ${fileName.value} 导入`,
      field_list: fieldList,
    });
  } finally {
    loading.value = false;
  }
}

function resetUpload() {
  step.value = 'upload';
  fileName.value = '';
  fileData.value = [];
  headers.value = [];
  tableName.value = '';
  tableDesc.value = '';
  fieldMappings.value = [];
}
</script>

<template>
  <div class="flex min-h-[480px] flex-col">
    <!-- Upload Step -->
    <div v-if="step === 'upload'" class="flex flex-1 flex-col items-center justify-center gap-4">
      <div class="flex h-16 w-16 items-center justify-center rounded-2xl bg-indigo-100">
        <FileSpreadsheet class="size-8 text-indigo-600" />
      </div>
      
      <div class="text-center">
        <h3 class="text-lg font-semibold">从 Excel 创建数据表</h3>
        <p class="text-sm text-muted-foreground">上传 Excel 文件，自动解析列结构生成数据表</p>
      </div>
      
      <div class="w-full max-w-md">
        <Label class="sr-only">Excel 文件</Label>
        <Input
          type="file"
          accept=".xlsx,.xls"
          class="cursor-pointer"
          :disabled="loading"
          @change="handleFileUpload"
        />
      </div>
      
      <div v-if="loading" class="flex items-center gap-2 text-sm text-muted-foreground">
        <Loader2 class="size-4 animate-spin" />
        <span>正在解析...</span>
      </div>
      
      <Button variant="outline" size="sm" @click="handleCancel">
        取消
      </Button>
    </div>
    
    <!-- Preview Step -->
    <div v-else class="flex flex-1 flex-col gap-4 overflow-hidden">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <FileSpreadsheet class="size-4 text-indigo-600" />
          <span class="text-sm font-medium">{{ fileName }}</span>
        </div>
        <Button variant="ghost" size="sm" class="h-7 text-xs" @click="resetUpload">
          重新上传
        </Button>
      </div>
      
      <Separator />
      
      <div class="space-y-3">
        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <Label class="text-xs">数据表名称 <span class="text-red-500">*</span></Label>
            <Input v-model="tableName" placeholder="请输入表名" class="h-9" />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs">描述</Label>
            <Input v-model="tableDesc" placeholder="可选" class="h-9" />
          </div>
        </div>
      </div>
      
      <Separator />
      
      <div class="space-y-2">
        <h4 class="text-sm font-semibold">字段映射</h4>
        <p class="text-xs text-muted-foreground">Excel 列 → 数据表字段</p>
        
        <div class="rounded-lg border">
          <Table>
            <TableHeader>
              <TableRow class="bg-gray-50">
                <TableHead class="w-40 text-xs font-medium">Excel 列名</TableHead>
                <TableHead class="text-xs font-medium">字段名</TableHead>
                <TableHead class="w-28 text-xs font-medium">类型</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="(mapping, i) in fieldMappings" :key="i">
                <TableCell class="text-sm text-gray-600">{{ mapping.excelColumn }}</TableCell>
                <TableCell>
                  <Input v-model="mapping.fieldName" placeholder="field_name" class="h-8 text-xs" />
                </TableCell>
                <TableCell>
                  <select v-model="mapping.fieldType" class="h-8 w-full rounded border px-2 text-xs">
                    <option v-for="opt in fieldTypeOptions" :key="opt.value" :value="opt.value">
                      {{ opt.label }}
                    </option>
                  </select>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </div>
      
      <Separator />
      
      <div class="space-y-2">
        <h4 class="text-sm font-semibold">数据预览（前 5 行）</h4>
        <div class="rounded-lg border overflow-auto max-h-32">
          <Table>
            <TableHeader>
              <TableRow class="bg-gray-50">
                <TableHead v-for="h in headers" :key="h" class="text-xs font-medium">{{ h }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="(row, i) in previewRows" :key="i">
                <TableCell v-for="(cell, j) in row" :key="j" class="text-xs">{{ cell }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </div>
      
      <div class="flex justify-end gap-2 pt-2">
        <Button variant="outline" size="sm" @click="handleCancel">
          取消
        </Button>
        <Button size="sm" class="gap-1.5 bg-indigo-600 hover:bg-indigo-700" :disabled="!canSubmit || loading" @click="handleSubmit">
          <Loader2 v-if="loading" class="size-3.5 animate-spin" />
          <Check v-else class="size-3.5" />
          <span>创建数据表</span>
        </Button>
      </div>
    </div>
  </div>
</template>