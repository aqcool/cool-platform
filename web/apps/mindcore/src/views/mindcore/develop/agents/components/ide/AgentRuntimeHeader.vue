<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Bot, ChevronDown, ChevronRight, LoaderCircle, Send, SquarePen } from "lucide-vue-next";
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
  <header class="flex shrink-0 flex-col gap-2">
    <nav class="flex items-center gap-1.5 text-xs text-muted-foreground" aria-label="面包屑">
      <button type="button" class="transition-colors hover:text-foreground" @click="emit('back')">
        项目管理
      </button>
      <ChevronRight class="size-3.5 shrink-0 opacity-60" />
      <span class="truncate text-foreground">{{ name || "智能体详情" }}</span>
    </nav>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-3">
        <div
          class="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-accent-soft text-pill-active-icon"
        >
          <img v-if="avatarUri" :src="avatarUri" alt="" class="size-full object-cover" />
          <Bot v-else class="size-5" stroke-width="1.8" />
        </div>

        <div class="flex min-w-0 flex-wrap items-center gap-2">
          <h1 class="max-w-60 truncate text-xl font-semibold tracking-tight text-foreground">
            {{ name || "未命名 Agent" }}
          </h1>

          <Popover v-model:open="editOpen">
            <PopoverTrigger as-child>
              <Button
                variant="ghost"
                size="icon-sm"
                class="size-7 shrink-0 rounded-lg text-muted-foreground hover:bg-surface hover:text-foreground"
                aria-label="编辑名称与头像"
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
                class="h-8 gap-1.5 rounded-xl border-0 bg-surface px-2.5 text-xs font-medium text-foreground shadow-[var(--mc-elev-pill)] hover:bg-surface-hover"
              >
                <component
                  :is="currentMode.icon"
                  class="size-3.5 shrink-0 text-muted-foreground"
                  stroke-width="2"
                />
                <span class="truncate">{{ currentMode.label }}</span>
                <ChevronDown class="size-3.5 shrink-0 text-muted-foreground" stroke-width="2" />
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

          <Badge
            v-if="published"
            variant="outline"
            class="h-6 border-emerald-200 bg-emerald-50 px-2 text-[11px] font-normal text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300"
          >
            已发布
          </Badge>
          <Badge v-if="isDefault" variant="secondary" class="h-6 px-2 text-[11px] font-normal">
            默认
          </Badge>
        </div>
      </div>

      <div class="flex shrink-0 items-center gap-3">
        <span
          v-if="autoSaveLabel"
          class="hidden whitespace-nowrap text-xs text-muted-foreground tabular-nums sm:inline"
        >
          {{ autoSaveLabel }}
        </span>
        <Button
          size="sm"
          :variant="published ? 'outline' : 'default'"
          :class="[
            'h-9 rounded-xl px-4 text-xs font-medium',
            published
              ? 'border-0 bg-surface shadow-[var(--mc-elev-pill)] hover:bg-surface-hover'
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
    </div>
  </header>
</template>
