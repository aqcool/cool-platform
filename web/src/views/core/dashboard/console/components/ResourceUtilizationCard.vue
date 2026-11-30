<script setup lang="ts">
import { computed } from 'vue'
import { Layers, ArrowRight } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

interface AssetItem {
  label: string
  count: number
  recent: number
  color: string
}

const assets: AssetItem[] = [
  { label: '智能体', count: 48, recent: 6, color: '#22c55e' },
  { label: '工作流', count: 36, recent: 4, color: '#8b5cf6' },
  { label: '知识库', count: 22, recent: 3, color: '#f59e0b' },
  { label: '插件', count: 31, recent: 2, color: '#818cf8' },
  { label: '数据集', count: 14, recent: 1, color: '#0ea5e9' },
]

const totalCount = computed(() => assets.reduce((sum, item) => sum + item.count, 0))
const totalRecent = computed(() => assets.reduce((sum, item) => sum + item.recent, 0))
const publishedRatio = 68

// 计算圆环图扇区
const pieSegments = computed(() => {
  const total = totalCount.value
  const radius = 36
  const gap = 0.03 // 扇区间隙
  let currentAngle = -Math.PI / 2

  return assets.map((item) => {
    const angle = (item.count / total) * 2 * Math.PI
    const startAngle = currentAngle + gap
    const endAngle = currentAngle + angle - gap
    currentAngle += angle

    const x1 = 50 + radius * Math.cos(startAngle)
    const y1 = 50 + radius * Math.sin(startAngle)
    const x2 = 50 + radius * Math.cos(endAngle)
    const y2 = 50 + radius * Math.sin(endAngle)

    const largeArc = angle > Math.PI ? 1 : 0

    return {
      path: `M ${x1} ${y1} A ${radius} ${radius} 0 ${largeArc} 1 ${x2} ${y2}`,
      color: item.color,
    }
  })
})
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden rounded-2xl border border-border/50 bg-card shadow-[0_8px_30px_rgb(0,0,0,0.04)]">
    <!-- 头部 -->
    <div class="flex items-center justify-between border-b border-border/40 px-4 py-2.5">
      <div class="flex items-center gap-1.5">
        <Layers class="h-3.5 w-3.5 text-primary" />
        <span class="text-xs font-semibold">业务资产规模</span>
      </div>
      <Button variant="ghost" size="sm" class="h-7 gap-1 px-2.5 text-[11px] text-muted-foreground hover:text-foreground">
        查看全部
        <ArrowRight class="h-3 w-3" />
      </Button>
    </div>

    <div class="flex flex-1 gap-4 p-4">
      <!-- 左侧：圆环图 -->
      <div class="flex flex-col items-center justify-center gap-1">
        <div class="relative h-[90px] w-[90px]">
          <svg viewBox="0 0 100 100" class="h-full w-full -rotate-90">
            <!-- 背景圆环 -->
            <circle cx="50" cy="50" r="36" fill="none" stroke="currentColor" stroke-width="8" class="text-muted/20" />
            <!-- 数据扇区 -->
            <path
              v-for="(segment, i) in pieSegments"
              :key="i"
              :d="segment.path"
              fill="none"
              :stroke="segment.color"
              stroke-width="8"
              stroke-linecap="round"
              class="transition-all duration-500"
            />
          </svg>
          <!-- 中心文字 -->
          <div class="absolute inset-0 flex flex-col items-center justify-center">
            <span class="text-lg font-bold tabular-nums">{{ totalCount }}</span>
            <span class="text-[10px] text-muted-foreground">总计</span>
          </div>
        </div>
      </div>

      <!-- 右侧：列表 -->
      <div class="flex flex-1 flex-col justify-center gap-2.5">
        <!-- 顶部统计 -->
        <div class="flex items-center gap-3 text-[11px]">
          <span class="text-muted-foreground">
            近7日新增
            <span class="ml-0.5 font-semibold tabular-nums text-emerald-600 dark:text-emerald-400">+{{ totalRecent }}</span>
          </span>
          <span class="text-muted-foreground">
            已发布占比
            <span class="ml-0.5 font-semibold tabular-nums">{{ publishedRatio }}%</span>
          </span>
        </div>

        <!-- 资产列表 -->
        <div class="flex flex-col gap-1.5">
          <div v-for="item in assets" :key="item.label" class="flex items-center gap-2">
            <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: item.color }" />
            <span class="text-[11px] text-muted-foreground w-14 shrink-0">{{ item.label }}</span>
            <div class="flex-1 h-1.5 rounded-full bg-muted/40 overflow-hidden">
              <div
                class="h-full rounded-full transition-all"
                :style="{ width: `${(item.count / Math.max(...assets.map(a => a.count))) * 100}%`, backgroundColor: item.color }"
              />
            </div>
            <div class="flex items-center gap-1 text-[11px] w-12 justify-end shrink-0">
              <span class="font-semibold tabular-nums">{{ item.count }}</span>
              <span class="text-emerald-600 dark:text-emerald-400 text-[10px]">+{{ item.recent }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
