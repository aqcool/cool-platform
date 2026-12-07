<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Pencil, Plus, SlidersHorizontal, Trash2 } from 'lucide-vue-next';
import {
  createAttributeSchema,
  deleteAttributeSchema,
  listAttributeSchemas,
  updateAttributeSchema,
} from '@cool/api/polaris/v1/attribute-schema';
import type { UserAttributeSchema } from '@cool/api/types/polaris/v1/attribute_schema';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Badge } from '@cool/ui/components/ui/badge';
import { Switch } from '@cool/ui/components/ui/switch';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';

const VALUE_TYPE_LABELS: Record<string, string> = {
  string: '文本 (string)',
  number: '数字 (number)',
  bool: '布尔 (bool)',
  enum: '枚举 (enum)',
  array: '数组 (array)',
};

const confirm = useConfirm();
const loading = ref(false);
const items = ref<UserAttributeSchema[]>([]);
const open = ref(false);
const editingId = ref<string | null>(null);
const submitting = ref(false);

const form = reactive({
  key: '',
  label: '',
  value_type: 'string',
  oidc_claim: '',
  enum_options_text: '',
  required: false,
  user_editable: true,
});

async function loadData() {
  loading.value = true;
  try {
    const resp = await listAttributeSchemas();
    items.value = resp.items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载自定义属性失败');
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  editingId.value = null;
  form.key = '';
  form.label = '';
  form.value_type = 'string';
  form.oidc_claim = '';
  form.enum_options_text = '';
  form.required = false;
  form.user_editable = true;
  open.value = true;
}

function openEdit(item: UserAttributeSchema) {
  editingId.value = item.id;
  form.key = item.key;
  form.label = item.label;
  form.value_type = item.value_type || 'string';
  form.oidc_claim = item.oidc_claim || '';
  form.enum_options_text = (item.enum_options || []).join(', ');
  form.required = item.required;
  form.user_editable = item.user_editable;
  open.value = true;
}

async function handleSubmit() {
  if (!form.key.trim() || !form.label.trim()) {
    toast.error('请填写属性键名与展示名称');
    return;
  }
  const enumOptions =
    form.value_type === 'enum'
      ? form.enum_options_text
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean)
      : [];

  submitting.value = true;
  try {
    if (editingId.value) {
      await updateAttributeSchema(editingId.value, {
        label: form.label.trim(),
        value_type: form.value_type,
        oidc_claim: form.oidc_claim.trim(),
        required: form.required,
        user_editable: form.user_editable,
        enum_options: enumOptions,
        update_enum_options: true,
      });
      toast.success('自定义属性已更新');
    } else {
      await createAttributeSchema({
        key: form.key.trim(),
        label: form.label.trim(),
        value_type: form.value_type,
        oidc_claim: form.oidc_claim.trim(),
        required: form.required,
        user_editable: form.user_editable,
        enum_options: enumOptions,
      });
      toast.success('已新增自定义属性');
    }
    open.value = false;
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || (editingId.value ? '更新失败' : '创建失败'));
  } finally {
    submitting.value = false;
  }
}

async function handleDelete(item: UserAttributeSchema) {
  const ok = await confirm.show({
    title: '删除自定义属性',
    content: `确定要删除属性「${item.label} (${item.key})」吗？`,
    confirmText: '确认删除',
    confirmVariant: 'destructive',
  });
  if (!ok) return;
  try {
    await deleteAttributeSchema(item.id);
    toast.success(`已删除属性 ${item.label}`);
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '删除失败');
  }
}

onMounted(loadData);
</script>

