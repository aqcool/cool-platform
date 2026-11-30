<script setup lang="ts">
import { Progress } from '@/components/ui/progress'

interface Resource {
  name: string
  usage: number
  total: string
  icon: string
}

const resources: Resource[] = [
  {
    name: 'CPU 使用率',
    usage: 45,
    total: '8核',
    icon: 'M9 3v2m6-2v2M9 19v2m6-2v2M3 9h2m-2 6h2m16-6h2m-2 6h2M7 19h10a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2H7a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2ZM9 9h6v6H9V9Z',
  },
  {
    name: '内存使用',
    usage: 62,
    total: '16GB',
    icon: 'M4 4h16v16H4V4zM8 8h8v8H8V8z',
  },
  {
    name: '存储空间',
    usage: 78,
    total: '500GB',
    icon: 'M4 7v10c0 2 1 3 3 3h10c2 0 3-1 3-3V7c0-2-1-3-3-3H7c-2 0-3 1-3 3Zm0 5h16M8 4v4m8-4v4',
  },
  {
    name: '网络带宽',
    usage: 34,
    total: '1Gbps',
    icon: 'M12 2v20M2 12h20M4.93 4.93l14.14 14.14M19.07 4.93L4.93 19.07',
  },
]
</script>

<template>
  <div class="flex flex-col h-full">
    <div class="space-y-3 flex-1 overflow-auto">
      <div v-for="resource in resources" :key="resource.name" class="flex items-center gap-3">
        <div class="flex items-center gap-2 w-28">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            class="h-4 w-4 text-muted-foreground shrink-0"
          >
            <path :d="resource.icon" />
          </svg>
          <span class="text-sm font-medium whitespace-nowrap">{{ resource.name }}</span>
        </div>
        <Progress :model-value="resource.usage" class="flex-1" />
        <span class="text-sm text-muted-foreground whitespace-nowrap w-28 text-right">
          {{ resource.usage }}% / {{ resource.total }}
        </span>
      </div>
    </div>
  </div>
</template>