<script setup lang="ts">
import { ChevronRight, Flame } from 'lucide-vue-next'
import InsightCardShell from './InsightCardShell.vue'
</script>

<template>
  <InsightCardShell>
    <div class="flex h-full flex-col px-5 py-4">
      <div class="flex shrink-0 items-start justify-between">
        <span class="text-sm font-semibold text-foreground">Token 消耗</span>
        <Flame class="h-4 w-4 text-orange-500" />
      </div>

      <div class="mt-auto flex items-end justify-between gap-2">
        <div>
          <p class="text-xl font-bold leading-none tracking-tight sm:text-2xl">18.47 M</p>
          <p class="mt-1.5 text-xs text-muted-foreground">高于平时</p>
        </div>
        <button
          type="button"
          class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-muted/70 text-muted-foreground transition-colors hover:bg-muted"
          aria-label="查看详情"
        >
          <ChevronRight class="h-3.5 w-3.5" />
        </button>
      </div>
    </div>
  </InsightCardShell>
</template>
