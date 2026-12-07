<script setup lang="ts">
import { Paperclip } from "lucide-vue-next";
import {
  PromptInputActionMenu,
  PromptInputActionMenuContent,
  PromptInputActionMenuTrigger,
  usePromptInput,
} from "@/components/ai-elements/prompt-input";
import {
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
} from "@cool/ui/components/ui/dropdown-menu";

defineProps<{
  disabled?: boolean;
}>();

const { openFileDialog } = usePromptInput();
</script>

<template>
  <PromptInputActionMenu>
    <PromptInputActionMenuTrigger
      :disabled="disabled"
      class="size-9 rounded-full bg-muted"
      aria-label="添加"
      title="添加"
    />
    <PromptInputActionMenuContent
      side="top"
      align="start"
      :side-offset="12"
      class="w-72 rounded-2xl p-2 shadow-lg"
    >
      <DropdownMenuLabel class="px-3 pb-1 pt-2 text-xs text-muted-foreground">
        添加
      </DropdownMenuLabel>
      <DropdownMenuGroup>
        <DropdownMenuItem class="min-h-12 rounded-xl px-3 py-2" @select.prevent="openFileDialog">
          <Paperclip data-icon="inline-start" />
          <span class="flex min-w-0 flex-col gap-0.5">
            <span class="font-medium">文件</span>
            <span class="truncate text-xs text-muted-foreground">文档、表格、图片或演示文稿</span>
          </span>
        </DropdownMenuItem>
      </DropdownMenuGroup>
    </PromptInputActionMenuContent>
  </PromptInputActionMenu>
</template>
