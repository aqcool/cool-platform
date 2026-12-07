<script setup lang="ts">
import { computed } from 'vue';

export interface ConfigNavItem {
  key: number;
  name: string;
}

const props = defineProps<{
  currentTab: number;
  items?: readonly ConfigNavItem[];
}>();

const emit = defineEmits<{
  'update:currentTab': [value: number];
}>();

const defaultItems: ConfigNavItem[] = [
  { name: '基本设置', key: 1 },
  { name: '登录注册', key: 6 },
  { name: '存储配置', key: 8 },
  { name: '安全设置', key: 9 },
];

const navItems = computed(() => props.items || defaultItems);

function handleTabChange(key: number) {
  emit('update:currentTab', key);
}
</script>

<template>
  <nav class="flex flex-col gap-1">
    <button
      v-for="item in navItems"
      :key="item.key"
      type="button"
      class="flex items-center gap-2 rounded-lg px-3 py-2 text-left text-sm transition-colors"
      :class="
        props.currentTab === item.key
          ? 'bg-pill-active font-medium text-pill-active-foreground'
          : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
      "
      @click="handleTabChange(item.key)"
    >
      <span>{{ item.name }}</span>
    </button>
  </nav>
</template>
