<template>
  <bubble-menu
    v-if="editor"
    :editor="editor"
    :tippy-options="{ duration: 100, placement: 'top' }"
    :should-show="({ editor }) => editor.isActive('callout')"
    class="bg-white dark:bg-gray-800 shadow-lg border border-gray-100 dark:border-gray-700 rounded-lg flex items-center p-1 gap-1"
  >
    <Popover>
      <PopoverTrigger as-child>
        <Button variant="ghost" size="sm">
          <Palette class="w-4 h-4" />
          <ChevronDown class="w-3 h-3 ml-0.5" />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="p-2 w-48">
        <div class="grid grid-cols-6 gap-2">
          <button
            v-for="color in ['default', 'blue', 'green', 'yellow', 'red', 'purple']"
            :key="color"
            class="w-6 h-6 rounded border border-gray-200 dark:border-gray-700 hover:scale-110 transition-transform"
            :class="[
              color === 'default'
                ? 'bg-gray-100'
                : color === 'blue'
                  ? 'bg-blue-100'
                  : color === 'green'
                    ? 'bg-green-100'
                    : color === 'yellow'
                      ? 'bg-yellow-100'
                      : color === 'red'
                        ? 'bg-red-100'
                        : 'bg-purple-100',
            ]"
            @click="
              handleAction(() =>
                editor?.chain().focus().updateAttributes('callout', { color }).run()
              )
            "
            :title="color"
          ></button>
        </div>
      </PopoverContent>
    </Popover>

    <Button
      variant="ghost"
      size="sm"
      @click="handleAction(() => editor?.chain().focus().toggleCallout().run())"
    >
      <Trash2 class="w-4 h-4" />
    </Button>
  </bubble-menu>
</template>

<script setup lang="ts">
import {
  ChevronDown,
  Palette,
  Trash2,
} from 'lucide-vue-next';

import { BubbleMenu } from '@tiptap/vue-3/menus';
import { Editor } from '@tiptap/core';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';

const props = defineProps<{
  editor: Editor;
}>();

const emit = defineEmits(['action-performed']);

function handleAction(action: () => void) {
  action();
  emit('action-performed');
}
</script>
