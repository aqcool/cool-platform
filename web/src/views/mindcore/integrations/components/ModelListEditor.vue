<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Switch } from '@/components/ui/switch';
import { provider_configs } from '../provider_configs';
import type { ModelConfig } from '@/api/mindcore/v1/integration';

export interface ModelListEditorEmits {
  (e: 'update:models', value: ModelConfig[]): void;
}

const props = defineProps<{
  provider: string;
  modelValue: ModelConfig[];
}>();

const emit = defineEmits<ModelListEditorEmits>();

// 预设模型列表
const presetModels = computed(() => {
  const config = provider_configs[props.provider];
  if (!config || config.models.length === 0) return [];
  return config.models;
});

const models = computed({
  get: () => props.modelValue,
  set: (value: ModelConfig[]) => emit('update:models', value),
});

const isCustomProvider = computed(() => {
  const config = provider_configs[props.provider];
  return !config || config.models.length === 0;
});

// 添加模型
function addModel() {
  const newModel: ModelConfig = {
    name: '',
    max_tokens: 4096,
    thinking_mode: false,
    image_support: false,
    tool_calling: false,
  };
  emit('update:models', [...props.modelValue, newModel]);
}

// 移除模型
function removeModel(index: number) {
  const newModels = [...props.modelValue];
  newModels.splice(index, 1);
  emit('update:models', newModels);
}

// 更新模型字段
function updateModel(index: number, field: keyof ModelConfig, value: any) {
  const newModels = [...props.modelValue];
  (newModels[index] as any)[field] = value;
  emit('update:models', newModels);
}

// 从预设中选择模型
function selectPresetModel(model: ModelConfig) {
  // 检查是否已存在
  if (props.modelValue.some(m => m.name === model.name)) return;
  emit('update:models', [...props.modelValue, { ...model }]);
}
</script>

<template>
  <div class="space-y-4">
    <!-- 预设模型选择（仅非自定义提供商显示） -->
    <div v-if="!isCustomProvider && presetModels.length > 0" class="space-y-2">
      <Label class="text-sm font-medium">选择预设模型</Label>
      <div class="flex flex-wrap gap-2">
        <Button
          v-for="model in presetModels"
          :key="model.name"
          variant="outline"
          size="sm"
          :disabled="models.some(m => m.name === model.name)"
          @click="selectPresetModel(model)"
        >
          {{ model.name }}
        </Button>
      </div>
    </div>

    <!-- 已选模型列表 -->
    <div v-if="models.length > 0" class="space-y-3">
      <Label class="text-sm font-medium">已配置模型</Label>
      <div
        v-for="(model, index) in models"
        :key="index"
        class="border rounded-lg p-3 space-y-3 bg-muted/30"
      >
        <!-- 模型名称 -->
        <div class="flex items-center gap-2">
          <Input
            :model-value="model.name"
            placeholder="模型名称，如 gpt-4o"
            class="flex-1"
            @update:model-value="updateModel(index, 'name', $event)"
          />
          <Button
            variant="ghost"
            size="icon"
            class="text-destructive hover:text-destructive"
            @click="removeModel(index)"
          >
            <Trash2 class="h-4 w-4" />
          </Button>
        </div>

        <!-- max_tokens 和能力开关 -->
        <div class="grid grid-cols-2 gap-3">
          <div class="flex items-center gap-2">
            <Label class="text-xs whitespace-nowrap">上下文</Label>
            <NumberField
              :model-value="model.max_tokens"
              :min="1"
              class="flex-1 h-8"
              @update:model-value="updateModel(index, 'max_tokens', $event)"
            >
              <NumberFieldInput placeholder="128000" class="text-xs" />
            </NumberField>
            <span class="text-xs text-muted-foreground">tokens</span>
          </div>

          <div class="flex items-center gap-3">
            <div class="flex items-center gap-1.5">
              <Switch
                :model-value="model.thinking_mode"
                size="sm"
                @update:model-value="updateModel(index, 'thinking_mode', $event)"
              />
              <Label class="text-xs">思考</Label>
            </div>
            <div class="flex items-center gap-1.5">
              <Switch
                :model-value="model.image_support"
                size="sm"
                @update:model-value="updateModel(index, 'image_support', $event)"
              />
              <Label class="text-xs">图片</Label>
            </div>
            <div class="flex items-center gap-1.5">
              <Switch
                :model-value="model.tool_calling"
                size="sm"
                @update:model-value="updateModel(index, 'tool_calling', $event)"
              />
              <Label class="text-xs">工具</Label>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 添加模型按钮 -->
    <Button variant="outline" size="sm" class="w-full" @click="addModel">
      <Plus class="h-4 w-4 mr-1" />
      添加模型
    </Button>
  </div>
</template>
