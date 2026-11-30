<script setup lang="ts">
import { VisArea, VisAxis, VisLine, VisXYContainer } from '@unovis/vue'
import type { ChartConfig } from '@/components/ui/chart'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  ChartContainer,
  ChartCrosshair,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  componentToString,
} from '@/components/ui/chart'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

const chartData = [
  { date: new Date('2026-04-01'), api_calls: 222, agent_calls: 150 },
  { date: new Date('2026-04-02'), api_calls: 97, agent_calls: 180 },
  { date: new Date('2026-04-03'), api_calls: 167, agent_calls: 120 },
  { date: new Date('2026-04-04'), api_calls: 242, agent_calls: 260 },
  { date: new Date('2026-04-05'), api_calls: 373, agent_calls: 290 },
  { date: new Date('2026-04-06'), api_calls: 301, agent_calls: 340 },
  { date: new Date('2026-04-07'), api_calls: 245, agent_calls: 180 },
  { date: new Date('2026-04-08'), api_calls: 409, agent_calls: 320 },
  { date: new Date('2026-04-09'), api_calls: 59, agent_calls: 110 },
  { date: new Date('2026-04-10'), api_calls: 261, agent_calls: 190 },
  { date: new Date('2026-04-11'), api_calls: 327, agent_calls: 350 },
  { date: new Date('2026-04-12'), api_calls: 292, agent_calls: 210 },
  { date: new Date('2026-04-13'), api_calls: 342, agent_calls: 380 },
  { date: new Date('2026-04-14'), api_calls: 137, agent_calls: 220 },
  { date: new Date('2026-04-15'), api_calls: 120, agent_calls: 170 },
  { date: new Date('2026-04-16'), api_calls: 138, agent_calls: 190 },
  { date: new Date('2026-04-17'), api_calls: 446, agent_calls: 360 },
  { date: new Date('2026-04-18'), api_calls: 364, agent_calls: 410 },
  { date: new Date('2026-04-19'), api_calls: 243, agent_calls: 180 },
  { date: new Date('2026-04-20'), api_calls: 89, agent_calls: 150 },
  { date: new Date('2026-04-21'), api_calls: 137, agent_calls: 200 },
  { date: new Date('2026-04-22'), api_calls: 224, agent_calls: 170 },
  { date: new Date('2026-04-23'), api_calls: 138, agent_calls: 230 },
  { date: new Date('2026-04-24'), api_calls: 387, agent_calls: 290 },
  { date: new Date('2026-04-25'), api_calls: 215, agent_calls: 250 },
  { date: new Date('2026-04-26'), api_calls: 75, agent_calls: 130 },
  { date: new Date('2026-04-27'), api_calls: 383, agent_calls: 420 },
  { date: new Date('2026-04-28'), api_calls: 122, agent_calls: 180 },
  { date: new Date('2026-04-29'), api_calls: 315, agent_calls: 240 },
  { date: new Date('2026-04-30'), api_calls: 454, agent_calls: 380 },
  { date: new Date('2026-05-01'), api_calls: 165, agent_calls: 220 },
  { date: new Date('2026-05-02'), api_calls: 293, agent_calls: 310 },
  { date: new Date('2026-05-03'), api_calls: 247, agent_calls: 190 },
  { date: new Date('2026-05-04'), api_calls: 385, agent_calls: 420 },
  { date: new Date('2026-05-05'), api_calls: 481, agent_calls: 390 },
  { date: new Date('2026-05-06'), api_calls: 498, agent_calls: 520 },
  { date: new Date('2026-05-07'), api_calls: 388, agent_calls: 300 },
]
type Data = typeof chartData[number]

const chartConfig = {
  api_calls: {
    label: 'API调用',
    color: 'var(--chart-1)',
  },
  agent_calls: {
    label: '智能体调用',
    color: 'var(--chart-2)',
  },
} satisfies ChartConfig

