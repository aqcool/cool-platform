<script setup lang="ts">
import { Moon, Sun } from 'lucide-vue-next';
import { useWebsiteTheme } from '@/composables/useWebsiteTheme';

const { isDark, toggleDark } = useWebsiteTheme();
</script>

<template>
  <button
    type="button"
    class="flex h-8 w-8 items-center justify-center rounded-full text-[var(--muted-foreground)] transition-colors hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]"
    :title="isDark ? '切换到浅色模式' : '切换到深色模式'"
    :aria-label="isDark ? '切换到浅色模式' : '切换到深色模式'"
    @click="toggleDark"
  >
    <Sun v-if="isDark" class="h-4 w-4" />
    <Moon v-else class="h-4 w-4" />
  </button>
</template>
