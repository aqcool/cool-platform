<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { BarChart3, Bot, Sparkles } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { useUserStore } from '@/store/modules/user'

const router = useRouter()
const userStore = useUserStore()

const displayName = computed(() => userStore.realName || userStore.username || '管理员')
</script>

<template>
  <div class="flex w-full flex-wrap items-end gap-3 sm:gap-6 xl:gap-12">
    <div class="min-w-[200px] flex-1">
      <h1 class="text-xl font-bold leading-tight tracking-tight sm:text-2xl">
        <span class="text-foreground">欢迎回来，</span>
        <span class="text-primary">{{ displayName }}</span>
      </h1>
      <p class="mt-1 text-sm text-muted-foreground">一览平台运行概况与关键指标</p>
    </div>

    <div class="flex flex-wrap items-center gap-3 sm:gap-4">
      <Button
        class="h-9 gap-2 rounded-lg px-4 shadow-md shadow-primary/25"
        @click="router.push('/mindcore/develop')"
      >
        <Sparkles class="h-4 w-4" />
        运行验证
      </Button>
      <Button
        variant="outline"
        class="h-9 gap-2 rounded-lg border-emerald-400/70 bg-card px-4 font-semibold text-foreground hover:bg-emerald-50/80 dark:hover:bg-emerald-950/20"
        @click="router.push('/mindcore/develop')"
      >
        <Bot class="h-4 w-4 text-emerald-600 dark:text-emerald-400" />
        项目管理
      </Button>
      <Button
        variant="outline"
        class="h-9 gap-2 rounded-lg border-sky-400/70 bg-card px-4 font-semibold text-foreground hover:bg-sky-50/80 dark:hover:bg-sky-950/20"
        @click="router.push('/mindcore/library')"
      >
        <BarChart3 class="h-4 w-4 text-sky-600 dark:text-sky-400" />
        资源库
      </Button>
    </div>
  </div>
</template>
