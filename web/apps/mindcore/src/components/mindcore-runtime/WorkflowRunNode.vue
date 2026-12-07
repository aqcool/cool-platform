<script setup lang="ts">
import { computed } from 'vue';
import { Check, CircleAlert, Loader2, Minus } from 'lucide-vue-next';
import { Node, NodeContent, NodeFooter, NodeHeader, NodeTitle } from '@/components/ai-elements/node';
import { Badge } from '@cool/ui/components/ui/badge';

const props = defineProps<{ id: string; data: Record<string, any> }>();
const state = computed(() => String(props.data.runState || 'idle'));
const stateMeta = computed(() => ({
  idle: { label: '未运行', class: 'bg-slate-100 text-slate-500', icon: Minus },
  pending: { label: '等待', class: 'bg-slate-100 text-slate-500', icon: Minus },
  running: { label: '运行中', class: 'bg-blue-50 text-blue-700', icon: Loader2 },
  success: { label: '成功', class: 'bg-emerald-50 text-emerald-700', icon: Check },
  failed: { label: '失败', class: 'bg-red-50 text-red-700', icon: CircleAlert },
}[state.value] || { label: state.value, class: 'bg-slate-100 text-slate-500', icon: Minus }));
</script>

<template>
  <Node class="min-w-56 overflow-hidden border-slate-200 shadow-sm" :class="state === 'running' ? 'ring-2 ring-blue-200' : state === 'failed' ? 'border-red-300' : ''" :handles="{ target: true, source: true }">
    <NodeHeader class="border-b border-slate-100 px-3 py-2"><div class="flex items-center justify-between gap-2"><NodeTitle class="truncate text-xs">{{ data.title || id }}</NodeTitle><Badge variant="secondary" class="gap-1 rounded-md px-1.5 py-0.5 text-[10px]" :class="stateMeta.class"><component :is="stateMeta.icon" class="size-3" :class="state === 'running' ? 'animate-spin' : ''" />{{ stateMeta.label }}</Badge></div></NodeHeader>
    <NodeContent class="px-3 py-2 text-[11px] leading-4 text-slate-500">{{ data.description || data.runtime_type || 'Workflow 节点' }}</NodeContent>
    <NodeFooter v-if="data.durationMs || data.error" class="border-t border-slate-100 px-3 py-1.5 text-[10px] text-slate-400"><span>{{ data.durationMs ? `${data.durationMs} ms` : '' }}</span><span v-if="data.error" class="truncate text-red-500">{{ data.error }}</span></NodeFooter>
  </Node>
</template>
