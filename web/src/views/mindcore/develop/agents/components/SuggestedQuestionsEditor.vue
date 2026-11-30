<script setup lang="ts">
import { computed, ref } from 'vue';
import { X, Plus, HelpCircle } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

const props = defineProps<{
  modelValue: string; // JSON array string
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const newQuestion = ref('');

const questions = computed<string[]>(() => {
  try {
    const parsed = JSON.parse(props.modelValue || '[]');
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
});

function addQuestion() {
  const q = newQuestion.value.trim();
  if (!q) return;
  const current = [...questions.value];
  if (!current.includes(q)) {
    current.push(q);
    emit('update:modelValue', JSON.stringify(current));
  }
  newQuestion.value = '';
}

function removeQuestion(index: number) {
  const current = [...questions.value];
  current.splice(index, 1);
  emit('update:modelValue', JSON.stringify(current));
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') {
    e.preventDefault();
    addQuestion();
  }
}
</script>

<template>
  <div class="space-y-2">
    <div class="flex items-center gap-1.5">
      <HelpCircle class="size-3.5 text-gray-500" />
      <label class="text-sm font-medium text-gray-700">推荐问题</label>
    </div>

    <div v-if="questions.length > 0" class="flex flex-wrap gap-1.5">
      <span
        v-for="(q, idx) in questions"
        :key="idx"
        class="group inline-flex items-center gap-1 rounded-full border border-gray-200 bg-gray-50 px-2.5 py-1 text-xs text-gray-600"
      >
        {{ q }}
        <button
          class="ml-0.5 rounded-full opacity-0 transition-opacity group-hover:opacity-100 hover:bg-gray-200"
          @click="removeQuestion(idx)"
        >
          <X class="size-3 text-gray-400" />
        </button>
      </span>
    </div>

    <div class="flex gap-1.5">
      <Input
        v-model="newQuestion"
        placeholder="输入推荐问题，回车添加"
        class="h-8 text-xs"
        @keydown="handleKeydown"
      />
      <Button variant="ghost" size="icon" class="size-8 shrink-0" @click="addQuestion">
        <Plus class="size-3.5 text-gray-400" />
      </Button>
    </div>
  </div>
</template>
