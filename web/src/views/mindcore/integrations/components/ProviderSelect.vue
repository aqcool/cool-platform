<script setup lang="ts">
import { computed } from 'vue';
import { provider_configs, provider_list } from '../provider_configs';

export interface ProviderSelectEmits {
  (e: 'update:provider', value: string): void;
  (e: 'update:baseUrl', value: string): void;
  (e: 'update:apiKeyPlaceholder', value: string): void;
}

const props = defineProps<{
  modelValue: string;
}>();

const emit = defineEmits<ProviderSelectEmits>();

const selectedProvider = computed({
  get: () => props.modelValue,
  set: (value: string) => {
    emit('update:provider', value);
    // 自动填充 base_url 和 api_key_placeholder
    const config = provider_configs[value];
    if (config) {
      emit('update:baseUrl', config.base_url);
      emit('update:apiKeyPlaceholder', config.api_key_placeholder);
    } else {
      emit('update:baseUrl', '');
      emit('update:apiKeyPlaceholder', '');
    }
  },
});

const isCustomProvider = computed(() => selectedProvider.value === 'custom');
</script>

<template>
  <div class="space-y-4">
    <!-- 提供商选择 -->
    <div class="grid grid-cols-4 items-center gap-4">
      <Label class="text-right">提供商</Label>
      <div class="col-span-3">
        <select
          v-model="selectedProvider"
          class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
        >
          <option value="" disabled>选择提供商</option>
          <option v-for="p in provider_list" :key="p.key" :value="p.key">
            {{ p.name }}
          </option>
        </select>
      </div>
    </div>

    <!-- 自定义时显示提示 -->
    <div v-if="isCustomProvider" class="grid grid-cols-4 items-center gap-4">
      <Label class="text-right text-muted-foreground">提示</Label>
      <div class="col-span-3 text-sm text-muted-foreground">
        请手动填写 API 地址和模型配置
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { Label } from '@/components/ui/label';
export default {
  components: { Label },
};
</script>
