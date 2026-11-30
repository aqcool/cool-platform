<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { ListDatabases, type Database } from '@/api/mindcore/v1/database';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

const databases = ref<Database[]>([]);
const loading = ref(false);

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}

onMounted(async () => {
  loading.value = true;
  try {
    const res = await ListDatabases({ page: 1, page_size: 100 });
    databases.value = res.items || [];
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label>数据表</Label>
      <Select
        :model-value="String(props.data.database_id || '')"
        @update:model-value="updateField('database_id', Number($event) || 0)"
      >
        <SelectTrigger>
          <SelectValue :placeholder="loading ? '加载中...' : '选择数据库'" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-for="db in databases" :key="db.id" :value="String(db.id)">
            {{ db.name }} ({{ db.type }})
          </SelectItem>
        </SelectContent>
      </Select>
    </div>
    <div class="space-y-2">
      <Label>操作</Label>
      <Select
        :model-value="(props.data.operation as string) || 'query'"
        @update:model-value="updateField('operation', $event)"
      >
        <SelectTrigger><SelectValue /></SelectTrigger>
        <SelectContent>
          <SelectItem value="query">查询</SelectItem>
        </SelectContent>
      </Select>
    </div>
    <div class="space-y-2">
      <Label>过滤关键词（可选）</Label>
      <Input
        :model-value="(props.data.filter as string) || ''"
        placeholder="匹配记录字段内容"
        @update:model-value="updateField('filter', $event)"
      />
    </div>
    <div class="space-y-2">
      <Label>最大条数</Label>
      <NumberField
        :model-value="Number(props.data.limit) || 50"
        :min="1"
        :max="500"
        @update:model-value="updateField('limit', $event)"
      >
        <NumberFieldInput />
      </NumberField>
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input
        :model-value="(props.data.output_variable as string) || 'database_result'"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
