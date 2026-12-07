<script setup lang="ts">
import { computed, type Component } from "vue";
import { cn } from "@cool/ui/lib/utils";

const props = withDefaults(
  defineProps<{
    icon: Component;
    tone?: string;
    size?: "sm" | "md" | "lg";
    interactive?: boolean;
  }>(),
  {
    tone: "border-slate-200 bg-slate-50 text-slate-700",
    size: "md",
    interactive: false,
  }
);

const metrics = computed(() => {
  if (props.size === "sm") {
    return { container: "size-8 rounded-[10px]", icon: "size-4", px: 16 };
  }
  if (props.size === "lg") {
    return { container: "size-10 rounded-[13px]", icon: "size-[19px]", px: 20 };
  }
  return { container: "size-9 rounded-xl", icon: "size-[17px]", px: 18 };
});
</script>

<template>
  <span
    :class="
      cn(
        'relative isolate flex shrink-0 items-center justify-center overflow-hidden border shadow-[0_1px_2px_rgba(15,23,42,0.08),inset_0_1px_0_rgba(255,255,255,0.72)]',
        metrics.container,
        tone,
        interactive &&
          'transition-[transform,box-shadow] duration-200 group-hover:scale-[1.05] group-hover:shadow-[0_4px_10px_rgba(15,23,42,0.12),inset_0_1px_0_rgba(255,255,255,0.8)] motion-reduce:transition-none'
      )
    "
  >
    <span
      aria-hidden="true"
      class="absolute inset-px rounded-[inherit] bg-gradient-to-br from-white/80 via-white/20 to-transparent dark:from-white/10 dark:via-transparent"
    />
    <span
      aria-hidden="true"
      class="absolute -right-2 -top-2 size-6 rounded-full bg-current opacity-[0.08]"
    />
    <component
      :is="icon"
      :size="metrics.px"
      variant="solid-tint"
      surface="surface"
      :class="cn('relative z-10 drop-shadow-[0_1px_0_rgba(255,255,255,0.65)]', metrics.icon)"
      :stroke-width="1.9"
      aria-hidden="true"
    />
    <span
      aria-hidden="true"
      class="absolute bottom-1 right-1 size-1 rounded-full bg-current opacity-45 shadow-[0_0_0_2px_rgba(255,255,255,0.72)] dark:shadow-[0_0_0_2px_rgba(15,23,42,0.58)]"
    />
  </span>
</template>
