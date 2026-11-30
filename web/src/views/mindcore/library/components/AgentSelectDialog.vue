<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogScrollContent class="!w-[640px] !max-h-[588px] border border-border bg-background p-0 shadow-xl">
      <div class="flex flex-col overflow-hidden rounded-lg bg-background">
        <!-- Header -->
        <DialogHeader class="shrink-0 px-6 py-4 border-b border-gray-100">
          <div class="flex items-center justify-between gap-4">
            <DialogTitle class="text-lg font-semibold">
              选择智能体用于对比调试
            </DialogTitle>
            <div class="flex items-center gap-2">
              <div class="relative">
                <Search class="absolute left-2.5 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                <Input
                  v-model="searchQuery"
                  placeholder="搜索"
                  class="h-8 w-[180px] pl-8"
                />
              </div>
            </div>
          </div>
        </DialogHeader>

        <!-- Loading -->
        <div v-if="loading" class="flex min-h-[200px] items-center justify-center">
          <Spinner class="h-6 w-6" />
        </div>

        <!-- Agent List -->
        <div v-else class="flex-1 overflow-y-auto max-h-[480px]">
          <!-- Empty -->
          <div v-if="filteredAgents.length === 0" class="flex flex-col items-center justify-center py-16 text-muted-foreground">
            <Bot class="h-12 w-12 mb-4 opacity-50" />
            <p class="text-sm">暂无可用智能体</p>
          </div>

          <!-- List -->
          <div v-else class="p-3 space-y-1">
            <div
              v-for="agent in filteredAgents"
              :key="agent.id"
              class="flex items-center gap-3 px-3 h-[80px] rounded-lg hover:bg-muted/50 cursor-pointer transition-colors"
              @click="handleSelectAgent(agent)"
            >
              <!-- Avatar -->
              <img
                v-if="agent.avatar_uri"
                :src="agent.avatar_uri"
                class="w-[52px] h-[52px] rounded-lg object-cover shrink-0"
                alt=""
              />
              <div
                v-else
                class="w-[52px] h-[52px] rounded-lg bg-gradient-to-br from-blue-100 to-purple-100 flex items-center justify-center shrink-0"
              >
                <Bot class="h-6 w-6 text-blue-600" />
              </div>

              <!-- Info -->
              <div class="flex-1 min-w-0 overflow-hidden border-b border-gray-100 pb-3 pt-2 h-full flex flex-col gap-1 justify-center">
                <div class="font-medium text-base truncate">
                  {{ agent.name || '未命名智能体' }}
                </div>
                <div class="text-xs text-muted-foreground flex items-center gap-1">
                  <span>最近编辑</span>
                  <span>{{ formatTime(agent.updated_at) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Footer Gradient -->
        <div class="h-[20px] bg-gradient-to-t from-background to-transparent sticky bottom-0 pointer-events-none"></div>
      </div>
    </DialogScrollContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Bot, Search } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { ListAgents, Agent } from '@/api/mindcore/v1/agent';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const emit = defineEmits(['select', 'close']);

const showModal = ref(false);
const searchQuery = ref('');

const { loading, data: agentRes, send: loadAgents } = useMindcoreRequest(
  () => ListAgents({ page: 1, page_size: 50 }),
  { initialData: { items: [], total: 0 } }
);

const agents = computed(() => agentRes.value?.items ?? []);

const filteredAgents = computed(() => {
  if (!searchQuery.value.trim()) return agents.value;
  const query = searchQuery.value.toLowerCase();
  return agents.value.filter(agent =>
    agent.name?.toLowerCase().includes(query) ||
    agent.description?.toLowerCase().includes(query)
  );
});

function formatTime(dateStr: string): string {
  if (!dateStr) return '-';
  const date = new Date(dateStr);
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffMins = Math.floor(diffMs / 60000);
  const diffHours = Math.floor(diffMs / 3600000);
  const diffDays = Math.floor(diffMs / 86400000);

  if (diffMins < 1) return '刚刚';
  if (diffMins < 60) return `${diffMins}分钟前`;
  if (diffHours < 24) return `${diffHours}小时前`;
  if (diffDays < 7) return `${diffDays}天前`;

  return date.toLocaleDateString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
  });
}

function handleSelectAgent(agent: Agent) {
  emit('select', agent);
  closeModal();
  toast.success(`已选择智能体: ${agent.name}`);
}

function handleModalOpenChange(open: boolean) {
  if (!open) {
    closeModal();
  }
}

function closeModal() {
  showModal.value = false;
  searchQuery.value = '';
  emit('close');
}

async function openModal() {
  showModal.value = true;
  searchQuery.value = '';
  try {
    await loadAgents();
  } catch {
    toast.error('加载智能体列表失败');
  }
}

defineExpose({
  openModal,
});
</script>