<script setup lang="ts">
import { computed } from 'vue';
import { Brain, Image as ImageIcon, Wrench, CheckCircle, XCircle, AlertCircle, type LucideIcon } from 'lucide-vue-next';
import { Badge } from '@/components/ui/badge';
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from '@/components/ui/hover-card';

export type CapabilityType = 'thinking' | 'image' | 'tool' | 'status';

export interface CapabilityBadgeProps {
  type: CapabilityType;
  value?: boolean | number;
  statusValue?: number;
}

const props = withDefaults(defineProps<CapabilityBadgeProps>(), {
  value: true,
  statusValue: 0,
});

// 图标映射
const iconMap: Record<string, LucideIcon> = {
  thinking: Brain,
  image: ImageIcon,
  tool: Wrench,
  status: AlertCircle,
};

// 标签映射
const labelMap: Record<string, string> = {
  thinking: '思考模式',
  image: '图片输入',
  tool: '工具调用',
};

// 状态配置
const statusConfig: Record<number, { icon: LucideIcon; label: string }> = {
  0: { icon: AlertCircle, label: '未配置' },
  1: { icon: CheckCircle, label: '已启用' },
  2: { icon: XCircle, label: '已禁用' },
  3: { icon: AlertCircle, label: '连接错误' },
};

const icon = computed<LucideIcon>(() => {
  if (props.type === 'status') {
    return statusConfig[props.statusValue]?.icon || AlertCircle;
  }
  return iconMap[props.type] || AlertCircle;
});

const label = computed(() => {
  if (props.type === 'status') {
    return statusConfig[props.statusValue]?.label || '未知状态';
  }
  return labelMap[props.type] || '';
});

const showBadge = computed(() => {
  if (props.type === 'status') {
    return true; // 状态始终显示
  }
  return props.value === true;
});

const badgeClass = computed(() => {
  if (props.type !== 'status') {
    return 'bg-secondary text-secondary-foreground';
  }
  const classes: Record<number, string> = {
    0: 'bg-amber-50 text-amber-600',
    1: 'bg-emerald-50 text-emerald-600',
    2: 'bg-gray-100 text-gray-500',
    3: 'bg-red-50 text-red-600',
  };
  return classes[props.statusValue] || 'bg-gray-100 text-gray-500';
});
</script>

<template>
  <Badge
    v-if="showBadge"
    variant="secondary"
    class="cursor-default p-1.5 border-transparent"
    :class="badgeClass"
  >
    <HoverCard>
      <HoverCardTrigger as-child>
        <component :is="icon" class="h-3.5 w-3.5" />
      </HoverCardTrigger>
      <HoverCardContent side="top" class="text-xs p-2 w-auto">
        {{ label }}
      </HoverCardContent>
    </HoverCard>
    <span class="sr-only">{{ label }}</span>
  </Badge>
</template>
