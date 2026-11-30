<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { AlertTriangle, ExternalLink, Search, X, GitBranch, Plus } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { isWorkflowRuntimeEnabled, ListWorkflows } from '@/api/mindcore/v1/workflow';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

type WorkflowRole = 'entry' | 'tool';
interface WorkflowBinding {
  workflow_id: number;
  role: WorkflowRole;
  name?: string;
}

const props = defineProps<{ workflowBindings?: string }>();
const emit = defineEmits<{ 'update:workflow-bindings': [value: string] }>();

const showDialog = ref(false);
const dialogRole = ref<WorkflowRole>('entry');
const boundWorkflows = ref<any[]>([]);
const searchQuery = ref('');
const router = useRouter();

const { loading, data: workflowRes, send: loadWorkflows } = useMindcoreRequest(
  () => ListWorkflows({ page_size: 100 }),
  { initialData: { items: [], total: 0 } },
);

const allWorkflows = computed(() => workflowRes.value?.items ?? []);
const availableWorkflows = computed(() => allWorkflows.value.filter(isWorkflowRuntimeEnabled));
const pickerList = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  if (!q) return availableWorkflows.value;
  return availableWorkflows.value.filter((workflow: any) =>
    `${workflow.name || ''} ${workflow.description || ''}`.toLowerCase().includes(q),
  );
});
const entryWorkflow = computed(() => boundWorkflows.value.find((item) => item.role === 'entry'));
const toolWorkflows = computed(() => boundWorkflows.value.filter((item) => item.role === 'tool'));

function makeBinding(id: unknown, role: WorkflowRole, name?: unknown): WorkflowBinding {
  const binding: WorkflowBinding = {
    workflow_id: Number(id),
    role,
  };
  const normalizedName = String(name ?? '').trim();
  if (normalizedName) binding.name = normalizedName;
  return binding;
}

function parseBindings(raw?: string): WorkflowBinding[] {
  try {
    const parsed = JSON.parse(raw || '[]');
    if (!Array.isArray(parsed)) return [];
    return parsed.filter(
      (item) =>
        Number(item?.workflow_id) > 0 &&
        (item?.role === 'entry' || item?.role === 'tool'),
    ).map((item) => makeBinding(item.workflow_id, item.role, item.name));
  } catch {
    return [];
  }
}

function serializeBindings(bindings: WorkflowBinding[]) {
  return JSON.stringify(bindings);
}

function syncBoundWorkflows() {
  const bindings = parseBindings(props.workflowBindings);
  boundWorkflows.value = bindings.map((binding) => {
    const workflow = allWorkflows.value.find((item) => String(item.id) === String(binding.workflow_id));
    return workflow
      ? Object.assign({}, workflow, { role: binding.role })
      : {
          id: binding.workflow_id,
          workflow_id: binding.workflow_id,
          role: binding.role,
          name: binding.name || `工作流 #${binding.workflow_id}`,
        };
  });
}

function openDialog(role: WorkflowRole = 'entry') {
  dialogRole.value = role;
  searchQuery.value = '';
  showDialog.value = true;
}

function selectWorkflow(workflow: any) {
  const binding = makeBinding(
    workflow.id,
    dialogRole.value,
    workflow.name || `工作流 #${workflow.id}`,
  );
  const next = boundWorkflows.value
    .filter((item) => dialogRole.value === 'entry' ? item.role !== 'entry' : item.workflow_id !== binding.workflow_id)
    .map((item) => makeBinding(item.id, item.role, item.name));
  if (dialogRole.value === 'entry') next.unshift(binding);
  else next.push(binding);
  emit('update:workflow-bindings', serializeBindings(next));
  showDialog.value = false;
}

function removeBinding(binding: any) {
  const next = boundWorkflows.value
    .filter((item) => !(item.role === binding.role && String(item.id) === String(binding.id)))
    .map((item) => makeBinding(item.id, item.role, item.name));
  emit('update:workflow-bindings', serializeBindings(next));
}

function openWorkflow(workflow: any) {
  if (!workflow?.id) return;
  router.push({ path: '/mindcore/library/workflow', query: { id: workflow.id } });
}

watch([() => props.workflowBindings, workflowRes], syncBoundWorkflows, { immediate: true });
watch(showDialog, (visible) => {
  if (visible) loadWorkflows();
});
onMounted(() => loadWorkflows());

defineExpose({ openDialog });
</script>

