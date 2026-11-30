<script setup lang="ts">
const props = defineProps<{
  currentTab: number;
}>();

const emit = defineEmits<{
  'update:currentTab': [value: number];
}>();

const navItems = [
  {
    name: '基本设置',
    key: 1,
  },
  {
    name: '登录注册',
    key: 6,
  },
  {
    name: '存储配置',
    key: 8,
  },
  {
    name: '预览配置',
    key: 10,
  },
] as const;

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
      class="flex items-center gap-2 rounded-lg px-3 py-2 text-sm transition-colors hover:bg-accent"
      :class="
        props.currentTab === item.key
          ? 'bg-accent font-medium text-accent-foreground'
          : 'text-muted-foreground'
      "
      @click="handleTabChange(item.key)"
    >
      <span>{{ item.name }}</span>
    </button>
  </nav>
</template>
