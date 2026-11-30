<script setup lang="ts">
import { Cpu, Target } from 'lucide-vue-next'
import ConsoleHero from './components/ConsoleHero.vue'
import QuickInsightsCard from './components/QuickInsightsCard.vue'
import TokenConsumptionCard from './components/TokenConsumptionCard.vue'
import MetricStatCard from './components/MetricStatCard.vue'
import PromoUpgradeCard from './components/PromoUpgradeCard.vue'
import TrendChart from './components/TrendChart.vue'
import SystemStatusPanel from './components/SystemStatusPanel.vue'
import ModelGrid from './components/ModelGrid.vue'
import BottomInsightCards from './components/BottomInsightCards.vue'
</script>

<template>
  <div
    class="-m-4 flex h-[calc(100%+2rem)] min-h-0 w-[calc(100%+2rem)] flex-col gap-5 overflow-auto bg-white p-4 pb-8 dark:bg-background md:-m-6 md:h-[calc(100%+3rem)] md:w-[calc(100%+3rem)] md:gap-6 md:p-6"
  >
    <ConsoleHero />

    <div class="flex flex-col gap-6">
      <div class="grid auto-rows-[120px] gap-6 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-6">
        <QuickInsightsCard class="sm:col-span-2 lg:col-span-2 2xl:col-span-4" />
        <TokenConsumptionCard class="sm:col-span-2 lg:col-span-1 2xl:col-span-2" />

        <MetricStatCard
          title="AI 模型准确率"
          value="97.2%"
          hint="性能稳定"
          :icon="Target"
          icon-class="text-emerald-600 dark:text-emerald-400"
          class="2xl:col-span-2"
        />
        <MetricStatCard
          title="处理能力"
          value="96 TFLOPS"
          hint="性能处于峰值"
          :icon="Cpu"
          icon-class="text-violet-600 dark:text-violet-400"
          class="2xl:col-span-2"
        />
        <PromoUpgradeCard class="2xl:col-span-2" />
      </div>

      <div class="grid grid-cols-12 items-stretch gap-4">
        <div class="col-span-12 flex min-h-0 lg:col-span-8">
          <TrendChart class="min-h-0 w-full flex-1" />
        </div>
        <div class="col-span-12 flex flex-col gap-4 lg:col-span-4">
          <SystemStatusPanel />
          <ModelGrid />
        </div>
      </div>

      <BottomInsightCards />
    </div>
  </div>
</template>
