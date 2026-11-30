<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { X, GitBranch } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { ListWorkflows } from '@/api/mindcore/v1/workflow';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = defineProps<{
  workflowId?: string;
}>();

const emit = defineEmits<{
  select: [id: string];
  clear: [];
}>();

const showDialog = ref(false);
const boundWorkflow = ref<any>(null);

const { loading, data: workflowRes, send: loadWorkflows } = useMindcoreRequest(
  () => ListWorkflows({ page_size: 100 }),
  { initialData: { items: [], total: 0 } }
);

const availableWorkflows = computed(() => workflowRes.value?.items ?? []);

watch(workflowRes, (res) => {
  if (!props.workflowId || !res?.items) return;
  boundWorkflow.value = res.items.find((w) => String(w.id) === props.workflowId) ?? null;
});

function selectWorkflow(workflow: any) {
  boundWorkflow.value = workflow;
  emit('select', String(workflow.id));
  showDialog.value = false;
}

function clearWorkflow() {
  boundWorkflow.value = null;
  emit('clear');
}

watch(
  () => props.workflowId,
  (id) => {
    if (id && availableWorkflows.value.length > 0) {
      boundWorkflow.value = availableWorkflows.value.find((w) => String(w.id) === id);
    } else if (!id) {
      boundWorkflow.value = null;
    }
  }
);

watch(showDialog, (v) => {
  if (v) loadWorkflows();
});

defineExpose({ openDialog: () => { showDialog.value = true; } });
</script>

<template>
  <div class="space-y-3">
    <div v-if="!boundWorkflow" class="rounded-lg border border-dashed border-gray-200 py-6 text-center text-xs text-gray-400">
      暂未绑定工作流
    </div>

    <div v-else class="group flex items-center justify-between rounded-lg border border-gray-100 bg-gray-50/50 px-3 py-2">
      <div class="flex items-center gap-2">
        <GitBranch class="size-4 text-blue-500" />
        <div>
          <div class="text-sm font-medium text-gray-800">{{ boundWorkflow.name }}</div>
          <div class="text-xs text-gray-400">{{ boundWorkflow.description || '工作流' }}</div>
        </div>
      </div>
      <Button
        variant="ghost"
        size="icon"
        class="size-6 opacity-0 transition-opacity group-hover:opacity-100"
        @click="clearWorkflow"
      >
        <X class="size-3 text-gray-400" />
      </Button>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="!w-[480px]">
        <DialogHeader>
          <DialogTitle>选择工作流</DialogTitle>
        </DialogHeader>
        <div class="max-h-[400px] space-y-2 overflow-y-auto">
          <div v-if="loading" class="py-8 text-center text-sm text-gray-400">加载中...</div>
          <div
            v-for="workflow in availableWorkflows"
            :key="workflow.id"
            class="flex cursor-pointer items-center justify-between rounded-lg border border-gray-100 px-3 py-2.5 transition-colors hover:border-blue-200 hover:bg-blue-50/30"
            @click="selectWorkflow(workflow)"
          >
            <div class="flex items-center gap-2">
              <GitBranch class="size-4 text-blue-500" />
              <div>
                <div class="text-sm font-medium">{{ workflow.name }}</div>
                <div class="text-xs text-gray-400">{{ workflow.description || '无描述' }}</div>
              </div>
            </div>
            <span
              v-if="String(workflow.id) === workflowId"
              class="text-xs text-green-600"
            >
              已绑定
            </span>
          </div>
          <div v-if="!loading && availableWorkflows.length === 0" class="py-8 text-center text-sm text-gray-400">
            暂无可用工作流
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
