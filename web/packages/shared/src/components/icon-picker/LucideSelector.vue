<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { ChevronLeft, ChevronRight, Smile } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@cool/ui/components/ui/popover';
import { ScrollArea } from '@cool/ui/components/ui/scroll-area';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@cool/ui/components/ui/tooltip';
import { getLucideIconComponent, lucideIconNames } from '../../utils/icons';

const props = withDefaults(
  defineProps<{
    modelValue?: string;
  }>(),
  { modelValue: '' },
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const formValue = computed({
  get: () => props.modelValue,
  set: (value: string) => emit('update:modelValue', value),
});

const isOpen = ref(false);
const searchText = ref('');
const currentPage = ref(1);
const pageSize = 48;

const allIcons = lucideIconNames;

watch(searchText, () => {
  currentPage.value = 1;
});

const filteredIcons = computed(() => {
  if (!searchText.value) return allIcons;
  const search = searchText.value.toLowerCase();
  return allIcons.filter((name) => name.toLowerCase().includes(search));
});

const totalPages = computed(() => Math.max(1, Math.ceil(filteredIcons.value.length / pageSize)));

const displayedIcons = computed(() => {
  const start = (currentPage.value - 1) * pageSize;
  return filteredIcons.value.slice(start, start + pageSize);
});

function getIconComponent(name: string) {
  return getLucideIconComponent(name);
}

function onIconClick(iconName: string) {
  formValue.value = iconName;
  isOpen.value = false;
}

function onPageChange(page: number) {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page;
  }
}
</script>

<template>
  <div class="relative inline-block">
    <Popover v-model:open="isOpen">
      <PopoverTrigger as-child>
        <Button variant="outline" class="h-9 w-10 p-0">
          <component
            :is="formValue ? getIconComponent(formValue) : Smile"
            class="h-4 w-4"
          />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-[420px] p-0" align="start">
        <div class="border-b p-3">
          <Input
            v-model="searchText"
            placeholder="搜索图标..."
            class="w-full"
          />
        </div>

        <div class="p-3">
          <ScrollArea class="h-[280px]">
            <div class="grid grid-cols-8 gap-1 pr-3">
              <TooltipProvider v-for="iconName in displayedIcons" :key="iconName">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="h-10 w-10"
                      :class="{ 'bg-accent': formValue === iconName }"
                      @click="onIconClick(iconName)"
                    >
                      <component
                        :is="getIconComponent(iconName)"
                        class="h-4 w-4"
                      />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>
                    <p>{{ iconName }}</p>
                  </TooltipContent>
                </Tooltip>
              </TooltipProvider>
            </div>
          </ScrollArea>

          <div class="mt-3 flex items-center justify-between border-t pt-3">
            <span class="text-xs text-muted-foreground">
              共 {{ filteredIcons.length }} 个图标
            </span>
            <div class="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                :disabled="currentPage === 1"
                @click="onPageChange(currentPage - 1)"
              >
                <ChevronLeft class="h-4 w-4" />
              </Button>
              <span class="min-w-[60px] text-center text-sm">
                {{ currentPage }} / {{ totalPages }}
              </span>
              <Button
                variant="outline"
                size="sm"
                :disabled="currentPage === totalPages"
                @click="onPageChange(currentPage + 1)"
              >
                <ChevronRight class="h-4 w-4" />
              </Button>
            </div>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  </div>
</template>
