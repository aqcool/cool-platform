<script lang="ts" setup>
import { ChevronRight, LayoutGrid } from 'lucide-vue-next';
import { computed } from 'vue';
import type { ProviderTypeMeta } from './catalog';

const props = withDefaults(
  defineProps<{
    items: ProviderTypeMeta[];
    layout?: 'grid' | 'adaptive';
    showMoreCard?: boolean;
    emptyText?: string;
  }>(),
  {
    layout: 'grid',
    showMoreCard: false,
    emptyText: '未找到匹配的身份源',
  }
);

const emit = defineEmits<{
  (e: 'select', item: ProviderTypeMeta): void;
  (e: 'more'): void;
}>();

const gridClass = computed(() => {
  if (props.layout === 'adaptive') {
    const totalCount = props.items.length + (props.showMoreCard ? 1 : 0);
    if (totalCount === 1) return 'mx-auto max-w-md grid-cols-1 gap-4';
    if (totalCount === 2) return 'grid-cols-1 gap-4 sm:grid-cols-2';
    if (totalCount === 3) return 'grid-cols-1 gap-4 md:grid-cols-3';
  }
  return 'grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4';
});
</script>

<template>
  <div
    v-if="props.items.length === 0 && !props.showMoreCard"
    class="rounded-2xl border border-[var(--hairline)] bg-surface py-14 text-center text-sm text-muted-foreground shadow-[var(--card-shadow)]"
  >
    {{ props.emptyText }}
  </div>

  <div v-else class="grid" :class="gridClass">
    <button
      v-for="item in props.items"
      :key="item.value"
      type="button"
      class="group flex items-start gap-3.5 rounded-2xl border border-[var(--hairline)] bg-surface p-5 text-left shadow-[var(--card-shadow)] transition-all duration-150 hover:-translate-y-0.5 hover:border-foreground/15 hover:shadow-md dark:hover:border-white/20"
      @click="emit('select', item)"
    >
      <div
        class="flex size-11 shrink-0 items-center justify-center rounded-xl border border-[var(--hairline)] bg-canvas/70 p-2"
      >
        <img :src="item.icon" :alt="item.name" class="size-7 object-contain" />
      </div>

      <div class="min-w-0 flex-1">
        <div
          class="truncate text-[15px] font-semibold tracking-[-0.01em] text-foreground transition-colors group-hover:text-pill-active-icon"
        >
          {{ item.name }}
        </div>
        <p class="mt-1.5 line-clamp-2 text-xs leading-relaxed text-muted-foreground">
          {{ item.description }}
        </p>
      </div>

      <ChevronRight
        aria-hidden="true"
        class="mt-0.5 size-4 shrink-0 text-muted-foreground opacity-0 -translate-x-1 transition-all duration-150 group-hover:translate-x-0 group-hover:opacity-80"
      />
    </button>

    <button
      v-if="props.showMoreCard"
      type="button"
      class="group flex items-start gap-3.5 rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/70 p-5 text-left shadow-[var(--card-shadow)] transition-all duration-150 hover:-translate-y-0.5 hover:border-foreground/20 hover:bg-surface hover:shadow-md dark:hover:border-white/25"
      @click="emit('more')"
    >
      <div
        class="flex size-11 shrink-0 items-center justify-center rounded-xl border border-[var(--hairline)] bg-canvas/70 text-muted-foreground transition-colors group-hover:text-pill-active-icon"
      >
        <LayoutGrid class="size-5" />
      </div>

      <div class="min-w-0 flex-1">
        <div
          class="truncate text-[15px] font-semibold tracking-[-0.01em] text-foreground transition-colors group-hover:text-pill-active-icon"
        >
          更多身份源
        </div>
        <p class="mt-1.5 line-clamp-2 text-xs leading-relaxed text-muted-foreground">
          查看全部可接入的身份源并搜索配置。
        </p>
      </div>

      <ChevronRight
        aria-hidden="true"
        class="mt-0.5 size-4 shrink-0 text-muted-foreground opacity-0 -translate-x-1 transition-all duration-150 group-hover:translate-x-0 group-hover:opacity-80"
      />
    </button>
  </div>
</template>
