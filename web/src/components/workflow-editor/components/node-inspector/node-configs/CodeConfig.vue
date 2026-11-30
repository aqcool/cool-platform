<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const language = computed(() => (props.data.language as string) || 'javascript');
const code = computed(() => (props.data.code as string) || '');
const outputVariables = computed(() => (props.data.output_variables as string[]) || []);

const defaultCode: Record<string, string> = {
  javascript: '// 输入变量通过 input_variables 获取\nconst result = input.query;\n\n// 返回输出变量\nreturn { result };',
  python: '# 输入变量通过 input 字典获取\nresult = input["query"]\n\n# 返回输出字典\nreturn {"result": result}'
};

function updateField(field: string, value: string | string[]) {
  emit('update', { ...props.data, [field]: value });
}

function changeLanguage(lang: string) {
  const newCode = code.value || defaultCode[lang] || '';
  emit('update', { ...props.data, language: lang, code: newCode });
}

function addOutputVariable() {
  emit('update', { ...props.data, output_variables: [...outputVariables.value, ''] });
}

function removeOutputVariable(index: number) {
  emit('update', { ...props.data, output_variables: outputVariables.value.filter((_, i) => i !== index) });
}

function updateOutputVariable(index: number, value: string) {
  const newVars = [...outputVariables.value];
  newVars[index] = value;
  emit('update', { ...props.data, output_variables: newVars });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">语言</Label>
      <Select :model-value="language" @update:model-value="changeLanguage($event)">
        <SelectTrigger>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="javascript">JavaScript</SelectItem>
          <SelectItem value="python">Python</SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">代码</Label>
      <Textarea 
        :model-value="code" 
        class="min-h-[200px] font-mono text-sm"
        placeholder="输入代码..."
        @update:model-value="updateField('code', $event)" 
      />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <div class="space-y-2">
        <div v-for="(variable, index) in outputVariables" :key="index" class="flex items-center gap-2">
          <Input
            :model-value="variable"
            placeholder="变量名"
            class="flex-1"
            @update:model-value="updateOutputVariable(index, $event)"
          />
          <Button variant="ghost" size="icon" class="h-8 w-8 text-red-500" @click="removeOutputVariable(index)">
            <Trash2 class="h-4 w-4" />
          </Button>
        </div>
      </div>
      <Button variant="outline" size="sm" class="w-full" @click="addOutputVariable">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        添加输出变量
      </Button>
    </div>
  </div>
</template>
