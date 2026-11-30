<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden">
    <!-- Header -->
    <div class="shrink-0">
      <h2 class="text-xl font-semibold tracking-tight">配置管理</h2>
      <p class="text-sm text-muted-foreground">
        {{ currentTab?.description || '管理系统各项配置，包括基础信息、登录策略、存储驱动、预览服务。' }}
      </p>
    </div>

    <!-- Two column layout -->
    <div class="flex min-h-0 flex-1 gap-4 overflow-hidden">
      <!-- Sidebar -->
      <aside class="flex h-full min-h-0 w-50 shrink-0 flex-col rounded-lg  bg-card">
        <div class="h-0 flex-1 overflow-y-auto p-2">
          <ConfigSidebar v-model:current-tab="type" />
        </div>
      </aside>

      <!-- Content -->
      <main class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg  bg-card">
        <div class="min-h-0 flex-1 overflow-y-auto p-4">
          <div class="space-y-6">
            <component
              :is="activeComponent"
              ref="activeComponentRef"
              :key="type"
            />
          </div>
        </div>

        <!-- Save buttons -->
        <div class="shrink-0 flex justify-end bg-background p-4">
          <div class="flex gap-2">
            <Button variant="outline" :disabled="!hasChanges" @click="handleReset">
              重置
            </Button>
            <Button :disabled="!hasChanges || !isValid || saving" @click="handleSave">
              <span v-if="saving">保存中...</span>
              <span v-else>保存更改</span>
            </Button>
          </div>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { Button } from '@/components/ui/button';
import { pushHashRouterParameter } from '@/utils/urlUtils';

import ConfigSidebar from './components/config-sidebar.vue';

const BasicSetting = defineAsyncComponent(() => import('./basic.vue'));
const UploadSetting = defineAsyncComponent(() => import('./storage.vue'));
const LoginSetting = defineAsyncComponent(() => import('./login.vue'));
const PreviewSetting = defineAsyncComponent(() => import('./preview.vue'));

const typeTabList = [
  { name: '基本设置', key: 1, component: BasicSetting, description: '配置系统基础信息，如站点名称、Logo、主题等。' },
  { name: '登录注册', key: 6, component: LoginSetting, description: '配置用户登录与注册策略，包括认证方式、密码规则等。' },
  { name: '存储配置', key: 8, component: UploadSetting, description: '配置存储驱动，支持本地、S3、OSS 等多种存储方式。' },
  { name: '预览配置', key: 10, component: PreviewSetting, description: '配置预览服务，设置文件预览格式和转换选项。' },
] as const;

const route = useRoute();
const type = ref(Number(route.query.type || 1));
const activeComponentRef = ref();
const saving = ref(false);

const currentTab = computed(() => typeTabList.find((item) => item.key === type.value));
const activeComponent = computed(() => currentTab.value?.component ?? BasicSetting);

const hasChanges = computed(() => {
  if (!activeComponentRef.value?.getDirtyState) return false;
  return activeComponentRef.value.getDirtyState();
});

const isValid = computed(() => {
  if (!activeComponentRef.value?.isValid) return true;
  return activeComponentRef.value.isValid.value?.valid !== false;
});

watch(
  () => route.query.type,
  (next) => {
    if (next) type.value = Number(next);
  },
  { immediate: true }
);

watch(type, (next) => {
  pushHashRouterParameter(route.fullPath, 'type', next);
});

async function handleSave() {
  if (!activeComponentRef.value?.save) return;
  saving.value = true;
  try {
    await activeComponentRef.value.save();
  } finally {
    saving.value = false;
  }
}

function handleReset() {
  if (activeComponentRef.value?.formEl) {
    activeComponentRef.value.formEl.reset();
  }
}
</script>
