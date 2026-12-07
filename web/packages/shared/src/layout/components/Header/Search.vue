<script setup lang="ts">
import { watchEffect, computed, nextTick, ref, watch, onUnmounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter, type RouteRecordNameGeneric } from 'vue-router';
import useBoolean from '../../../composables/useBoolean';
import { useMagicKeys, usePreferredReducedMotion } from '@vueuse/core';
import { translateRouteTitle } from '../../../locale/index';
import { useAsyncRouteStore } from '../../../store/modules/asyncRoute';
import {
  CornerDownLeft,
  ArrowUp,
  ArrowDown,
  ChevronRight,
} from 'lucide-vue-next';
import { KubaiIcon } from '../../../components/kubai-icons';

import {
  CommandDialog,
  CommandGroup,
  CommandItem,
  CommandList,
  CommandSeparator,
} from '@cool/ui/components/ui/command';
import { Kbd } from '@cool/ui/components/ui/kbd';
import { Button } from '@cool/ui/components/ui/button';

interface Props {
  variant?: 'input' | 'icon';
}

interface MenuOption {
  label: string;
  value: string;
}

interface FlatMenuItem {
  name?: RouteRecordNameGeneric;
  path?: string;
  meta?: { title?: string };
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'icon',
});

const { t } = useI18n();
const routeStore = useAsyncRouteStore();
const router = useRouter();
const prefersReducedMotion = usePreferredReducedMotion();

const searchQuery = ref('');
const selectedIndex = ref(0);
const scrollbarRef = ref<{ $el?: HTMLElement } | null>(null);

const menusFlat = computed<FlatMenuItem[]>(() => flattenMenus(routeStore.getMenus));

const options = computed<MenuOption[]>(() => {
  const query = searchQuery.value.trim().toLowerCase();
  if (!query) return [];

  return menusFlat.value
    .filter((item) => {
      const translatedTitle = translateRouteTitle(item.meta?.title, item.name).toLowerCase();
      const rawTitle = (item.meta?.title || '').toLowerCase();
      const name = String(item.name || '').toLowerCase();
      const path = (item.path || '').toLowerCase();
      return (
        translatedTitle.includes(query) ||
        rawTitle.includes(query) ||
        name.includes(query) ||
        path.includes(query)
      );
    })
    .map((item) => ({
      label: translateRouteTitle(item.meta?.title, item.name) || String(item.name || item.path || ''),
      value: item.path || '',
    }))
    .filter((item) => item.value);
});

const {
  bool: showModal,
  setTrue: openModal,
  setFalse: closeModal,
  toggle: toggleModal,
} = useBoolean(false);

const { bool: keyboardFlag, setFalse: setKeyboardFalse } = useBoolean(false);

const { ctrl_k, meta_k, escape } = useMagicKeys({
  passive: false,
  onEventFired(e) {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k' && e.type === 'keydown') {
      e.preventDefault();
    }
  },
});

watchEffect(() => {
  if (ctrl_k.value || meta_k.value) toggleModal();
});

watchEffect(() => {
  if (escape.value && showModal.value) handleClose();
});

watch(searchQuery, () => {
  selectedIndex.value = 0;
});

function flattenMenus(tree: FlatMenuItem[]): FlatMenuItem[] {
  const result: FlatMenuItem[] = [];

  const walk = (items: FlatMenuItem[]) => {
    for (const item of items) {
      result.push(item);
      const children = (item as FlatMenuItem & { children?: FlatMenuItem[] }).children;
      if (children?.length) walk(children);
    }
  };

  walk(tree);
  return result;
}

function handleClose() {
  searchQuery.value = '';
  selectedIndex.value = 0;
  closeModal();
}

function handleSelect(value: string) {
  handleClose();
  router.push(value);
  nextTick(() => {
    searchQuery.value = '';
  });
}

function handleSearchKeydown(event: KeyboardEvent) {
  if (!showModal.value || !options.value.length) return;

  if (event.key === 'ArrowUp') {
    event.preventDefault();
    handleArrowup();
  } else if (event.key === 'ArrowDown') {
    event.preventDefault();
    handleArrowdown();
  } else if (event.key === 'Enter') {
    event.preventDefault();
    handleEnter();
  }
}

watch(showModal, (open) => {
  if (open) {
    window.addEventListener('keydown', handleSearchKeydown);
    return;
  }
  window.removeEventListener('keydown', handleSearchKeydown);
});

