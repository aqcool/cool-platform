<script setup lang="ts">
import { useRoute } from 'vue-router';

export interface NavItem {
  title: string;
  url: string;
  icon?: any;
}

export interface NavGroup {
  title: string;
  items: NavItem[];
}

defineProps<{
  groups: NavGroup[];
}>();

const emit = defineEmits<{
  navigate: [];
}>();

const route = useRoute();

function isItemActive(url: string) {
  return route.path === url || route.path.startsWith(`${url}/`);
}
</script>

<template>
  <nav class="space-y-5" aria-label="侧边导航">
    <div v-for="group in groups" :key="group.title">
      <div class="mb-1.5 px-3 text-[12px] font-medium text-eyebrow">
        {{ group.title }}
      </div>
      <div class="space-y-1">
        <router-link
          v-for="item in group.items"
          :key="item.url"
          :to="item.url"
          data-kubai-trigger
          class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none transition-colors duration-150"
          :class="
            isItemActive(item.url)
              ? 'bg-pill-active font-medium text-pill-active-foreground'
              : 'text-foreground/80 hover:bg-surface-hover hover:text-foreground'
          "
          @click="emit('navigate')"
        >
          <span
            v-if="item.icon"
            class="flex h-[18px] w-[18px] shrink-0 items-center justify-center [&>svg]:h-[18px] [&>svg]:w-[18px]"
            :class="
              isItemActive(item.url)
                ? 'text-pill-active-icon'
                : 'text-muted-foreground group-hover:text-foreground'
            "
          >
            <component :is="item.icon" :active="isItemActive(item.url)" />
          </span>
          <span class="truncate">{{ item.title }}</span>
        </router-link>
      </div>
    </div>
  </nav>
</template>
