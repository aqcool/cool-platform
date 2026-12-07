<script setup lang="ts">
import type { PrimitiveProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import type { ButtonVariants } from "."
import { Primitive } from "reka-ui"
import { cn } from "@cool/ui/lib/utils"
import { buttonVariants } from "."
import { Spinner } from "@cool/ui/components/ui/spinner"

interface Props extends PrimitiveProps {
  variant?: ButtonVariants["variant"]
  size?: ButtonVariants["size"]
  class?: HTMLAttributes["class"]
  loading?: boolean
  disabled?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  as: "button",
  loading: false,
  disabled: false,
})
</script>

<template>
  <Primitive
    data-slot="button"
    :data-variant="variant"
    :data-size="size"
    :as="as"
    :as-child="asChild"
    :disabled="props.loading || props.disabled"
    :aria-busy="props.loading"
    :class="cn(buttonVariants({ variant, size }), props.class)"
  >
    <Spinner v-if="props.loading" class="mr-1" />
    <slot />
  </Primitive>
</template>