<template>
  <div class="mx-auto max-w-4xl space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h2 class="text-base font-semibold text-foreground">自定义用户属性</h2>
        <p class="mt-1 text-xs text-muted-foreground">
          定义租户级扩展用户字段（如工号、职级、成本中心），可按需映射到 OIDC Claims。
        </p>
      </div>
      <Button size="sm" @click="openCreate">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        新增属性
      </Button>
    </div>

    <div v-if="loading" class="space-y-3">
      <Skeleton v-for="i in 3" :key="i" class="h-20 w-full rounded-xl" />
    </div>

    <div v-else-if="items.length > 0" class="space-y-2.5">
      <div
        v-for="item in items"
        :key="item.id"
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-3.5"
      >
        <div class="space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-medium text-foreground">{{ item.label }}</span>
            <code class="rounded bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">{{ item.key }}</code>
            <Badge variant="outline">{{ VALUE_TYPE_LABELS[item.value_type] || item.value_type }}</Badge>
            <Badge v-if="item.required" variant="default">必填</Badge>
            <Badge v-if="item.oidc_claim" variant="secondary">OIDC: {{ item.oidc_claim }}</Badge>
          </div>
          <div class="flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
            <span>{{ item.user_editable ? '允许用户在个人中心自行修改' : '仅管理员可维护' }}</span>
            <span v-if="item.enum_options?.length">可选值: {{ item.enum_options.join(' / ') }}</span>
          </div>
        </div>
        <div class="flex items-center gap-1">
          <Button size="sm" variant="ghost" @click="openEdit(item)">
            <Pencil class="h-4 w-4" />
          </Button>
          <Button size="sm" variant="ghost" class="text-destructive" @click="handleDelete(item)">
            <Trash2 class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>

    <Empty v-else class="rounded-xl border border-dashed border-border py-10">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <SlidersHorizontal class="h-5 w-5" />
        </EmptyMedia>
        <EmptyTitle>暂未定义自定义用户属性</EmptyTitle>
        <EmptyDescription>
          创建扩展字段后，可用于用户档案维护及 OIDC Token Claims 输出。
        </EmptyDescription>
      </EmptyHeader>
    </Empty>

    <Dialog :open="open" @update:open="open = $event">
      <DialogContent class="sm:max-w-[460px]">
        <DialogHeader>
          <DialogTitle>{{ editingId ? '编辑自定义用户属性' : '新增自定义用户属性' }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-4 py-2">
          <div class="space-y-1.5">
            <Label>属性键名（英文标识）</Label>
            <Input
              v-model="form.key"
              :disabled="Boolean(editingId)"
              placeholder="employee_no"
              class="font-mono text-xs"
            />
          </div>
          <div class="space-y-1.5">
            <Label>展示名称</Label>
            <Input v-model="form.label" placeholder="员工工号" />
          </div>
          <div class="space-y-1.5">
            <Label>字段类型</Label>
            <Select v-model="form.value_type">
              <SelectTrigger>
                <SelectValue placeholder="选择类型" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="string">文本 (string)</SelectItem>
                <SelectItem value="number">数字 (number)</SelectItem>
                <SelectItem value="bool">布尔 (bool)</SelectItem>
                <SelectItem value="enum">枚举 (enum)</SelectItem>
                <SelectItem value="array">数组 (array)</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div v-if="form.value_type === 'enum'" class="space-y-1.5">
            <Label>枚举可选值（逗号分隔）</Label>
            <Input v-model="form.enum_options_text" placeholder="P5, P6, P7, P8" />
          </div>
          <div class="space-y-1.5">
            <Label>OIDC Claim 映射（可选）</Label>
            <Input v-model="form.oidc_claim" placeholder="employee_no" class="font-mono text-xs" />
          </div>
          <div class="flex items-center justify-between">
            <Label>是否必填</Label>
            <Switch :model-value="form.required" @update:model-value="(v) => (form.required = Boolean(v))" />
          </div>
          <div class="flex items-center justify-between">
            <Label>允许用户自助编辑</Label>
            <Switch :model-value="form.user_editable" @update:model-value="(v) => (form.user_editable = Boolean(v))" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="open = false">取消</Button>
          <Button :disabled="submitting" @click="handleSubmit">保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
