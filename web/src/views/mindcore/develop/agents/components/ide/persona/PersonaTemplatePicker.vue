<script setup lang="ts">
import { ref, watch } from 'vue';
import { ListPrompts, type Prompt } from '@/api/mindcore/v1/prompt';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { DEFAULT_PERSONA_TEMPLATE } from './personaDefaultTemplate';
import { cozeAgentTheme as t } from '../cozeAgentTheme';

const open = defineModel<boolean>('open', { default: false });

const emit = defineEmits<{
  select: [promptText: string];
}>();

const loading = ref(false);
const prompts = ref<Prompt[]>([]);

const builtInTemplates = [
  {
    id: 'default-persona',
    name: '人物角色设定',
    description: 'Coze 默认结构化人设模板',
    prompt_text: DEFAULT_PERSONA_TEMPLATE,
  },
];

async function loadPrompts() {
  loading.value = true;
  try {
    const res = await ListPrompts({ page: 1, page_size: 50 });
    prompts.value = res?.items ?? [];
  } catch {
    prompts.value = [];
  } finally {
    loading.value = false;
  }
}

function pick(text: string) {
  emit('select', text);
  open.value = false;
}

watch(open, (v) => {
  if (v) void loadPrompts();
});
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[80vh] max-w-lg overflow-hidden p-0">
      <DialogHeader class="border-b px-5 py-4">
        <DialogTitle class="text-base">提示词库</DialogTitle>
      </DialogHeader>
      <div class="max-h-[60vh] overflow-y-auto p-3">
        <div v-if="loading" class="py-8 text-center text-sm text-muted-foreground">
          加载中…
        </div>
        <ul v-else class="flex flex-col gap-2">
          <li v-for="item in builtInTemplates" :key="item.id">
            <button
              type="button"
              class="flex w-full flex-col gap-1 rounded-lg border p-3 text-left transition-colors hover:bg-[#f7f8fa]"
              :style="{ borderColor: t.iconBorder }"
              @click="pick(item.prompt_text)"
            >
              <span class="text-sm font-medium" :style="{ color: t.textPrimary }">
                {{ item.name }}
              </span>
              <span class="text-xs" :style="{ color: t.textSecondary }">
                {{ item.description }}
              </span>
            </button>
          </li>
          <li v-for="item in prompts" :key="item.id">
            <button
              type="button"
              class="flex w-full flex-col gap-1 rounded-lg border p-3 text-left transition-colors hover:bg-[#f7f8fa]"
              :style="{ borderColor: t.iconBorder }"
              @click="pick(item.prompt_text)"
            >
              <span class="text-sm font-medium" :style="{ color: t.textPrimary }">
                {{ item.name }}
              </span>
              <span v-if="item.description" class="text-xs" :style="{ color: t.textSecondary }">
                {{ item.description }}
              </span>
            </button>
          </li>
          <li
            v-if="!loading && !prompts.length"
            class="py-4 text-center text-xs text-muted-foreground"
          >
            暂无团队提示词，可使用上方内置模板
          </li>
        </ul>
      </div>
    </DialogContent>
  </Dialog>
</template>
