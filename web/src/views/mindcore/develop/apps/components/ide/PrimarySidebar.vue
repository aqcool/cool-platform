<script setup lang="ts">
import { ref, inject, computed, type ComputedRef } from 'vue';
import { ChevronLeft, ChevronRight, FolderTree, Workflow, Plug, Database } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import ResourceFolder from './ResourceFolder.vue';
import WorkflowResourceList from './WorkflowResourceList.vue';
import PluginResourceList from './PluginResourceList.vue';
import DataResourceList from './DataResourceList.vue';

const appId = inject<ComputedRef<string>>('appId');
const primarySidebarVisible = inject<ref<boolean>>('primarySidebarVisible');

const expandedFolders = ref({
  workflow: true,
  plugin: true,
  data: true,
});

function toggleFolder(folder: string) {
  expandedFolders.value[folder as keyof typeof expandedFolders.value] = !expandedFolders.value[folder as keyof typeof expandedFolders.value];
}

function toggleSidebar() {
  if (primarySidebarVisible) {
    primarySidebarVisible.value = !primarySidebarVisible.value;
  }
}
</script>

<template>
  <div class="flex h-full flex-col">
    <!-- Header -->
    <div class="flex h-12 shrink-0 items-center justify-between border-b px-3">
      <span class="text-sm font-semibold text-gray-800">资源</span>
      <Button variant="ghost" size="icon" class="size-7" @click="toggleSidebar">
        <ChevronLeft class="size-4" />
      </Button>
    </div>

    <!-- Resource List -->
    <div class="flex-1 overflow-y-auto">
      <!-- Workflow Section -->
      <ResourceFolder
        title="工作流"
        icon="workflow"
        :expanded="expandedFolders.workflow"
        @toggle="toggleFolder('workflow')"
      >
        <WorkflowResourceList :app-id="appId?.value || ''" />
      </ResourceFolder>

      <!-- Plugin Section -->
      <ResourceFolder
        title="插件"
        icon="plugin"
        :expanded="expandedFolders.plugin"
        @toggle="toggleFolder('plugin')"
      >
        <PluginResourceList :app-id="appId?.value || ''" />
      </ResourceFolder>

      <!-- Data Section -->
      <ResourceFolder
        title="数据"
        icon="data"
        :expanded="expandedFolders.data"
        @toggle="toggleFolder('data')"
      >
        <DataResourceList :app-id="appId?.value || ''" />
      </ResourceFolder>
    </div>
  </div>
</template>