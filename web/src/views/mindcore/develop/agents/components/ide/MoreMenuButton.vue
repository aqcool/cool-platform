<script setup lang="ts">
import { ref } from 'vue';
import { MoreHorizontal, Copy, Trash2, Share2, Download } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { toast } from 'vue-sonner';

defineProps<{
  class?: string;
}>();

const emit = defineEmits<{
  copy: [];
  delete: [];
  share: [];
  export: [];
}>();

const open = ref(false);

function handleCopy() {
  emit('copy');
  open.value = false;
}

function handleDelete() {
  emit('delete');
  open.value = false;
}

function handleShare() {
  emit('share');
  open.value = false;
}

function handleExport() {
  emit('export');
  open.value = false;
}
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        variant="ghost"
        size="icon"
        :class="[
          'size-8 rounded-lg border border-gray-200/90 bg-white shadow-none hover:bg-gray-50/90',
          $props.class,
        ]"
      >
        <MoreHorizontal class="size-4" />
      </Button>
    </PopoverTrigger>
    <PopoverContent class="w-48 p-1" align="end">
      <div
        class="flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-gray-600 hover:bg-gray-50"
        @click="handleCopy"
      >
        <Copy class="size-3.5" />
        复制智能体
      </div>
      <div
        class="flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-gray-600 hover:bg-gray-50"
        @click="handleShare"
      >
        <Share2 class="size-3.5" />
        分享
      </div>
      <div
        class="flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-gray-600 hover:bg-gray-50"
        @click="handleExport"
      >
        <Download class="size-3.5" />
        导出
      </div>
      <div
        class="flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-red-600 hover:bg-red-50"
        @click="handleDelete"
      >
        <Trash2 class="size-3.5" />
        删除智能体
      </div>
    </PopoverContent>
  </Popover>
</template>