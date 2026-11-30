<template>
  <Dialog :open="show" @update:open="$emit('update:show', $event)">
    <DialogContent class="sm:max-w-[800px]">
      <DialogHeader>
        <DialogTitle>{{ formData.id ? '编辑FAQ' : '添加FAQ' }}</DialogTitle>
      </DialogHeader>
      <div class="py-4 space-y-4">
        <div class="space-y-2">
          <Label for="standardQuestion">标准问题 *</Label>
          <Input
            id="standardQuestion"
            :model-value="formData.standardQuestion"
            placeholder="请输入标准问题"
            @update:model-value="updateField('standardQuestion', $event)"
          />
        </div>

        <div class="space-y-2">
          <Label>答案 * <span class="text-xs text-gray-400 font-normal">(至少一个)</span></Label>
          <div class="space-y-2">
            <div
              v-for="(answer, index) in formData.answers"
              :key="index"
              class="flex items-center gap-2"
            >
              <Input
                :model-value="answer"
                placeholder="请输入答案"
                @update:model-value="updateAnswer(index, $event)"
              />
              <Button
                v-if="formData.answers.length > 1"
                variant="ghost"
                size="icon"
                class="h-10 w-10"
                @click="removeAnswer(index)"
              >
                <X class="h-4 w-4" />
              </Button>
            </div>
            <Button variant="outline" size="sm" class="w-full" @click="addAnswer">
              <Plus class="h-4 w-4 mr-2" />添加答案
            </Button>
          </div>
        </div>

        <div class="space-y-2">
          <Label>相似问题</Label>
          <div class="space-y-2">
            <div
              v-for="(question, index) in formData.similarQuestions"
              :key="index"
              class="flex items-center gap-2"
            >
              <Input
                :model-value="question"
                placeholder="请输入相似问题"
                @update:model-value="updateSimilarQuestion(index, $event)"
              />
              <Button
                variant="ghost"
                size="icon"
                class="h-10 w-10"
                @click="removeSimilarQuestion(index)"
              >
                <X class="h-4 w-4" />
              </Button>
            </div>
            <Button variant="outline" size="sm" class="w-full" @click="addSimilarQuestion">
              <Plus class="h-4 w-4 mr-2" />添加相似问题
            </Button>
          </div>
        </div>

        <div class="space-y-2">
          <Label>反例问题</Label>
          <div class="space-y-2">
            <div
              v-for="(question, index) in formData.negativeQuestions"
              :key="index"
              class="flex items-center gap-2"
            >
              <Input
                :model-value="question"
                placeholder="请输入反例问题"
                @update:model-value="updateNegativeQuestion(index, $event)"
              />
              <Button
                variant="ghost"
                size="icon"
                class="h-10 w-10"
                @click="removeNegativeQuestion(index)"
              >
                <X class="h-4 w-4" />
              </Button>
            </div>
            <Button variant="outline" size="sm" class="w-full" @click="addNegativeQuestion">
              <Plus class="h-4 w-4 mr-2" />添加反例问题
            </Button>
          </div>
        </div>

        <div class="space-y-2">
          <Label>设置</Label>
          <div class="flex items-center gap-6">
            <div class="flex items-center gap-2">
              <Checkbox
                :checked="formData.isEnabled"
                @update:checked="updateField('isEnabled', $event)"
              />
              <Label class="cursor-pointer">启用</Label>
            </div>
            <div class="flex items-center gap-2">
              <Checkbox
                :checked="formData.isRecommended"
                @update:checked="updateField('isRecommended', $event)"
              />
              <Label class="cursor-pointer">推荐</Label>
            </div>
          </div>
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
import { Checkbox } from '@/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Plus, X } from 'lucide-vue-next';
import type { FAQEntry } from '../../model';

const props = defineProps<{
  show: boolean;
  formData: FAQEntry;
  loading: boolean;
}>();

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void;
  (e: 'confirm', data: FAQEntry): void;
  (e: 'update:formData', data: FAQEntry): void;
}>();


function updateField(field: keyof FAQEntry, value: any) {
  emit('update:formData', { ...props.formData, [field]: value });
}

function updateAnswer(index: number, value: string) {
  const answers = [...props.formData.answers];
  answers[index] = value;
  updateField('answers', answers);
}

function addAnswer() {
  updateField('answers', [...props.formData.answers, '']);
}

function removeAnswer(index: number) {
  const answers = props.formData.answers.filter((_, i) => i !== index);
  updateField('answers', answers);
}

function updateSimilarQuestion(index: number, value: string) {
  const questions = [...props.formData.similarQuestions];
  questions[index] = value;
  updateField('similarQuestions', questions);
}

function addSimilarQuestion() {
  updateField('similarQuestions', [...props.formData.similarQuestions, '']);
}

function removeSimilarQuestion(index: number) {
  const questions = props.formData.similarQuestions.filter((_, i) => i !== index);
  updateField('similarQuestions', questions);
}

function updateNegativeQuestion(index: number, value: string) {
  const questions = [...props.formData.negativeQuestions];
  questions[index] = value;
  updateField('negativeQuestions', questions);
}

function addNegativeQuestion() {
  updateField('negativeQuestions', [...props.formData.negativeQuestions, '']);
}

function removeNegativeQuestion(index: number) {
  const questions = props.formData.negativeQuestions.filter((_, i) => i !== index);
  updateField('negativeQuestions', questions);
}

function handleConfirm() {
  if (!props.formData.standardQuestion?.trim()) {
    toast.error('请输入标准问题');
    return;
  }
  if (!props.formData.answers || props.formData.answers.length === 0) {
    toast.error('请至少输入一个答案');
    return;
  }
  if (props.formData.answers.some((a) => !a.trim())) {
    toast.error('答案不能为空');
    return;
  }
  emit('confirm', props.formData);
}
</script>
