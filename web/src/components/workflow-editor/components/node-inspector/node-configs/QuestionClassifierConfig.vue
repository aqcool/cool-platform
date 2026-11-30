<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

type ClassRow = { name: string; keyword: string };

const classes = computed(
  () => (props.data.classes as ClassRow[]) || [],
);

function emitUpdate(patch: Record<string, unknown>) {
  emit('update', { ...props.data, ...patch });
}

function addClass() {
  emitUpdate({
    classes: [...classes.value, { name: `class_${classes.value.length + 1}`, keyword: '' }],
  });
}

function removeClass(index: number) {
  emitUpdate({ classes: classes.value.filter((_, i) => i !== index) });
}

function updateClass(index: number, field: keyof ClassRow, value: string) {
  const next = [...classes.value];
  next[index] = { ...next[index], [field]: value };
  emitUpdate({ classes: next });
}
</script>

<template>
  <div class="space-y-4">
    <p class="text-xs text-muted-foreground">按关键词匹配问题变量，输出分类名作为分支 label（连线时使用）。</p>
    <div class="space-y-2">
      <Label>问题变量</Label>
      <Input
        :model-value="(props.data.question_variable as string) || 'query'"
        @update:model-value="emitUpdate({ question_variable: $event })"
      />
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input
        :model-value="(props.data.output_variable as string) || 'classification'"
        @update:model-value="emitUpdate({ output_variable: $event })"
      />
    </div>
    <div class="space-y-2">
      <Label>默认分支</Label>
      <Input
        :model-value="(props.data.default_class as string) || 'else'"
        @update:model-value="emitUpdate({ default_class: $event })"
      />
    </div>
    <div class="flex items-center justify-between">
      <Label>使用 LLM 分类（无关键词命中时）</Label>
      <Switch
        :model-value="Boolean(props.data.use_llm)"
        @update:model-value="emitUpdate({ use_llm: $event })"
      />
    </div>
    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <Label>分类规则</Label>
        <Button variant="outline" size="sm" class="h-7" @click="addClass">
          <Plus class="mr-1 h-3 w-3" />添加
        </Button>
      </div>
      <div
        v-for="(row, index) in classes"
        :key="index"
        class="space-y-2 rounded-lg border border-border p-2"
      >
        <div class="flex items-center justify-between gap-2">
          <Input
            :model-value="row.name"
            placeholder="分支名"
            @update:model-value="updateClass(index, 'name', $event)"
          />
          <Button variant="ghost" size="icon" class="h-7 w-7 text-destructive" @click="removeClass(index)">
            <Trash2 class="h-3.5 w-3.5" />
          </Button>
        </div>
        <Input
          :model-value="row.keyword"
          placeholder="关键词（包含即命中）"
          @update:model-value="updateClass(index, 'keyword', $event)"
        />
      </div>
    </div>
  </div>
</template>
