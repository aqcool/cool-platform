<script setup lang="ts">
import { ref, watch } from 'vue';
import { Plus, X, GitBranch } from 'lucide-vue-next';
import { ListWorkflows } from '@/api/mindcore/v1/workflow';
import WorkflowSection from '../WorkflowSection.vue';

const props = defineProps<{
  workflowId: string;
}>();

const emit = defineEmits<{
  select: [id: string];
  clear: [];
}>();

const workflowSectionRef = ref<InstanceType<typeof WorkflowSection> | null>(null);
const boundWorkflow = ref<{ id: string; name: string; description?: string } | null>(null);

async function loadBound() {
  if (!props.workflowId) {
    boundWorkflow.value = null;
    return;
  }
  try {
    const res = await ListWorkflows({ page_size: 100 });
    const found = res?.items?.find((w) => String(w.id) === props.workflowId);
    boundWorkflow.value = found
      ? { id: String(found.id), name: found.name, description: found.description }
      : { id: props.workflowId, name: `对话流 #${props.workflowId}` };
  } catch {
    boundWorkflow.value = { id: props.workflowId, name: `对话流 #${props.workflowId}` };
  }
}

watch(() => props.workflowId, loadBound, { immediate: true });

function openPicker() {
  workflowSectionRef.value?.openDialog();
}
</script>

<template>
  <div class="chatflow-config px-1">
    <div class="text-sm font-medium leading-5 text-[#1d2129]">对话流配置</div>

    <div class="mt-4">
      <button
        v-if="!workflowId"
        type="button"
        class="flex h-[120px] w-full cursor-pointer items-center justify-center gap-2 rounded-[10px] border border-dashed border-[#e5e6eb] bg-[rgba(107,92,255,0.04)] text-[#6b5cff] transition-colors hover:bg-[rgba(107,92,255,0.08)]"
        @click="openPicker"
      >
        <Plus class="size-[18px]" stroke-width="2" />
        <span class="text-base font-medium leading-[22px]">点击添加对话流</span>
      </button>

      <div
        v-else
        class="group flex items-center justify-between rounded-[10px] border border-[#e5e6eb] bg-white px-3 py-3"
      >
        <div class="flex min-w-0 items-center gap-2.5">
          <GitBranch class="size-4 shrink-0 text-[#6b5cff]" />
          <div class="min-w-0">
            <div class="truncate text-sm font-medium text-[#1d2129]">
              {{ boundWorkflow?.name }}
            </div>
            <div v-if="boundWorkflow?.description" class="truncate text-xs text-[#86909c]">
              {{ boundWorkflow.description }}
            </div>
          </div>
        </div>
        <button
          type="button"
          class="inline-flex size-6 shrink-0 items-center justify-center rounded opacity-0 transition-opacity hover:bg-[rgba(46,46,56,0.06)] group-hover:opacity-100"
          title="移除对话流"
          @click="emit('clear')"
        >
          <X class="size-3.5 text-[#86909c]" />
        </button>
      </div>
    </div>

    <p class="mt-4 text-xs leading-4 text-[#86909c]">
      每次对话都会调用该对话流，用户「本轮对话输入」会作为对话流的输入参数
      「USER_INPUT」传入
    </p>

    <WorkflowSection
      ref="workflowSectionRef"
      class="hidden"
      :workflow-id="workflowId"
      @select="emit('select', $event)"
      @clear="emit('clear')"
    />
  </div>
</template>
