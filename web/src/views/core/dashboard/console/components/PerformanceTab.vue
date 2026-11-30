<script setup lang="ts">
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Progress } from '@/components/ui/progress'

interface PerformanceMetric {
  name: string
  value: number
  unit: string
  change: number
  status: 'good' | 'warning' | 'critical'
}

const metrics: PerformanceMetric[] = [
  { name: '平均响应时间', value: 245, unit: 'ms', change: -12, status: 'good' },
  { name: 'P95 响应时间', value: 890, unit: 'ms', change: 5, status: 'warning' },
  { name: '吞吐量', value: 1250, unit: 'req/s', change: 8, status: 'good' },
  { name: '错误率', value: 0.8, unit: '%', change: -0.2, status: 'good' },
]

const slowRequests = [
  { endpoint: '/api/v1/chat/completions', duration: 2.3, timestamp: '09:25:30' },
  { endpoint: '/api/v1/knowledge/search', duration: 1.8, timestamp: '09:24:15' },
  { endpoint: '/api/v1/agents/execute', duration: 1.5, timestamp: '09:23:45' },
  { endpoint: '/api/v1/workflow/run', duration: 1.2, timestamp: '09:22:10' },
]

function getStatusColor(status: PerformanceMetric['status']) {
  const colors = {
    good: 'bg-green-500',
    warning: 'bg-yellow-500',
    critical: 'bg-red-500',
  }
  return colors[status]
}

function getChangeColor(change: number) {
  return change > 0 ? 'text-red-500' : 'text-green-500'
}
</script>

<template>
  <div class="flex flex-col gap-4 h-full">
    <!-- 性能指标卡片 -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      <Card v-for="metric in metrics" :key="metric.name">
        <CardHeader class="pb-2">
          <div class="flex items-center justify-between">
            <CardTitle class="text-sm font-medium">{{ metric.name }}</CardTitle>
            <div :class="['w-2 h-2 rounded-full', getStatusColor(metric.status)]" />
          </div>
        </CardHeader>
        <CardContent>
          <div class="text-2xl font-bold">
            {{ metric.value }}<span class="text-sm text-muted-foreground ml-1">{{ metric.unit }}</span>
          </div>
          <p :class="['text-xs mt-1', getChangeColor(metric.change)]">
            {{ metric.change > 0 ? '+' : '' }}{{ metric.change }}{{ metric.unit === '%' ? '%' : '' }} 较昨日
          </p>
        </CardContent>
      </Card>
    </div>

    <!-- 慢请求分析 -->
    <Card class="flex-1 min-h-0">
      <CardHeader>
        <CardTitle>慢请求分析 (Top 10)</CardTitle>
      </CardHeader>
      <CardContent class="h-[calc(100%-80px)] overflow-auto">
        <div class="space-y-3">
          <div
            v-for="(req, index) in slowRequests"
            :key="index"
            class="flex items-center justify-between p-3 rounded-lg border bg-muted/30"
          >
            <div class="flex items-center gap-3 flex-1 min-w-0">
              <Badge variant="outline" class="shrink-0">{{ index + 1 }}</Badge>
              <code class="text-sm truncate">{{ req.endpoint }}</code>
            </div>
            <div class="flex items-center gap-4 shrink-0">
              <span class="text-sm text-muted-foreground">{{ req.timestamp }}</span>
              <Badge variant="destructive">{{ req.duration }}s</Badge>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
