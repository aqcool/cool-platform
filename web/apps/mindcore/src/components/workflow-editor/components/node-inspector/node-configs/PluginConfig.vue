<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { AlertTriangle, ExternalLink } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@cool/ui/components/ui/select';
import WorkflowVariableInput from '@/components/workflow-editor/WorkflowVariableInput.vue';
import type { WorkflowContextVariable } from '@/components/workflow-editor/context-variables';
import {
  isPluginRuntimeEnabled,
  isToolRuntimeEnabled,
  ListPlugins,
  ListTools,
  type Plugin,
  type Tool,
} from '@cool/api/mindcore/v1/plugin';

interface Props {
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();
const router = useRouter();

const plugins = ref<Plugin[]>([]);
const tools = ref<Tool[]>([]);
const loadingPlugins = ref(false);
const loadingTools = ref(false);

const pluginId = computed(() => Number(props.data.plugin_id) || 0);
const toolId = computed(() => Number(props.data.tool_id) || 0);
const selectedTool = computed(() => tools.value.find((tool) => String(tool.id) === String(toolId.value)));
const selectedPlugin = computed(() => plugins.value.find((plugin) => String(plugin.id) === String(pluginId.value)));
const runnablePlugins = computed(() => plugins.value.filter(isPluginRuntimeEnabled));
const pluginMissing = computed(() => Boolean(pluginId.value && !loadingPlugins.value && !selectedPlugin.value));
const pluginUnavailable = computed(() => Boolean(selectedPlugin.value && !isPluginRuntimeEnabled(selectedPlugin.value)));
const toolMissing = computed(() => Boolean(toolId.value && pluginId.value && !loadingTools.value && !selectedTool.value));
const bindingUnavailable = computed(() => pluginMissing.value || pluginUnavailable.value || toolMissing.value);
const outputVariable = computed(() => (props.data.output_variable as string) || 'plugin_result');
const runtimeContractRows = computed(() => [
  { label: '节点类型', value: '插件调用' },
  { label: '输入来源', value: '请求参数 JSON 支持运行上下文变量' },
  { label: '输出变量', value: outputVariable.value },
  { label: '运行限制', value: selectedTool.value ? '仅调用当前插件下的已启用工具' : '选择工具后生效' },
]);
const parametersJson = computed(() => {
  const p = props.data.parameters;
  if (typeof p === 'string') return p;
  try {
    return JSON.stringify(p ?? {}, null, 2);
  } catch {
    return '{}';
  }
});
const parametersParseError = computed(() => {
  const raw = parametersJson.value.trim();
  if (!raw) return '';
  try {
    JSON.parse(raw);
    return '';
  } catch (error: any) {
    return error?.message || '请求参数 JSON 格式错误';
  }
});

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}

function updatePlugin(id: string) {
  emit('update', { ...props.data, plugin_id: Number(id) || 0, tool_id: 0 });
}

function updateTool(id: string) {
  emit('update', { ...props.data, tool_id: Number(id) || 0 });
}

function updateParameters(raw: string) {
  try {
    const parsed = JSON.parse(raw || '{}');
    emit('update', { ...props.data, parameters: parsed });
  } catch {
    emit('update', { ...props.data, parameters: raw });
  }
}

function openPluginAsset() {
  if (!pluginId.value) return;
  router.push({ path: '/mindcore/library/plugin', query: { id: String(pluginId.value) } });
}

function openPluginLibrary() {
  router.push({ path: '/mindcore/library', query: { tab: 'plugin' } });
}

function openRuntimeEvidence() {
  router.push({
    path: '/mindcore/runtime',
    query: {
      audit_source: 'tool_execution',
      plugin_id: pluginId.value ? String(pluginId.value) : undefined,
      tool_id: toolId.value ? String(toolId.value) : undefined,
    },
  });
}

async function loadPlugins() {
  loadingPlugins.value = true;
  try {
    const res = await ListPlugins({ page: 1, page_size: 100 });
    plugins.value = res.items || [];
  } finally {
    loadingPlugins.value = false;
  }
}

