<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { Bot, Search } from 'lucide-vue-next';
import { ListAgents, type Agent } from '@cool/api/mindcore/v1/agent';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';

const props = defineProps<{
  open: boolean;
  excludeAgentId?: string;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
  select: [agent: { id: string; name: string; avatar_uri?: string }];
}>();

const keyword = ref('');

const { loading, data: agentRes, send: loadAgents } = useMindcoreRequest(
  () => ListAgents({ page_size: 200 }),
  { initialData: { items: [], total: 0 } }
);

const agents = computed(() => agentRes.value?.items ?? []);

const filteredAgents = computed(() => {
  const kw = keyword.value.trim().toLowerCase();
  return agents.value.filter((a) => {
    if (props.excludeAgentId && String(a.id) === props.excludeAgentId) return false;
    if (a.bot_mode === 'multi_agent') return false;
    if (!kw) return true;
    return a.name.toLowerCase().includes(kw) || (a.description || '').toLowerCase().includes(kw);
  });
});

watch(
  () => props.open,
  (v) => {
    if (v) {
      keyword.value = '';
      void loadAgents();
    }
  },
);

function pick(agent: Agent) {
  emit('select', {
    id: String(agent.id),
    name: agent.name,
    avatar_uri: agent.icon_uri,
  });
  emit('update:open', false);
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="!max-w-[520px]">
      <DialogHeader>
        <DialogTitle>选择可复用 Agent</DialogTitle>
      </DialogHeader>
      <p class="text-xs text-muted-foreground">复用当前空间中可独立运行的单 Agent 资产</p>
      <div class="relative">
        <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input v-model="keyword" placeholder="搜索智能体" class="border-[var(--hairline)] bg-canvas/55 pl-9 shadow-none focus-visible:bg-surface" />
      </div>
      <div class="max-h-[360px] space-y-1 overflow-y-auto">
        <div v-if="loading" class="py-10 text-center text-sm text-muted-foreground">加载中…</div>
        <Button
          v-for="agent in filteredAgents"
          :key="agent.id"
          variant="ghost"
          class="h-auto w-full justify-start gap-3 rounded-xl px-3 py-2.5 text-left hover:bg-surface-hover"
          @click="pick(agent)"
        >
          <div class="flex size-9 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon">
            <Bot class="size-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="truncate text-sm font-medium text-foreground">{{ agent.name }}</div>
            <div v-if="agent.description" class="truncate text-xs text-muted-foreground">
              {{ agent.description }}
            </div>
          </div>
        </Button>
        <div
          v-if="!loading && filteredAgents.length === 0"
          class="py-10 text-center text-sm text-muted-foreground"
        >
          暂无可复用的 Agent 资产
        </div>
      </div>
      <div class="flex justify-end">
        <Button variant="outline" class="rounded-xl border-[var(--hairline)]" @click="emit('update:open', false)">取消</Button>
      </div>
    </DialogContent>
  </Dialog>
</template>