onUnmounted(() => {
  window.removeEventListener('keydown', handleSearchKeydown);
});

function handleArrowup() {
  if (selectedIndex.value === 0) selectedIndex.value = options.value.length - 1;
  else selectedIndex.value -= 1;
  handleScroll(selectedIndex.value);
}

function handleArrowdown() {
  if (selectedIndex.value === options.value.length - 1) selectedIndex.value = 0;
  else selectedIndex.value += 1;
  handleScroll(selectedIndex.value);
}

function handleScroll(currentIndex: number) {
  const keepIndex = 5;
  const elHeight = 56;
  const distance =
    currentIndex * elHeight > keepIndex * elHeight
      ? currentIndex * elHeight - keepIndex * elHeight
      : 0;
  const scrollEl = scrollbarRef.value?.$el;
  scrollEl?.scrollTo?.({
    top: distance,
    behavior: prefersReducedMotion.value ? 'auto' : 'smooth',
  });
}

function handleEnter() {
  const target = options.value[selectedIndex.value];
  if (target) handleSelect(target.value);
}

function handleMouseEnter(index: number) {
  if (keyboardFlag.value) return;
  selectedIndex.value = index;
}
</script>

<template>
  <!-- 搜索框样式 (variant='input') -->
  <div
    v-if="props.variant === 'input'"
    data-kubai-trigger
    class="hidden md:flex items-center justify-between text-sm text-muted-foreground border border-border bg-muted/5 px-3 py-1.5 rounded-md min-w-55 cursor-pointer hover:bg-muted/10 transition-colors h-8"
    :class="[showModal ? 'opacity-0 pointer-events-none' : '']"
    @click="openModal"
    role="button"
    tabindex="0"
    :aria-label="t('layout.search.openSearch')"
    @keydown.enter="openModal"
    @keydown.space.prevent="openModal"
  >
    <div class="flex items-center gap-2">
      <KubaiIcon name="search" :size="16" surface="canvas" />
      <span class="text-xs font-semibold">{{ t('layout.search.searchMenu') }}</span>
    </div>
    <Kbd>⌘+K</Kbd>
  </div>

  <!-- 移动端图标按钮 (variant='input' 时) -->
  <Button
    v-if="props.variant === 'input'"
    variant="outline"
    size="icon"
    data-kubai-trigger
    class="md:hidden"
    @click="openModal"
  >
    <KubaiIcon name="search" :size="16" surface="canvas" />
  </Button>

  <!-- 图标样式 (variant='icon') -->
  <button
    v-if="props.variant === 'icon'"
    type="button"
    data-kubai-trigger
    class="flex h-8 cursor-pointer items-center gap-1.5 rounded-lg px-2 text-xs text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring focus-visible:outline-offset-2"
    :class="[showModal ? 'opacity-0 pointer-events-none' : '']"
    :aria-label="t('layout.search.openSearch')"
    @click="openModal"
  >
    <KubaiIcon name="search" :size="16" surface="canvas" />
    <span class="hidden font-mono text-[11px] opacity-75 sm:inline">⌘K</span>
  </button>

  <CommandDialog
    :open="showModal"
    :title="t('layout.search.quickSearch')"
    :description="t('layout.search.description')"
    command-class="rounded-xl"
    content-class="border-border/60 shadow-2xl"
    @update:open="(open) => !open && handleClose()"
  >
    <!-- 搜索输入区 -->
    <div class="relative border-b border-border/50">
      <div
        :class="[
          'flex h-12 items-center gap-3 border-0 bg-muted/30 px-4',
          searchQuery ? 'pr-16' : '',
        ]"
      >
        <KubaiIcon name="search" :size="16" surface="surface" trigger="none" class="opacity-50" />
        <input
          v-model="searchQuery"
          type="search"
          :placeholder="t('layout.search.placeholder')"
          class="h-full w-full border-0 bg-transparent text-sm shadow-none outline-none placeholder:text-muted-foreground focus-visible:ring-0"
          autofocus
        />
      </div>
      <div
        v-if="searchQuery"
        class="pointer-events-none absolute inset-y-0 right-4 flex items-center"
      >
        <Kbd
          class="h-5 rounded border border-border/60 bg-background/80 px-1.5 text-[10px] font-medium"
        >
          esc
        </Kbd>
      </div>
    </div>

    <!-- 搜索结果列表 -->
    <CommandList ref="scrollbarRef" class="max-h-[min(420px,50vh)] scroll-py-2">
      <!-- 空状态 - 有输入但无结果 -->
      <div v-if="searchQuery && options.length === 0" class="py-14">
        <div class="flex flex-col items-center gap-3 px-6 text-center">
          <div class="flex size-12 items-center justify-center rounded-full bg-muted/60">
            <KubaiIcon name="search" :size="20" surface="surface" trigger="hover" class="text-muted-foreground" />
          </div>
          <div class="space-y-1">
            <p class="text-sm font-medium">{{ t('layout.search.noMatch') }}</p>
            <p class="text-xs text-muted-foreground">{{ t('layout.search.tryOther') }}</p>
          </div>
        </div>
      </div>

      <!-- 空状态 - 无输入 -->
      <div v-else-if="!searchQuery" class="px-6 py-12">
        <div class="flex flex-col items-center gap-4 text-center">
          <div class="flex size-14 items-center justify-center rounded-2xl bg-primary/10">
            <KubaiIcon
              name="sparkles"
              :size="24"
              variant="solid-tint"
              surface="pill"
              trigger="hover"
              class="text-pill-active-icon"
            />
          </div>
          <div class="space-y-1">
            <p class="text-sm font-semibold">{{ t('layout.search.quickNav') }}</p>
            <p class="max-w-xs text-xs leading-relaxed text-muted-foreground">
              {{ t('layout.search.quickNavDesc') }}
            </p>
          </div>
          <div class="mt-1 flex items-center gap-5 text-xs text-muted-foreground">
            <div class="flex items-center gap-1.5">
              <Kbd>↑</Kbd>
              <Kbd>↓</Kbd>
              <span>{{ t('layout.search.navigate') }}</span>
            </div>
            <div class="flex items-center gap-1.5">
              <Kbd>↵</Kbd>
              <span>{{ t('layout.search.select') }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 搜索结果 -->
      <CommandGroup v-else :heading="t('layout.search.results')" class="px-2 py-2">
        <CommandItem
          v-for="(option, index) in options"
          :key="option.value"
          :value="option.value"
          data-kubai-trigger
          class="mb-0.5 flex cursor-pointer items-center justify-between rounded-lg px-3 py-2.5 transition-colors"
          :class="[
            index === selectedIndex ? 'bg-accent text-accent-foreground' : 'hover:bg-accent/50',
          ]"
          @click="handleSelect(option.value)"
          @mouseenter="handleMouseEnter(index)"
          @mousemove="setKeyboardFalse"
        >
          <div class="flex min-w-0 items-center gap-3">
            <div
              class="flex size-8 shrink-0 items-center justify-center rounded-md transition-colors"
              :class="
                index === selectedIndex
                  ? 'bg-primary/10 text-primary'
                  : 'bg-muted text-muted-foreground'
              "
            >
              <KubaiIcon
                name="file-text"
                :size="16"
                :active="index === selectedIndex"
                :surface="index === selectedIndex ? 'pill' : 'surface'"
              />
            </div>
            <div class="min-w-0">
              <p class="truncate text-sm font-medium">{{ option.label }}</p>
              <p
                class="truncate text-xs"
                :class="
                  index === selectedIndex ? 'text-accent-foreground/70' : 'text-muted-foreground'
                "
              >
                {{ option.value }}
              </p>
            </div>
          </div>
          <ChevronRight
            class="size-4 shrink-0 transition-transform"
            :class="[
              index === selectedIndex
                ? 'translate-x-0.5 text-accent-foreground'
                : 'text-muted-foreground/50',
            ]"
          />
        </CommandItem>
      </CommandGroup>
    </CommandList>

    <!-- 底部快捷键提示 -->
    <CommandSeparator />
    <div class="flex items-center gap-4 bg-muted/25 px-4 py-2.5 text-xs text-muted-foreground">
      <span class="inline-flex items-center gap-1.5">
        <CornerDownLeft class="size-3.5" />
        {{ t('layout.search.select') }}
      </span>
      <span class="inline-flex items-center gap-1.5">
        <ArrowUp class="size-3.5" />
        <ArrowDown class="size-3.5" />
        {{ t('layout.search.navigate') }}
      </span>
    </div>
  </CommandDialog>
</template>
