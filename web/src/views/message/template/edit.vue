<script lang="ts" setup>
import { reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';
import { createTemplate, updateTemplate, type Template } from '@/api/message/v1/template';

const emit = defineEmits<{
  reloadTable: [];
}>();

const open = ref(false);
const submitting = ref(false);
const isEdit = ref(false);
const editingId = ref<number | string>(0);

const form = reactive({
  code: '',
  name: '',
  channel: '2',
  subject: '',
  content: '',
  variables: '',
  description: '',
  status: '1',
  tenant_id: 0 as number | string,
});

function openModal(record: Template | null) {
  if (record) {
    isEdit.value = true;
    editingId.value = record.id;
    form.code = record.code || '';
    form.name = record.name || '';
    form.channel = String(record.channel || 2);
    form.subject = record.subject || '';
    form.content = record.content || '';
    form.variables = record.variables || '';
    form.description = record.description || '';
    form.status = String(record.status || 1);
    form.tenant_id = record.tenant_id || 0;
  } else {
    isEdit.value = false;
    editingId.value = 0;
    form.code = '';
    form.name = '';
    form.channel = '2';
    form.subject = '';
    form.content = '';
    form.variables = '';
    form.description = '';
    form.status = '1';
    form.tenant_id = 0;
  }
  open.value = true;
}

async function handleSubmit() {
  if (!form.code.trim() || !form.name.trim() || !form.content.trim()) {
    toast.error('请填写模板编码、名称和内容');
    return;
  }
  if (form.variables.trim()) {
    try {
      JSON.parse(form.variables.trim());
    } catch {
      toast.error('变量定义必须是合法的 JSON 格式');
      return;
    }
  }

  submitting.value = true;
  try {
    const payload: Partial<Template> = {
      code: form.code.trim(),
      name: form.name.trim(),
      channel: Number(form.channel),
      subject: form.subject.trim(),
      content: form.content,
      variables: form.variables.trim(),
      description: form.description.trim(),
      status: Number(form.status),
      tenant_id: form.tenant_id,
    };
    if (isEdit.value) {
      await updateTemplate(editingId.value, payload);
      toast.success('模板更新成功');
    } else {
      await createTemplate(payload);
      toast.success('模板创建成功');
    }
    open.value = false;
    emit('reloadTable');
  } catch (error: any) {
    toast.error(error?.message || (isEdit.value ? '更新失败' : '创建失败'));
  } finally {
    submitting.value = false;
  }
}

defineExpose({ openModal });
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-xl">
      <DialogHeader>
        <DialogTitle>{{ isEdit ? '编辑消息模板' : '新建消息模板' }}</DialogTitle>
        <DialogDescription>
          支持使用 Go 模板语法（如 <code class="font-mono">&#123;&#123;.code&#125;&#125;</code>）定义动态变量。
        </DialogDescription>
      </DialogHeader>

      <div class="space-y-4 py-2">
        <div class="grid grid-cols-2 gap-4">
          <div class="space-y-1.5">
            <Label for="tpl-name">模板名称 *</Label>
            <Input id="tpl-name" v-model="form.name" placeholder="例如：登录验证码邮件" />
          </div>
          <div class="space-y-1.5">
            <Label for="tpl-code">模板编码 *</Label>
            <Input
              id="tpl-code"
              v-model="form.code"
              :disabled="isEdit"
              placeholder="例如：login_verify_email"
              class="font-mono"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div class="space-y-1.5">
            <Label>发送渠道 *</Label>
            <Select v-model="form.channel">
              <SelectTrigger>
                <SelectValue placeholder="选择渠道" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="1">站内信</SelectItem>
                <SelectItem value="2">邮件</SelectItem>
                <SelectItem value="3">短信</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div v-if="isEdit" class="space-y-1.5">
            <Label>状态</Label>
            <Select v-model="form.status">
              <SelectTrigger>
                <SelectValue placeholder="选择状态" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="1">启用</SelectItem>
                <SelectItem value="2">禁用</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        <div v-if="form.channel !== '3'" class="space-y-1.5">
          <Label for="tpl-subject">主题 / 标题</Label>
          <Input id="tpl-subject" v-model="form.subject" placeholder="邮件主题或站内信标题" />
        </div>

        <div class="space-y-1.5">
          <Label for="tpl-content">模板内容 *</Label>
          <Textarea
            id="tpl-content"
            v-model="form.content"
            rows="5"
            placeholder="例如：您的验证码是 {{.code}}，5 分钟内有效。"
          />
        </div>

        <div class="space-y-1.5">
          <Label for="tpl-variables">变量说明（可选 JSON）</Label>
          <Input
            id="tpl-variables"
            v-model="form.variables"
            placeholder='例如：{"code":"验证码","minutes":"有效分钟数"}'
            class="font-mono text-xs"
          />
        </div>

        <div class="space-y-1.5">
          <Label for="tpl-desc">描述</Label>
          <Input id="tpl-desc" v-model="form.description" placeholder="说明该模板的适用业务场景" />
        </div>
      </div>

      <DialogFooter>
        <Button type="button" variant="outline" :disabled="submitting" @click="open = false">
          取消
        </Button>
        <Button type="button" :disabled="submitting" @click="handleSubmit">
          {{ submitting ? '保存中...' : '保存' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
