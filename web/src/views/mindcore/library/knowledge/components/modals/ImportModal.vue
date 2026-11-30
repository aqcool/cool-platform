<template>
  <Dialog :open="show" @update:open="$emit('update:show', $event)">
    <DialogContent class="sm:max-w-[500px]">
      <DialogHeader>
        <DialogTitle>导入预解析数据</DialogTitle>
      </DialogHeader>
      <div class="py-4">
        <div class="space-y-2">
          <Label for="import-path">服务器数据路径</Label>
          <Input
            id="import-path"
            :model-value="importPath"
            placeholder="例如: /Users/anqiang/Desktop/doc-parser-tools/output"
            @update:model-value="$emit('update:importPath', $event)"
          />
        </div>
        <div class="text-xs text-gray-500 mt-4">
          系统将扫描该目录下包含 .parsed_done 标记的文件夹。<br />
          已完成的文档将直接导入，未完成的将自动加入解析队列。
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="$emit('update:show', false)">取消</Button>
        <Button :loading="loading" @click="$emit('confirm', importPath)"> 开始导入 </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

defineProps<{
  show: boolean;
  importPath: string;
  loading: boolean;
}>();

defineEmits<{
  (e: 'update:show', value: boolean): void;
  (e: 'update:importPath', value: string): void;
  (e: 'confirm', path: string): void;
}>();
</script>
