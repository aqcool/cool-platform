<script setup lang="ts">
import { FolderKanban, HardDrive, Pause, Play, X } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Progress } from '@/components/ui/progress'

const inProcessItems = [
  {
    id: '1',
    name: '反馈视频 (.mp4)',
    percent: 70,
    size: '1.2 GiB',
    barClass: 'bg-emerald-500/15 [&_[data-slot=progress-indicator]]:bg-emerald-500',
    action: 'pause' as const,
  },
  {
    id: '2',
    name: '公司营收 (.xlsx)',
    percent: 20,
    size: '12 MiB',
    barClass: 'bg-rose-500/15 [&_[data-slot=progress-indicator]]:bg-rose-500',
    action: 'play' as const,
  },
]
</script>

<template>
  <Popover>
    <PopoverTrigger as-child>
      <Button
        variant="ghost"
        size="icon"
        class="size-8 border border-border"
        aria-label="文件概览"
        type="button"
      >
        <FolderKanban class="h-4 w-4" />
      </Button>
    </PopoverTrigger>

    <PopoverContent align="end" side="bottom" :side-offset="8" class="w-72 p-0">
      <div class="border-b px-4 py-3">
        <span class="text-sm font-semibold">概览</span>
      </div>

      <div class="space-y-4 p-4">
        <div class="rounded-lg border border-blue-500/20 bg-blue-500/5 p-3">
          <div class="mb-3 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <div class="flex size-8 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600">
                <HardDrive class="size-4" />
              </div>
              <span class="text-sm font-semibold">本地存储</span>
            </div>
            <span class="text-sm font-semibold">64%</span>
          </div>
          <Progress :model-value="64" class="mb-3 h-2 bg-blue-500/15 [&_[data-slot=progress-indicator]]:bg-blue-500" />
          <div class="flex items-center justify-between text-xs font-semibold">
            <span>162 GB</span>
            <span class="font-normal text-muted-foreground">已用 / 共 250 GB</span>
          </div>
        </div>

        <div>
          <p class="mb-2 text-sm font-semibold">传输中</p>
          <div class="space-y-3 rounded-lg border p-3">
            <div v-for="item in inProcessItems" :key="item.id" class="space-y-2">
              <div class="flex items-start justify-between gap-2">
                <p class="min-w-0 flex-1 truncate text-xs font-medium">{{ item.name }}</p>
                <div class="flex shrink-0 items-center gap-1">
                  <Button variant="ghost" size="icon" class="size-6" type="button" aria-label="暂停或继续">
                    <Pause v-if="item.action === 'pause'" class="size-3.5" />
                    <Play v-else class="size-3.5" />
                  </Button>
                  <Button variant="ghost" size="icon" class="size-6" type="button" aria-label="取消">
                    <X class="size-3.5" />
                  </Button>
                </div>
              </div>
              <div class="flex items-center justify-between text-xs text-muted-foreground">
                <span>{{ item.percent }}%</span>
                <span>{{ item.size }}</span>
              </div>
              <Progress :model-value="item.percent" class="h-1.5" :class="item.barClass" />
            </div>
          </div>
        </div>
      </div>
    </PopoverContent>
  </Popover>
</template>
