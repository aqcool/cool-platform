<script setup lang="ts">
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import MetricCards from './components/MetricCards.vue'
import TrendChart from './components/TrendChart.vue'
import SystemResources from './components/SystemResources.vue'
import ModelStats from './components/ModelStats.vue'
import PerformanceTab from './components/PerformanceTab.vue'
import LogsTab from './components/LogsTab.vue'

const tabs = [
  { name: '概览', value: 'overview' },
  { name: '性能', value: 'performance' },
  { name: '日志', value: 'logs' },
]

const activeTab = ref(tabs[0].value)
</script>

<template>
  <div class="flex flex-col w-full h-full min-h-0">
    <div class="flex items-center justify-between shrink-0 mb-4">
      <div>
        <h1 class="text-2xl font-bold">控制台</h1>
        <p class="text-sm text-muted-foreground ">系统运维监控中心</p>
      </div>
    </div>

    <Tabs :default-value="activeTab" class="w-full flex-1 min-h-0 flex flex-col">
      <TabsList class="shrink-0">
        <TabsTrigger
          v-for="tab in tabs"
          :key="tab.value"
          :value="tab.value"
        >
          {{ tab.name }}
        </TabsTrigger>
      </TabsList>
      <TabsContent value="overview" class="flex-1 min-h-0 flex flex-col gap-4">
        <!-- 关键指标卡片 -->
        <MetricCards class="shrink-0" />
        
        <!-- 图表与侧边栏 - 占满剩余空间 -->
        <div class="flex flex-col gap-4 lg:flex-row flex-1 min-h-0">
          <!-- 调用趋势图表 -->
          <div class="flex-2 min-w-0 min-h-0">
            <TrendChart class="h-full" />
          </div>
          
          <!-- 侧边栏 - 两个独立卡片占满高度 -->
          <div class="flex-1 flex flex-col gap-4 min-h-0">
            <Card class="flex-1 min-h-0">
              <CardHeader>
                <CardTitle>系统资源</CardTitle>
              </CardHeader>
              <CardContent class="flex-1">
                <SystemResources />
              </CardContent>
            </Card>
            <Card class="flex-1 min-h-0">
              <CardHeader>
                <CardTitle>模型调用统计</CardTitle>
              </CardHeader>
              <CardContent class="flex-1">
                <ModelStats />
              </CardContent>
            </Card>
          </div>
        </div>
      </TabsContent>
      
      <TabsContent value="performance" class="flex-1 min-h-0">
        <PerformanceTab />
      </TabsContent>
      
      <TabsContent value="logs" class="flex-1 min-h-0">
        <LogsTab />
      </TabsContent>
    </Tabs>
  </div>
</template>
