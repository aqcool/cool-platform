<script setup lang="ts">
import type { MediaVolumeRange } from 'media-chrome'
import type { HTMLAttributes } from 'vue'
import { ButtonGroupText } from '@cool/ui/components/ui/button-group'
import { cn } from '@cool/ui/lib/utils'

interface Props extends /* @vue-ignore */ Partial<MediaVolumeRange> {
  class?: HTMLAttributes['class']
}

const props = defineProps<Props>()
</script>

<template>
  <ButtonGroupText
    as-child
    class="bg-transparent"
  >
    <media-volume-range
      :class="cn('', props.class)"
      data-slot="audio-player-volume-range"
    />
  </ButtonGroupText>
</template>
