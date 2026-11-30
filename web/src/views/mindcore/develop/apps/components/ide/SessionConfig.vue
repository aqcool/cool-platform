<script setup lang="ts">
import { ref, reactive } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';
import { Textarea } from '@/components/ui/textarea';
import { Switch } from '@/components/ui/switch';
import { toast } from 'vue-sonner';

const form = reactive({
  model: 'gpt-4',
  temperature: 0.7,
  max_tokens: 2048,
  top_p: 1,
  frequency_penalty: 0,
  presence_penalty: 0,
  system_prompt: '',
  user_prompt: '',
  enable_history: true,
  history_count: 10,
});

function handleSave() {
  toast.info('会话配置保存功能开发中');
}
</script>

<template>
  <div class="p-4">
    <div class="space-y-4">
      <!-- Model Selection -->
      <div class="space-y-2">
        <Label class="text-xs text-gray-500">模型</Label>
        <Input v-model="form.model" placeholder="选择模型" class="h-8 text-xs" />
      </div>

      <Separator />

      <!-- Temperature -->
      <div class="space-y-2">
        <Label class="text-xs text-gray-500">温度 (Temperature)</Label>
        <Input
          v-model.number="form.temperature"
          type="number"
          min="0"
          max="2"
          step="0.1"
          class="h-8 text-xs"
        />
        <p class="text-xs text-gray-400">控制输出的随机性，0-2，越高越随机</p>
      </div>

      <!-- Max Tokens -->
      <div class="space-y-2">
        <Label class="text-xs text-gray-500">最大输出长度</Label>
        <Input
          v-model.number="form.max_tokens"
          type="number"
          min="1"
          class="h-8 text-xs"
        />
      </div>

      <!-- Top P -->
      <div class="space-y-2">
        <Label class="text-xs text-gray-500">Top P</Label>
        <Input
          v-model.number="form.top_p"
          type="number"
          min="0"
          max="1"
          step="0.1"
          class="h-8 text-xs"
        />
      </div>

      <Separator />

      <!-- System Prompt -->
      <div class="space-y-2">
        <Label class="text-xs text-gray-500">系统提示词</Label>
        <Textarea
          v-model="form.system_prompt"
          placeholder="设置系统提示词..."
          class="min-h-20 text-xs"
        />
      </div>

      <!-- User Prompt -->
      <div class="space-y-2">
        <Label class="text-xs text-gray-500">用户提示词模板</Label>
        <Textarea
          v-model="form.user_prompt"
          placeholder="设置用户提示词模板..."
          class="min-h-20 text-xs"
        />
      </div>

      <Separator />

      <!-- History Settings -->
      <div class="space-y-2">
        <div class="flex items-center justify-between">
          <Label class="text-xs text-gray-500">启用历史记忆</Label>
          <Switch v-model:checked="form.enable_history" />
        </div>
        <div v-if="form.enable_history" class="space-y-2">
          <Label class="text-xs text-gray-500">历史消息数量</Label>
          <Input
            v-model.number="form.history_count"
            type="number"
            min="1"
            max="50"
            class="h-8 text-xs"
          />
        </div>
      </div>
    </div>
  </div>
</template>