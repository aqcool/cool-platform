<script setup lang="ts">
/**
 * 批量写入运行数据弹窗
 */
import { computed, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import { Upload, FileText, Loader2, Check } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Separator } from '@cool/ui/components/ui/separator';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@cool/ui/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@cool/ui/components/ui/table';
import { UpdateDatabaseRecords, type DatabaseField, type DatabaseRecord } from '@cool/api/mindcore/v1/database';

interface Props {
  open: boolean;
  databaseId: string;
  tableFields: DatabaseField[];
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
const previewData = shallowRef<DatabaseRecord[]>([]);

const canSubmit = computed(() => previewData.value.length > 0);
const previewRows = computed(() => previewData.value.slice(0, 5));
const importFields = computed(() => props.tableFields.filter((field) => !field.is_system_field));

function normalizeKey(value: string) {
  return value.trim().toLowerCase().replace(/\s+/g, '_');
}

function splitCsvLine(line: string) {
  const cells: string[] = [];
  let current = '';
  let quoted = false;

  for (let i = 0; i < line.length; i += 1) {
    const char = line[i];
    const next = line[i + 1];
    if (char === '"' && quoted && next === '"') {
      current += '"';
      i += 1;
      continue;
    }
    if (char === '"') {
      quoted = !quoted;
      continue;
    }
    if (char === ',' && !quoted) {
      cells.push(current.trim());
      current = '';
      continue;
    }
    current += char;
  }
  cells.push(current.trim());
  return cells;
}

function parseCsv(text: string) {
  const lines = text
    .replace(/^\uFEFF/, '')
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean);
  if (lines.length < 2) return [];
  const headers = splitCsvLine(lines[0]);
  return lines.slice(1).map((line) => {
    const cells = splitCsvLine(line);
    return Object.fromEntries(headers.map((header, index) => [header, cells[index] ?? '']));
  });
}

function parseJson(text: string) {
  const parsed = JSON.parse(text);
  if (Array.isArray(parsed)) return parsed;
  if (Array.isArray(parsed?.items)) return parsed.items;
  if (Array.isArray(parsed?.records)) return parsed.records;
  throw new Error('JSON 必须是数组，或包含 items/records 数组');
}

function mapRowsToRecords(rows: Array<Record<string, unknown>>) {
  const fields = importFields.value;
  const fieldLookup = new Map<string, DatabaseField>();
  fields.forEach((field) => {
    fieldLookup.set(normalizeKey(field.name), field);
    if (field.desc) fieldLookup.set(normalizeKey(field.desc), field);
  });

  return rows
    .map((row, index) => {
      const values: Record<string, string> = {};
      Object.entries(row || {}).forEach(([key, value]) => {
        const field = fieldLookup.get(normalizeKey(key));
        if (!field) return;
        values[field.name] = value == null ? '' : String(value);
      });
      return { id: `preview_${index}`, values };
    })
    .filter((record) => Object.keys(record.values).length > 0);
}

/**
 * 处理文件上传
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
    const text = await file.text();
    const rawRows = file.name.endsWith('.json') || file.type === 'application/json'
      ? parseJson(text)
      : parseCsv(text);
    fileData.value = rawRows.map((row: Record<string, unknown>) =>
      Object.fromEntries(Object.entries(row || {}).map(([key, value]) => [key, value == null ? '' : String(value)]))
    );
    previewData.value = mapRowsToRecords(rawRows);
    if (previewData.value.length === 0) {
      throw new Error('文件字段未匹配当前数据资产字段');
    }
    step.value = 'preview';
    toast.success('数据文件已解析');
  } catch (error: any) {
    toast.error(`解析失败: ${error.message || '未知错误'}`);
    fileName.value = '';
  } finally {
    loading.value = false;
  }
}

/**
 * 提交写入
 */
async function handleSubmit() {
  if (!canSubmit.value) {
    toast.warning('请上传待写入的数据文件');
    return;
  }
  
  loading.value = true;
  try {
    await UpdateDatabaseRecords(props.databaseId, {
      record_data_add: previewData.value.map((row) => ({ values: row.values })),
    });
    
    toast.success(`已写入 ${previewData.value.length} 条运行数据`);
    emit('complete');
    handleClose();
  } catch (error: any) {
    toast.error(`写入失败: ${error.message || '未知错误'}`);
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
          批量写入运行数据
        </DialogTitle>
      </DialogHeader>
      
      <!-- Upload Step -->
      <div v-if="step === 'upload'" class="flex min-h-[320px] flex-col items-center justify-center gap-4">
        <div class="flex h-16 w-16 items-center justify-center rounded-2xl bg-indigo-100">
          <Upload class="size-8 text-indigo-600" />
        </div>
        
        <div class="text-center">
          <h3 class="text-base font-semibold">上传待写入文件</h3>
          <p class="text-sm text-muted-foreground">支持 CSV、JSON</p>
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
            重新选择
          </Button>
        </div>
        
        <Separator />
        
        <div class="space-y-2">
          <h4 class="text-sm font-semibold">写入预览（前 5 条）</h4>
          <div class="rounded-lg border overflow-auto max-h-48">
            <Table>
              <TableHeader>
                <TableRow class="bg-gray-50">
                  <TableHead v-for="field in importFields" :key="field.id || field.name" class="text-xs font-medium">
                    {{ field.desc || field.name }}
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="(row, i) in previewRows" :key="i">
                  <TableCell v-for="field in importFields" :key="field.id || field.name" class="text-xs">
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
          <span>确认写入</span>
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
