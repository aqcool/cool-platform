<template>
  <Dialog :open="open" @update:open="handleOpenChange">
    <DialogContent class="sm:max-w-[600px]">
      <DialogHeader>
        <DialogTitle>发布历史</DialogTitle>
        <DialogDescription>查看插件的所有版本发布记录</DialogDescription>
      </DialogHeader>

      <div class="max-h-[480px] overflow-y-auto">
        <!-- 加载中 -->
        <div v-if="loading" class="flex items-center justify-center py-16">
          <Spinner class="h-6 w-6" />
        </div>

        <!-- 无记录 -->
        <div v-else-if="versions.length === 0" class="flex flex-col items-center justify-center py-16 text-muted-foreground">
          <ClockIcon class="mb-2 h-8 w-8" />
          <p class="text-sm">暂无发布记录</p>
          <p class="mt-1 text-xs">发布插件后，版本历史将在此显示</p>
        </div>

        <!-- 版本列表 -->
        <div v-else class="space-y-3 py-2">
          <div
            v-for="ver in versions"
            :key="ver.id"
            class="rounded-lg border border-border bg-card p-4"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <Badge variant="secondary" class="shrink-0 text-xs font-mono">
                    v{{ ver.version_number }}
                  </Badge>
                  <span class="text-xs text-muted-foreground">
                    {{ formatDate(ver.published_at || ver.created_at) }}
                  </span>
                </div>
                <p v-if="ver.change_log" class="mt-2 text-sm text-foreground leading-relaxed whitespace-pre-wrap">
                  {{ ver.change_log }}
                </p>
                <p v-else class="mt-2 text-sm text-muted-foreground/60 italic">
                  无变更日志
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <DialogFooter class="border-t border-border pt-4">
        <div class="flex w-full items-center justify-between">
          <span class="text-xs text-muted-foreground">
            共 {{ total }} 个版本
          </span>
          <Button variant="outline" @click="emit('update:open', false)">关闭</Button>
        </div>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Spinner } from '@/components/ui/spinner';
import { Clock as ClockIcon } from 'lucide-vue-next';
import {
  ListPluginVersions,
  type PluginVersion,
} from '@/api/mindcore/v1/plugin';

const props = defineProps<{
  pluginId: string;
  open: boolean;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
}>();

const loading = ref(false);
const versions = ref<PluginVersion[]>([]);
const total = ref(0);

function formatDate(dateStr: string): string {
  if (!dateStr) return '';
  const d = new Date(dateStr);
  return d.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).replace(/\//g, '-');
}

async function loadVersions() {
  if (!props.pluginId) return;

  loading.value = true;
  try {
    const res = await ListPluginVersions(props.pluginId, {
      page: 1,
      page_size: 50,
    });
    // Sort by version_number descending
    const items = res?.items || [];
    items.sort((a, b) => b.version_number - a.version_number);
    versions.value = items;
    total.value = res?.total || items.length;
  } catch (error) {
    console.error(error);
    versions.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

function handleOpenChange(open: boolean) {
  if (!open) {
    versions.value = [];
    total.value = 0;
  }
  emit('update:open', open);
}

// Load versions when dialog opens
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    loadVersions();
  }
});
</script>
