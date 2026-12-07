<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Bot, ChevronDown, ChevronLeft, LoaderCircle, Send, SquarePen } from "lucide-vue-next";
import { Input } from "@cool/ui/components/ui/input";
import { Label } from "@cool/ui/components/ui/label";
import { Button } from "@cool/ui/components/ui/button";
import { Badge } from "@cool/ui/components/ui/badge";
import { Popover, PopoverContent, PopoverTrigger } from "@cool/ui/components/ui/popover";
import AgentModeSelectPopover from "./AgentModeSelectPopover.vue";
import AvatarUpload from "./AvatarUpload.vue";
import type { AgentIDEMode } from "./agentMode";
import { getModeOption } from "./agentMode";

const props = defineProps<{
  name: string;
  avatarUri?: string;
  agentMode: AgentIDEMode;
  saving?: boolean;
  published?: boolean;
  isDefault?: boolean;
  publishing?: boolean;
  autoSaveLabel?: string;
}>();

const emit = defineEmits<{
  back: [];
  edit: [{ name: string; avatarUri: string }];
  "update:agentMode": [value: AgentIDEMode];
  modeSelect: [value: AgentIDEMode];
  publishToggle: [];
}>();

const modeOpen = ref(false);
const currentMode = computed(() => getModeOption(props.agentMode));

const editOpen = ref(false);
const editForm = ref({ name: "", avatarUri: "" });

watch(
  () => [props.name, props.avatarUri],
  () => {
    editForm.value = { name: props.name, avatarUri: props.avatarUri || "" };
  },
  { immediate: true }
);

function saveEdit() {
  emit("edit", { name: editForm.value.name.trim(), avatarUri: editForm.value.avatarUri });
  editOpen.value = false;
}

function onModeSelect(mode: AgentIDEMode) {
  emit("update:agentMode", mode);
  emit("modeSelect", mode);
  modeOpen.value = false;
}
</script>

<template>
  <header class="flex shrink-0 flex-wrap items-center justify-between gap-3 px-1">
    <div class="flex min-w-0 items-center gap-2">
      <Button
        variant="ghost"
        size="icon-sm"
        class="size-8 shrink-0 rounded-xl text-muted-foreground hover:bg-surface-hover hover:text-foreground"
        aria-label="返回"
        @click="emit('back')"
      >
        <ChevronLeft class="size-4" :stroke-width="2" />
      </Button>

      <div
        class="flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-accent-soft text-pill-active-icon"
      >
        <img v-if="avatarUri" :src="avatarUri" alt="" class="size-full object-cover" />
        <Bot v-else class="size-4" stroke-width="2" />
      </div>

      <div class="min-w-0">
        <h1 class="max-w-56 truncate text-lg font-semibold tracking-tight text-foreground">
          {{ name || "未命名 Agent" }}
        </h1>
      </div>
      <Badge v-if="isDefault" variant="secondary" class="shrink-0">默认</Badge>

      <Popover v-model:open="editOpen">
        <PopoverTrigger as-child>
          <Button
            variant="ghost"
            size="icon-sm"
            class="size-7 shrink-0 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
            aria-label="编辑"
          >
            <SquarePen class="size-3.5" :stroke-width="2" />
          </Button>
        </PopoverTrigger>
        <PopoverContent
          class="w-80 rounded-2xl border border-[var(--hairline)] bg-popover shadow-[var(--popover-shadow)]"
          align="start"
        >
          <div class="flex flex-col gap-3">
            <div class="flex flex-col gap-1.5">
              <Label class="text-xs text-muted-foreground">头像</Label>
              <AvatarUpload v-model="editForm.avatarUri" />
            </div>
            <div class="flex flex-col gap-1.5">
              <Label class="text-xs text-muted-foreground">名称</Label>
              <Input
                v-model="editForm.name"
                placeholder="智能体名称"
                class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none focus-visible:bg-surface"
              />
            </div>
            <div class="flex justify-end gap-2 pt-1">
              <Button
                variant="outline"
                size="sm"
                class="h-8 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
                @click="editOpen = false"
              >
                取消
              </Button>
              <Button size="sm" class="h-8 rounded-xl shadow-sm" @click="saveEdit">
                保存
              </Button>
            </div>
          </div>
        </PopoverContent>
      </Popover>

      <Popover v-model:open="modeOpen">
        <PopoverTrigger as-child>
          <Button
            variant="outline"
            size="sm"
            class="h-9 max-w-xs gap-1.5 rounded-xl border-[var(--hairline)] bg-surface px-3 text-xs font-medium text-foreground shadow-[var(--mc-elev-pill)] hover:bg-surface-hover"
          >
            <component
              :is="currentMode.icon"
              class="shrink-0 text-muted-foreground"
              stroke-width="2"
            />
            <span class="truncate">{{ currentMode.label }}</span>
            <ChevronDown class="shrink-0 text-muted-foreground" stroke-width="2" />
          </Button>
        </PopoverTrigger>
        <PopoverContent
          align="start"
          class="w-80 max-w-[calc(100vw-2rem)] rounded-2xl border border-[var(--hairline)] bg-popover p-2 shadow-[var(--popover-shadow)]"
          :side-offset="6"
        >
          <AgentModeSelectPopover :model-value="agentMode" @select="onModeSelect" />
        </PopoverContent>
      </Popover>
    </div>

    <div class="flex shrink-0 items-center gap-2.5">
      <span
        v-if="autoSaveLabel"
        class="whitespace-nowrap text-xs leading-none text-muted-foreground"
      >
        {{ autoSaveLabel }}
      </span>
      <Button
        size="sm"
        :variant="published ? 'outline' : 'default'"
        :class="[
          'h-9 rounded-xl px-3.5 text-xs font-medium',
          published
            ? 'border-[var(--hairline)] bg-surface shadow-[var(--mc-elev-pill)]'
            : 'shadow-sm',
        ]"
        :disabled="publishing || saving"
        @click="emit('publishToggle')"
      >
        <LoaderCircle v-if="publishing" data-icon="inline-start" class="animate-spin" />
        <Send v-else data-icon="inline-start" />
        {{ published ? "取消发布" : "发布" }}
      </Button>
    </div>
  </header>
</template>
