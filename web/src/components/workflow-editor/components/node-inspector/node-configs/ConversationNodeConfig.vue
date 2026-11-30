<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

const props = defineProps<{
  data: Record<string, unknown>;
  mode: 'create' | 'history' | 'clear' | 'message';
}>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

const convVar = computed(() => (props.data.conversation_id_variable as string) || 'conversation_id');

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <template v-if="props.mode === 'create'">
      <div class="space-y-2">
        <Label>Agent ID（0=从上下文）</Label>
        <Input type="number" :model-value="String(Number(props.data.agent_id) || 0)" @update:model-value="updateField('agent_id', Number($event) || 0)" />
      </div>
      <div class="space-y-2">
        <Label>Workflow ID（0=从上下文）</Label>
        <Input type="number" :model-value="String(Number(props.data.workflow_id) || 0)" @update:model-value="updateField('workflow_id', Number($event) || 0)" />
      </div>
      <div class="space-y-2">
        <Label>标题</Label>
        <Input :model-value="(props.data.title as string) || ''" @update:model-value="updateField('title', $event)" />
      </div>
      <div class="space-y-2">
        <Label>输出变量</Label>
        <Input :model-value="(props.data.output_variable as string) || 'conversation_id'" @update:model-value="updateField('output_variable', $event)" />
      </div>
    </template>

    <template v-else-if="props.mode !== 'create'">
      <div class="space-y-2">
        <Label>会话 ID 变量</Label>
        <Input :model-value="convVar" @update:model-value="updateField('conversation_id_variable', $event)" />
      </div>
    </template>

    <template v-if="props.mode === 'history'">
      <div class="space-y-2">
        <Label>条数上限</Label>
        <NumberField :model-value="Number(props.data.limit) || 20" :min="1" :max="100" @update:model-value="updateField('limit', $event)">
          <NumberFieldInput />
        </NumberField>
      </div>
      <div class="space-y-2">
        <Label>输出变量</Label>
        <Input :model-value="(props.data.output_variable as string) || 'conversation_history'" @update:model-value="updateField('output_variable', $event)" />
      </div>
    </template>

    <template v-if="props.mode === 'message'">
      <div class="space-y-2">
        <Label>角色</Label>
        <Select :model-value="(props.data.role as string) || 'assistant'" @update:model-value="updateField('role', $event)">
          <SelectTrigger><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="user">user</SelectItem>
            <SelectItem value="assistant">assistant</SelectItem>
            <SelectItem value="system">system</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div class="space-y-2">
        <Label>内容变量</Label>
        <Input :model-value="(props.data.content_variable as string) || 'content'" @update:model-value="updateField('content_variable', $event)" />
      </div>
      <div class="space-y-2">
        <Label>输出变量</Label>
        <Input :model-value="(props.data.output_variable as string) || 'message_id'" @update:model-value="updateField('output_variable', $event)" />
      </div>
    </template>
  </div>
</template>
