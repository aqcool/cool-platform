<template>
  <div
    class="w-64 shrink-0 border-r border-gray-100 bg-gray-50/50 flex flex-col p-5 overflow-y-auto"
  >
    <!-- Info Section -->
    <div class="mb-8">
      <div class="text-xs font-medium text-gray-400 mb-3 uppercase tracking-wider">关于</div>
      <div class="text-sm text-gray-600 leading-relaxed mb-4 break-words">
        {{ kbInfo?.description || '暂无描述信息' }}
      </div>

      <div class="flex flex-wrap gap-2.5" v-if="qaEnabled || graphEnabled || multimodalEnabled">
        <Tooltip v-if="qaEnabled">
          <TooltipTrigger as-child>
            <div
              class="flex items-center justify-center w-7 h-7 rounded-lg bg-green-50 text-green-600 border border-green-100 hover:bg-green-100 hover:border-green-200 hover:scale-105 transition-all cursor-default shadow-sm"
            >
              <MessageCircle class="w-3.5 h-3.5" />
            </div>
          </TooltipTrigger>
          <TooltipContent>问答能力已开启</TooltipContent>
        </Tooltip>

        <Tooltip v-if="graphEnabled">
          <TooltipTrigger as-child>
            <div
              class="flex items-center justify-center w-7 h-7 rounded-lg bg-orange-50 text-orange-600 border border-orange-100 hover:bg-orange-100 hover:border-orange-200 hover:scale-105 transition-all cursor-default shadow-sm"
            >
              <GitBranch class="w-3.5 h-3.5" />
            </div>
          </TooltipTrigger>
          <TooltipContent>知识图谱已开启</TooltipContent>
        </Tooltip>

        <Tooltip v-if="multimodalEnabled">
          <TooltipTrigger as-child>
            <div
              class="flex items-center justify-center w-7 h-7 rounded-lg bg-purple-50 text-purple-600 border border-purple-100 hover:bg-purple-100 hover:border-purple-200 hover:scale-105 transition-all cursor-default shadow-sm"
            >
              <Image class="w-3.5 h-3.5" />
            </div>
          </TooltipTrigger>
          <TooltipContent>多模态能力已开启</TooltipContent>
        </Tooltip>
      </div>
    </div>

    <!-- Tags Section -->
    <div class="mb-6">
      <div class="flex items-center justify-between mb-3">
        <div class="text-xs font-medium text-gray-400 uppercase tracking-wider">标签</div>
        <div
          v-if="!showAddTagInput"
          class="cursor-pointer text-xs text-primary hover:text-blue-600 transition-colors flex items-center"
          @click="startAddTag"
        >
          <Plus class="w-3 h-3 mr-1" />添加
        </div>
      </div>

      <!-- Add Tag Input -->
      <div v-if="showAddTagInput" class="mb-3">
        <Popover
          :open="showTagColorPicker"
          @update:open="(val: boolean) => $emit('update:showTagColorPicker', val)"
        >
          <PopoverTrigger as-child>
            <Input
              ref="addTagInputRef"
              :model-value="newTagName"
              placeholder="名称"
              @update:model-value="handleNewTagInput"
              @blur="handleInputBlur"
              class="w-full h-8"
            />
          </PopoverTrigger>
          <PopoverContent class="w-40 p-2">
            <div class="grid grid-cols-4 gap-2">
              <button
                v-for="color in tagColorOption"
                :key="color"
                class="w-6 h-6 rounded border border-gray-200 hover:scale-110 transition-transform"
                :style="{ backgroundColor: color }"
                @mousedown.prevent
                @click="handleCreateTag(color)"
              ></button>
            </div>
          </PopoverContent>
        </Popover>
      </div>

      <div class="flex flex-wrap gap-2">
        <Badge
          :variant="isAllTagsActive ? 'default' : 'outline'"
          class="cursor-pointer"
          @click="$emit('selectAllTags')"
        >
          全部
        </Badge>
        <div
          v-for="tag in tagList"
          :key="tag.id"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-medium cursor-pointer transition-colors"
          :style="getTagPillStyle(tag, selectedTagIds.includes(tag.id))"
          @click="$emit('selectTag', tag.id)"
        >
          <span class="truncate max-w-[6em]">{{ tag.name }}</span>
          <button class="ml-0.5 hover:opacity-70" @click.stop="$emit('deleteTag', tag)">
            <X class="w-3 h-3" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, nextTick } from 'vue';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { Input } from '@/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { GitBranch, Plus, X, MessageCircle, Image } from 'lucide-vue-next';
import { Badge } from '@/components/ui/badge';
import type { KnowledgeTag } from './composables/useKnowledgeTags';

const props = defineProps<{
  kbInfo: any;
  tagList: KnowledgeTag[];
  selectedTagIds: string[];
  showAddTagInput: boolean;
  showTagColorPicker: boolean;
  newTagName: string;
  tagColorOption: string[];
}>();

const emit = defineEmits<{
  (e: 'selectAllTags'): void;
  (e: 'selectTag', tagId: string): void;
  (e: 'deleteTag', tag: KnowledgeTag): void;
  (e: 'createTag', color: string): void;
  (e: 'startAddTag'): void;
  (e: 'update:showAddTagInput', value: boolean): void;
  (e: 'update:showTagColorPicker', value: boolean): void;
  (e: 'update:newTagName', value: string): void;
}>();

const addTagInputRef = ref<InstanceType<typeof Input> | null>(null);

const qaEnabled = computed(() => !!props.kbInfo?.questionGenerationConfig?.enabled);
const graphEnabled = computed(
  () =>
    !!(
      props.kbInfo?.extractConfig?.enabled ||
      props.kbInfo?.nodeExtractConfig?.enabled ||
      props.kbInfo?.graphConfig?.enabled
    )
);
const multimodalEnabled = computed(
  () => !!(props.kbInfo?.vlmConfig?.enabled || props.kbInfo?.multimodalConfig?.enabled)
);

const isAllTagsActive = computed(() => props.selectedTagIds.length === 0);

function getTagPillStyle(tag: KnowledgeTag, active: boolean) {
  if (!tag.color) {
    return active ? { borderColor: 'var(--primary)', color: 'var(--primary)' } : {};
  }
  return active
    ? { backgroundColor: tag.color, color: '#fff', borderColor: tag.color }
    : {
        color: tag.color,
        borderColor: tag.color,
        backgroundColor: 'transparent',
      };
}

function handleNewTagInput(value: string) {
  emit('update:newTagName', value);
  emit('update:showTagColorPicker', value.trim().length > 0);
}

function startAddTag() {
  emit('startAddTag');
  nextTick(() => {
    const input = addTagInputRef.value?.$el as HTMLInputElement | undefined;
    if (input) {
      input.focus();
    } else {
      setTimeout(() => {
        (addTagInputRef.value?.$el as HTMLInputElement | undefined)?.focus();
      }, 50);
    }
  });
}

function handleInputBlur() {
  setTimeout(() => {
    if (!props.newTagName.trim() && !props.showTagColorPicker) {
      emit('update:showAddTagInput', false);
    }
  }, 200);
}

function handleCreateTag(color: string) {
  emit('createTag', color);
}
</script>
