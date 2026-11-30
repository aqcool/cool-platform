<script setup lang="ts">
import { ArrowLeftRight, LayoutGrid, RefreshCw } from 'lucide-vue-next'
import { VisAxis, VisLine, VisXYContainer } from '@unovis/vue'
import type { ChartConfig } from '@/components/ui/chart'
import {
  ChartContainer,
  ChartCrosshair,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  componentToString,
} from '@/components/ui/chart'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

const chartData = [
  { date: new Date('2026-03-01'), qwen: 410, deepseek: 310, wenxin: 320 },
  { date: new Date('2026-03-02'), qwen: 380, deepseek: 295, wenxin: 305 },
  { date: new Date('2026-03-03'), qwen: 420, deepseek: 330, wenxin: 315 },
  { date: new Date('2026-03-04'), qwen: 395, deepseek: 300, wenxin: 290 },
  { date: new Date('2026-03-05'), qwen: 430, deepseek: 340, wenxin: 325 },
  { date: new Date('2026-03-06'), qwen: 410, deepseek: 310, wenxin: 320 },
]
type Data = (typeof chartData)[number]

const chartConfig = {
  qwen: {
    label: '通义千问',
    color: 'hsl(24 95% 53%)',
  },
  deepseek: {
    label: 'DeepSeek',
    color: 'hsl(142 71% 45%)',
  },
  wenxin: {
    label: '文心一言',
    color: 'hsl(217 91% 60%)',
  },
} satisfies ChartConfig

const timeRange = ref('month')
</script>

<template>
  <div class="flex h-full min-h-0 flex-col overflow-hidden rounded-2xl border border-border/50 bg-card shadow-[0_8px_30px_rgb(0,0,0,0.04)]">
    <div class="flex items-start justify-between gap-3 border-b border-border/40 px-4 py-3">
      <div class="min-w-0">
        <p class="text-xs font-semibold text-foreground">模型概览</p>
        <div class="mt-0.5 flex items-baseline gap-1.5">
          <span class="text-2xl font-bold leading-none tracking-tight">627K</span>
          <span class="rounded bg-primary/10 px-1 py-0.5 text-[10px] font-semibold text-primary">+2.14%</span>
        </div>
        <p class="mt-0.5 text-[11px] text-muted-foreground">今日处理的 Token 数</p>
      </div>

      <div class="flex shrink-0 items-center gap-0.5">
        <Button variant="ghost" size="icon" class="h-7 w-7 rounded-full bg-muted/50" aria-label="切换视图">
          <ArrowLeftRight class="h-3 w-3" />
        </Button>
        <Button variant="ghost" size="icon" class="h-7 w-7 rounded-full bg-muted/50" aria-label="网格视图">
          <LayoutGrid class="h-3 w-3" />
        </Button>
        <Button variant="ghost" size="icon" class="h-7 w-7 rounded-full bg-muted/50" aria-label="刷新">
          <RefreshCw class="h-3 w-3" />
        </Button>
        <Select v-model="timeRange">
          <SelectTrigger class="h-7 w-[4.75rem] rounded-md border-border/60 px-2 text-[11px]" aria-label="选择时间范围">
            <SelectValue placeholder="本月" />
          </SelectTrigger>
          <SelectContent class="rounded-lg">
            <SelectItem value="month" class="text-xs">本月</SelectItem>
            <SelectItem value="week" class="text-xs">本周</SelectItem>
            <SelectItem value="today" class="text-xs">今日</SelectItem>
          </SelectContent>
        </Select>
      </div>
    </div>

    <div class="flex min-h-0 flex-1 flex-col px-2 pb-3 pt-1 sm:px-4">
      <ChartContainer
        :config="chartConfig"
        class="flex min-h-[200px] w-full flex-1 flex-col !aspect-auto !justify-start [&_[data-vis-xy-container]]:min-h-0 [&_[data-vis-xy-container]]:flex-1"
        :cursor="false"
      >
        <VisXYContainer
          :data="chartData"
          :margin="{ left: -24, top: 8, right: 8, bottom: 0 }"
          :y-domain="[250, 450]"
        >
          <VisLine
            :x="(d: Data) => d.date"
            :y="[(d: Data) => d.qwen, (d: Data) => d.deepseek, (d: Data) => d.wenxin]"
            :color="(_d: Data, i: number) => [chartConfig.qwen.color, chartConfig.deepseek.color, chartConfig.wenxin.color][i]"
            :line-width="2"
            :curve-type="'basis'"
          />
          <VisAxis
            type="x"
            :x="(d: Data) => d.date"
            :tick-line="false"
            :domain-line="false"
            :grid-line="false"
            :num-ticks="6"
            :tick-format="(d: number) => {
              const date = new Date(d)
              return date.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' })
            }"
          />
          <VisAxis type="y" :num-ticks="5" :tick-line="false" :domain-line="false" :grid-line="true" />
          <ChartTooltip />
          <ChartCrosshair
            :template="componentToString(chartConfig, ChartTooltipContent, {
              labelFormatter: (d) => new Date(d).toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' }),
            })"
            :color="(_d: Data, i: number) => [chartConfig.qwen.color, chartConfig.deepseek.color, chartConfig.wenxin.color][i % 3]"
          />
        </VisXYContainer>
        <ChartLegendContent class="shrink-0 justify-center pt-1 text-[11px]" />
      </ChartContainer>
    </div>
  </div>
</template>
