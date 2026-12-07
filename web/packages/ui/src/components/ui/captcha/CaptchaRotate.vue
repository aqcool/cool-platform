<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import CaptchaLoading from './CaptchaLoading.vue'
import type { CaptchaChallengeData } from './types'
import { clampCaptchaValue } from './types'

const props = withDefaults(defineProps<{ data: CaptchaChallengeData; loading?: boolean }>(), {
  loading: false,
})
const emit = defineEmits<{ (e: 'complete', value: string): void }>()
const degrees = ref(0)
const dragging = ref(false)
const pointerId = ref<number | null>(null)
const activeTrack = ref<HTMLElement | null>(null)
const committed = ref(false)
const percent = computed(() => degrees.value / 360 * 100)

watch(() => props.data, (data) => {
  cleanupDrag()
  degrees.value = clampCaptchaValue(data.angle || 0, 0, 360)
  committed.value = false
}, { deep: true, immediate: true })

onBeforeUnmount(cleanupDrag)

function updateDegrees(event: PointerEvent, track: HTMLElement) {
  const rect = track.getBoundingClientRect()
  if (rect.width <= 0) return
  degrees.value = clampCaptchaValue((event.clientX - rect.left) / rect.width * 360, 0, 360)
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
  updateDegrees(event, track)
}

function move(event: PointerEvent) {
  if (!dragging.value || event.pointerId !== pointerId.value || !activeTrack.value) return
  updateDegrees(event, activeTrack.value)
}

function submit() {
  if (committed.value || props.loading || !props.data.thumb) return
  committed.value = true
  emit('complete', String(Math.round(degrees.value)))
}

function finishDrag(event: PointerEvent) {
  if (!dragging.value || event.pointerId !== pointerId.value) return
  if (activeTrack.value) updateDegrees(event, activeTrack.value)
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
  let next = degrees.value
  if (event.key === 'ArrowLeft' || event.key === 'ArrowDown') next -= 1
  else if (event.key === 'ArrowRight' || event.key === 'ArrowUp') next += 1
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = 360
  else return
  event.preventDefault()
  degrees.value = clampCaptchaValue(next, 0, 360)
}

function handleKeyup(event: KeyboardEvent) {
  if (['ArrowLeft', 'ArrowDown', 'ArrowRight', 'ArrowUp', 'Home', 'End'].includes(event.key)) submit()
}
</script>

<template>
  <div data-slot="captcha-rotate" class="flex w-full flex-col items-center gap-4">
    <div data-slot="captcha-frame" class="relative aspect-square h-auto w-full max-w-[220px] select-none overflow-hidden rounded-full bg-muted shadow-md">
      <img v-if="props.data.image" :src="props.data.image" alt="旋转验证码底图" draggable="false" class="block size-full object-contain" />
      <CaptchaLoading v-else />
      <img
        v-if="props.data.thumb"
        :src="props.data.thumb"
        alt="待旋转图片"
        draggable="false"
        class="absolute inset-0 size-full select-none object-contain transition-transform duration-75"
        :style="{ transform: `rotate(${degrees}deg)` }"
      />
      <div class="pointer-events-none absolute inset-0 rounded-full border-4 border-background/80 shadow-inner" />
    </div>

    <div data-slot="captcha-control" class="flex w-full flex-col gap-3 py-1">
      <span class="text-sm font-medium">拖动滑块将图片转正</span>
      <div
        data-slot="captcha-rotate-slider"
        role="slider"
        aria-label="拖动滑块将图片转正"
        :aria-valuemin="0"
        :aria-valuemax="360"
        :aria-valuenow="Math.round(degrees)"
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
