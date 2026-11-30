<script setup lang="ts">
import { Download, Globe } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

const trends = [
  { name: '北京', value: 92, barClass: 'bg-primary' },
  { name: '上海', value: 88, barClass: 'bg-primary/85' },
  { name: '深圳', value: 76, barClass: 'bg-primary/70' },
  { name: '杭州', value: 71, barClass: 'bg-primary/60' },
  { name: '成都', value: 58, barClass: 'bg-primary/50' },
  { name: '广州', value: 52, barClass: 'bg-primary/40' },
]
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden rounded-2xl border border-border/50 bg-card shadow-[0_8px_30px_rgb(0,0,0,0.04)]">
    <div class="flex items-center justify-between border-b border-border/40 px-4 py-2.5">
      <div class="flex items-center gap-1.5">
        <Globe class="h-3.5 w-3.5 text-primary" />
        <span class="text-xs font-semibold">AI 趋势</span>
      </div>
      <Button variant="outline" size="sm" class="h-7 gap-1 rounded-lg px-2.5 text-[11px]">
        <Download class="h-3 w-3" />
        下载
      </Button>
    </div>

    <div class="flex flex-1 flex-col justify-center gap-3 p-4">
      <div v-for="item in trends" :key="item.name" class="space-y-1.5">
        <div class="flex items-center justify-between text-[11px]">
          <span class="text-muted-foreground">{{ item.name }}</span>
          <span class="font-semibold tabular-nums">{{ item.value }}%</span>
        </div>
        <div class="h-2.5 overflow-hidden rounded-full bg-muted/40">
          <div
            class="h-full rounded-full transition-all"
            :class="item.barClass"
            :style="{ width: `${item.value}%` }"
          />
        </div>
      </div>
    </div>
  </div>
</template>
