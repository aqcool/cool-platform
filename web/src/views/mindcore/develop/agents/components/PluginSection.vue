<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { X, Puzzle } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { ListPlugins, ListTools } from '@/api/mindcore/v1/plugin';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = defineProps<{
  modelValue: string; // plugin_config JSON
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

interface BoundPlugin {
  plugin_id: string;
  plugin_name: string;
  tools: Array<{ tool_id: string; tool_name: string }>;
}

const showDialog = ref(false);

const { loading, data: pluginRes, send: loadPlugins } = useMindcoreRequest(
  () => ListPlugins({ page_size: 100 }),
  { initialData: { items: [], total: 0 } }
);

const availablePlugins = computed(() => pluginRes.value?.items ?? []);

const boundPlugins = computed<BoundPlugin[]>(() => {
  try {
    const parsed = JSON.parse(props.modelValue || '[]');
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
});

async function addPlugin(plugin: any) {
  let tools: Array<{ tool_id: string; tool_name: string }> = [];
  try {
    const toolRes = await ListTools(plugin.id, { page_size: 100 });
    tools = (toolRes?.items || []).map((t: any) => ({
      tool_id: String(t.id),
      tool_name: t.name,
    }));
  } catch {
    // ignore
  }

  const current = [...boundPlugins.value];
  if (!current.find((p) => p.plugin_id === String(plugin.id))) {
    current.push({
      plugin_id: String(plugin.id),
      plugin_name: plugin.name,
      tools,
    });
    emit('update:modelValue', JSON.stringify(current));
  }
  showDialog.value = false;
}

function removePlugin(pluginId: string) {
  const updated = boundPlugins.value.filter((p) => p.plugin_id !== pluginId);
  emit('update:modelValue', JSON.stringify(updated));
}

watch(showDialog, (v) => {
  if (v) loadPlugins();
});

defineExpose({ openDialog: () => { showDialog.value = true; } });
</script>

<template>
  <div class="space-y-3">
    <div v-if="boundPlugins.length === 0" class="rounded-lg border border-dashed border-gray-200 py-6 text-center text-xs text-gray-400">
      暂未绑定插件
    </div>

    <div v-else class="space-y-2">
      <div
        v-for="plugin in boundPlugins"
        :key="plugin.plugin_id"
        class="group flex items-center justify-between rounded-lg border border-gray-100 bg-gray-50/50 px-3 py-2"
      >
        <div class="flex items-center gap-2">
          <Puzzle class="size-4 text-purple-500" />
          <div>
            <div class="text-sm font-medium text-gray-800">{{ plugin.plugin_name }}</div>
            <div class="text-xs text-gray-400">{{ plugin.tools.length }} 个工具</div>
          </div>
        </div>
        <Button
          variant="ghost"
          size="icon"
          class="size-6 opacity-0 transition-opacity group-hover:opacity-100"
          @click="removePlugin(plugin.plugin_id)"
        >
          <X class="size-3 text-gray-400" />
        </Button>
      </div>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="!w-[480px]">
        <DialogHeader>
          <DialogTitle>选择插件</DialogTitle>
        </DialogHeader>
        <div class="max-h-[400px] space-y-2 overflow-y-auto">
          <div v-if="loading" class="py-8 text-center text-sm text-gray-400">加载中...</div>
          <div
            v-for="plugin in availablePlugins"
            :key="plugin.id"
            class="flex cursor-pointer items-center justify-between rounded-lg border border-gray-100 px-3 py-2.5 transition-colors hover:border-purple-200 hover:bg-purple-50/30"
            @click="addPlugin(plugin)"
          >
            <div class="flex items-center gap-2">
              <Puzzle class="size-4 text-purple-500" />
              <div>
                <div class="text-sm font-medium">{{ plugin.name }}</div>
                <div class="text-xs text-gray-400">{{ plugin.description || '无描述' }}</div>
              </div>
            </div>
            <span
              v-if="boundPlugins.find((p) => p.plugin_id === String(plugin.id))"
              class="text-xs text-green-600"
            >
              已添加
            </span>
          </div>
          <div v-if="!loading && availablePlugins.length === 0" class="py-8 text-center text-sm text-gray-400">
            暂无可用插件
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
