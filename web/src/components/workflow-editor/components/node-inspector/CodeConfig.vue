<script setup lang="ts">
import { computed } from 'vue';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { Plus, Trash2, Play } from 'lucide-vue-next';

const props = defineProps<{
  modelValue: any;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: any];
}>();

const localData = computed({
  get: () => props.modelValue || {},
  set: (val) => emit('update:modelValue', val),
});

const language = computed({
  get: () => localData.value.language || 'javascript',
  set: (val) => {
    localData.value = { ...localData.value, language: val };
  },
});

const code = computed({
  get: () => localData.value.code || '',
  set: (val) => {
    localData.value = { ...localData.value, code: val };
  },
});

const inputVariables = computed({
  get: () => localData.value.input_variables || {},
  set: (val) => {
    localData.value = { ...localData.value, input_variables: val };
  },
});

const outputVariables = computed({
  get: () => localData.value.output_variables || [],
  set: (val) => {
    localData.value = { ...localData.value, output_variables: val };
  },
});

const timeout = computed({
  get: () => localData.value.timeout || 30,
  set: (val) => {
    localData.value = { ...localData.value, timeout: Number(val) };
  },
});

function addOutputVariable() {
  outputVariables.value = [
    ...outputVariables.value,
    { name: '', type: 'string' },
  ];
}

function removeOutputVariable(index: number) {
  outputVariables.value = outputVariables.value.filter((_, i) => i !== index);
}

async function testCode() {
  // TODO: 调用后端测试接口
  console.log('Testing code:', code.value);
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label>语言</Label>
      <Select v-model="language">
        <SelectTrigger>
          <SelectValue placeholder="选择语言" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="javascript">JavaScript</SelectItem>
          <SelectItem value="python">Python (即将支持)</SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div class="space-y-2">
      <Label>代码</Label>
      <Textarea
        v-model="code"
        :rows="10"
        placeholder="输入代码..."
        class="font-mono text-sm"
      />
      <Button size="sm" variant="outline" class="gap-2" @click="testCode">
        <Play class="h-4 w-4" />
        测试运行
      </Button>
    </div>

    <div class="space-y-2">
      <Label>超时时间（秒）</Label>
      <Input
        v-model.number="timeout"
        type="number"
        min="1"
        max="300"
        placeholder="执行超时时间"
      />
    </div>

    <div class="space-y-2">
      <Label>输出变量</Label>
      <div class="space-y-2">
        <div
          v-for="(output, index) in outputVariables"
          :key="index"
          class="flex items-center gap-2"
        >
          <Input
            v-model="output.name"
            placeholder="变量名"
            class="flex-1"
          />
          <Select v-model="output.type">
            <SelectTrigger class="w-32">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="string">字符串</SelectItem>
              <SelectItem value="number">数字</SelectItem>
              <SelectItem value="boolean">布尔值</SelectItem>
              <SelectItem value="object">对象</SelectItem>
              <SelectItem value="array">数组</SelectItem>
            </SelectContent>
          </Select>
          <Button
            variant="ghost"
            size="icon"
            @click="removeOutputVariable(index)"
          >
            <Trash2 class="h-4 w-4" />
          </Button>
        </div>
      </div>
      <Button size="sm" variant="outline" class="gap-2" @click="addOutputVariable">
        <Plus class="h-4 w-4" />
        添加输出变量
      </Button>
    </div>

    <div class="space-y-2">
      <Label class="text-sm text-muted-foreground">
        提示：代码执行在沙箱环境中，超时 {{ timeout }} 秒后自动终止。
      </Label>
    </div>
  </div>
</template>