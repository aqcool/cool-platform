<script setup lang="ts">
import { Brain, Diamond, Hexagon, Plus, SlidersHorizontal } from 'lucide-vue-next'
import type { Component } from 'vue'
import { h } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const PentagonIcon: Component = {
  render: () =>
    h('svg', {
      xmlns: 'http://www.w3.org/2000/svg',
      viewBox: '0 0 24 24',
      fill: 'currentColor',
      class: 'h-5 w-5',
    }, [
      h('path', { d: 'M12 2.5 20.5 9 17 20.5H7L3.5 9 12 2.5Z' }),
    ]),
}

interface ModelItem {
  name: string
  users: string
  icon: Component
  iconClass: string
  bgClass: string
}

const models: ModelItem[] = [
  {
    name: 'DeepSeek',
    users: '99k 用户',
    icon: Hexagon,
    iconClass: 'text-sky-500',
    bgClass: 'bg-sky-100 dark:bg-sky-500/15',
  },
  {
    name: '通义千问',
    users: '120k 用户',
    icon: Diamond,
    iconClass: 'text-violet-500',
    bgClass: 'bg-violet-100 dark:bg-violet-500/15',
  },
  {
    name: '文心一言',
    users: '85k 用户',
    icon: PentagonIcon,
    iconClass: 'text-emerald-500',
    bgClass: 'bg-emerald-100 dark:bg-emerald-500/15',
  },
]
</script>

<template>
  <div class="flex flex-col overflow-hidden rounded-2xl border border-border/50 bg-card shadow-[0_8px_30px_rgb(0,0,0,0.04)]">
    <div class="flex items-center justify-between border-b border-border/40 px-4 py-2.5">
      <div class="flex items-center gap-1.5">
        <Brain class="h-3.5 w-3.5 text-primary" />
        <span class="text-xs font-semibold">模型</span>
      </div>
      <button
        type="button"
        class="rounded p-0.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
        aria-label="筛选"
      >
        <SlidersHorizontal class="h-3.5 w-3.5" />
      </button>
    </div>

    <div class="p-4">
      <div class="grid grid-cols-2 gap-3">
        <button
          type="button"
          class="flex min-h-[76px] items-center gap-3 rounded-xl p-2 text-left transition-colors hover:bg-muted/40"
          @click="router.push('/mindcore/integrations')"
        >
          <div
            class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border-2 border-dashed border-border/80 bg-muted/20"
          >
            <Plus class="h-5 w-5 text-muted-foreground" />
          </div>
          <span class="text-sm font-medium text-muted-foreground">添加模型</span>
        </button>

        <button
          v-for="model in models"
          :key="model.name"
          type="button"
          class="flex min-h-[76px] items-center gap-3 rounded-xl p-2 text-left transition-colors hover:bg-muted/40"
          @click="router.push('/mindcore/integrations')"
        >
          <div
            class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl"
            :class="model.bgClass"
          >
            <component :is="model.icon" class="h-5 w-5" :class="model.iconClass" />
          </div>
          <div class="min-w-0">
            <p class="truncate text-sm font-semibold leading-tight">{{ model.name }}</p>
            <p class="mt-0.5 text-xs text-muted-foreground">{{ model.users }}</p>
          </div>
        </button>
      </div>
    </div>
  </div>
</template>
