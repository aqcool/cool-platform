<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import InsightCardShell from './InsightCardShell.vue'

const router = useRouter()
</script>

<template>
  <InsightCardShell variant="promo">
    <div class="flex h-full flex-col justify-between px-5 py-4">
      <p class="max-w-[11rem] text-sm font-semibold leading-snug text-white">
        扩展平台 AI 集成能力
      </p>

      <div class="flex items-end justify-between gap-2">
        <p class="text-xs text-white/70">模型 · 插件 · 第三方服务</p>
        <Button
          size="sm"
          class="h-7 rounded-full bg-white px-4 text-xs text-[#1B2559] hover:bg-white/90"
          @click="router.push('/mindcore/integrations')"
        >
          管理集成
        </Button>
      </div>
    </div>
  </InsightCardShell>
</template>
