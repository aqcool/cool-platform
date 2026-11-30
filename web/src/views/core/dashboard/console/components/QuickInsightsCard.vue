<script setup lang="ts">
import { Pin } from 'lucide-vue-next'
import InsightCardShell from './InsightCardShell.vue'

const insights = [
  { value: '¥1,245', label: '今日' },
  { value: '¥12.74 K', label: '本月' },
  { value: '+18.4%', label: '增长', accent: true },
]
</script>

<template>
  <InsightCardShell class="h-[120px]">
    <div class="flex h-full flex-col px-5 py-4">
      <div class="mb-2 flex shrink-0 items-center justify-between">
        <span class="text-sm font-semibold text-foreground">快速洞察</span>
        <button
          type="button"
          class="text-orange-500"
          aria-label="固定卡片"
        >
          <Pin class="h-4 w-4" />
        </button>
      </div>

      <div class="grid min-h-0 flex-1 grid-cols-3">
        <div
          v-for="(item, index) in insights"
          :key="item.label"
          class="flex flex-col items-center justify-center px-2"
          :class="index > 0 ? 'border-l border-dashed border-border/60' : ''"
        >
          <p
            class="text-xl font-bold leading-none tracking-tight sm:text-2xl"
            :class="item.accent ? 'text-emerald-600 dark:text-emerald-400' : 'text-foreground'"
          >
            {{ item.value }}
          </p>
          <p class="mt-1.5 text-xs text-muted-foreground">{{ item.label }}</p>
        </div>
      </div>
    </div>
  </InsightCardShell>
</template>
