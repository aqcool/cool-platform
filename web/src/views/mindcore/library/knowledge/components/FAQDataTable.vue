<template>
  <div class="h-full bg-white rounded-lg shadow-sm border border-gray-100">
    <Table>
      <TableHeader>
        <TableRow class="hover:bg-transparent">
          <TableHead class="w-12">
            <Checkbox :checked="allChecked" @update:checked="handleCheckAll" />
          </TableHead>
          <TableHead class="w-[300px] text-center">标准问题</TableHead>
          <TableHead class="text-center">答案预览</TableHead>
          <TableHead class="w-[100px] text-center">相似问题数</TableHead>
          <TableHead class="w-[100px] text-center">状态</TableHead>
          <TableHead class="w-[150px] text-center">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="row in dataList" :key="row.id" class="hover:bg-muted/50">
          <TableCell>
            <Checkbox
              :checked="checkedKeys.includes(row.id)"
              @update:checked="toggleCheck(row.id)"
            />
          </TableCell>
          <TableCell class="max-w-[300px] text-center">
            <div class="truncate" :title="row.standardQuestion">
              {{ row.standardQuestion }}
            </div>
          </TableCell>
          <TableCell class="max-w-[200px] text-center">
            <div class="truncate" :title="row.answers?.[0]">
              {{ row.answers?.[0] || '' }}
            </div>
          </TableCell>
          <TableCell class="text-center">{{ row.similarQuestions?.length || 0 }}</TableCell>
          <TableCell class="text-center">
            <Badge
              :class="
                row.isEnabled
                  ? 'bg-green-50 text-green-700 hover:bg-green-100'
                  : 'bg-red-50 text-red-700 hover:bg-red-100'
              "
            >
              {{ row.isEnabled ? '启用' : '禁用' }}
            </Badge>
          </TableCell>
          <TableCell>
            <div class="flex items-center justify-center gap-2">
              <Button variant="ghost" size="sm" class="h-8 text-primary" @click="emit('edit', row)">
                编辑
              </Button>
              <Button
                variant="ghost"
                size="sm"
                class="h-8 text-destructive"
                @click="emit('delete', row)"
              >
                删除
              </Button>
            </div>
          </TableCell>
        </TableRow>
        <TableRow v-if="dataList.length === 0">
          <TableCell :colspan="6" class="h-32 text-center text-muted-foreground">
            暂无数据
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch } from 'vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import type { FAQEntry } from '../model';

const props = defineProps<{
  dataList: FAQEntry[];
}>();

const emit = defineEmits<{
  (e: 'check', rowKeys: string[]): void;
  (e: 'edit', row: FAQEntry): void;
  (e: 'delete', row: FAQEntry): void;
}>();

const checkedKeys = ref<string[]>([]);

const allChecked = computed(() => {
  return props.dataList.length > 0 && checkedKeys.value.length === props.dataList.length;
});

function handleCheckAll(checked: boolean | string) {
  const isChecked = checked === true || checked === 'indeterminate';
  checkedKeys.value = isChecked ? props.dataList.map((row) => row.id) : [];
  emit('check', checkedKeys.value);
}

function toggleCheck(id: string) {
  const index = checkedKeys.value.indexOf(id);
  if (index > -1) {
    checkedKeys.value.splice(index, 1);
  } else {
    checkedKeys.value.push(id);
  }
  emit('check', checkedKeys.value);
}

// Watch for dataList changes to update checked keys
watch(
  () => props.dataList.map((row) => row.id).join(','),
  () => {
    // Remove checked keys that no longer exist in the data
    checkedKeys.value = checkedKeys.value.filter((id) =>
      props.dataList.some((row) => row.id === id)
    );
  }
);
</script>
