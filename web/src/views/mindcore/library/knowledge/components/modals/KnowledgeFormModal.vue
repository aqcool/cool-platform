<template>
  <Dialog :open="show" @update:open="$emit('update:show', $event)">
    <DialogContent class="sm:max-w-[600px]">
      <DialogHeader>
        <DialogTitle>{{ formData?.id ? '编辑知识' : '添加知识' }}</DialogTitle>
      </DialogHeader>
      <div class="py-4 space-y-4">
        <div class="space-y-2">
          <Label for="title">标题 *</Label>
          <Input
            id="title"
            :model-value="formData.title"
            placeholder="请输入标题"
            @update:model-value="updateField('title', $event)"
          />
        </div>

        <div class="space-y-2">
          <Label for="description">描述</Label>
          <Textarea
            id="description"
            :model-value="formData.description"
            placeholder="请输入描述"
            rows="4"
            @update:model-value="updateField('description', $event)"
          />
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="$emit('update:show', false)">取消</Button>
        <Button :loading="loading" @click="handleConfirm">确定</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { Button } from '@/components/ui/button';
import { toast } from 'vue-sonner';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import type { KnowledgeItem } from '../../model';

const props = defineProps<{
  show: boolean;
  formData: KnowledgeItem;
  loading: boolean;
}>();

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void;
  (e: 'confirm', data: KnowledgeItem): void;
  (e: 'update:formData', data: KnowledgeItem): void;
}>();


function updateField(field: keyof KnowledgeItem, value: string) {
  emit('update:formData', { ...props.formData, [field]: value });
}

function handleConfirm() {
  if (!props.formData.title?.trim()) {
    toast.error('请输入标题');
    return;
  }
  emit('confirm', props.formData);
}
</script>
