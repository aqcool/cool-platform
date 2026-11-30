<script setup lang="ts">
import { ChevronRight } from 'lucide-vue-next'
import type { Component } from 'vue'
import InsightCardShell from './InsightCardShell.vue'

defineProps<{
  title: string
  value: string
  hint: string
  icon: Component
  iconClass?: string
}>()
</script>

<template>
  <InsightCardShell class="group">
    <div class="flex h-full flex-col px-5 py-4">
      <div class="flex shrink-0 items-start justify-between gap-2">
        <span class="text-sm font-semibold leading-tight text-foreground">{{ title }}</span>
        <component :is="icon" class="h-4 w-4 shrink-0" :class="iconClass" />
      </div>

      <div class="mt-auto flex items-end justify-between gap-2">
        <div class="min-w-0">
          <p class="text-xl font-bold leading-none tracking-tight sm:text-2xl">{{ value }}</p>
          <p class="mt-1.5 text-xs text-muted-foreground">{{ hint }}</p>
        </div>
        <button
          type="button"
          class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-muted/70 text-muted-foreground transition-colors hover:bg-muted group-hover:text-foreground"
          aria-label="查看详情"
        >
          <ChevronRight class="h-3.5 w-3.5" />
        </button>
      </div>
    </div>
  </InsightCardShell>
</template>
