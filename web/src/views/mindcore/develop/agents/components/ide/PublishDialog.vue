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
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import {
  AGENT_CONNECTOR_API,
  AGENT_CONNECTOR_SDK,
  type PublishConnector,
} from '@/api/mindcore/v1/agent';
import { ListDraftBotPublishConnectors } from '@/api/mindcore/v1/draftbot';

const props = defineProps<{
  open: boolean;
  agentId: string;
  loading?: boolean;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
  confirm: [connectorIds: number[]];
}>();

const connectors = ref<PublishConnector[]>([]);
const selected = ref<number[]>([AGENT_CONNECTOR_API, AGENT_CONNECTOR_SDK]);
const loadingList = ref(false);

const connectorOptions = [
  { id: AGENT_CONNECTOR_API, label: 'API (1024)', type: 'api' },
  { id: AGENT_CONNECTOR_SDK, label: 'Web SDK (999)', type: 'sdk' },
];

function toggle(id: number, checked: boolean) {
  if (checked) {
    if (!selected.value.includes(id)) selected.value = [...selected.value, id];
  } else {
    selected.value = selected.value.filter((x) => x !== id);
  }
}

async function loadConnectors() {
  if (!props.agentId) return;
  loadingList.value = true;
  try {
    const res = await ListDraftBotPublishConnectors(props.agentId);
    connectors.value = res?.connector_list || [];
  } finally {
    loadingList.value = false;
  }
}

function handleConfirm() {
  if (selected.value.length === 0) return;
  emit('confirm', [...selected.value]);
}

watch(
  () => props.open,
  (open) => {
    if (open) {
      selected.value = [AGENT_CONNECTOR_API, AGENT_CONNECTOR_SDK];
      loadConnectors();
    }
  },
);
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="max-w-md">
      <DialogHeader>
        <DialogTitle>发布智能体</DialogTitle>
        <DialogDescription>选择要发布的渠道，将当前草稿配置发布为线上版本。</DialogDescription>
      </DialogHeader>

      <div class="space-y-3 py-2">
        <div
          v-for="opt in connectorOptions"
          :key="opt.id"
          class="flex items-center gap-3 rounded-md border border-gray-100 px-3 py-2"
        >
          <Checkbox
            :id="`conn-${opt.id}`"
            :checked="selected.includes(opt.id)"
            @update:checked="(v: boolean) => toggle(opt.id, v)"
          />
          <Label :for="`conn-${opt.id}`" class="flex-1 cursor-pointer text-sm font-normal">
            {{ opt.label }}
            <span
              v-if="connectors.find((c) => c.connector_type === opt.type)?.is_published"
              class="ml-2 text-xs text-green-600"
            >
              已发布
            </span>
          </Label>
        </div>
        <p v-if="loadingList" class="text-xs text-gray-400">加载渠道状态...</p>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="emit('update:open', false)">取消</Button>
        <Button :disabled="loading || selected.length === 0" @click="handleConfirm">
          {{ loading ? '发布中...' : '确认发布' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
