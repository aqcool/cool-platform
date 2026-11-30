<template>
  <Dialog :open="open" @update:open="$emit('update:open', $event)">
    <DialogContent class="sm:max-w-[560px]">
      <DialogHeader>
        <DialogTitle>选择集成类型</DialogTitle>
        <DialogDescription>选择要添加的集成类型</DialogDescription>
      </DialogHeader>

      <div class="relative">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
        <Input v-model="searchKeyword" placeholder="搜索类型..." class="pl-9 mb-4" />
      </div>

      <div class="max-h-80 overflow-auto space-y-2">
        <div
          v-for="type in filteredItems"
          :key="`${type.integration_type}:${type.provider_type || type.provider_key || ''}`"
          class="flex items-center gap-3 rounded-lg border p-3 cursor-pointer hover:bg-accent transition-colors"
          @click="handleSelect(type)"
        >
          <div
            class="flex h-8 w-8 shrink-0 items-center justify-center rounded-md"
            :class="getIconBg(type.integration_type)"
          >
            <component :is="getIcon(type.integration_type)" class="h-4 w-4" :class="getIconColor(type.integration_type)" />
          </div>
          <div class="min-w-0">
            <div class="font-medium text-sm">{{ type.provider_name }}</div>
            <div v-if="type.provider_type" class="text-[11px] text-muted-foreground">{{ type.provider_type }}</div>
            <div class="text-xs text-muted-foreground truncate">{{ type.provider_description }}</div>
          </div>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { Search } from 'lucide-vue-next';
import { Input } from '@/components/ui/input';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import type { IntegrationCatalogItem } from '@/api/mindcore/v1/integration';
import { getIcon, getIconBg, getIconColor } from '../utils';

const props = defineProps<{
  open: boolean;
  items: IntegrationCatalogItem[];
}>();

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void;
  (e: 'select', item: IntegrationCatalogItem): void;
}>();

const searchKeyword = ref('');

const filteredItems = computed(() => {
  const kw = searchKeyword.value.trim().toLowerCase();
  if (!kw) return props.items;
  return props.items.filter(item =>
    `${item.integration_name} ${item.integration_description} ${item.provider_name} ${item.provider_description} ${item.provider_type}`.toLowerCase().includes(kw)
  );
});

function handleSelect(type: IntegrationCatalogItem) {
  emit('select', type);
}
</script>
