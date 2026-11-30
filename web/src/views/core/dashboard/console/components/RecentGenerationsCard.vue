<script setup lang="ts">
import { Cloud, Cpu, Eye, List, Settings2, Sparkles } from 'lucide-vue-next'
import type { Component } from 'vue'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'

interface GenerationTask {
  task: string
  status: 'progress' | 'hold' | 'done'
  statusLabel: string
  duration: string
  icon: Component
}

const tasks: GenerationTask[] = [
  { task: '模型微调', status: 'progress', statusLabel: '进行中', duration: '2h 30m', icon: Settings2 },
  { task: '数据集处理', status: 'hold', statusLabel: '暂停', duration: '1h 15m', icon: Cloud },
  { task: 'AI 图像生成', status: 'done', statusLabel: '完成', duration: '45m', icon: Sparkles },
  { task: '推理任务运行', status: 'progress', statusLabel: '进行中', duration: '3h 10m', icon: Cpu },
]

const statusDotClass: Record<GenerationTask['status'], string> = {
  progress: 'bg-sky-500',
  hold: 'bg-amber-500',
  done: 'bg-emerald-500',
}

const statusTextClass: Record<GenerationTask['status'], string> = {
  progress: 'text-sky-600 dark:text-sky-400',
  hold: 'text-amber-600 dark:text-amber-400',
  done: 'text-emerald-600 dark:text-emerald-400',
}
</script>

<template>
  <div class="overflow-hidden rounded-2xl border border-border/50 bg-card shadow-[0_8px_30px_rgb(0,0,0,0.04)]">
    <div class="flex items-center justify-between border-b border-border/40 px-4 py-2.5">
      <div class="flex items-center gap-1.5">
        <List class="h-3.5 w-3.5 text-primary" />
        <span class="text-xs font-semibold">最近生成</span>
      </div>
      <Button variant="outline" size="sm" class="h-7 rounded-lg px-2.5 text-[11px]">
        导出
      </Button>
    </div>

    <div class="overflow-x-auto px-4 pb-4 pt-2">
      <Table>
        <TableHeader>
          <TableRow class="border-border/40 hover:bg-transparent">
            <TableHead class="h-9 text-[11px] font-semibold text-muted-foreground">任务</TableHead>
            <TableHead class="h-9 text-[11px] font-semibold text-muted-foreground">状态</TableHead>
            <TableHead class="h-9 text-[11px] font-semibold text-muted-foreground">耗时</TableHead>
            <TableHead class="h-9 w-14 text-right text-[11px] font-semibold text-muted-foreground">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="row in tasks"
            :key="row.task"
            class="border-border/30 hover:bg-muted/30"
          >
            <TableCell class="py-3">
              <div class="flex items-center gap-2">
                <component :is="row.icon" class="h-4 w-4 text-muted-foreground" />
                <span class="text-sm font-medium">{{ row.task }}</span>
              </div>
            </TableCell>
            <TableCell class="py-3">
              <div class="flex items-center gap-1.5">
                <span class="h-1.5 w-1.5 rounded-full" :class="statusDotClass[row.status]" />
                <span class="text-xs font-medium" :class="statusTextClass[row.status]">
                  {{ row.statusLabel }}
                </span>
              </div>
            </TableCell>
            <TableCell class="py-3 text-sm text-muted-foreground">{{ row.duration }}</TableCell>
            <TableCell class="py-3 text-right">
              <Button variant="ghost" size="icon" class="h-7 w-7 rounded-full" aria-label="查看详情">
                <Eye class="h-3.5 w-3.5 text-muted-foreground" />
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>
  </div>
</template>
