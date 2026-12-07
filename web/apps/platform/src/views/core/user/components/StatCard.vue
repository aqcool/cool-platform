<template>
  <Card class="border-0 shadow-sm hover:shadow-md transition-shadow duration-200">
    <CardContent class="p-5">
      <div class="flex items-start justify-between">
        <div class="flex-1">
          <p class="text-sm font-medium text-gray-600 mb-2">{{ title }}</p>
          <div class="flex items-baseline gap-2">
            <span class="text-3xl font-bold text-gray-900 tabular-nums">
              {{ formattedValue }}
            </span>
            <span
              v-if="trend"
              class="text-sm font-medium"
              :class="trendColor"
            >
              {{ trend }}
            </span>
          </div>
        </div>
        <div
          class="w-12 h-12 rounded-xl flex items-center justify-center"
          :class="iconBgColor"
        >
          <component :is="icon" class="w-6 h-6" :class="iconColor" />
        </div>
      </div>
    </CardContent>
  </Card>
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import { Card, CardContent } from '@cool/ui/components/ui/card';
import type { Component } from 'vue';

interface Props {
  title: string;
  value: number;
  icon: Component;
  color?: 'blue' | 'green' | 'purple' | 'red' | 'orange';
  trend?: string;
}

const props = withDefaults(defineProps<Props>(), {
  color: 'blue',
  trend: undefined,
});

const formattedValue = computed(() => {
  return new Intl.NumberFormat('zh-CN').format(props.value);
});

const trendColor = computed(() => {
  if (!props.trend) return '';
  return props.trend.startsWith('+') ? 'text-green-600' : 'text-red-600';
});

const iconBgColor = computed(() => {
  const colors = {
    blue: 'bg-blue-50',
    green: 'bg-green-50',
    purple: 'bg-purple-50',
    red: 'bg-red-50',
    orange: 'bg-orange-50',
  };
  return colors[props.color];
});

const iconColor = computed(() => {
  const colors = {
    blue: 'text-blue-600',
    green: 'text-green-600',
    purple: 'text-purple-600',
    red: 'text-red-600',
    orange: 'text-orange-600',
  };
  return colors[props.color];
});
</script>
