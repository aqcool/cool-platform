<script setup lang="ts">
import { ref, watch } from 'vue';
import { ArrowLeft, Play, Send, ChevronDown, Info } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { ListAgentVersions } from '@/api/mindcore/v1/agent';

const props = defineProps<{
  agentId: string;
  name: string;
  status: number;
  saving: boolean;
  publishing: boolean;
}>();

const emit = defineEmits<{
  back: [];
  save: [];
  publish: [];
  run: [];
}>();

const statusMap: Record<number, { label: string; class: string }> = {
  1: { label: '草稿', class: 'bg-gray-100 text-gray-600' },
  2: { label: '已发布', class: 'bg-green-100 text-green-700' },
  3: { label: '已下线', class: 'bg-yellow-100 text-yellow-700' },
};

interface Version {
  id: string;
  version: string;
  change_log: string;
  created_at: string;
}

const versions = ref<Version[]>([]);
const versionOpen = ref(false);
const detailOpen = ref(false);

async function loadVersions() {
  if (!props.agentId) return;
  try {
    const res = await ListAgentVersions(props.agentId, { page_size: 20 });
    versions.value = (res?.items || []).map((v) => ({
      id: String(v.id),
      version: v.version_name || `v0.0.${v.version_number || 1}`,
      change_log: v.change_log || '',
      created_at: v.created_at || '',
    }));
  } catch { /* ignore */ }
}

watch(versionOpen, (v) => { if (v) loadVersions(); });

const latestVersion = ref('v0.0.1');
watch(() => props.agentId, () => { if (props.agentId) loadVersions(); }, { immediate: true });
watch(versions, (v) => { if (v.length > 0) latestVersion.value = v[0].version; });
</script>

<template>
  <div class="flex h-14 shrink-0 items-center justify-between border-b bg-white px-4">
    <div class="flex items-center gap-3">
      <Button variant="ghost" size="icon" class="size-8" @click="emit('back')">
        <ArrowLeft class="size-4" />
      </Button>
      <span class="text-sm font-semibold text-gray-900">{{ name || '新智能体' }}</span>
      <span
        v-if="statusMap[status]"
        class="rounded-full px-2 py-0.5 text-xs font-medium"
        :class="statusMap[status].class"
      >
        {{ statusMap[status].label }}
      </span>

      <!-- Version Dropdown -->
      <Popover v-model:open="versionOpen">
        <PopoverTrigger as-child>
          <Button variant="ghost" size="sm" class="h-7 gap-1 px-2 text-xs text-gray-500">
            {{ latestVersion }}
            <ChevronDown class="size-3" />
          </Button>
        </PopoverTrigger>
        <PopoverContent class="!w-[260px] p-0" align="start">
          <div class="max-h-[300px] overflow-y-auto">
            <div v-if="versions.length === 0" class="px-3 py-4 text-center text-xs text-gray-400">
              暂无版本记录
            </div>
            <div
              v-for="v in versions"
              :key="v.id"
              class="flex items-center justify-between border-b border-gray-50 px-3 py-2 last:border-0 hover:bg-gray-50"
            >
              <div>
                <div class="text-xs font-medium text-gray-700">{{ v.version }}</div>
                <div class="text-xs text-gray-400">{{ v.change_log || '无变更说明' }}</div>
              </div>
              <div class="text-xs text-gray-300">{{ v.created_at.slice(0, 10) }}</div>
            </div>
          </div>
        </PopoverContent>
      </Popover>
    </div>

    <div class="flex items-center gap-2">
      <Button size="sm" variant="outline" @click="emit('run')">
        <Play class="mr-1.5 size-3.5" />
        运行
      </Button>
      <LoadingButton size="sm" variant="outline" :loading="publishing" @click="emit('publish')">
        <Send class="mr-1.5 size-3.5" />
        发布
      </LoadingButton>
      <LoadingButton size="sm" :loading="saving" @click="emit('save')">
        保存
      </LoadingButton>

      <!-- Detail Dropdown -->
      <Popover v-model:open="detailOpen">
        <PopoverTrigger as-child>
          <Button variant="ghost" size="sm" class="h-7 gap-1 px-2 text-xs text-gray-500">
            详情
            <ChevronDown class="size-3" />
          </Button>
        </PopoverTrigger>
        <PopoverContent class="!w-[200px] p-1" align="end">
          <div class="cursor-pointer rounded-md px-2.5 py-1.5 text-xs text-gray-600 hover:bg-gray-50">
            版本历史
          </div>
          <div class="cursor-pointer rounded-md px-2.5 py-1.5 text-xs text-gray-600 hover:bg-gray-50">
            删除智能体
          </div>
        </PopoverContent>
      </Popover>
    </div>
  </div>
</template>
