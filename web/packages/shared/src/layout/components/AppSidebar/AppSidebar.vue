<script setup lang="ts">
import { computed } from 'vue';
import { useAsyncRouteStore } from '../../../store/modules/asyncRoute';
import NavMain, { type NavGroup } from '../../../components/NavMain.vue';

const emit = defineEmits<{
  navigate: [];
}>();

const asyncRouteStore = useAsyncRouteStore();

function joinRoutePath(parentPath: string, path: string) {
  if (!parentPath) return path || '';
  if (!path) return parentPath;
  if (path.startsWith('/')) return path;
  return `${parentPath}/${path}`.replace('//', '/');
}

const navGroups = computed<NavGroup[]>(() => {
  return asyncRouteStore.getMenus
    .map((group) => ({
      title: String(group.meta?.title || group.name || ''),
      items: (group.children || []).map((child) => ({
        title: String(child.meta?.title || child.name || '未命名'),
        url: joinRoutePath(group.path, child.path),
        icon: child.meta?.icon,
      })),
    }))
    .filter((group) => group.items.length > 0);
});
</script>

<template>
  <NavMain :groups="navGroups" @navigate="emit('navigate')" />
</template>
