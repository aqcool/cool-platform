<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Undo2 } from 'lucide-vue-next'
import { Button } from '@cool/ui/components/ui/button'
import CaptchaFrame from './CaptchaFrame.vue'
import CaptchaLoading from './CaptchaLoading.vue'
import type { CaptchaChallengeData, CaptchaPoint } from './types'
import { captchaStageHeight, captchaStageWidth } from './types'

const props = withDefaults(defineProps<{ data: CaptchaChallengeData; loading?: boolean }>(), {
  loading: false,
})
const emit = defineEmits<{ (e: 'complete', value: string): void }>()
const dots = ref<CaptchaPoint[]>([])
const committed = ref(false)
const stageWidth = computed(() => captchaStageWidth(props.data))
const stageHeight = computed(() => captchaStageHeight(props.data))
const requiredPoints = computed(() => props.data.requiredPoints || 0)

watch(() => props.data.image, () => {
  dots.value = []
  committed.value = false
})

function addPoint(event: MouseEvent) {
  if (props.loading || committed.value || requiredPoints.value <= 0 || dots.value.length >= requiredPoints.value) return
  const stage = event.currentTarget as HTMLElement
  const rect = stage.getBoundingClientRect()
  dots.value.push({
    x: Math.round((event.clientX - rect.left) * (stageWidth.value / rect.width)),
    y: Math.round((event.clientY - rect.top) * (stageHeight.value / rect.height)),
  })
  if (dots.value.length === requiredPoints.value) {
    committed.value = true
    emit('complete', dots.value.map((dot) => `${dot.x},${dot.y}`).join(','))
  }
}
</script>

<template>
  <div data-slot="captcha-click" class="flex w-full flex-col items-center gap-3">
    <div class="flex w-full items-center justify-between rounded-lg bg-muted/50 px-3 py-2 text-sm">
      <span class="text-muted-foreground">请按顺序点击</span>
      <img v-if="props.data.thumb" :src="props.data.thumb" alt="待点选内容" class="max-h-10 max-w-44 object-contain" />
    </div>

    <CaptchaFrame
      as="button"
      type="button"
      class="max-w-none cursor-crosshair focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
      :disabled="props.loading || !props.data.image"
      :width="stageWidth"
      :height="stageHeight"
      aria-label="点选验证码图片"
      @click="addPoint"
    >
      <img v-if="props.data.image" :src="props.data.image" alt="点选验证码" draggable="false" class="block h-full w-full object-fill" />
      <CaptchaLoading v-else />
      <span
        v-for="(dot, index) in dots"
        :key="`${dot.x}-${dot.y}-${index}`"
        class="pointer-events-none absolute flex size-6 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border-2 border-primary-foreground bg-primary text-xs font-semibold text-primary-foreground shadow-md"
        :style="{ left: `${dot.x / stageWidth * 100}%`, top: `${dot.y / stageHeight * 100}%` }"
      >{{ index + 1 }}</span>
    </CaptchaFrame>

    <div data-slot="captcha-actions" class="flex w-full items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <Button type="button" variant="outline" :disabled="dots.length === 0" @click="dots.pop()">
          <Undo2 data-icon="inline-start" />
          撤销
        </Button>
        <span class="text-sm tabular-nums text-muted-foreground">已选择 {{ dots.length }}/{{ requiredPoints }}</span>
      </div>
    </div>
  </div>
</template>
