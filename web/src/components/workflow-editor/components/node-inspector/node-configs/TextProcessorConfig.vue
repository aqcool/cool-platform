<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

function updateField(field: string, value: string) {
  emit('update', { ...props.data, [field]: value });
}

function updateInputVars(raw: string) {
  const names = raw
    .split(/[,，\n]/)
    .map((s) => s.trim())
    .filter(Boolean);
  emit('update', { ...props.data, input_variables: names });
}

const inputVarsText = computed(() => {
  const arr = props.data.input_variables;
  if (Array.isArray(arr)) return arr.map(String).join(', ');
  return '';
});
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label>操作</Label>
      <Select
        :model-value="(props.data.operation as string) || 'concat'"
        @update:model-value="updateField('operation', $event)"
      >
        <SelectTrigger><SelectValue /></SelectTrigger>
        <SelectContent>
          <SelectItem value="concat">拼接</SelectItem>
          <SelectItem value="join">拼接 (join)</SelectItem>
        </SelectContent>
      </Select>
    </div>
    <div class="space-y-2">
      <Label>模板（优先）</Label>
      <Textarea
        class="min-h-[80px] font-mono text-sm"
        :model-value="(props.data.template as string) || ''"
        placeholder="{{.a}} — {{.b}}"
        @update:model-value="updateField('template', $event)"
      />
    </div>
    <div class="space-y-2">
      <Label>输入变量（逗号分隔，无模板时使用）</Label>
      <Input
        :model-value="inputVarsText"
        placeholder="a, b, c"
        @update:model-value="updateInputVars($event)"
      />
    </div>
    <div class="space-y-2">
      <Label>分隔符</Label>
      <Input
        :model-value="(props.data.separator as string) || '\\n'"
        @update:model-value="updateField('separator', $event)"
      />
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input
        :model-value="(props.data.output_variable as string) || 'text_result'"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