async function loadTools(pluginID: number) {
  tools.value = [];
  if (!pluginID) return;
  loadingTools.value = true;
  try {
    const res = await ListTools(pluginID, { page: 1, page_size: 100 });
    tools.value = (res.items || []).filter(isToolRuntimeEnabled);
  } finally {
    loadingTools.value = false;
  }
}

watch([pluginId, selectedPlugin, loadingPlugins], ([id, plugin, pluginListLoading]) => {
  if (!id) {
    tools.value = [];
    return;
  }
  if (pluginListLoading) return;
  if (!plugin || !isPluginRuntimeEnabled(plugin)) {
    tools.value = [];
    return;
  }
  void loadTools(id);
}, { immediate: true });

onMounted(() => {
  void loadPlugins();
});
</script>

<template>
  <div class="space-y-4">
    <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-3">
      <div class="flex items-start justify-between gap-3">
        <div>
          <div class="text-sm font-medium text-slate-950">节点说明</div>
          <p class="mt-1 text-xs leading-5 text-slate-600">
            绑定插件工具后，工作流会执行真实调用，可在运行记录中查看请求、响应和耗时。
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            class="h-7 gap-1 bg-white px-2 text-xs"
            @click="openRuntimeEvidence"
          >
            <ExternalLink class="size-3.5" />
            运行记录
          </Button>
          <span
            class="rounded-full px-2 py-0.5 text-xs font-medium"
            :class="bindingUnavailable ? 'bg-destructive/10 text-destructive' : 'bg-emerald-50 text-emerald-700'"
          >
            {{ bindingUnavailable ? '不可运行' : selectedTool ? '可运行' : '待选择' }}
          </span>
        </div>
      </div>
      <div class="mt-3 grid gap-2 text-xs">
        <div
          v-for="row in runtimeContractRows"
          :key="row.label"
          class="flex items-center justify-between gap-3 rounded-md bg-white px-2.5 py-2 text-slate-600"
        >
          <span class="shrink-0 text-slate-500">{{ row.label }}</span>
          <span class="truncate text-right font-medium text-slate-800">{{ row.value }}</span>
        </div>
      </div>
    </div>
    <div
      v-if="bindingUnavailable"
      class="rounded-lg border border-destructive/25 bg-destructive/10 px-3 py-2 text-xs leading-5 text-destructive"
    >
      <div class="flex items-start gap-2">
        <AlertTriangle class="mt-0.5 size-3.5 shrink-0" />
        <div>
          <div class="font-medium">绑定资源不可用</div>
          <p v-if="pluginMissing">
            插件 #{{ pluginId }} 不存在或不属于当前租户，运行会失败。请重新选择当前插件资产。
          </p>
          <p v-else-if="pluginUnavailable">
            插件「{{ selectedPlugin?.name }}」未启用运行调用，工作流执行会失败。请启用插件或重新选择。
          </p>
          <p v-else>
            工具 #{{ toolId }} 不存在或不属于插件 #{{ pluginId }}，运行会失败。请重新选择该插件下的可执行工具。
          </p>
        </div>
      </div>
    </div>
    <div class="space-y-2">
      <div class="flex items-center justify-between gap-2">
        <Label class="text-sm font-medium">插件资产</Label>
        <Button
          v-if="pluginId && !pluginMissing"
          variant="ghost"
          size="sm"
          class="h-7 gap-1 px-2 text-xs text-slate-500 hover:text-slate-950"
          @click="openPluginAsset"
        >
          <ExternalLink class="size-3.5" />
          打开资产
        </Button>
        <Button
          v-else-if="pluginMissing"
          variant="ghost"
          size="sm"
          class="h-7 gap-1 px-2 text-xs text-slate-500 hover:text-slate-950"
          @click="openPluginLibrary"
        >
          <ExternalLink class="size-3.5" />
          插件库
        </Button>
      </div>
      <Select :model-value="pluginId ? String(pluginId) : ''" @update:model-value="updatePlugin(String($event ?? ''))">
        <SelectTrigger class="w-full">
          <SelectValue :placeholder="loadingPlugins ? '加载插件...' : '选择插件'" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-if="pluginId && !plugins.some((plugin) => String(plugin.id) === String(pluginId))" :value="String(pluginId)">
            插件 #{{ pluginId }}（已失效）
          </SelectItem>
          <SelectItem v-else-if="selectedPlugin && !isPluginRuntimeEnabled(selectedPlugin)" :value="String(selectedPlugin.id)">
            {{ selectedPlugin.name }}（未启用）
          </SelectItem>
          <SelectItem v-for="plugin in runnablePlugins" :key="plugin.id" :value="String(plugin.id)">
            {{ plugin.name }}
          </SelectItem>
          <SelectItem v-if="runnablePlugins.length === 0 && !loadingPlugins" value="__no_plugins__" disabled>
            暂无可运行插件
          </SelectItem>
        </SelectContent>
      </Select>
      <p v-if="selectedPlugin?.description" class="text-xs leading-5 text-muted-foreground">
        {{ selectedPlugin.description }}
      </p>
      <p v-else-if="runnablePlugins.length === 0 && !loadingPlugins" class="text-xs leading-5 text-muted-foreground">
        先在插件资产中创建并启用插件和工具，工作流才能调用外部 API 或内部服务。
      </p>
    </div>
    <div class="space-y-2">
      <Label class="text-sm font-medium">可执行工具</Label>
      <Select
        :model-value="toolId ? String(toolId) : ''"
        :disabled="!pluginId || pluginUnavailable || loadingTools"
        @update:model-value="updateTool(String($event ?? ''))"
      >
        <SelectTrigger class="w-full">
          <SelectValue :placeholder="!pluginId ? '先选择插件' : pluginUnavailable ? '插件未启用' : loadingTools ? '加载工具...' : '选择工具'" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-if="toolId && !tools.some((tool) => String(tool.id) === String(toolId))" :value="String(toolId)">
            工具 #{{ toolId }}（已失效）
          </SelectItem>
          <SelectItem v-for="tool in tools" :key="tool.id" :value="String(tool.id)">
            {{ tool.name }}
          </SelectItem>
          <SelectItem v-if="pluginId && tools.length === 0 && !loadingTools" value="__no_tools__" disabled>
            该插件暂无工具
          </SelectItem>
        </SelectContent>
      </Select>
      <p v-if="selectedTool?.desc" class="text-xs leading-5 text-muted-foreground">
        {{ selectedTool.desc }}
      </p>
      <p v-else-if="toolMissing" class="text-xs leading-5 text-destructive">
        当前工具不在该插件的可执行工具列表中，请重新选择。
      </p>
      <p v-else-if="!pluginId" class="text-xs leading-5 text-muted-foreground">
        先选择插件，再选择该插件下的可执行工具。
      </p>
      <p v-else-if="pluginUnavailable" class="text-xs leading-5 text-destructive">
        当前插件未启用运行调用，无法选择工具。
      </p>
      <p v-else-if="pluginId && tools.length === 0 && !loadingTools" class="text-xs leading-5 text-muted-foreground">
        先为该插件配置可执行工具，再回到工作流中选择。
      </p>
    </div>
    <div class="space-y-2">
      <Label class="text-sm font-medium">请求参数 JSON</Label>
      <WorkflowVariableInput
        :model-value="parametersJson"
        :options="contextVariables || []"
        binding-key="parameters"
        mode="template"
        placeholder='{"query": "{{.query}}"}'
        @update:model-value="updateParameters(String($event))"
      />
      <p
        v-if="parametersParseError"
        class="rounded-md border border-amber-200 bg-amber-50 px-2.5 py-2 text-xs leading-5 text-amber-700"
      >
        {{ parametersParseError }}
      </p>
      <p v-else class="text-xs leading-5 text-muted-foreground">
        支持使用工作流上下文变量，例如 <code v-pre class="rounded bg-slate-100 px-1 py-0.5">{"query":"{{.query}}"}</code>。
      </p>
    </div>
    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <Input
        :model-value="outputVariable"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
