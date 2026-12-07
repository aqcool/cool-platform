<script setup lang="ts">
import { computed, onMounted } from 'vue';
import { useWorkflowRuntimeContract } from './runtime-contract';
import type { RuntimeNodeType, WorkflowComponentView } from './types';
import { Button } from '@cool/ui/components/ui/button';
import WorkflowIconBadge from './WorkflowIconBadge.vue';

const emit = defineEmits<{
  addNode: [type: RuntimeNodeType];
}>();

const workflowRuntimeContract = useWorkflowRuntimeContract();
const paletteNodes = computed(() =>
  workflowRuntimeContract.components.value.filter(workflowRuntimeContract.isAuthoringNode)
);
const categoryMeta: Record<string, { title: string; description: string }> = {
  basic: { title: '输入输出', description: '定义入口和结果' },
  ai: { title: '模型与提示词', description: '组织提示词并调用已配置模型' },
  knowledge: { title: '知识库', description: '检索、写入和删除知识' },
  integration: { title: '插件与外部调用', description: '连接插件、HTTP 和代码执行' },
  database: { title: '数据库', description: '读写结构化业务数据' },
  logic: { title: '流程控制', description: '分支、循环和子流程' },
  data: { title: '数据处理', description: '变量、文本和 JSON 转换' },
};
const categoryOrder = ['basic', 'ai', 'knowledge', 'integration', 'database', 'logic', 'data'];
const groupedNodes = computed(() =>
  categoryOrder
    .map((category) => ({
      category,
      meta: categoryMeta[category],
      nodes: paletteNodes.value.filter((item) => item.category === category),
    }))
    .filter((group) => group.nodes.length > 0)
);

function handleAddNode(item: WorkflowComponentView) {
  emit('addNode', item.type);
}

onMounted(() => {
  void workflowRuntimeContract.load();
});
</script>

<template>
  <aside class="flex h-full w-72 shrink-0 flex-col border-r bg-background">
    <div class="border-b px-4 py-3">
      <h2 class="text-sm font-semibold">节点面板</h2>
      <p class="mt-1 text-xs text-muted-foreground">按运行能力添加可执行节点</p>
    </div>

    <div class="flex-1 space-y-5 overflow-auto p-3">
      <section v-for="group in groupedNodes" :key="group.category" class="space-y-2">
        <div class="px-1">
          <div class="text-xs font-semibold text-foreground">{{ group.meta.title }}</div>
          <div class="mt-0.5 text-[11px] leading-4 text-muted-foreground">
            {{ group.meta.description }}
          </div>
        </div>

        <div class="space-y-2">
          <Button
            v-for="item in group.nodes"
            :key="item.type"
            variant="outline"
            class="group h-auto w-full items-start justify-start gap-3 whitespace-normal px-3 py-2.5 text-left"
            @click="handleAddNode(item)"
          >
            <WorkflowIconBadge
              :icon="item.icon"
              :tone="item.tone"
              size="sm"
              interactive
              class="mt-0.5"
            />
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <span class="truncate text-sm font-medium text-foreground">{{ item.title }}</span>
                <span
                  class="shrink-0 text-[10px] font-medium text-muted-foreground opacity-0 transition group-hover:opacity-100"
                  >添加</span
                >
              </div>
              <p class="mt-1 line-clamp-2 text-xs leading-4 text-muted-foreground">
                {{ item.description }}
              </p>
            </div>
          </Button>
        </div>
      </section>
    </div>
  </aside>
</template>
