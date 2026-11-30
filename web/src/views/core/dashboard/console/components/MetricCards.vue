<script setup lang="ts">
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'

interface Metric {
  title: string
  value: string
  change: string
  changeType: 'up' | 'down' | 'neutral'
  icon: string
}

const metrics: Metric[] = [
  {
    title: 'API 调用',
    value: '12,847',
    change: '+23.5%',
    changeType: 'up',
    icon: 'M22 12h-4l-3 9L9 3l-3 9H2',
  },
  {
    title: '在线用户',
    value: '156',
    change: '+12',
    changeType: 'up',
    icon: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75M9 7a4 4 0 1 0 0 8a4 4 0 0 0 0-8',
  },
  {
    title: '活跃会话',
    value: '423',
    change: '+8.2%',
    changeType: 'up',
    icon: 'M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2M9 7a4 4 0 1 0 0 8a4 4 0 0 0 0-8M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75',
  },
  {
    title: '模型调用',
    value: '3,291',
    change: '+15.3%',
    changeType: 'up',
    icon: 'M12 2L2 7l10 5l10-5l-10-5zM2 17l10 5l10-5M2 12l10 5l10-5',
  },
  {
    title: 'Token 使用',
    value: '1.2M',
    change: '+28.7%',
    changeType: 'up',
    icon: 'M4 4h16v16H4V4zM8 8h8v8H8V8z',
  },
  {
    title: '平均响应',
    value: '245ms',
    change: '-12ms',
    changeType: 'down',
    icon: 'M12 2v20M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6',
  },
]
</script>

<template>
  <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
    <Card v-for="metric in metrics" :key="metric.title">
      <CardHeader class="flex flex-row items-center justify-between pb-2 space-y-0">
        <CardTitle class="text-sm font-medium">
          {{ metric.title }}
        </CardTitle>
        <svg
          xmlns="http://www.w3.org/2000/svg"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          class="h-4 w-4 text-muted-foreground"
        >
          <path :d="metric.icon" />
        </svg>
      </CardHeader>
      <CardContent>
        <div class="text-2xl font-bold">{{ metric.value }}</div>
        <p
          class="text-xs text-muted-foreground"
          :class="{
            'text-green-600': metric.changeType === 'up',
            'text-red-600': metric.changeType === 'down',
          }"
        >
          {{ metric.change }} from last hour
        </p>
      </CardContent>
    </Card>
  </div>
</template>