const svgDefs = `
  <linearGradient id="fillApiCalls" x1="0" y1="0" x2="0" y2="1">
    <stop
      offset="5%"
      stop-color="var(--color-api_calls)"
      stop-opacity="0.8"
    />
    <stop
      offset="95%"
      stop-color="var(--color-api_calls)"
      stop-opacity="0.1"
    />
  </linearGradient>
  <linearGradient id="fillAgentCalls" x1="0" y1="0" x2="0" y2="1">
    <stop
      offset="5%"
      stop-color="var(--color-agent_calls)"
      stop-opacity="0.8"
    />
    <stop
      offset="95%"
      stop-color="var(--color-agent_calls)"
      stop-opacity="0.1"
    />
  </linearGradient>
`

const timeRange = ref('7d')
const filterRange = computed(() => {
  return chartData.filter((item) => {
    const date = new Date(item.date)
    const referenceDate = new Date('2026-05-07')
    let daysToSubtract = 90
    if (timeRange.value === '30d') {
      daysToSubtract = 30
    }
    else if (timeRange.value === '7d') {
      daysToSubtract = 7
    }
    const startDate = new Date(referenceDate)
    startDate.setDate(startDate.getDate() - daysToSubtract)
    return date >= startDate
  })
})
</script>

<template>
  <Card class="pt-0">
    <CardHeader class="flex items-center gap-2 space-y-0 border-b py-5 sm:flex-row">
      <div class="grid flex-1 gap-1">
        <CardTitle>调用趋势</CardTitle>
        <CardDescription>
          显示平台调用量的趋势变化
        </CardDescription>
      </div>
      <Select v-model="timeRange">
        <SelectTrigger
          class="hidden w-40 rounded-lg sm:ml-auto sm:flex"
          aria-label="Select a value"
        >
          <SelectValue placeholder="Last 7 days" />
        </SelectTrigger>
        <SelectContent class="rounded-xl">
          <SelectItem value="90d" class="rounded-lg">
            Last 3 months
          </SelectItem>
          <SelectItem value="30d" class="rounded-lg">
            Last 30 days
          </SelectItem>
          <SelectItem value="7d" class="rounded-lg">
            Last 7 days
          </SelectItem>
        </SelectContent>
      </Select>
    </CardHeader>
    <CardContent class="px-2 pt-4 sm:px-6 sm:pt-6">
      <ChartContainer :config="chartConfig" class="aspect-auto h-full w-full" :cursor="false">
        <VisXYContainer
          :data="filterRange"
          :svg-defs="svgDefs"
          :margin="{ left: -40 }"
          :y-domain="[0, 600]"
        >
          <VisArea
            :x="(d: Data) => d.date"
            :y="[(d: Data) => d.agent_calls, (d: Data) => d.api_calls]"
            :color="(_d: Data, i: number) => ['url(#fillAgentCalls)', 'url(#fillApiCalls)'][i]"
            :opacity="0.6"
          />
          <VisLine
            :x="(d: Data) => d.date"
            :y="[(d: Data) => d.agent_calls, (d: Data) => d.api_calls]"
            :color="(_d: Data, i: number) => [chartConfig.agent_calls.color, chartConfig.api_calls.color][i]"
            :line-width="1"
          />
          <VisAxis
            type="x"
            :x="(d: Data) => d.date"
            :tick-line="false"
            :domain-line="false"
            :grid-line="false"
            :num-ticks="6"
            :tick-format="(d: number, _index: number) => {
              const date = new Date(d)
              return date.toLocaleDateString('zh-CN', {
                month: 'short',
                day: 'numeric',
              })
            }"
          />
          <VisAxis
            type="y"
            :num-ticks="3"
            :tick-line="false"
            :domain-line="false"
          />
          <ChartTooltip />
          <ChartCrosshair
            :template="componentToString(chartConfig, ChartTooltipContent, {
              labelFormatter: (d) => {
                return new Date(d).toLocaleDateString('zh-CN', {
                  month: 'short',
                  day: 'numeric',
                })
              },
            })"
            :color="(_d: Data, i: number) => [chartConfig.agent_calls.color, chartConfig.api_calls.color][i % 2]"
          />
        </VisXYContainer>

        <ChartLegendContent />
      </ChartContainer>
    </CardContent>
  </Card>
</template>