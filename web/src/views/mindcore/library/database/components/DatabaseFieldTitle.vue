<script setup lang="ts">
/**
 * 字段标题组件（带 Tooltip）
 * 对标 coze-studio 的 DatabaseFieldTitle
 * 显示字段名称和详细说明 Tooltip
 */
import { computed } from 'vue';
import { Info } from 'lucide-vue-next';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';

interface Props {
  field: string;
  required?: boolean;
  tip?: string | any;
}

const props = withDefaults(defineProps<Props>(), {
  required: false,
});

const hasTip = computed(() => Boolean(props.tip));
</script>

<template>
  <div class="flex items-center gap-1.5">
    <span class="text-sm font-medium text-gray-700">{{ field }}</span>
    <span v-if="required" class="text-red-500">*</span>
    
    <TooltipProvider v-if="hasTip">
      <Tooltip>
        <TooltipTrigger as-child>
          <Info class="size-3.5 text-gray-400 hover:text-gray-600 cursor-help" />
        </TooltipTrigger>
        <TooltipContent class="max-w-md p-3">
          <div class="text-sm leading-relaxed">
            <component :is="tip" v-if="typeof tip !== 'string'" />
            <p v-else>{{ tip }}</p>
          </div>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  </div>
</template>