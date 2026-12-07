<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { FileText, LoaderCircle } from 'lucide-vue-next';
import { ListPromptTemplates, type PromptTemplate } from '@cool/api/mindcore/v1/prompt-template';
import { Button } from '@cool/ui/components/ui/button';
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@cool/ui/components/ui/command';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const emit = defineEmits<{
  select: [template: PromptTemplate];
}>();

const open = ref(false);
const loadError = ref(false);

const {
  loading,
  data: templateResponse,
  send: loadPromptTemplates,
} = useMindcoreRequest(
  () =>
    ListPromptTemplates({
      page_size: 100,
      filter: 'status = 1',
      order_by: 'created_at desc',
    }),
  { initialData: { items: [], total: 0 } }
);

const templates = computed(() =>
  (templateResponse.value?.items ?? []).filter(
    (item) =>
      item.status === 1 ||
      item.status === '1' ||
      item.status === 'ACTIVE' ||
      item.status === 'active'
  )
);

async function load() {
  loadError.value = false;
  try {
    await loadPromptTemplates();
  } catch {
    loadError.value = true;
  }
}

function selectTemplate(template: PromptTemplate) {
  emit('select', template);
  open.value = false;
}

watch(open, (visible) => {
  if (visible) void load();
});
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="h-7 rounded-lg px-2 text-xs font-medium text-muted-foreground hover:bg-surface-hover hover:text-foreground"
      >
        <FileText data-icon="inline-start" />
        选择提示词
      </Button>
    </PopoverTrigger>

    <PopoverContent
      align="end"
      class="w-80 rounded-2xl border border-[var(--hairline)] bg-popover p-0 shadow-[var(--popover-shadow)]"
    >
      <Command>
        <CommandInput placeholder="搜索提示词..." />
        <CommandList class="max-h-72">
          <div
            v-if="loading || loadError || templates.length === 0"
            class="flex min-h-24 items-center justify-center px-4 text-sm text-muted-foreground"
          >
            <LoaderCircle v-if="loading" class="mr-2 size-4 animate-spin" />
            {{ loading ? '加载中...' : loadError ? '提示词加载失败' : '暂无可用提示词' }}
          </div>

          <CommandEmpty v-else>没有匹配的提示词</CommandEmpty>

          <CommandGroup v-if="templates.length > 0">
            <CommandItem
              v-for="template in templates"
              :key="template.id"
              :value="`${template.name} ${template.content}`"
              class="items-start py-2"
              @select="selectTemplate(template)"
            >
              <FileText class="mt-0.5 size-4" />
              <span class="min-w-0 flex-1">
                <span class="block truncate font-medium">{{ template.name }}</span>
                <span class="block truncate text-xs text-muted-foreground">
                  {{ template.content }}
                </span>
              </span>
            </CommandItem>
          </CommandGroup>
        </CommandList>
      </Command>
    </PopoverContent>
  </Popover>
</template>
