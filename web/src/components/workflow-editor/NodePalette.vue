<script setup lang="ts">
import { Plus } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { NODE_REGISTRY } from './registry';
import type { RuntimeNodeType } from './types';

const emit = defineEmits<{
  addNode: [type: RuntimeNodeType];
  applySimpleTemplate: [];
  applyRagTemplate: [];
}>();

function handleAddNode(item: { type: RuntimeNodeType; executable: boolean }) {
  if (!item.executable) {
    toast.info('该节点暂不可执行');
    return;
  }
  emit('addNode', item.type);
}
</script>

<template>
  <aside class="flex h-full w-64 shrink-0 flex-col border-r bg-background">
    <div class="border-b px-4 py-3">
      <h2 class="text-sm font-semibold">节点面板</h2>
      <p class="mt-1 text-xs text-muted-foreground">基础工作流 MVP 节点</p>
    </div>

    <div class="flex-1 space-y-3 overflow-auto p-3">
      <Card
        v-for="item in NODE_REGISTRY"
        :key="item.type"
        class="relative cursor-pointer rounded-xl transition hover:border-primary hover:shadow-sm"
        :class="{ 'opacity-60': !item.executable }"
        @click="handleAddNode(item)"
      >
        <CardContent class="flex items-start gap-3 p-3">
          <div :class="['mt-0.5 flex h-8 w-8 items-center justify-center rounded-lg border text-xs font-semibold', item.executable ? item.tone : 'bg-slate-50 text-slate-400 border-slate-200']">
            <Plus class="h-4 w-4" />
          </div>
          <div class="min-w-0">
            <div class="flex items-center gap-1.5">
              <span class="text-sm font-medium" :class="item.executable ? '' : 'text-slate-400'">{{ item.title }}</span>
              <span v-if="!item.executable" class="rounded bg-slate-100 px-1 py-0.5 text-[10px] leading-none text-slate-400">即将支持</span>
            </div>
            <p class="mt-1 text-xs text-muted-foreground">{{ item.description }}</p>
          </div>
        </CardContent>
      </Card>
    </div>

    <Card class="m-3 rounded-xl">
      <CardHeader class="pb-2">
        <CardTitle class="text-sm">快速模板</CardTitle>
      </CardHeader>
      <CardContent class="space-y-2">
        <Button class="w-full justify-start" variant="outline" size="sm" @click="emit('applySimpleTemplate')">
          start -> llm -> end
        </Button>
        <Button class="w-full justify-start" variant="outline" size="sm" @click="emit('applyRagTemplate')">
          start -> knowledge -> llm -> end
        </Button>
      </CardContent>
    </Card>
  </aside>
</template>
