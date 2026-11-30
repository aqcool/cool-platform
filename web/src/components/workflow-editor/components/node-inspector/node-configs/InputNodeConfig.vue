<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

type VarRow = { name: string; default: string };

const rows = computed(() => (props.data.input_variables as VarRow[]) || []);

function emitRows(next: VarRow[]) {
  emit('update', { ...props.data, input_variables: next });
}

function addRow() {
  emitRows([...rows.value, { name: `var_${rows.value.length + 1}`, default: '' }]);
}

function removeRow(index: number) {
  emitRows(rows.value.filter((_, i) => i !== index));
}

function updateRow(index: number, field: keyof VarRow, value: string) {
  const next = [...rows.value];
  next[index] = { ...next[index], [field]: value };
  emitRows(next);
}
</script>

<template>
  <div class="space-y-4">
    <p class="text-xs text-muted-foreground">
      将默认值写入上下文（仅当变量尚不存在时）。主流程入口请优先使用「开始」节点。
    </p>
    <div class="flex items-center justify-between">
      <Label>输入变量</Label>
      <Button variant="outline" size="sm" class="h-7" @click="addRow">
        <Plus class="mr-1 h-3 w-3" />添加
      </Button>
    </div>
    <div
      v-for="(row, index) in rows"
      :key="index"
      class="space-y-2 rounded-lg border border-border p-2"
    >
      <div class="flex gap-2">
        <Input
          :model-value="row.name"
          placeholder="变量名"
          @update:model-value="updateRow(index, 'name', $event)"
        />
        <Button variant="ghost" size="icon" class="h-9 w-9 shrink-0 text-destructive" @click="removeRow(index)">
          <Trash2 class="h-3.5 w-3.5" />
        </Button>
      </div>
      <Input
        :model-value="row.default"
        placeholder="默认值 / {{.query}}"
        @update:model-value="updateRow(index, 'default', $event)"
      />
    </div>
  </div>
</template>
