<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { Textarea } from '@/components/ui/textarea';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Slider } from '@/components/ui/slider';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { ListModels } from '@/api/mindcore/v1/integration';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const model = computed(() => (props.data.model as string) || '');
const systemPrompt = computed(() => (props.data.system_prompt as string) || '');
const userPrompt = computed(() => (props.data.user_prompt_template as string) || '');
const outputVariable = computed(() => (props.data.output_variable as string) || 'answer');
const temperature = computed(() => Number(props.data.temperature) || 0.7);
const maxTokens = computed(() => Number(props.data.max_tokens) || 2000);
const modelOptions = ref<Array<{ id: string; name: string }>>([]);

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}

function updateModelValue(value: unknown) {
  const nextValue = value === '__default__' || value == null ? '' : String(value);
  updateField('model', nextValue);
}

function updateTemperatureValue(value: number[] | undefined) {
  updateField('temperature', value?.[0] ?? temperature.value);
}

async function loadModels() {
  try {
    const res = await ListModels({ page: 1, page_size: 100, integration_type: 'model' });
    modelOptions.value = (res.items || []).flatMap((integration) => {
      const providerLabel = integration.provider_type || integration.name;
      return (integration.items || [])
        .filter((item) => {
          try {
            const data = JSON.parse(item.data || '{}');
            return !data.type || data.type === 'chat_model';
          } catch {
            return true;
          }
        })
        .map((item) => ({
          id: `${providerLabel}/${item.item_key}`,
          name: `${providerLabel} / ${item.name}`,
        }));
    });
  } catch (error) {
    console.error(error);
  }
}

onMounted(loadModels);
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">模型</Label>
      <Select
        :model-value="model || '__default__'"
        @update:model-value="updateModelValue"
      >
        <SelectTrigger>
          <SelectValue placeholder="默认模型或选择 MindCore 模型" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="__default__">使用租户默认模型</SelectItem>
          <SelectItem
            v-for="item in modelOptions"
            :key="item.id"
            :value="String(item.id)"
          >
            {{ item.name }}
          </SelectItem>
        </SelectContent>
      </Select>
      <p class="text-xs text-slate-500">为空时运行时会使用当前租户默认 LLM 模型。</p>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">System Prompt</Label>
      <Textarea 
        :model-value="systemPrompt" 
        placeholder="你是一个有用的助手..." 
        class="min-h-[100px] font-mono text-sm" 
        @update:model-value="updateField('system_prompt', $event)" 
      />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">User Prompt</Label>
      <Textarea 
        :model-value="userPrompt" 
        placeholder="{{.query}}" 
        class="min-h-[100px] font-mono text-sm" 
        @update:model-value="updateField('user_prompt_template', $event)" 
      />
      <p class="text-xs text-slate-500">支持 Go template 语法，例如: <code v-pre>{{.query}}</code></p>
    </div>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <Label class="text-sm font-medium">Temperature</Label>
        <span class="text-sm text-slate-500">{{ temperature }}</span>
      </div>
      <Slider 
        :model-value="[temperature]" 
        :max="1" 
        :min="0" 
        :step="0.1"
        @update:model-value="updateTemperatureValue"
      />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">Max Tokens</Label>
      <NumberField
        :model-value="maxTokens"
        :min="1"
        @update:model-value="updateField('max_tokens', $event)"
      >
        <NumberFieldInput />
      </NumberField>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <Input :model-value="outputVariable" placeholder="answer" @update:model-value="updateField('output_variable', $event)" />
    </div>
  </div>
</template>
