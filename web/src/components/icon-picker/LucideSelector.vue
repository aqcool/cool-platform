<template>
  <div class="relative inline-block">
    <Popover v-model:open="isOpen">
      <PopoverTrigger asChild>
        <Button variant="outline" class="h-9 w-10 p-0">
          <component
            :is="formValue ? getIconComponent(formValue) : Smile"
            class="w-4 h-4"
          />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-[420px] p-0" align="start">
        <div class="p-3 border-b">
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
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="h-10 w-10"
                      :class="{ 'bg-accent': formValue === iconName }"
                      @click="onIconClick(iconName)"
                    >
                      <component
                        :is="getIconComponent(iconName)"
                        class="w-4 h-4"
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

          <div class="flex items-center justify-between mt-3 pt-3 border-t">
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
                <ChevronLeft class="w-4 h-4" />
              </Button>
              <span class="text-sm min-w-[60px] text-center">
                {{ currentPage }} / {{ totalPages }}
              </span>
              <Button
                variant="outline"
                size="sm"
                :disabled="currentPage === totalPages"
                @click="onPageChange(currentPage + 1)"
              >
                <ChevronRight class="w-4 h-4" />
              </Button>
            </div>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  </div>
</template>

<script lang="ts">
import { computed, defineComponent, ref, watch } from 'vue';
import { ChevronLeft, ChevronRight, Smile } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import { getLucideIconComponent, lucideIconNames } from '@/utils/icons';

export default defineComponent({
  name: 'LucideSelector',
  components: {
    Button,
    Input,
    Popover,
    PopoverContent,
    PopoverTrigger,
    ScrollArea,
    Tooltip,
    TooltipContent,
    TooltipProvider,
    TooltipTrigger,
    ChevronLeft,
    ChevronRight,
    Smile,
  },
  props: {
    modelValue: {
      type: String,
      default: '',
    },
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    const formValue = computed({
      get() {
        return props.modelValue;
      },
      set(value) {
        emit('update:modelValue', value);
      },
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

    const totalPages = computed(() => {
      return Math.max(1, Math.ceil(filteredIcons.value.length / pageSize));
    });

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

    return {
      formValue,
      isOpen,
      searchText,
      currentPage,
      pageSize,
      totalPages,
      displayedIcons,
      filteredIcons,

      getIconComponent,
      onIconClick,
      onPageChange,
    };
  },
});
</script>
