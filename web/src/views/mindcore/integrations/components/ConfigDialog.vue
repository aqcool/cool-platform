<template>
  <Dialog :open="open" @update:open="$emit('update:open', $event)">
    <DialogContent class="sm:max-w-180">
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>
          {{ description }}
        </DialogDescription>
      </DialogHeader>

      <div class="grid gap-4 py-4 max-h-[65vh] overflow-y-auto px-1">
        <!-- Provider 下拉选择（当有多个 Provider 选项时显示） -->
        <div v-if="(providerCatalogItems?.length ?? 0) > 1" class="grid grid-cols-[100px_1fr] items-center gap-4">
          <Label>服务商</Label>
          <div>
            <select
              :value="modelValue.extra['provider_type'] || ''"
              class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              @change="handleProviderChange(($event.target as HTMLSelectElement).value)"
            >
              <option value="" disabled>选择服务商</option>
              <option v-for="item in providerCatalogItems" :key="item.provider_type" :value="item.provider_type">
                {{ item.provider_name }}
              </option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-[100px_1fr] items-center gap-4">
          <Label>名称</Label>
          <Input
            :model-value="modelValue.name"
            :placeholder="namePlaceholder"
            @update:model-value="updateField('name', $event)"
          />
        </div>

        <div class="grid grid-cols-[100px_1fr] items-center gap-4">
          <Label>描述</Label>
          <Textarea
            :model-value="modelValue.description"
            placeholder="可选，用于补充说明"
            rows="2"
            @update:model-value="updateField('description', $event)"
          />
        </div>

        <!-- 动态表单字段 - 按分组渲染 -->
        <template v-for="(group, groupIdx) in formFields" :key="groupIdx">
          <!-- 分组标题 -->
          <div class="mt-4 first:mt-0">
            <h3 class="text-sm font-semibold text-muted-foreground">{{ group.section }}</h3>
            <div class="mt-1 h-px bg-border" />
          </div>

          <!-- 分组内的字段 -->
          <div
            v-for="field in group.fields"
            :key="field.key"
            class="grid grid-cols-[100px_1fr] items-center gap-4"
            :class="{ 'items-start': field.type === 'textarea' }"
          >
            <Label :class="field.type === 'textarea' ? 'mt-2' : ''">{{ field.label }}</Label>

            <!-- 提供商选择组件 -->
            <div v-if="field.type === 'provider-select'">
              <ProviderSelect
                v-model="modelValue.extra['provider']"
                @update:provider="updateExtraField('provider', $event)"
                @update:baseUrl="updateExtraField('base_url', $event)"
                @update:apiKeyPlaceholder="updateExtraField('api_key_placeholder', $event)"
              />
            </div>

            <!-- 能力编辑器组件 -->
            <CapabilityEditor
              v-else-if="field.type === 'capability-editor'"
              :model-value="parsedCapabilities"
              @update:model-value="handleCapabilitiesUpdate"
            />

            <ModelListEditor
              v-else-if="field.type === 'model-list-editor'"
              :provider="modelValue.extra['provider_type'] || modelValue.extra['provider'] || ''"
              :model-value="parsedModels"
              @update:models="handleModelsUpdate"
            />

            <!-- 密码字段 -->
            <div v-else-if="field.type === 'password'" class="flex gap-2">
              <Input
                :model-value="getFieldValue(field.key)"
                :type="showFields[field.key] ? 'text' : 'password'"
                :placeholder="getPlaceholder(field)"
                class="flex-1"
                @update:model-value="updateExtraField(field.key, $event)"
              />
              <Button variant="outline" size="icon" @click="toggleFieldVisibility(field.key)">
                <Eye v-if="!showFields[field.key]" class="h-4 w-4" />
                <EyeOff v-else class="h-4 w-4" />
              </Button>
            </div>

            <!-- 下拉选择 -->
            <select
              v-else-if="field.type === 'select'"
              :value="getFieldValue(field.key)"
              class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
              @change="updateExtraField(field.key, ($event.target as HTMLSelectElement).value)"
            >
              <option value="" disabled>{{ field.placeholder || '请选择' }}</option>
              <option v-for="opt in field.options" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
            </select>

            <!-- 多行文本 -->
            <Textarea
              v-else-if="field.type === 'textarea'"
              :model-value="getFieldValue(field.key)"
              :placeholder="field.placeholder"
              rows="3"
              @update:model-value="updateExtraField(field.key, $event)"
            />

            <!-- 数字输入 -->
            <div v-else-if="field.type === 'number'" class="flex items-center gap-2">
              <NumberField
                :model-value="Number(getFieldValue(field.key) || 0)"
                :min="field.min"
                :max="field.max"
                :step="field.step"
                class="w-40"
                @update:model-value="updateExtraField(field.key, $event)"
              >
                <NumberFieldInput :placeholder="field.placeholder" />
              </NumberField>
              <span v-if="field.suffix" class="text-sm text-muted-foreground">{{ field.suffix }}</span>
            </div>

            <!-- 普通文本 -->
            <Input
              v-else
              :model-value="getFieldValue(field.key)"
              :placeholder="getPlaceholder(field)"
              @update:model-value="updateExtraField(field.key, $event)"
            />
          </div>
        </template>
      </div>

      <DialogFooter class="gap-2">
        <Button variant="outline" @click="$emit('update:open', false)">取消</Button>
        <Button variant="outline" @click="$emit('test')" :disabled="testing">
          {{ testing ? '测试中...' : '测试连接' }}
        </Button>
        <Button @click="$emit('save')" :disabled="saving">
          {{ saving ? '保存中...' : '保存' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { Eye, EyeOff } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import ProviderSelect from './ProviderSelect.vue';
import CapabilityEditor from './CapabilityEditor.vue';
import ModelListEditor from './ModelListEditor.vue';
import type { FormFieldGroup } from '../formConfig';
import type { ModelConfig, IntegrationCatalogItem } from '@/api/mindcore/v1/integration';

export interface ConfigFormData {
  name: string;
  description: string;
  extra: Record<string, string>;
}

export interface ModelCapabilities {
  thinking: boolean;
  image: boolean;
  tool: boolean;
}

const props = defineProps<{
  open: boolean;
  title: string;
  description: string;
  namePlaceholder: string;
  formFields: FormFieldGroup[];
  providerCatalogItems?: IntegrationCatalogItem[];
  modelValue: ConfigFormData;
  saving: boolean;
  testing: boolean;
}>();

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void;
  (e: 'update:modelValue', value: ConfigFormData): void;
  (e: 'save'): void;
  (e: 'test'): void;
  (e: 'select-provider', providerType: string): void;
}>();

const showFields = ref<Record<string, boolean>>({});

// 解析 capabilities 字段（从 JSON 字符串转为对象）
const parsedCapabilities = computed<ModelCapabilities>(() => {
  const capStr = props.modelValue.extra['capabilities'];
  if (!capStr) {
    return { thinking: false, image: false, tool: false };
  }
  try {
    return JSON.parse(capStr);
  } catch {
    return { thinking: false, image: false, tool: false };
  }
});

const parsedModels = computed<ModelConfig[]>(() => {
  const models = props.modelValue.extra['models'];
  if (!models) return [];
  try {
    const parsed = JSON.parse(models);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
});

// 更新 capabilities 字段
function handleCapabilitiesUpdate(capabilities: ModelCapabilities) {
  updateExtraField('capabilities', JSON.stringify(capabilities));
}

function handleModelsUpdate(models: ModelConfig[]) {
  updateExtraField('models', JSON.stringify(models));
}

// 获取字段值
function getFieldValue(key: string): string {
  return props.modelValue.extra[key] || '';
}

// 获取 placeholder
function getPlaceholder(field: { placeholder?: string; key: string }) {
  // 如果有 api_key_placeholder，使用它
  if (field.key === 'api_key') {
    const placeholder = props.modelValue.extra['api_key_placeholder'];
    if (placeholder) return placeholder;
  }
  return field.placeholder || '';
}

function updateField(key: 'name' | 'description', value: string | number) {
  emit('update:modelValue', {
    ...props.modelValue,
    [key]: String(value),
  });
}

function updateExtraField(key: string, value: string | number) {
  emit('update:modelValue', {
    ...props.modelValue,
    extra: {
      ...props.modelValue.extra,
      [key]: String(value),
    },
  });
}

function handleProviderChange(providerType: string) {
  updateExtraField('provider_type', providerType);
  emit('select-provider', providerType);
}

function toggleFieldVisibility(key: string) {
  showFields.value[key] = !showFields.value[key];
}
</script>
