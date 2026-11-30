<script setup lang="ts">
import { computed } from 'vue'
import { useUserStore } from '@/store/modules/user'

const userStore = useUserStore()

const displayName = computed(
  () => userStore.info?.realName || userStore.info?.username || '用户',
)
</script>

<template>
  <header>
    <h1 class="text-3xl font-bold tracking-tight text-[#1B2559] dark:text-foreground md:text-4xl">
      你好，{{ displayName }}
    </h1>
    <p class="mt-2 text-base text-muted-foreground md:text-lg">
      今天我能帮您做些什么？
    </p>
  </header>
</template>
