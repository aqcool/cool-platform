<script setup lang="ts">
import { ref, onMounted, watch, inject, computed } from 'vue';
import { useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { Plus, MoreHorizontal, Plug, Pencil, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { toast } from 'vue-sonner';
import { useUserStore } from '@/store/modules/user';
import { GetDevPluginList, DeletePlugin, type Plugin } from '@/api/mindcore/v1/plugin';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';
import PluginEditDialog from '@/views/mindcore/library/components/PluginEditDialog.vue';

const props = defineProps<{
  appId: string;
}>();

const appResourceTick = inject<{ value: number } | undefined>('appResourceTick');

const router = useRouter();
const userStore = useUserStore();
const { currentTenantId, info } = storeToRefs(userStore);

const pluginEditRef = ref<InstanceType<typeof PluginEditDialog> | null>(null);

const canLoad = computed(() => {
  const devId = info.value?.id;
  const tenantId = currentTenantId.value || info.value?.tenantId;
  return !!(devId && tenantId);
});

const {
  loading: requestLoading,
  data: pluginRes,
  send,
} = useMindcoreRequest(
  () =>
    GetDevPluginList({
      tenant_id: currentTenantId.value || info.value!.tenantId!,
      dev_id: info.value!.id!,
      page: 1,
      page_size: 100,
    }),
  {
    initialData: { plugins: [] as Plugin[] },
    immediate: false,
    watchingStates: [() => props.appId, currentTenantId, () => info.value?.id],
  }
);

const loading = computed(() => canLoad.value && requestLoading.value);

const plugins = computed(() => {
  if (!canLoad.value) return [];
  const list = pluginRes.value?.plugins ?? [];
  if (props.appId) {
    return list.filter(
      (p) => !p.project_id || String(p.project_id) === String(props.appId),
    );
  }
  return list;
});

function loadPlugins() {
  if (!canLoad.value) return;
  return send();
}

function handleCreate() {
  pluginEditRef.value?.openModal(props.appId);
}

function handleEdit(plugin: Plugin) {
  router.push({
    path: '/mindcore/library/plugin',
    query: { id: String(plugin.id) },
  });
}

async function handleDelete(plugin: Plugin) {
  if (!confirm(`确定删除插件「${plugin.name}」？`)) return;
  try {
    await DeletePlugin(plugin.id);
    toast.success('已删除');
    await loadPlugins();
  } catch (error: unknown) {
    const msg = error instanceof Error ? error.message : '删除失败';
    toast.error(msg);
  }
}

watch(() => appResourceTick?.value, loadPlugins);

onMounted(() => {
  loadPlugins();
});
</script>

<template>
  <div class="px-2">
    <PluginEditDialog ref="pluginEditRef" @reload-table="loadPlugins" />

    <div class="mb-1 px-1 pt-1">
      <Button
        variant="ghost"
        size="sm"
        class="h-7 w-full justify-start gap-1.5 text-xs text-gray-600"
        :disabled="loading"
        @click="handleCreate"
      >
        <Plus class="size-3" />
        新建插件
      </Button>
    </div>

    <div v-if="loading" class="px-2 py-4 text-center text-xs text-gray-400">加载中…</div>

    <div v-else-if="plugins.length > 0" class="space-y-0.5">
      <div
        v-for="plugin in plugins"
        :key="plugin.id"
        class="group flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 hover:bg-gray-100"
        @click="handleEdit(plugin)"
      >
        <Plug class="size-3 shrink-0 text-purple-500" />
        <span class="flex-1 truncate text-xs text-gray-700">{{ plugin.name }}</span>
        <Popover>
          <PopoverTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="size-6 shrink-0 opacity-0 group-hover:opacity-100"
              @click.stop
            >
              <MoreHorizontal class="size-3.5" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-32 p-1">
            <Button
              variant="ghost"
              size="sm"
              class="h-7 w-full justify-start gap-1.5 text-xs"
              @click.stop="handleEdit(plugin)"
            >
              <Pencil class="size-3" />
              编辑
            </Button>
            <Button
              variant="ghost"
              size="sm"
              class="h-7 w-full justify-start gap-1.5 text-xs text-red-600 hover:text-red-600"
              @click.stop="handleDelete(plugin)"
            >
              <Trash2 class="size-3" />
              删除
            </Button>
          </PopoverContent>
        </Popover>
      </div>
    </div>

    <div v-else class="px-2 py-4 text-center text-xs text-gray-400">暂无插件</div>
  </div>
</template>
