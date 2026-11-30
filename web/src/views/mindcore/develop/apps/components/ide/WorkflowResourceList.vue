<script setup lang="ts">
import { ref, onMounted, watch, inject, computed } from 'vue';
import { useRouter } from 'vue-router';
import { Plus, MoreHorizontal, Play, Pencil, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { toast } from 'vue-sonner';
import {
  ListWorkflows,
  DeleteWorkflow,
  type Workflow,
} from '@/api/mindcore/v1/workflow';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = defineProps<{
  appId: string;
}>();

const appResourceTick = inject<{ value: number } | undefined>('appResourceTick');

const router = useRouter();

function filterByApp(items: Workflow[]) {
  if (!props.appId) return items;
  const appId = Number(props.appId);
  return items.filter((w) => {
    const wid = (w as Workflow & { app_id?: number }).app_id;
    return !wid || wid === 0 || wid === appId;
  });
}

const {
  loading,
  data: workflowRes,
  send: loadWorkflows,
} = useMindcoreRequest(
  () => ListWorkflows({ page: 1, page_size: 100 }),
  { initialData: { items: [], total: 0 } }
);

const workflows = computed(() => filterByApp(workflowRes.value?.items ?? []));

function handleCreate() {
  router.push({
    path: '/mindcore/library/workflow',
    query: props.appId ? { app_id: props.appId } : {},
  });
}

function handleEdit(workflow: Workflow) {
  router.push({
    path: '/mindcore/library/workflow',
    query: { id: String(workflow.id) },
  });
}

async function handleDelete(workflow: Workflow) {
  if (!confirm(`确定删除工作流「${workflow.name}」？`)) return;
  try {
    await DeleteWorkflow(workflow.id);
    toast.success('已删除');
    await loadWorkflows();
  } catch (error: unknown) {
    toast.error(error instanceof Error ? error.message : '删除失败');
  }
}

function refreshWorkflows() {
  if (!props.appId) return;
  loadWorkflows();
}

watch(() => props.appId, refreshWorkflows);
watch(() => appResourceTick?.value, refreshWorkflows);
onMounted(refreshWorkflows);
</script>

<template>
  <div class="px-2">
    <div class="mb-1 px-1 pt-1">
      <Button
        variant="ghost"
        size="sm"
        class="h-7 w-full justify-start gap-1.5 text-xs text-gray-600"
        :disabled="loading"
        @click="handleCreate"
      >
        <Plus class="size-3" />
        新建工作流
      </Button>
    </div>

    <div v-if="loading" class="px-2 py-4 text-center text-xs text-gray-400">加载中…</div>

    <div v-else-if="workflows.length > 0" class="space-y-0.5">
      <div
        v-for="workflow in workflows"
        :key="workflow.id"
        class="group flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 hover:bg-gray-100"
        @click="handleEdit(workflow)"
      >
        <Play class="size-3 shrink-0 text-blue-500" />
        <span class="flex-1 truncate text-xs text-gray-700">{{ workflow.name }}</span>

        <Popover>
          <PopoverTrigger as-child @click.stop>
            <Button variant="ghost" size="icon" class="size-6 opacity-0 group-hover:opacity-100">
              <MoreHorizontal class="size-3" />
            </Button>
          </PopoverTrigger>
          <PopoverContent class="w-40 p-1" align="end" @click.stop>
            <div
              class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-xs hover:bg-gray-50"
              @click="handleEdit(workflow)"
            >
              <Pencil class="size-3" />
              编辑
            </div>
            <div
              class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-xs text-red-600 hover:bg-red-50"
              @click="handleDelete(workflow)"
            >
              <Trash2 class="size-3" />
              删除
            </div>
          </PopoverContent>
        </Popover>
      </div>
    </div>

    <div v-else class="px-2 py-4 text-center text-xs text-gray-400">暂无工作流</div>
  </div>
</template>
