<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { translateRouteTitle } from '../../../locale/index';
import { useAsyncRouteStore } from '../../../store/modules/asyncRoute';
import NavMain, { type NavGroup } from '../../../components/NavMain.vue';

const emit = defineEmits<{
  navigate: [];
}>();

const { t } = useI18n();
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
      title:
        translateRouteTitle(group.meta?.title as string | undefined, group.name) ||
        String(group.name || ''),
      items: (group.children || []).map((child) => ({
        title:
          translateRouteTitle(child.meta?.title as string | undefined, child.name) ||
          String(child.name || t('common.untitled')),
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
