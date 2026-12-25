<script setup lang="ts">
import { X } from 'lucide-vue-next';

defineProps<{ open: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[100] grid place-items-center bg-black/45 p-4 backdrop-blur-xs"
      @click.self="emit('close')"
    >
      <div class="console-surface w-full max-w-md rounded-2xl p-6 text-[var(--foreground)] shadow-[var(--popover-shadow)]">
        <div class="flex items-start justify-between gap-4">
          <div>
            <h3 class="text-lg font-semibold">联系我们</h3>
            <p class="mt-1 text-sm text-[var(--muted-foreground)]">
              预约产品演示、获取试用版本或咨询部署方案。
            </p>
          </div>
          <button
            type="button"
            class="rounded-full p-1.5 text-[var(--muted-foreground)] transition hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]"
            @click="emit('close')"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <div class="mt-5 space-y-2.5 text-sm">
          <div class="flex items-center justify-between rounded-xl bg-[var(--canvas)] px-4 py-3">
            <span class="text-[var(--muted-foreground)]">公司主体</span>
            <span class="font-medium">武汉灵创引擎网络科技有限公司</span>
          </div>
          <div class="flex items-center justify-between rounded-xl bg-[var(--canvas)] px-4 py-3">
            <span class="text-[var(--muted-foreground)]">官方网站</span>
            <span class="font-mono-code">anqiang.cool</span>
          </div>
          <div class="flex items-center justify-between rounded-xl bg-[var(--canvas)] px-4 py-3">
            <span class="text-[var(--muted-foreground)]">演示方式</span>
            <span class="font-medium">支持远程或上门演示</span>
          </div>
        </div>

        <div class="mt-6 flex items-center justify-end gap-2">
          <RouterLink
            to="/contact"
            class="rounded-full border border-[var(--hairline)] px-4 py-2 text-xs font-medium text-[var(--foreground)] transition hover:bg-[var(--surface-hover)]"
            @click="emit('close')"
          >
            前往联系表单
          </RouterLink>
          <button
            type="button"
            class="rounded-full bg-[var(--brand-bg)] px-5 py-2 text-xs font-medium text-[var(--brand-fg)] transition hover:opacity-90"
            @click="emit('close')"
          >
            关闭
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
