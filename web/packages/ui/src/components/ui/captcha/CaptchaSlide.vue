<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import CaptchaFrame from './CaptchaFrame.vue'
import CaptchaLoading from './CaptchaLoading.vue'
import type { CaptchaChallengeData } from './types'
import { captchaStageHeight, captchaStageWidth, clampCaptchaValue } from './types'

const props = withDefaults(defineProps<{ data: CaptchaChallengeData; loading?: boolean }>(), {
  loading: false,
})
const emit = defineEmits<{ (e: 'complete', value: string): void }>()
const position = ref(0)
const dragging = ref(false)
const pointerId = ref<number | null>(null)
const activeTrack = ref<HTMLElement | null>(null)
const committed = ref(false)
const stageWidth = computed(() => captchaStageWidth(props.data))
const stageHeight = computed(() => captchaStageHeight(props.data))
const max = computed(() => Math.max(0, stageWidth.value - (props.data.thumbWidth || 0)))
const x = computed(() => position.value)
const percent = computed(() => max.value > 0 ? position.value / max.value * 100 : 0)

watch(() => props.data, (data) => {
  cleanupDrag()
  position.value = clampCaptchaValue(data.thumbX || 0, 0, Math.max(0, captchaStageWidth(data) - (data.thumbWidth || 0)))
  committed.value = false
}, { deep: true, immediate: true })

onBeforeUnmount(cleanupDrag)

function updatePosition(event: PointerEvent, track: HTMLElement) {
  const rect = track.getBoundingClientRect()
  if (rect.width <= 0) return
  const next = (event.clientX - rect.left) / rect.width * max.value
  position.value = clampCaptchaValue(next, 0, max.value)
}

function startDrag(event: PointerEvent) {
  if (props.loading || !props.data.thumb || committed.value) return
  const track = event.currentTarget as HTMLElement
  dragging.value = true
  pointerId.value = event.pointerId
  activeTrack.value = track
  window.addEventListener('pointermove', move, true)
  window.addEventListener('pointerup', finishDrag, true)
  window.addEventListener('pointercancel', cancelDrag, true)
  window.addEventListener('blur', finishFromWindowBlur)
  track.setPointerCapture(event.pointerId)
  updatePosition(event, track)
}

function move(event: PointerEvent) {
  if (!dragging.value || event.pointerId !== pointerId.value || !activeTrack.value) return
  updatePosition(event, activeTrack.value)
}

function submit() {
  if (committed.value || props.loading || !props.data.thumb) return
  committed.value = true
  emit('complete', `${Math.round(position.value)},${Math.round(props.data.thumbY || 0)}`)
}

function finishDrag(event: PointerEvent) {
  if (!dragging.value || event.pointerId !== pointerId.value) return
  const track = activeTrack.value
  if (track) updatePosition(event, track)
  cleanupDrag()
  submit()
}

function cancelDrag(event: PointerEvent) {
  if (event.pointerId !== pointerId.value) return
  cleanupDrag()
}

function handleLostPointerCapture() {
  if (!dragging.value) return
  cleanupDrag()
  submit()
}

function finishFromWindowBlur() {
  if (!dragging.value) return
  cleanupDrag()
  submit()
}

function cleanupDrag() {
  const track = activeTrack.value
  const id = pointerId.value
  dragging.value = false
  pointerId.value = null
  activeTrack.value = null
  window.removeEventListener('pointermove', move, true)
  window.removeEventListener('pointerup', finishDrag, true)
  window.removeEventListener('pointercancel', cancelDrag, true)
  window.removeEventListener('blur', finishFromWindowBlur)
  if (track && id !== null && track.hasPointerCapture(id)) track.releasePointerCapture(id)
}

function handleKeydown(event: KeyboardEvent) {
  if (props.loading || !props.data.thumb || committed.value) return
  let next = position.value
  if (event.key === 'ArrowLeft' || event.key === 'ArrowDown') next -= 1
  else if (event.key === 'ArrowRight' || event.key === 'ArrowUp') next += 1
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = max.value
  else return
  event.preventDefault()
  position.value = clampCaptchaValue(next, 0, max.value)
}

function handleKeyup(event: KeyboardEvent) {
  if (['ArrowLeft', 'ArrowDown', 'ArrowRight', 'ArrowUp', 'Home', 'End'].includes(event.key)) submit()
}
</script>

<template>
  <div data-slot="captcha-slide" class="flex w-full flex-col items-center gap-4">
    <CaptchaFrame class="max-w-none" :width="stageWidth" :height="stageHeight">
      <img v-if="props.data.image" :src="props.data.image" alt="滑动拼图验证码" draggable="false" class="block h-full w-full object-fill" />
      <CaptchaLoading v-else />
      <img
        v-if="props.data.thumb"
        :src="props.data.thumb"
        alt="拼图滑块"
        draggable="false"
        class="absolute select-none"
        :style="{
          left: `${x / stageWidth * 100}%`,
          top: `${(props.data.thumbY || 0) / stageHeight * 100}%`,
          width: `${(props.data.thumbWidth || 0) / stageWidth * 100}%`,
          height: `${(props.data.thumbHeight || 0) / stageHeight * 100}%`,
        }"
      />
    </CaptchaFrame>

    <div data-slot="captcha-control" class="flex w-full flex-col gap-3 py-1">
      <span class="text-sm font-medium">拖动滑块完成拼图</span>
      <div
        data-slot="captcha-slider"
        role="slider"
        :aria-valuemin="0"
        :aria-valuemax="max"
        :aria-valuenow="Math.round(position)"
        aria-label="拖动滑块完成拼图"
        :aria-disabled="props.loading || !props.data.thumb"
        :tabindex="props.loading || !props.data.thumb ? -1 : 0"
        class="group relative flex h-5 w-full touch-none select-none items-center outline-none"
        @pointerdown="startDrag"
        @lostpointercapture="handleLostPointerCapture"
        @keydown="handleKeydown"
        @keyup="handleKeyup"
      >
        <div class="h-1.5 w-full rounded-full bg-muted" />
        <div
          class="absolute size-4 -translate-x-1/2 rounded-full border border-primary bg-white shadow-sm transition-shadow group-hover:ring-4 group-hover:ring-ring/40 group-focus-visible:ring-4 group-focus-visible:ring-ring/40"
          :style="{ left: `${percent}%` }"
        />
      </div>
    </div>
  </div>
</template>
