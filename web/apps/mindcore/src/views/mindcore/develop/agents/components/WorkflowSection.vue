<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { AlertTriangle, ExternalLink, Search, X, GitBranch, Plus } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@cool/ui/components/ui/dialog';
import { isWorkflowRuntimeEnabled, ListWorkflows } from '@cool/api/mindcore/v1/workflow';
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
  <div class="space-y-2.5">
    <div class="rounded-xl border border-[var(--hairline)] bg-canvas/45 p-3">
      <div class="flex items-center justify-between">
        <div class="text-xs font-medium text-muted-foreground">入口</div>
        <Button
          variant="outline"
          size="sm"
          class="h-7 rounded-lg border-[var(--hairline)] bg-surface text-xs hover:bg-surface-hover"
          @click="openDialog('entry')"
        >
          <Plus class="mr-1 size-3" />选择
        </Button>
      </div>
      <div v-if="!entryWorkflow" class="pt-2 text-xs text-muted-foreground">未选择</div>
      <div
        v-else
        class="group mt-2 flex items-center justify-between rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2"
      >
        <div class="flex min-w-0 items-center gap-2.5">
          <div class="flex size-7 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-pill-active-icon">
            <GitBranch class="size-3.5" />
          </div>
          <div class="min-w-0">
            <div class="flex items-center gap-1.5">
              <div class="truncate text-sm font-medium text-foreground">{{ entryWorkflow.name }}</div>
              <AlertTriangle v-if="!isWorkflowRuntimeEnabled(entryWorkflow)" class="size-3.5 shrink-0 text-amber-500" />
            </div>
            <div v-if="entryWorkflow.description" class="truncate text-xs text-muted-foreground">{{ entryWorkflow.description }}</div>
          </div>
        </div>
        <div class="flex items-center gap-1 opacity-0 transition-opacity group-hover:opacity-100">
          <Button variant="ghost" size="icon" class="size-7 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground" title="打开工作流" @click="openWorkflow(entryWorkflow)"><ExternalLink class="size-3.5" /></Button>
          <Button variant="ghost" size="icon" class="size-7 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive" title="移除入口" @click="removeBinding(entryWorkflow)"><X class="size-3.5" /></Button>
        </div>
      </div>
    </div>

    <div class="rounded-xl border border-[var(--hairline)] bg-canvas/45 p-3">
      <div class="flex items-center justify-between">
        <div class="text-xs font-medium text-muted-foreground">工具</div>
        <Button
          variant="outline"
          size="sm"
          class="h-7 rounded-lg border-[var(--hairline)] bg-surface text-xs hover:bg-surface-hover"
          @click="openDialog('tool')"
        >
          <Plus class="mr-1 size-3" />添加
        </Button>
      </div>
      <div v-if="toolWorkflows.length === 0" class="pt-2 text-xs text-muted-foreground">未添加</div>
      <div
        v-for="workflow in toolWorkflows"
        :key="`tool-${workflow.id}`"
        class="group mt-2 flex items-center justify-between rounded-xl border border-[var(--hairline)] bg-surface px-3 py-2"
      >
        <div class="flex min-w-0 items-center gap-2.5">
          <div class="flex size-7 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-pill-active-icon">
            <GitBranch class="size-3.5" />
          </div>
          <div class="truncate text-sm font-medium text-foreground">{{ workflow.name }}</div>
        </div>
        <div class="flex items-center gap-1 opacity-0 transition-opacity group-hover:opacity-100">
          <Button variant="ghost" size="icon" class="size-7 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground" title="打开工作流" @click="openWorkflow(workflow)"><ExternalLink class="size-3.5" /></Button>
          <Button variant="ghost" size="icon" class="size-7 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive" title="移除工具" @click="removeBinding(workflow)"><X class="size-3.5" /></Button>
        </div>
      </div>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="!w-[480px]">
        <DialogHeader><DialogTitle>{{ dialogRole === 'entry' ? '选择入口工作流' : '添加工具工作流' }}</DialogTitle></DialogHeader>
        <div class="relative">
          <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input v-model="searchQuery" placeholder="搜索工作流名称或说明" class="border-[var(--hairline)] bg-canvas/55 pl-9 shadow-none focus-visible:bg-surface" />
        </div>
        <div class="max-h-[400px] space-y-2 overflow-y-auto">
          <div v-if="loading" class="py-8 text-center text-sm text-muted-foreground">加载中…</div>
          <div
            v-for="workflow in pickerList"
            :key="workflow.id"
            class="flex cursor-pointer items-center justify-between rounded-xl border border-[var(--hairline)] bg-canvas/35 px-3 py-2.5 transition-colors hover:bg-surface-hover"
            @click="selectWorkflow(workflow)"
          >
            <div class="flex min-w-0 items-center gap-2.5">
              <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-pill-active-icon">
                <GitBranch class="size-4" />
              </div>
              <div class="min-w-0">
                <div class="truncate text-sm font-medium text-foreground">{{ workflow.name }}</div>
                <div class="truncate text-xs text-muted-foreground">{{ workflow.description || '无描述' }}</div>
              </div>
            </div>
            <span v-if="dialogRole === 'entry' && String(workflow.id) === String(entryWorkflow?.id)" class="shrink-0 text-xs font-medium text-pill-active-icon">已绑定</span>
          </div>
          <div v-if="!loading && pickerList.length === 0" class="py-8 text-center text-sm text-muted-foreground">暂无可用工作流</div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
