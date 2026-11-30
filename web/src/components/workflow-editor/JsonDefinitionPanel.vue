<script setup lang="ts">
import { computed } from 'vue';
import { FileCode } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Textarea } from '@/components/ui/textarea';

const open = defineModel<boolean>('open', { required: true });
const json = defineModel<string>('json', { required: true });

const props = defineProps<{
  errors: string[];
}>();

const emit = defineEmits<{
  apply: [];
}>();

const hasErrors = computed(() => props.errors.length > 0);
</script>

<template>
  <Dialog :open="open" @update:open="open = $event">
    <DialogContent class="sm:max-w-[760px]">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          <FileCode class="h-4 w-4" />
          工作流定义 JSON
        </DialogTitle>
        <DialogDescription>
          用于调试后端 runtime definition，应用前会重新解析并回写画布。
        </DialogDescription>
      </DialogHeader>
      <div class="space-y-3">
        <Textarea v-model="json" class="min-h-[420px] font-mono text-xs" />
        <div v-if="errors.length" class="rounded-md border border-destructive/30 bg-destructive/10 p-3 text-xs text-destructive">
          <div v-for="error in errors" :key="error">{{ error }}</div>
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="open = false">关闭</Button>
        <Button :disabled="hasErrors" @click="emit('apply')">解析并应用到画布</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
