<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { Bot, Search } from 'lucide-vue-next';
import { ListAgents, type Agent } from '@/api/mindcore/v1/agent';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';

const props = defineProps<{
  open: boolean;
  excludeBotId?: string;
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
    if (props.excludeBotId && String(a.id) === props.excludeBotId) return false;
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
        <DialogTitle>选择工作空间智能体</DialogTitle>
      </DialogHeader>
      <p class="text-xs text-[#86909c]">暂时仅支持添加当前空间中单 Agent 模式的智能体</p>
      <div class="relative">
        <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-[#86909c]" />
        <Input v-model="keyword" placeholder="搜索智能体" class="pl-9" />
      </div>
      <div class="max-h-[360px] space-y-1 overflow-y-auto">
        <div v-if="loading" class="py-10 text-center text-sm text-[#86909c]">加载中…</div>
        <button
          v-for="agent in filteredAgents"
          :key="agent.id"
          type="button"
          class="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left transition-colors hover:bg-[#f7f8fa]"
          @click="pick(agent)"
        >
          <div class="flex size-9 items-center justify-center rounded-lg bg-[rgba(51,112,255,0.12)]">
            <Bot class="size-4 text-[#3370ff]" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="truncate text-sm font-medium text-[#1d2129]">{{ agent.name }}</div>
            <div v-if="agent.description" class="truncate text-xs text-[#86909c]">
              {{ agent.description }}
            </div>
          </div>
        </button>
        <div
          v-if="!loading && filteredAgents.length === 0"
          class="py-10 text-center text-sm text-[#86909c]"
        >
          没有单 Agent 模式的智能体
        </div>
      </div>
      <div class="flex justify-end">
        <Button variant="outline" @click="emit('update:open', false)">取消</Button>
      </div>
    </DialogContent>
  </Dialog>
</template>
