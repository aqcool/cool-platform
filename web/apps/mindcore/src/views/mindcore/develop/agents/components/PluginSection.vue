<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { AlertTriangle, Check, ExternalLink, Search, X, Puzzle } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@cool/ui/components/ui/dialog';
import { isPluginRuntimeEnabled, isToolRuntimeEnabled, ListPlugins, ListTools, type PluginStatus, type Tool } from '@cool/api/mindcore/v1/plugin';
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
const searchQuery = ref('');
const router = useRouter();
const selectedPlugin = ref<any | null>(null);
const toolLoading = ref(false);
const availableTools = ref<Tool[]>([]);
const selectedToolIds = ref<Set<string>>(new Set());
const boundToolStatusMap = ref<Map<string, boolean>>(new Map());

const { loading, data: pluginRes, send: loadPlugins } = useMindcoreRequest(
  () => ListPlugins({ page_size: 100 }),
  { initialData: { items: [], total: 0 } }
);

const allPlugins = computed(() => pluginRes.value?.items ?? []);
const availablePlugins = computed(() => allPlugins.value.filter(isPluginRuntimeEnabled));
const pluginStatusMap = computed(() => {
  const map = new Map<string, PluginStatus>();
  for (const plugin of allPlugins.value) {
    map.set(String(plugin.id), plugin.status);
  }
  return map;
});
const pickerList = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  if (!q) return availablePlugins.value;
  return availablePlugins.value.filter((item: any) => `${item.name || ''} ${item.description || ''}`.toLowerCase().includes(q));
});

