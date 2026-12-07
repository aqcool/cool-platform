<script setup lang="ts">
import { ref } from "vue";
import { MessageSquare, MoreHorizontal, Plus, Trash2 } from "lucide-vue-next";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cool/ui/components/ui/alert-dialog";
import { Button } from "@cool/ui/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@cool/ui/components/ui/dropdown-menu";
import { ScrollArea } from "@cool/ui/components/ui/scroll-area";
import { Spinner } from "@cool/ui/components/ui/spinner";

export type AgentSessionItem = {
  id: string;
  title: string;
  updatedAt: string;
};

const props = defineProps<{
  items: AgentSessionItem[];
  activeId: string;
  loading?: boolean;
  disabled?: boolean;
  mobile?: boolean;
}>();

const emit = defineEmits<{
  newSession: [];
  selectSession: [sessionId: string];
  deleteSession: [sessionId: string];
}>();

const deleteDialogOpen = ref(false);
const pendingDelete = ref<AgentSessionItem | null>(null);

function requestDelete(item: AgentSessionItem) {
  if (props.disabled) return;
  pendingDelete.value = item;
  deleteDialogOpen.value = true;
}

function confirmDelete() {
  if (pendingDelete.value) emit("deleteSession", pendingDelete.value.id);
  pendingDelete.value = null;
}

function sessionTime(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const now = new Date();
  if (date.toDateString() === now.toDateString()) {
    return new Intl.DateTimeFormat("zh-CN", {
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
    }).format(date);
  }
  if (date.getFullYear() === now.getFullYear()) {
    return new Intl.DateTimeFormat("zh-CN", { month: "numeric", day: "numeric" }).format(date);
  }
  return new Intl.DateTimeFormat("zh-CN", {
    year: "numeric",
    month: "numeric",
    day: "numeric",
  }).format(date);
}
</script>

<template>
  <aside
    :class="[
      'min-h-0 w-60 shrink-0 flex-col bg-muted/20',
      mobile ? 'flex h-full w-full' : 'hidden md:flex',
    ]"
  >
    <div class="px-2.5 pb-2 pt-2.5">
      <Button
        variant="ghost"
        class="h-9 w-full justify-start rounded-xl bg-background/80 shadow-xs ring-1 ring-border/40 hover:bg-background"
        :disabled="disabled"
        @click="$emit('newSession')"
      >
        <Plus data-icon="inline-start" />
        新会话
      </Button>
    </div>

    <ScrollArea class="min-h-0 flex-1 px-2 pb-2">
      <div v-if="loading" class="flex h-24 items-center justify-center">
        <Spinner class="size-4 text-muted-foreground" />
      </div>
      <div v-else-if="items.length" class="flex flex-col gap-0.5">
        <div
          v-for="item in items"
          :key="item.id"
          class="group flex items-center rounded-xl transition-colors hover:bg-background/65"
          :class="
            item.id === activeId
              ? 'bg-background text-foreground shadow-xs ring-1 ring-border/35'
              : ''
          "
        >
          <button
            type="button"
            class="flex min-w-0 flex-1 items-center gap-2 px-2.5 py-2 text-left disabled:pointer-events-none disabled:opacity-50"
            :aria-current="item.id === activeId ? 'page' : undefined"
            :disabled="disabled"
            @click="$emit('selectSession', item.id)"
          >
            <MessageSquare class="size-3.5 shrink-0 text-muted-foreground" />
            <span class="flex min-w-0 flex-1 items-center gap-2">
              <span class="min-w-0 flex-1 truncate text-sm font-medium">{{ item.title }}</span>
              <span class="shrink-0 text-[11px] text-muted-foreground">
                {{ sessionTime(item.updatedAt) }}
              </span>
            </span>
          </button>
          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button
                variant="ghost"
                size="icon-sm"
                class="mr-1 shrink-0 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 data-[state=open]:opacity-100"
                :disabled="disabled"
                aria-label="会话操作"
              >
                <MoreHorizontal />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuGroup>
                <DropdownMenuItem variant="destructive" @select="requestDelete(item)">
                  <Trash2 />
                  删除会话
                </DropdownMenuItem>
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
      <p v-else class="px-3 py-8 text-center text-xs text-muted-foreground">暂无会话</p>
    </ScrollArea>

    <AlertDialog v-model:open="deleteDialogOpen">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除会话？</AlertDialogTitle>
          <AlertDialogDescription>
            “{{ pendingDelete?.title || "该会话" }}”的消息记录将被删除。
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>取消</AlertDialogCancel>
          <AlertDialogAction
            class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            @click="confirmDelete"
          >
            删除
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </aside>
</template>
