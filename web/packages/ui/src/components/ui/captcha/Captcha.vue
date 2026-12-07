<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { computed } from 'vue'
import { cn } from '@cool/ui/lib/utils'
import { Button } from '@cool/ui/components/ui/button'
import CaptchaError from './CaptchaError.vue'
import CaptchaTraditional from './CaptchaTraditional.vue'
import CaptchaClick from './CaptchaClick.vue'
import CaptchaSlide from './CaptchaSlide.vue'
import CaptchaSlideRegion from './CaptchaSlideRegion.vue'
import CaptchaRotate from './CaptchaRotate.vue'
import type { CaptchaChallengeData, CaptchaType } from './types'

interface Props {
  type: CaptchaType
  data: CaptchaChallengeData
  loading?: boolean
  error?: string
  class?: HTMLAttributes['class']
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  error: '',
  class: undefined,
})

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'complete', value: string): void
}>()

const isTraditional = computed(() => ['digit', 'string', 'math', 'chinese'].includes(props.type))
const isClick = computed(() => props.type === 'click' || props.type === 'chap_click')
</script>

<template>
  <div data-slot="captcha" :class="cn('flex w-full flex-col items-center gap-4', props.class)">
    <CaptchaError v-if="props.error" :message="props.error" />
    <CaptchaTraditional
      v-else-if="isTraditional"
      :data="props.data"
      :loading="props.loading"
      @refresh="emit('refresh')"
      @complete="emit('complete', $event)"
    />
    <CaptchaClick
      v-else-if="isClick"
      :data="props.data"
      :loading="props.loading"
      @complete="emit('complete', $event)"
    />
    <CaptchaSlide
      v-else-if="props.type === 'slide'"
      :data="props.data"
      :loading="props.loading"
      @complete="emit('complete', $event)"
    />
    <CaptchaSlideRegion
      v-else-if="props.type === 'slide_region'"
      :data="props.data"
      :loading="props.loading"
      @complete="emit('complete', $event)"
    />
    <CaptchaRotate
      v-else
      :data="props.data"
      :loading="props.loading"
      @complete="emit('complete', $event)"
    />

    <div v-if="!isTraditional || props.error" data-slot="captcha-footer" class="w-full">
      <Button type="button" variant="outline" class="w-full" :disabled="props.loading" @click="emit('refresh')">
        {{ props.error ? '重新获取' : '换一张' }}
      </Button>
    </div>
  </div>
</template>
