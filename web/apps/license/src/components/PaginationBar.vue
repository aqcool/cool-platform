<script setup lang="ts">
import { computed } from 'vue';
import { Button } from '@cool/ui/components/ui/button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';

const props = withDefaults(
  defineProps<{
    page: number;
    pageSize: number;
    total: number;
    pageSizeOptions?: number[];
  }>(),
  {
    pageSizeOptions: () => [12, 24, 48],
  },
);

const emit = defineEmits<{
  'update:page': [value: number];
  'update:pageSize': [value: number];
}>();

const totalPages = computed(() => Math.max(1, Math.ceil((props.total || 0) / Math.max(1, props.pageSize))));

function goTo(next: number) {
  const clamped = Math.min(totalPages.value, Math.max(1, next));
  if (clamped !== props.page) {
    emit('update:page', clamped);
  }
}

function onSizeChange(val: unknown) {
  const nextSize = Number(val);
  if (!Number.isFinite(nextSize) || nextSize <= 0 || nextSize === props.pageSize) return;
  emit('update:pageSize', nextSize);
  emit('update:page', 1);
}
</script>

<template>
  <div
    v-if="total > 0"
    class="mt-4 flex flex-wrap items-center justify-between gap-3 pt-1 text-xs text-muted-foreground"
  >
    <div class="flex items-center gap-3">
      <span class="tabular-nums">共 {{ total }} 条</span>
      <Select :model-value="String(pageSize)" @update:model-value="onSizeChange">
        <SelectTrigger class="h-7 w-[92px] rounded-lg text-xs">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-for="size in pageSizeOptions" :key="size" :value="String(size)">
            {{ size }} 条/页
          </SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div class="flex items-center gap-1.5">
      <Button
        variant="outline"
        size="sm"
        class="h-7 rounded-lg px-2.5 text-xs"
        :disabled="page <= 1"
        @click="goTo(page - 1)"
      >
        上一页
      </Button>
      <span class="min-w-12 text-center text-xs tabular-nums text-muted-foreground">
        {{ page }} / {{ totalPages }}
      </span>
      <Button
        variant="outline"
        size="sm"
        class="h-7 rounded-lg px-2.5 text-xs"
        :disabled="page >= totalPages"
        @click="goTo(page + 1)"
      >
        下一页
      </Button>
    </div>
  </div>
</template>
