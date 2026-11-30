<script setup lang="ts">
import { ref, watch } from 'vue';
import { History, RotateCcw } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { toast } from 'vue-sonner';
import { RollbackAgentVersion, type AgentVersion } from '@/api/mindcore/v1/agent';
import { ListDraftBotHistory } from '@/api/mindcore/v1/draftbot';

const props = defineProps<{
  agentId: string;
  triggerVariant?: 'default' | 'icon';
}>();

const emit = defineEmits<{
  rolledBack: [];
}>();

const open = ref(false);
const loading = ref(false);
const versions = ref<AgentVersion[]>([]);

async function load() {
  if (!props.agentId) return;
  loading.value = true;
  try {
    const res = await ListDraftBotHistory(props.agentId);
    versions.value = (res?.history_list || []).sort(
      (a, b) => (b.version_number || 0) - (a.version_number || 0),
    );
  } catch (e: any) {
    toast.error(e?.message || '加载版本失败');
  } finally {
    loading.value = false;
  }
}

async function rollback(ver: AgentVersion) {
  if (ver.status !== 2) {
    toast.error('只能回滚到已发布版本');
    return;
  }
  if (!confirm(`将草稿恢复为版本 ${ver.version_name || ver.version_number}？`)) return;
  try {
    await RollbackAgentVersion(props.agentId, ver.id);
    toast.success('已回滚到该版本配置');
    open.value = false;
    emit('rolledBack');
  } catch (e: any) {
    toast.error(e?.message || '回滚失败');
  }
}

watch(open, (v) => {
  if (v) load();
});
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        v-if="triggerVariant === 'icon'"
        variant="ghost"
        size="icon"
        class="size-8 rounded-lg border border-[#e5e6eb] bg-white text-[#4e5969] shadow-none hover:bg-[#f7f8fa]"
      >
        <History class="size-4" />
      </Button>
      <Button v-else variant="outline" size="sm" class="h-8 gap-1 text-xs">
        <History class="size-3.5" />
        版本
      </Button>
    </PopoverTrigger>
    <PopoverContent class="w-80 p-0" align="end">
      <div class="border-b px-3 py-2 text-xs font-medium text-gray-700">发布版本</div>
      <div v-if="loading" class="p-4 text-center text-xs text-gray-400">加载中…</div>
      <div v-else-if="versions.length === 0" class="p-4 text-center text-xs text-gray-400">
        暂无版本
      </div>
      <ul v-else class="max-h-64 overflow-y-auto py-1">
        <li
          v-for="ver in versions"
          :key="ver.id"
          class="flex items-center justify-between gap-2 px-3 py-2 hover:bg-gray-50"
        >
          <div class="min-w-0 flex-1">
            <div class="truncate text-xs font-medium text-gray-800">
              {{ ver.version_name || `v${ver.version_number}` }}
              <span
                v-if="ver.status === 2"
                class="ml-1 rounded bg-green-100 px-1 py-0.5 text-[10px] text-green-700"
              >已发布</span>
            </div>
            <div v-if="ver.change_log" class="truncate text-[10px] text-gray-400">
              {{ ver.change_log }}
            </div>
          </div>
          <Button
            v-if="ver.status === 2"
            variant="ghost"
            size="icon"
            class="size-7 shrink-0"
            title="回滚到此版本"
            @click="rollback(ver)"
          >
            <RotateCcw class="size-3.5" />
          </Button>
        </li>
      </ul>
    </PopoverContent>
  </Popover>
</template>
