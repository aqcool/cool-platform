<template>
  <div class="group/card relative rounded-xl border border-gray-200 bg-white shadow-sm hover:shadow-lg hover:-translate-y-1 hover:border-primary transition-all duration-300 h-full flex flex-col min-h-[180px]">
    <div class="flex items-start justify-between mb-1 p-4">
      <div class="flex items-center gap-2 min-w-0 flex-1">
        <div
          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg"
          :class="getIconBg(type)"
        >
          <!-- SVG 图标 -->
          <img
            v-if="isSvgIcon(icon)"
            :src="icon"
            class="h-4 w-4 object-contain"
            :alt="provider"
          />
          <!-- Lucide 图标 -->
          <component
            v-else
            :is="icon"
            class="h-4 w-4"
            :class="getIconColor(type)"
          />
        </div>
        <div class="min-w-0 flex-1">
          <span class="font-bold text-sm truncate block">{{ item.name }}</span>
          <span class="text-xs text-muted-foreground truncate block">{{ providerDisplayName }}</span>
        </div>
      </div>
    </div>

    <div class="text-xs text-muted-foreground line-clamp-2 px-4 flex-1">
      {{ item.description || catalogName }}
    </div>

    <!-- LLM 模型信息：现在每条记录就是一个模型 -->
    <div v-if="type === 'model'" class="px-4 pb-2">
      <!-- 模型能力标签 -->
      <div class="flex items-center gap-1">
        <CapabilityBadge type="thinking" :value="thinkingMode" />
        <CapabilityBadge type="image" :value="imageSupport" />
        <CapabilityBadge type="tool" :value="toolCalling" />
        <CapabilityBadge type="status" :status-value="item.status" />
      </div>
    </div>

    <!-- 非 模型服务类型的标签 -->
    <div v-if="type !== 'model'" class="px-4 pb-3 flex gap-1.5 flex-wrap">
      <Badge variant="outline" class="text-xs">
        {{ type.toUpperCase() }}
      </Badge>
    </div>

    <!-- 操作按钮 -->
    <div class="mt-auto px-4 py-3 flex items-center justify-between">
      <span class="text-xs text-muted-foreground">{{ formatDate(item.updated_at) }}</span>

      <div class="flex items-center gap-1 opacity-0 group-hover/card:opacity-100 transition-opacity duration-300">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8" @click="$emit('edit', item)">
              <Pencil class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>编辑</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="h-8 w-8"
              @click="$emit('toggleStatus', item)"
            >
              <Ban v-if="item.status === 1" class="h-4 w-4" />
              <Check v-else-if="item.status === 2" class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>{{ item.status === 2 ? '启用' : '禁用' }}</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-destructive hover:text-destructive" @click="$emit('delete', item)">
              <Trash2 class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>删除</TooltipContent>
        </Tooltip>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { Ban, Check, Pencil, Trash2 } from 'lucide-vue-next';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import type { Integration, IntegrationItem } from '@/api/mindcore/v1/integration';
import { getIcon, getIconBg, getIconColor, isSvgIcon } from '../utils';
import CapabilityBadge from './CapabilityBadge.vue';

type IntegrationDisplayItem = Integration & {
  __kind?: 'integration' | 'item';
  __parent?: Integration;
  __item?: IntegrationItem;
};

const props = defineProps<{
  item: Integration;
  catalogName: string;
}>();

defineEmits<{
  (e: 'edit', item: Integration): void;
  (e: 'toggleStatus', item: Integration): void;
  (e: 'delete', item: Integration): void;
}>();

const type = computed(() => props.item.integration_type);
const provider = computed(() => props.item.provider_type || '');
const icon = computed(() => getIcon(type.value, provider.value));

// 提供商显示名称
const providerDisplayName = computed(() => {
  const names: Record<string, string> = {
    'google': 'Google',
    'openai': 'OpenAI',
    'anthropic': 'Anthropic',
    'azure': 'Azure',
    'deepseek': 'DeepSeek',
    'zhipu': '智谱 AI',
    'minimax': 'MiniMax',
    'moonshot': '月之暗面',
    'baidu': '百度',
    'ali': '阿里',
  };
  return names[provider.value] || provider.value;
});

// 解析 item.data 获取模型能力
const modelCapabilities = computed(() => {
  const item = props.item as IntegrationDisplayItem;
  if (item.__item?.data) {
    const data = JSON.parse(item.__item.data || '{}') as Record<string, any>;
    const capabilities = data.capabilities || {};
    return {
      thinking: Boolean(capabilities.thinking),
      image: Boolean(capabilities.image_support),
      tool: Boolean(capabilities.tool_calling),
    };
  }
  return { thinking: false, image: false, tool: false };
});

// 能力标签
const thinkingMode = computed(() => modelCapabilities.value.thinking);
const imageSupport = computed(() => modelCapabilities.value.image);
const toolCalling = computed(() => modelCapabilities.value.tool);

// 格式化日期
function formatDate(dateStr: string) {
  if (!dateStr) return '';
  const date = new Date(dateStr);
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  });
}
</script>
