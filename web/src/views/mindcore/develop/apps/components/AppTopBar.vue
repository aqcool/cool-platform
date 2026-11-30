<script setup lang="ts">
import { ref, watch, computed } from 'vue';
import { ArrowLeft, Send, ChevronDown, MoreHorizontal, Copy, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { ListAppReleases } from '@/api/mindcore/v1/app';

const props = defineProps<{
  appId: string;
  name: string;
  status: number;
  saving: boolean;
  publishing: boolean;
  publishedVersion: number;
  canDelete?: boolean;
}>();

const emit = defineEmits<{
  back: [];
  save: [];
  publish: [];
  copy: [];
  delete: [];
}>();

const statusMap: Record<number, { label: string; class: string }> = {
  1: { label: '草稿', class: 'bg-gray-100 text-gray-600' },
  2: { label: '已发布', class: 'bg-green-100 text-green-700' },
  3: { label: '已下线', class: 'bg-yellow-100 text-yellow-700' },
};

interface ReleaseRecord {
  id: string;
  version_number: string;
  description: string;
  published_at: string;
}

const releases = ref<ReleaseRecord[]>([]);
const versionOpen = ref(false);
const moreOpen = ref(false);

async function loadReleases() {
  if (!props.appId) return;
  try {
    const res = await ListAppReleases(props.appId, { page_size: 20 });
    releases.value = (res?.items || []).map((r: any) => ({
      id: String(r.id),
      version_number: r.version || r.version_number || 'v0.0.1',
      description: r.change_log || r.description || '',
      published_at: r.published_at || '',
    }));
  } catch { /* ignore */ }
}

watch(versionOpen, (v) => { if (v) loadReleases(); });

const latestVersion = ref('v0.0.1');
watch(() => props.appId, () => { if (props.appId) loadReleases(); }, { immediate: true });
watch(releases, (v) => { if (v.length > 0) latestVersion.value = v[0].version_number; });
</script>

<template>
  <div class="flex h-14 shrink-0 items-center justify-between border-b bg-white px-4">
    <div class="flex items-center gap-3">
      <Button variant="ghost" size="icon" class="size-8" @click="emit('back')">
        <ArrowLeft class="size-4" />
      </Button>
      <span class="text-sm font-semibold text-gray-900">{{ name || '新应用' }}</span>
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
        <PopoverContent class="w-65! p-0" align="start">
          <div class="max-h-75 overflow-y-auto">
            <div v-if="releases.length === 0" class="px-3 py-4 text-center text-xs text-gray-400">
              暂无发布记录
            </div>
            <div
              v-for="r in releases"
              :key="r.id"
              class="flex items-center justify-between border-b border-gray-50 px-3 py-2 last:border-0 hover:bg-gray-50"
            >
              <div>
                <div class="text-xs font-medium text-gray-700">{{ r.version_number }}</div>
                <div class="text-xs text-gray-400">{{ r.description || '无变更说明' }}</div>
              </div>
              <div class="text-xs text-gray-300">{{ r.published_at.slice(0, 10) }}</div>
            </div>
          </div>
        </PopoverContent>
      </Popover>
    </div>

    <div class="flex items-center gap-2">
      <LoadingButton size="sm" variant="outline" :loading="publishing" @click="emit('publish')">
        <Send class="mr-1.5 size-3.5" />
        发布
      </LoadingButton>
      <LoadingButton size="sm" :loading="saving" @click="emit('save')">
        保存
      </LoadingButton>

      <!-- More Actions Dropdown -->
      <Popover v-model:open="moreOpen">
        <PopoverTrigger as-child>
          <Button variant="ghost" size="icon" class="size-8">
            <MoreHorizontal class="size-4" />
          </Button>
        </PopoverTrigger>
        <PopoverContent class="w-47.5 p-1" align="end">
          <div
            class="flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-gray-600 hover:bg-gray-50"
            @click="emit('copy'); moreOpen = false"
          >
            <Copy class="size-3.5" />
            复制应用
          </div>
          <div
            v-if="canDelete !== false"
            class="flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-red-600 hover:bg-red-50"
            @click="emit('delete'); moreOpen = false"
          >
            <Trash2 class="size-3.5" />
            删除应用
          </div>
        </PopoverContent>
      </Popover>
    </div>
  </div>
</template>