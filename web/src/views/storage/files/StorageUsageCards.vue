<script setup lang="ts">
import { Cloud, FileText, Film, Image as ImageIcon } from 'lucide-vue-next'
import { Card, CardContent } from '@/components/ui/card'
import { Progress } from '@/components/ui/progress'
import { Spinner } from '@/components/ui/spinner'
import type { StorageUsageCardData } from './useStorageUsage'
import { formatStorageGb } from './useStorageUsage'

defineProps<{
  loading?: boolean
  cards: StorageUsageCardData[]
}>()

const iconMap = {
  cloud: Cloud,
  image: ImageIcon,
  document: FileText,
  media: Film,
} as const
</script>

<template>
  <div v-if="loading || cards.length > 0" class="mt-2">
    <div v-if="loading" class="flex h-36 items-center justify-center rounded-xl border bg-card">
      <Spinner class="h-6 w-6 text-muted-foreground" />
    </div>

    <div v-else class="grid gap-6 md:grid-cols-2 2xl:grid-cols-4">
      <Card
        v-for="card in cards"
        :key="card.id"
        class="border-border/60 bg-card py-0 shadow-xs"
        :style="{ '--usage-accent': card.accentColor }"
      >
        <CardContent class="p-5">
          <div class="mb-4 flex items-start justify-between gap-3">
            <div class="flex items-center gap-3">
              <div
                class="flex size-10 items-center justify-center rounded-lg"
                :class="card.iconBgClass"
              >
                <component :is="iconMap[card.icon]" class="size-5" />
              </div>
              <span class="text-sm font-semibold text-foreground">{{ card.name }}</span>
            </div>
            <span class="text-sm font-semibold text-foreground">{{ card.percent }}%</span>
          </div>

          <div class="mb-4">
            <Progress
              :model-value="card.percent"
              class="h-2"
              :class="card.trackClass"
            />
          </div>

          <div class="flex items-center justify-between text-sm font-semibold">
            <span class="text-foreground">{{ formatStorageGb(card.used) }}</span>
            <span class="text-muted-foreground">{{ formatStorageGb(card.total) }}</span>
          </div>
        </CardContent>
      </Card>
    </div>
  </div>
</template>

<style scoped>
:deep([data-slot='progress-indicator']) {
  background-color: var(--usage-accent, hsl(var(--primary)));
}
</style>
