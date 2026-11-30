<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { ChevronDown, ChevronLeft, History, Layers, SquarePen } from 'lucide-vue-next';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import AgentModeSelectPopover from './AgentModeSelectPopover.vue';
import AgentVersionPanel from './AgentVersionPanel.vue';
import AvatarUpload from './AvatarUpload.vue';
import type { AgentIDEMode } from './agentMode';
import { getModeOption } from './agentMode';
import { cozeAgentTheme as t } from './cozeAgentTheme';

/**
 * Coze DOM: div.header--* .coz-bg-primary
 * h=56px, bg=#eef2f8
 */
const props = defineProps<{
  name: string;
  avatarUri?: string;
  agentMode: AgentIDEMode;
  saving?: boolean;
  publishing?: boolean;
  autoSaveLabel?: string;
  agentId?: string;
}>();

const emit = defineEmits<{
  back: [];
  publish: [];
  edit: [{ name: string; avatarUri: string }];
  'update:agentMode': [value: AgentIDEMode];
  modeSelect: [value: AgentIDEMode];
  versionRolledBack: [];
}>();

const modeOpen = ref(false);
const currentMode = computed(() => getModeOption(props.agentMode));

const editOpen = ref(false);
const editForm = ref({ name: '', avatarUri: '' });

watch(
  () => [props.name, props.avatarUri],
  () => {
    editForm.value = { name: props.name, avatarUri: props.avatarUri || '' };
  },
  { immediate: true },
);

function saveEdit() {
  emit('edit', { name: editForm.value.name.trim(), avatarUri: editForm.value.avatarUri });
  editOpen.value = false;
}

function onModeSelect(mode: AgentIDEMode) {
  emit('update:agentMode', mode);
  emit('modeSelect', mode);
  modeOpen.value = false;
}

const squareIconBtn =
  'inline-flex size-8 shrink-0 items-center justify-center rounded-lg border bg-white text-[#4e5969] transition-colors hover:bg-[#f7f8fa]';
</script>

<template>
  <header
    class="coz-bg-primary header--coze-agent flex h-14 shrink-0 items-center justify-between px-4"
    :style="{
      backgroundColor: t.headerBg,
      borderBottom: `1px solid ${t.headerBorder}`,
    }"
  >
    <!-- 左区 -->
    <div class="flex min-w-0 items-center gap-2">
      <button
        type="button"
        class="flex size-8 shrink-0 items-center justify-center rounded-md text-[#4e5969] transition-colors hover:bg-white/70"
        aria-label="返回"
        @click="emit('back')"
      >
        <ChevronLeft class="size-[18px] stroke-[2px]" />
      </button>

      <!-- Bot 图标：蓝紫渐变 + 白图层 -->
      <div
        class="flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-lg"
        :style="{
          background: `linear-gradient(135deg, ${t.logoGradientFrom} 0%, ${t.logoGradientTo} 100%)`,
        }"
      >
        <img
          v-if="avatarUri"
          :src="avatarUri"
          alt=""
          class="size-full object-cover"
        />
        <Layers v-else class="size-[18px] text-white" stroke-width="2" />
      </div>

      <h1
        class="max-w-[160px] shrink-0 truncate text-[15px] font-semibold leading-none"
        :style="{ color: t.textPrimary }"
      >
        {{ name || '未命名' }}
      </h1>

      <Popover v-model:open="editOpen">
        <PopoverTrigger as-child>
          <button
            type="button"
            :class="squareIconBtn"
            :style="{ borderColor: t.iconBorder }"
            aria-label="编辑"
          >
            <SquarePen class="size-3.5" stroke-width="2" />
          </button>
        </PopoverTrigger>
        <PopoverContent class="w-80" align="start">
          <div class="flex flex-col gap-3">
            <div class="flex flex-col gap-1.5">
              <Label class="text-xs text-muted-foreground">头像</Label>
              <AvatarUpload v-model="editForm.avatarUri" />
            </div>
            <div class="flex flex-col gap-1.5">
              <Label class="text-xs text-muted-foreground">名称</Label>
              <Input v-model="editForm.name" placeholder="智能体名称" class="h-9" />
            </div>
            <div class="flex gap-2">
              <button
                type="button"
                class="h-8 flex-1 rounded-md text-sm text-white"
                :style="{ backgroundColor: t.publishBg }"
                @click="saveEdit"
              >
                确定
              </button>
              <button
                type="button"
                class="h-8 flex-1 rounded-md border text-sm"
                :style="{ borderColor: t.iconBorder }"
                @click="editOpen = false"
              >
                取消
              </button>
            </div>
          </div>
        </PopoverContent>
      </Popover>

      <!-- Coze mode-change-popover -->
      <Popover v-model:open="modeOpen">
        <PopoverTrigger as-child>
          <button
            type="button"
            class="flex h-8 max-w-[min(300px,38vw)] items-center gap-1.5 rounded-lg border bg-white px-2.5 text-[13px] leading-none transition-colors hover:bg-[#f7f8fa]"
            :style="{ borderColor: t.iconBorder, color: t.textPrimary }"
          >
            <component
              :is="currentMode.icon"
              class="size-3.5 shrink-0 text-[#86909c]"
              stroke-width="2"
            />
            <span class="truncate">{{ currentMode.label }}</span>
            <ChevronDown class="size-3.5 shrink-0 text-[#c9cdd4]" stroke-width="2" />
          </button>
        </PopoverTrigger>
        <PopoverContent align="start" class="border-[#e5e6eb] p-3 shadow-lg" :side-offset="6">
          <AgentModeSelectPopover
            :model-value="agentMode"
            @select="onModeSelect"
          />
        </PopoverContent>
      </Popover>
    </div>

    <!-- 右区：仅 自动保存 + 历史 + 发布（与 Coze 一致） -->
    <div class="flex shrink-0 items-center gap-2.5">
      <span
        v-if="autoSaveLabel"
        class="whitespace-nowrap text-xs leading-none"
        :style="{ color: t.textSecondary }"
      >
        {{ autoSaveLabel }}
      </span>

      <AgentVersionPanel
        v-if="agentId"
        :agent-id="agentId"
        trigger-variant="icon"
        @rolled-back="emit('versionRolledBack')"
      />
      <button
        v-else
        type="button"
        :class="squareIconBtn"
        :style="{ borderColor: t.iconBorder }"
        disabled
        aria-label="版本历史"
      >
        <History class="size-4" stroke-width="2" />
      </button>

      <button
        type="button"
        class="h-8 rounded-lg bg-[#5a5cf5] px-4 text-[13px] font-medium leading-none text-white transition-colors hover:bg-[#4f52e8] disabled:opacity-50"
        :disabled="publishing || saving"
        @click="emit('publish')"
      >
        {{ publishing ? '发布中…' : '发布' }}
      </button>
    </div>
  </header>
</template>