<template>
  <div class="space-y-2">
    <div class="rounded-md bg-slate-50 p-2.5">
      <div class="flex items-center justify-between">
        <div class="text-xs font-medium text-slate-600">入口</div>
        <Button variant="outline" size="sm" class="h-7 text-xs" @click="openDialog('entry')">
          <Plus class="mr-1 size-3" />选择
        </Button>
      </div>
      <div v-if="!entryWorkflow" class="pt-2 text-xs text-slate-400">未选择</div>
      <div v-else class="group mt-2 flex items-center justify-between rounded-md border border-slate-200 bg-white px-3 py-2">
        <div class="flex min-w-0 items-center gap-2">
          <GitBranch class="size-4 shrink-0 text-slate-600" />
          <div class="min-w-0">
            <div class="flex items-center gap-1.5">
              <div class="truncate text-sm font-medium text-slate-900">{{ entryWorkflow.name }}</div>
              <AlertTriangle v-if="!isWorkflowRuntimeEnabled(entryWorkflow)" class="size-3.5 shrink-0 text-amber-500" />
            </div>
            <div v-if="entryWorkflow.description" class="truncate text-xs text-slate-500">{{ entryWorkflow.description }}</div>
          </div>
        </div>
        <div class="flex items-center gap-1 opacity-0 transition-opacity group-hover:opacity-100">
          <Button variant="ghost" size="icon" class="size-7" title="打开工作流" @click="openWorkflow(entryWorkflow)"><ExternalLink class="size-3.5" /></Button>
          <Button variant="ghost" size="icon" class="size-7 text-red-500" title="移除入口" @click="removeBinding(entryWorkflow)"><X class="size-3.5" /></Button>
        </div>
      </div>
    </div>

    <div class="rounded-md bg-slate-50 p-2.5">
      <div class="flex items-center justify-between">
        <div class="text-xs font-medium text-slate-600">工具</div>
        <Button variant="outline" size="sm" class="h-7 text-xs" @click="openDialog('tool')">
          <Plus class="mr-1 size-3" />添加
        </Button>
      </div>
      <div v-if="toolWorkflows.length === 0" class="pt-2 text-xs text-slate-400">未添加</div>
      <div v-for="workflow in toolWorkflows" :key="`tool-${workflow.id}`" class="group mt-2 flex items-center justify-between rounded-md border border-slate-200 bg-white px-3 py-2">
        <div class="flex min-w-0 items-center gap-2">
          <GitBranch class="size-4 shrink-0 text-slate-600" />
          <div class="truncate text-sm font-medium text-slate-900">{{ workflow.name }}</div>
        </div>
        <div class="flex items-center gap-1 opacity-0 transition-opacity group-hover:opacity-100">
          <Button variant="ghost" size="icon" class="size-7" title="打开工作流" @click="openWorkflow(workflow)"><ExternalLink class="size-3.5" /></Button>
          <Button variant="ghost" size="icon" class="size-7 text-red-500" title="移除工具" @click="removeBinding(workflow)"><X class="size-3.5" /></Button>
        </div>
      </div>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="!w-[480px]">
        <DialogHeader><DialogTitle>{{ dialogRole === 'entry' ? '选择入口工作流' : '添加工具工作流' }}</DialogTitle></DialogHeader>
        <div class="relative">
          <Search class="absolute left-2.5 top-2.5 size-4 text-slate-400" />
          <Input v-model="searchQuery" placeholder="搜索工作流名称或说明" class="pl-8" />
        </div>
        <div class="max-h-[400px] space-y-2 overflow-y-auto">
          <div v-if="loading" class="py-8 text-center text-sm text-gray-400">加载中…</div>
          <div v-for="workflow in pickerList" :key="workflow.id" class="flex cursor-pointer items-center justify-between rounded-lg border border-slate-200 px-3 py-2.5 hover:border-slate-300 hover:bg-slate-50" @click="selectWorkflow(workflow)">
            <div class="flex items-center gap-2">
              <GitBranch class="size-4 text-slate-600" />
              <div><div class="text-sm font-medium">{{ workflow.name }}</div><div class="text-xs text-gray-400">{{ workflow.description || '无描述' }}</div></div>
            </div>
            <span v-if="dialogRole === 'entry' && String(workflow.id) === String(entryWorkflow?.id)" class="text-xs text-green-600">已绑定</span>
          </div>
          <div v-if="!loading && pickerList.length === 0" class="py-8 text-center text-sm text-gray-400">暂无可用工作流</div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
