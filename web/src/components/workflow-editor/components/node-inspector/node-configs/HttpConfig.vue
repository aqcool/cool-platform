<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const url = computed(() => (props.data.url as string) || '');
const method = computed(() => (props.data.method as string) || 'GET');
const headers = computed(() => JSON.stringify(props.data.headers || {}, null, 2));
const body = computed(() => (props.data.body as string) || '');
const timeout = computed(() => Number(props.data.timeout) || 30000);
const outputVariable = computed(() => (props.data.output_variable as string) || 'response');

function updateField(field: string, value: string | number | Record<string, unknown>) {
  emit('update', { ...props.data, [field]: value });
}

function updateHeaders(value: string) {
  try {
    const parsed = JSON.parse(value);
    emit('update', { ...props.data, headers: parsed });
  } catch {
    // 忽略解析错误，用户还在输入中
  }
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">URL</Label>
      <Input :model-value="url" placeholder="https://api.example.com/endpoint" @update:model-value="updateField('url', $event)" />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">方法</Label>
      <Select :model-value="method" @update:model-value="updateField('method', $event)">
        <SelectTrigger>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="GET">GET</SelectItem>
          <SelectItem value="POST">POST</SelectItem>
          <SelectItem value="PUT">PUT</SelectItem>
          <SelectItem value="DELETE">DELETE</SelectItem>
          <SelectItem value="PATCH">PATCH</SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">Headers (JSON)</Label>
      <Textarea 
        :model-value="headers" 
        class="min-h-[80px] font-mono text-sm"
        @update:model-value="updateHeaders($event)" 
      />
    </div>

    <div v-if="method !== 'GET'" class="space-y-2">
      <Label class="text-sm font-medium">Body</Label>
      <Textarea 
        :model-value="body" 
        class="min-h-[100px] font-mono text-sm"
        placeholder='{"key": "value"}'
        @update:model-value="updateField('body', $event)" 
      />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">超时 (ms)</Label>
      <NumberField
        :model-value="timeout"
        :min="1000"
        @update:model-value="updateField('timeout', $event)"
      >
        <NumberFieldInput />
      </NumberField>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <Input :model-value="outputVariable" placeholder="response" @update:model-value="updateField('output_variable', $event)" />
    </div>
  </div>
</template>
