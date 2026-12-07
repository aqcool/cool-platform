<script setup lang="ts">
import { ref, watch } from 'vue'
import { ShieldCheck } from 'lucide-vue-next'
import { Button } from '@cool/ui/components/ui/button'
import { Input } from '@cool/ui/components/ui/input'
import CaptchaLoading from './CaptchaLoading.vue'
import type { CaptchaChallengeData } from './types'

const props = withDefaults(defineProps<{ data: CaptchaChallengeData; loading?: boolean }>(), {
  loading: false,
})

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'complete', value: string): void
}>()

const inputValue = ref('')

watch(() => props.data.image, () => {
  inputValue.value = ''
})

function confirm() {
  const value = inputValue.value.trim()
  if (value) emit('complete', value)
}
</script>

<template>
  <div data-slot="captcha-traditional" class="flex w-full flex-col gap-4">
    <button
      type="button"
      class="group relative flex h-28 w-full items-center justify-center overflow-hidden rounded-lg border bg-muted/30 transition-colors hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
      :disabled="props.loading"
      aria-label="刷新验证码"
      @click="emit('refresh')"
    >
      <img v-if="props.data.image" :src="props.data.image" alt="图形验证码，点击可刷新" class="h-full w-full object-contain p-2" />
      <CaptchaLoading v-else />
      <span
        v-if="props.data.image"
        class="absolute inset-x-0 bottom-0 bg-foreground/75 py-1.5 text-center text-xs text-background opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100"
      >
        点击换一张
      </span>
    </button>

    <form data-slot="captcha-actions" class="flex items-center gap-2" @submit.prevent="confirm">
      <div class="relative min-w-0 flex-1">
        <ShieldCheck data-icon="inline-start" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
        <Input v-model="inputValue" autofocus autocomplete="off" placeholder="请输入图中内容" class="pl-9" />
      </div>
      <Button type="submit" :disabled="!inputValue.trim() || props.loading">确认</Button>
    </form>
  </div>
</template>
