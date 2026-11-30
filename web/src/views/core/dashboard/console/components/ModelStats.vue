<script setup lang="ts">
import { Badge } from '@/components/ui/badge'

interface ModelStat {
  name: string
  calls: number
  percentage: number
  status: 'active' | 'inactive'
}

const modelStats: ModelStat[] = [
  {
    name: 'GPT-4',
    calls: 1247,
    percentage: 38,
    status: 'active',
  },
  {
    name: 'Claude-3',
    calls: 892,
    percentage: 27,
    status: 'active',
  },
  {
    name: 'DeepSeek',
    calls: 654,
    percentage: 20,
    status: 'active',
  },
  {
    name: 'Qwen',
    calls: 498,
    percentage: 15,
    status: 'active',
  },
]

const totalCalls = modelStats.reduce((sum, m) => sum + m.calls, 0)
</script>

<template>
  <div class="flex flex-col h-full">
    <div class="space-y-2 flex-1">
      <div class="text-sm text-muted-foreground">
        总调用次数: <span class="font-bold text-foreground">{{ totalCalls }}</span>
      </div>
      <div v-for="model in modelStats" :key="model.name" class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <span class="text-sm font-medium">{{ model.name }}</span>
          <Badge v-if="model.status === 'active'" variant="default" class="text-xs">
            活跃
          </Badge>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-sm text-muted-foreground">{{ model.calls }}</span>
          <div class="w-16 h-2 rounded-full bg-muted overflow-hidden">
            <div
              class="h-full rounded-full bg-primary"
              :style="{ width: `${model.percentage}%` }"
            />
          </div>
          <span class="text-xs text-muted-foreground">{{ model.percentage }}%</span>
        </div>
      </div>
    </div>
  </div>
</template>