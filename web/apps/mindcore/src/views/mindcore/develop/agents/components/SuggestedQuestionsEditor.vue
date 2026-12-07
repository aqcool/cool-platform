<script setup lang="ts">
import { computed, ref } from 'vue';
import { X, Plus } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';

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
    <div v-if="questions.length > 0" class="flex flex-wrap gap-1.5">
      <span
        v-for="(q, idx) in questions"
        :key="idx"
        class="group inline-flex items-center gap-1 rounded-full border border-[var(--hairline)] bg-canvas px-2.5 py-1 text-xs text-foreground"
      >
        {{ q }}
        <Button
          variant="ghost"
          size="icon-sm"
          class="ml-0.5 size-5 rounded-full opacity-0 group-hover:opacity-100"
          :aria-label="`删除推荐问题：${q}`"
          @click="removeQuestion(idx)"
        >
          <X class="text-muted-foreground" />
        </Button>
      </span>
    </div>

    <div class="flex gap-1.5">
      <Input
        v-model="newQuestion"
        placeholder="输入问题后回车"
        class="h-8 rounded-xl border-[var(--hairline)] bg-canvas/55 text-xs focus-visible:bg-surface"
        @keydown="handleKeydown"
      />
      <Button variant="ghost" size="icon" class="size-8 shrink-0" aria-label="添加问题" @click="addQuestion">
        <Plus class="size-3.5 text-muted-foreground" />
      </Button>
    </div>
  </div>
</template>
