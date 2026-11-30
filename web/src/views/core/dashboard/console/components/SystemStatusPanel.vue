<script setup lang="ts">
import { Activity, CheckCircle2, Clock, HardDrive, Zap } from 'lucide-vue-next'
import type { Component } from 'vue'

interface StatusItem {
  label: string
  value: string
  hint: string
  icon: Component
  iconClass: string
  hintClass: string
  bgClass: string
}

const statusItems: StatusItem[] = [
  {
    label: 'API 成功率',
    value: '98%',
    hint: '稳定',
    icon: CheckCircle2,
    iconClass: 'text-emerald-500',
    hintClass: 'text-emerald-600 dark:text-emerald-400',
    bgClass: 'bg-emerald-500/5',
  },
  {
    label: '响应时间',
    value: '200ms',
    hint: '可接受',
    icon: Clock,
    iconClass: 'text-sky-500',
    hintClass: 'text-sky-600 dark:text-sky-400',
    bgClass: 'bg-sky-500/5',
  },
  {
    label: 'AI 性能',
    value: '350 tok/req',
    hint: '高效',
    icon: Zap,
    iconClass: 'text-violet-500',
    hintClass: 'text-violet-600 dark:text-violet-400',
    bgClass: 'bg-violet-500/5',
  },
  {
    label: '服务器负载',
    value: '75%',
    hint: '高负载',
    icon: HardDrive,
    iconClass: 'text-rose-500',
    hintClass: 'text-rose-600 dark:text-rose-400',
    bgClass: 'bg-rose-500/5',
  },
]
</script>

<template>
  <div class="flex flex-col overflow-hidden rounded-2xl border border-border/50 bg-card shadow-[0_8px_30px_rgb(0,0,0,0.04)]">
    <div class="flex items-center justify-between border-b border-border/40 px-4 py-2.5">
      <div class="flex items-center gap-1.5">
        <Activity class="h-3.5 w-3.5 text-primary" />
        <span class="text-xs font-semibold">系统状态</span>
      </div>
      <div class="flex items-center gap-1 text-[10px] text-emerald-600 dark:text-emerald-400">
        <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
        运行正常
      </div>
    </div>

    <div class="grid grid-cols-2 gap-2 p-3">
      <div
        v-for="item in statusItems"
        :key="item.label"
        class="flex flex-col justify-between rounded-lg p-2.5"
        :class="item.bgClass"
      >
        <div class="flex items-start justify-between">
          <component :is="item.icon" class="h-3.5 w-3.5" :class="item.iconClass" />
          <span class="text-[9px] font-semibold" :class="item.hintClass">{{ item.hint }}</span>
        </div>
        <div class="mt-2">
          <p class="text-[10px] text-muted-foreground">{{ item.label }}</p>
          <p class="text-sm font-bold leading-tight">{{ item.value }}</p>
        </div>
      </div>
    </div>
  </div>
</template>
