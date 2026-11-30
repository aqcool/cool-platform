<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import CaptchaFrame from './CaptchaFrame.vue'
import CaptchaLoading from './CaptchaLoading.vue'
import type { CaptchaChallengeData } from './types'
import { captchaStageHeight, captchaStageWidth, clampCaptchaValue } from './types'

const props = withDefaults(defineProps<{ data: CaptchaChallengeData; loading?: boolean }>(), {
  loading: false,
})
const emit = defineEmits<{ (e: 'complete', value: string): void }>()
const position = reactive({ x: 0, y: 0 })
const drag = reactive({ active: false, pointerId: -1, offsetX: 0, offsetY: 0 })
const activeTile = ref<HTMLElement | null>(null)
const activeStage = ref<HTMLElement | null>(null)
const committed = ref(false)
const stageWidth = computed(() => captchaStageWidth(props.data))
const stageHeight = computed(() => captchaStageHeight(props.data))

watch(() => props.data, (data) => {
  cleanupDrag()
  position.x = clampCaptchaValue(data.thumbX || 0, 0, Math.max(0, captchaStageWidth(data) - (data.thumbWidth || 0)))
  position.y = clampCaptchaValue(data.thumbY || 0, 0, Math.max(0, captchaStageHeight(data) - (data.thumbHeight || 0)))
  committed.value = false
}, { deep: true, immediate: true })

onBeforeUnmount(cleanupDrag)

function startDrag(event: PointerEvent) {
  if (props.loading || !props.data.thumb || committed.value) return
  const tile = event.currentTarget as HTMLElement
  const rect = tile.getBoundingClientRect()
  const width = props.data.thumbWidth || rect.width
  const height = props.data.thumbHeight || rect.height
  drag.active = true
  drag.pointerId = event.pointerId
  drag.offsetX = (event.clientX - rect.left) * (width / rect.width)
  drag.offsetY = (event.clientY - rect.top) * (height / rect.height)
  activeTile.value = tile
  activeStage.value = tile.parentElement
  window.addEventListener('pointermove', move, true)
  window.addEventListener('pointerup', finishDrag, true)
  window.addEventListener('pointercancel', cancelDrag, true)
  window.addEventListener('blur', finishFromWindowBlur)
  tile.setPointerCapture(event.pointerId)
}

function move(event: PointerEvent) {
  if (!drag.active || event.pointerId !== drag.pointerId || !activeStage.value) return
  const stage = activeStage.value
  const rect = stage.getBoundingClientRect()
  const x = (event.clientX - rect.left) * (stageWidth.value / rect.width) - drag.offsetX
  const y = (event.clientY - rect.top) * (stageHeight.value / rect.height) - drag.offsetY
  position.x = clampCaptchaValue(x, 0, stageWidth.value - (props.data.thumbWidth || 0))
  position.y = clampCaptchaValue(y, 0, stageHeight.value - (props.data.thumbHeight || 0))
}

function submit() {
  if (committed.value || props.loading || !props.data.thumb) return
  committed.value = true
  emit('complete', `${Math.round(position.x)},${Math.round(position.y)}`)
}

function finishDrag(event: PointerEvent) {
  if (!drag.active || event.pointerId !== drag.pointerId) return
  move(event)
  cleanupDrag()
  submit()
}

function cancelDrag(event: PointerEvent) {
  if (event.pointerId !== drag.pointerId) return
  cleanupDrag()
}

function handleLostPointerCapture() {
  if (!drag.active) return
  cleanupDrag()
  submit()
}

function finishFromWindowBlur() {
  if (!drag.active) return
  cleanupDrag()
  submit()
}

function cleanupDrag() {
  const tile = activeTile.value
  const id = drag.pointerId
  drag.active = false
  drag.pointerId = -1
  activeTile.value = null
  activeStage.value = null
  window.removeEventListener('pointermove', move, true)
  window.removeEventListener('pointerup', finishDrag, true)
  window.removeEventListener('pointercancel', cancelDrag, true)
  window.removeEventListener('blur', finishFromWindowBlur)
  if (tile && id >= 0 && tile.hasPointerCapture(id)) tile.releasePointerCapture(id)
}
</script>

<template>
  <div data-slot="captcha-slide-region" class="flex w-full flex-col items-center gap-3">
    <CaptchaFrame class="max-w-none" :width="stageWidth" :height="stageHeight">
      <img v-if="props.data.image" :src="props.data.image" alt="区域拖拽验证码" draggable="false" class="block h-full w-full object-fill" />
      <CaptchaLoading v-else />
      <img
        v-if="props.data.thumb"
        :src="props.data.thumb"
        alt="待拖拽图块"
        draggable="false"
        class="absolute cursor-grab select-none active:cursor-grabbing"
        :style="{
          left: `${position.x / stageWidth * 100}%`,
          top: `${position.y / stageHeight * 100}%`,
          width: `${(props.data.thumbWidth || 0) / stageWidth * 100}%`,
          height: `${(props.data.thumbHeight || 0) / stageHeight * 100}%`,
        }"
        @pointerdown.stop="startDrag"
        @lostpointercapture="handleLostPointerCapture"
      />
    </CaptchaFrame>
    <p class="w-full text-sm text-muted-foreground">拖动图块到图片中的缺口位置</p>
  </div>
</template>
