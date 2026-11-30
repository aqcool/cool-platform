<script setup lang="ts">
import type { LucideIcon } from 'lucide-vue-next';
import { ChevronRight } from 'lucide-vue-next';
import { ref } from 'vue';
import { useRoute } from 'vue-router';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { useSidebar } from '@/components/ui/sidebar';

defineProps<{
  items: {
    title: string;
    url: string;
    icon: LucideIcon;
    isActive?: boolean;
    items?: { title: string; url: string }[];
  }[];
}>();

const route = useRoute();
const { state } = useSidebar();
const expandedItems = ref<Set<string>>(new Set());

const isItemActive = (url: string) => route.path === url || route.path.startsWith(url + '/');
const isCollapsed = () => state.value === 'collapsed';
</script>

<template>
  <nav class="flex w-full flex-col gap-1 px-2 py-1">
    <template v-for="item in items" :key="item.title">
      <Collapsible
        v-if="item.items?.length && !isCollapsed()"
        :default-open="isItemActive(item.url)"
        @update:open="
          (open) => (open ? expandedItems.add(item.title) : expandedItems.delete(item.title))
        "
      >
        <CollapsibleTrigger as-child>
          <Button
            variant="ghost"
            class="h-10 w-full justify-start gap-2 rounded-md px-3 hover:bg-sidebar-accent"
            :class="{
              'bg-sidebar-accent font-medium text-sidebar-accent-foreground': isItemActive(
                item.url
              ),
            }"
          >
            <component :is="item.icon" class="size-4 shrink-0" />
            <span class="flex-1 truncate text-left text-sm leading-none">{{ item.title }}</span>
            <ChevronRight
              class="size-4 shrink-0 transition-transform duration-200"
              :class="{ 'rotate-90': expandedItems.has(item.title) }"
            />
          </Button>
        </CollapsibleTrigger>
        <CollapsibleContent>
          <div class="mt-1 ml-3 flex flex-col gap-1 pl-3">
            <router-link
              v-for="subItem in item.items"
              :key="subItem.title"
              :to="subItem.url"
              class="flex h-9 items-center rounded-md px-3 text-sm leading-none transition-colors hover:bg-sidebar-accent"
              :class="{
                'bg-sidebar-accent font-medium text-sidebar-accent-foreground': isItemActive(
                  subItem.url
                ),
              }"
            >
              {{ subItem.title }}
            </router-link>
          </div>
        </CollapsibleContent>
      </Collapsible>

      <!-- 有子菜单但折叠状态：只显示图标 -->
      <router-link
        v-if="item.items?.length && isCollapsed()"
        :to="item.url"
        class="mx-auto flex h-10 w-10 items-center justify-center rounded-md transition-colors hover:bg-sidebar-accent"
        :class="{ 'bg-sidebar-accent': isItemActive(item.url) }"
      >
        <component :is="item.icon" class="size-4 shrink-0" />
      </router-link>

      <!-- 无子菜单 -->
      <router-link
        v-if="!item.items?.length"
        :to="item.url"
        class="flex h-10 items-center gap-2 rounded-md text-sm leading-none transition-colors hover:bg-sidebar-accent"
        :class="[
          isCollapsed() ? 'mx-auto w-10 justify-center px-0' : 'px-3',
          isItemActive(item.url)
            ? 'bg-sidebar-accent font-medium text-sidebar-accent-foreground'
            : '',
        ]"
      >
        <component :is="item.icon" class="size-4 shrink-0" />
        <span v-if="!isCollapsed()" class="truncate">{{ item.title }}</span>
      </router-link>
    </template>
  </nav>
</template>