const boundPlugins = computed<BoundPlugin[]>(() => {
  try {
    const parsed = JSON.parse(props.modelValue || '[]');
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
});

function isBoundPluginUnavailable(plugin: BoundPlugin) {
  const status = pluginStatusMap.value.get(String(plugin.plugin_id));
  return status == null || !isPluginRuntimeEnabled({ status });
}

function unavailableBoundToolNames(plugin: BoundPlugin) {
  return plugin.tools
    .filter((tool) => boundToolStatusMap.value.get(`${plugin.plugin_id}:${tool.tool_id}`) === false)
    .map((tool) => tool.tool_name || `工具 #${tool.tool_id}`);
}

function isBoundPluginRuntimeUnavailable(plugin: BoundPlugin) {
  return isBoundPluginUnavailable(plugin) || plugin.tools.length === 0 || unavailableBoundToolNames(plugin).length > 0;
}

function boundPluginRuntimeText(plugin: BoundPlugin) {
  if (isBoundPluginUnavailable(plugin)) return '插件未启用，运行时不会调用';
  if (plugin.tools.length === 0) return '未选择运行工具';
  const unavailable = unavailableBoundToolNames(plugin);
  if (unavailable.length > 0) return `工具不可用：${unavailable.join(' / ')}`;
  return plugin.tools.map(tool => tool.tool_name).join(' / ');
}

async function loadBoundToolStatuses() {
  const next = new Map<string, boolean>();
  await Promise.all(boundPlugins.value.map(async (plugin) => {
    try {
      const toolRes = await ListTools(plugin.plugin_id, { page_size: 100 });
      const tools = toolRes?.items || [];
      for (const boundTool of plugin.tools) {
        const current = tools.find((tool) => String(tool.id) === String(boundTool.tool_id));
        next.set(`${plugin.plugin_id}:${boundTool.tool_id}`, Boolean(current && isToolRuntimeEnabled(current)));
      }
    } catch {
      for (const boundTool of plugin.tools) {
        next.set(`${plugin.plugin_id}:${boundTool.tool_id}`, false);
      }
    }
  }));
  boundToolStatusMap.value = next;
}

async function loadPluginTools(plugin: any) {
  selectedPlugin.value = plugin;
  toolLoading.value = true;
  availableTools.value = [];
  selectedToolIds.value = new Set();
  try {
    const toolRes = await ListTools(plugin.id, { page_size: 100 });
    availableTools.value = (toolRes?.items || []).filter(isToolRuntimeEnabled);
    const existing = boundPlugins.value.find((item) => item.plugin_id === String(plugin.id));
    selectedToolIds.value = existing
      ? new Set(existing.tools.map((tool) => String(tool.tool_id)).filter((id) => availableTools.value.some((tool) => String(tool.id) === id)))
      : new Set(availableTools.value.map((tool) => String(tool.id)));
  } catch {
    availableTools.value = [];
    selectedToolIds.value = new Set();
  } finally {
    toolLoading.value = false;
  }
}

function toggleTool(toolId: string) {
  const next = new Set(selectedToolIds.value);
  if (next.has(toolId)) {
    next.delete(toolId);
  } else {
    next.add(toolId);
  }
  selectedToolIds.value = next;
}

function confirmPluginBinding() {
  const plugin = selectedPlugin.value;
  if (!plugin) return;
  const selected = availableTools.value
    .filter((tool) => selectedToolIds.value.has(String(tool.id)))
    .map((tool) => ({
      tool_id: String(tool.id),
      tool_name: tool.name,
    }));

  const nextBinding = {
    plugin_id: String(plugin.id),
    plugin_name: plugin.name,
    tools: selected,
  };
  const current = [...boundPlugins.value];
  const index = current.findIndex((p) => p.plugin_id === String(plugin.id));
  if (index >= 0) {
    current[index] = nextBinding;
  } else {
    current.push(nextBinding);
  }
  emit('update:modelValue', JSON.stringify(current));
  selectedPlugin.value = null;
  showDialog.value = false;
}

function removePlugin(pluginId: string) {
  const updated = boundPlugins.value.filter((p) => p.plugin_id !== pluginId);
  emit('update:modelValue', JSON.stringify(updated));
}

function openPlugin(pluginId: string) {
  router.push({ path: '/mindcore/library/plugin', query: { id: pluginId } });
}

watch(showDialog, (v) => {
  if (v) {
    selectedPlugin.value = null;
    availableTools.value = [];
    selectedToolIds.value = new Set();
    loadPlugins();
  }
});

watch(() => props.modelValue, () => {
  if (boundPlugins.value.length > 0) {
    void loadBoundToolStatuses();
  } else {
    boundToolStatusMap.value = new Map();
  }
});

onMounted(() => {
  if (boundPlugins.value.length > 0) {
    loadPlugins();
    void loadBoundToolStatuses();
  }
});

defineExpose({ openDialog: () => { showDialog.value = true; } });
</script>

<template>
  <div class="space-y-3">
    <div
      v-if="boundPlugins.length === 0"
      class="rounded-xl border border-dashed border-[var(--hairline)] bg-canvas/45 px-4 py-5 text-center text-xs text-muted-foreground"
    >
      未绑定插件
    </div>

    <div v-else class="space-y-2">
      <div
        v-for="plugin in boundPlugins"
        :key="plugin.plugin_id"
        class="group flex items-center justify-between rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2"
      >
        <div class="flex min-w-0 items-center gap-2.5">
          <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-pill-active-icon">
            <Puzzle class="size-4" />
          </div>
          <div class="min-w-0">
            <div class="flex min-w-0 items-center gap-1.5">
              <div class="truncate text-sm font-medium text-foreground">{{ plugin.plugin_name }}</div>
              <AlertTriangle v-if="isBoundPluginRuntimeUnavailable(plugin)" class="size-3.5 shrink-0 text-amber-500" />
            </div>
            <div class="truncate text-xs text-muted-foreground">
              {{ boundPluginRuntimeText(plugin) }}
            </div>
            <div class="mt-1 flex flex-wrap items-center gap-1.5">
              <span class="rounded-md bg-canvas px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground">
                {{ plugin.tools.length }} 个工具
              </span>
            </div>
          </div>
        </div>
        <div class="flex items-center gap-1 opacity-0 transition-opacity group-hover:opacity-100">
          <Button
            variant="ghost"
            size="icon"
            class="size-7 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
            title="打开插件验证页"
            @click="openPlugin(plugin.plugin_id)"
          >
            <ExternalLink class="size-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="size-7 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
            title="移除绑定"
            @click="removePlugin(plugin.plugin_id)"
          >
            <X class="size-3.5" />
          </Button>
        </div>
      </div>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="!w-[760px] !max-w-[calc(100vw-2rem)]">
        <DialogHeader>
          <DialogTitle>绑定插件</DialogTitle>
        </DialogHeader>
        <div class="grid min-h-[420px] gap-4 md:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)]">
          <section class="flex min-h-0 flex-col rounded-xl border border-[var(--hairline)] bg-canvas/35">
            <div class="border-b border-[var(--hairline)] p-3">
              <div class="relative">
                <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input v-model="searchQuery" placeholder="搜索插件名称或说明" class="h-9 border-[var(--hairline)] bg-surface pl-9 shadow-none" />
              </div>
            </div>
            <div class="min-h-0 flex-1 space-y-2 overflow-y-auto p-3">
              <div v-if="loading" class="py-8 text-center text-sm text-muted-foreground">加载中...</div>
              <Button
                v-for="plugin in pickerList"
                :key="plugin.id"
                variant="outline"
                class="h-auto w-full justify-between rounded-xl px-3 py-2.5 text-left shadow-none"
                :class="
                  selectedPlugin?.id === plugin.id
                    ? 'border-pill-active-icon/40 bg-accent-soft text-foreground hover:bg-accent-soft'
                    : 'border-[var(--hairline)] bg-surface hover:bg-surface-hover'
                "
                @click="loadPluginTools(plugin)"
              >
                <div class="flex min-w-0 items-center gap-2.5">
                  <Puzzle
                    class="size-4 shrink-0"
                    :class="selectedPlugin?.id === plugin.id ? 'text-pill-active-icon' : 'text-muted-foreground'"
                  />
                  <div class="min-w-0">
                    <div class="truncate text-sm font-medium text-foreground">{{ plugin.name }}</div>
                    <div class="truncate text-xs text-muted-foreground">{{ plugin.description || '无描述' }}</div>
                  </div>
                </div>
                <span
                  v-if="boundPlugins.find((p) => p.plugin_id === String(plugin.id))"
                  class="shrink-0 text-xs font-medium text-pill-active-icon"
                >
                  已绑定
                </span>
              </Button>
              <div v-if="!loading && pickerList.length === 0" class="py-8 text-center text-sm text-muted-foreground">
                暂无可用插件
              </div>
            </div>
          </section>

          <section class="flex min-h-0 flex-col rounded-xl border border-[var(--hairline)] bg-canvas/35">
            <div class="border-b border-[var(--hairline)] px-4 py-3">
              <div class="text-sm font-semibold text-foreground">
                {{ selectedPlugin?.name || '选择运行工具' }}
              </div>
            </div>
            <div class="min-h-0 flex-1 overflow-y-auto p-3">
              <div v-if="!selectedPlugin" class="flex h-full min-h-48 items-center justify-center rounded-xl border border-dashed border-[var(--hairline)] bg-surface/55 text-sm text-muted-foreground">
                先从左侧选择插件
              </div>
              <div v-else-if="toolLoading" class="py-8 text-center text-sm text-muted-foreground">正在读取工具...</div>
              <div v-else-if="availableTools.length === 0" class="rounded-xl border border-dashed border-[var(--hairline)] bg-surface/55 px-4 py-8 text-center text-sm text-muted-foreground">
                该插件还没有可绑定工具
              </div>
              <div v-else class="space-y-2">
                <Button
                  v-for="tool in availableTools"
                  :key="tool.id"
                  variant="outline"
                  class="h-auto w-full items-start justify-start gap-3 whitespace-normal rounded-xl px-3 py-2.5 text-left shadow-none"
                  :class="
                    selectedToolIds.has(String(tool.id))
                      ? 'border-pill-active-icon/40 bg-accent-soft hover:bg-accent-soft'
                      : 'border-[var(--hairline)] bg-surface hover:bg-surface-hover'
                  "
                  @click="toggleTool(String(tool.id))"
                >
                  <span
                    class="mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-md border"
                    :class="
                      selectedToolIds.has(String(tool.id))
                        ? 'border-transparent bg-brand text-brand-foreground'
                        : 'border-[var(--hairline)] bg-surface text-transparent'
                    "
                  >
                    <Check class="size-3.5" />
                  </span>
                  <span class="min-w-0 flex-1">
                    <span class="block truncate text-sm font-medium text-foreground">{{ tool.name }}</span>
                    <span class="mt-1 line-clamp-2 block text-xs leading-5 text-muted-foreground">{{ tool.desc || tool.path || '可执行插件工具' }}</span>
                  </span>
                </Button>
              </div>
            </div>
            <div class="flex items-center justify-between border-t border-[var(--hairline)] px-4 py-3">
              <span class="text-xs text-muted-foreground">已选 {{ selectedToolIds.size }} 个工具</span>
              <Button
                size="sm"
                class="h-9 rounded-xl shadow-sm"
                :disabled="!selectedPlugin || toolLoading || selectedToolIds.size === 0"
                @click="confirmPluginBinding"
              >
                绑定插件
              </Button>
            </div>
          </section>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
