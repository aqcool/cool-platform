<script setup lang="ts">
import { computed, reactive, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Separator } from '@/components/ui/separator';
import { Spinner } from '@/components/ui/spinner';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { Database as DatabaseIcon, GripVertical, Plus, Trash2, FileSpreadsheet, Layout } from 'lucide-vue-next';
import {
  CreateDatabase,
  GetDatabase,
  UpdateDatabase,
  type CreateDatabaseRequest,
  type DatabaseField,
  type DatabaseFieldType,
} from '@/api/mindcore/v1/database';
import { SYSTEM_FIELDS, TEMPLATE_LIST, getFieldListByMode } from '../constants/database-field';
import NL2DBPopover from './NL2DBPopover.vue';
import DatabaseCreateFromExcel from './DatabaseCreateFromExcel.vue';

const emit = defineEmits<{ reloadTable: [] }>();
const router = useRouter();

const showModal = shallowRef(false);
const loading = shallowRef(false);
const formBtnLoading = shallowRef(false);
const createType = shallowRef<'custom' | 'excel' | 'template'>('custom');
const showEntry = shallowRef(true);

interface FormState {
  id?: string;
  name: string;
  table_desc: string;
  rw_mode: number;
  prompt_disabled: boolean;
  field_list: DatabaseField[];
}

const formValue = reactive<FormState>({
  name: '',
  table_desc: '',
  rw_mode: 3,
  prompt_disabled: false,
  field_list: [],
});

const errors = reactive<Record<string, string>>({});

const fieldTypeOptions = [
  { value: 1, label: '文本' },
  { value: 2, label: '整数' },
  { value: 4, label: '小数' },
  { value: 3, label: '日期' },
  { value: 5, label: '布尔' },
] satisfies Array<{ value: DatabaseFieldType; label: string }>;

const rwModeOptions = [
  { value: 1, label: '单用户读写' },
  { value: 2, label: '只读' },
  { value: 3, label: '多人读写' },
];

const isCreateMode = computed(() => !formValue.id);
const title = computed(() => isCreateMode.value ? '新建数据表' : '编辑数据表');
const nameCount = computed(() => formValue.name.length);
const descCount = computed(() => formValue.table_desc.length);

const systemFields: DatabaseField[] = SYSTEM_FIELDS;

const templateFields: DatabaseField[] = TEMPLATE_LIST[0].field_list;

function createDefaultField(index: number): DatabaseField {
  return {
    id: Date.now() + index,
    name: `field_${index + 1}`,
    desc: '',
    type: 1,
    must_required: false,
    is_system_field: false,
  };
}

function cloneFields(fields: DatabaseField[]) {
  return fields.map(field => ({ ...field }));
}

function normalizeFields(fields: DatabaseField[]) {
  const userFields = fields.filter(field => !field.is_system_field && !systemFields.some(systemField => systemField.name === field.name));
  return getFieldListByMode(userFields.length ? userFields : templateFields, formValue.rw_mode);
}

function resetForm() {
  formValue.id = undefined;
  formValue.name = '';
  formValue.table_desc = '';
  formValue.rw_mode = 3;
  formValue.prompt_disabled = false;
  formValue.field_list = normalizeFields([]);
  Object.keys(errors).forEach(key => delete errors[key]);
  createType.value = 'custom';
  showEntry.value = true;
}

function handleCreateTypeSelect(type: 'custom' | 'excel' | 'template') {
  createType.value = type;
  showEntry.value = false;
  if (type === 'template') {
    applyTemplate(TEMPLATE_LIST[0]);
  }
}

function applyTemplate(template: typeof TEMPLATE_LIST[0]) {
  formValue.name = template.name;
  formValue.table_desc = template.desc;
  formValue.field_list = getFieldListByMode([...template.field_list], formValue.rw_mode);
  toast.success(`已应用模板：${template.name}`);
}

function handleAIGenerate(fields: DatabaseField[]) {
  formValue.field_list = getFieldListByMode(fields, formValue.rw_mode);
}

function handleExcelSubmit(data: { name: string; desc: string; field_list: DatabaseField[] }) {
  formValue.name = data.name;
  formValue.table_desc = data.desc;
  formValue.field_list = getFieldListByMode(data.field_list, formValue.rw_mode);
  createType.value = 'custom';
  showEntry.value = false;
}

function validateForm(): boolean {
  Object.keys(errors).forEach(key => delete errors[key]);
  if (!formValue.name.trim()) {
    errors.name = '请输入数据表名称';
  }
  if (formValue.name.length > 50) {
    errors.name = '数据表名称不能超过 50 个字符';
  }
  if (formValue.table_desc.length > 100) {
    errors.table_desc = '数据表描述不能超过 100 个字符';
  }
  if (isCreateMode.value) {
    return Object.keys(errors).length === 0;
  }
  const seen = new Set<string>();
  formValue.field_list.forEach((field, index) => {
    const key = `field_${index}`;
    const normalized = field.name.trim();
    if (!normalized) {
      errors[key] = '字段名不能为空';
      return;
    }
    if (!/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(normalized)) {
      errors[key] = '字段名仅支持字母、数字和下划线，且不能以数字开头';
      return;
    }
    if (seen.has(normalized)) {
      errors[key] = '字段名不能重复';
      return;
    }
    seen.add(normalized);
  });
  if (formValue.field_list.length === 0) {
    errors.fields = '至少需要一个字段';
  }
  return Object.keys(errors).length === 0;
}

function addField() {
  formValue.field_list.push(createDefaultField(formValue.field_list.length));
}

function removeField(index: number) {
  if (formValue.field_list[index]?.is_system_field) {
    toast.warning('系统字段不可删除');
    return;
  }
  const userFieldCount = formValue.field_list.filter(field => !field.is_system_field).length;
  if (userFieldCount <= 1) {
    toast.warning('至少保留一个字段');
    return;
  }
  formValue.field_list.splice(index, 1);
}

function buildPayload(): CreateDatabaseRequest {
  return {
    name: formValue.name.trim(),
    type: 'table',
    table_desc: formValue.table_desc.trim(),
    icon_uri: 'database',
    field_list: formValue.field_list.map(field => ({
      ...field,
      name: field.name.trim(),
      desc: field.desc?.trim() || '',
      type: field.type || 1,
      must_required: !!field.must_required,
      is_system_field: !!field.is_system_field,
    })),
    rw_mode: formValue.rw_mode,
    prompt_disabled: formValue.prompt_disabled,
  };
}

async function confirmForm() {
  if (!validateForm()) return;
  formBtnLoading.value = true;
  try {
    if (formValue.id) {
      await UpdateDatabase(formValue.id, buildPayload());
      toast.success('数据表已更新');
      closeForm();
      emit('reloadTable');
    } else {
      const res = await CreateDatabase(buildPayload());
      toast.success('数据表已创建');
      closeForm();
      emit('reloadTable');
      if (res?.id) {
        await router.push({
          path: '/mindcore/library/database/detail',
          query: { id: String(res.id) },
        });
      }
    }
  } catch (error: any) {
    toast.error(`操作失败: ${error.message || '未知错误'}`);
  } finally {
    formBtnLoading.value = false;
  }
}

function closeForm() {
  showModal.value = false;
  resetForm();
}

function handleModalOpenChange(open: boolean) {
  if (!open) closeForm();
}

async function openModal(state?: { id?: string; refId?: string; ref_id?: string } | null) {
  showModal.value = true;
  resetForm();
  const databaseId = state?.refId || state?.ref_id || state?.id;
  if (!databaseId) return;
  loading.value = true;
  try {
    const res = await GetDatabase(databaseId);
    formValue.id = res.id;
    formValue.name = res.name;
    formValue.table_desc = res.table_desc || '';
    formValue.rw_mode = res.rw_mode || 3;
    formValue.prompt_disabled = !!res.prompt_disabled;
    formValue.field_list = normalizeFields(res.field_list?.length ? res.field_list : []);
  } catch (error: any) {
    toast.error(`加载数据表失败: ${error.message || '未知错误'}`);
    closeForm();
  } finally {
    loading.value = false;
  }
}

defineExpose({ openModal });
</script>

<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogScrollContent
      :class="[
        'border border-border bg-background p-0 shadow-xl',
        isCreateMode ? '!w-[680px] !max-w-[calc(100vw-48px)]' : '!w-[760px] !max-w-[760px]',
      ]"
      @interact-outside.prevent
      @pointer-down-outside.prevent
    >
      <div
        :class="[
          'flex flex-col overflow-hidden rounded-lg bg-background',
          isCreateMode ? 'max-h-[calc(100vh-64px)]' : 'max-h-[86vh]',
        ]"
      >
        <DialogHeader :class="['shrink-0 pr-12 text-left', isCreateMode ? 'px-8 pb-3 pt-7' : 'px-5 py-4']">
          <DialogTitle :class="isCreateMode ? 'text-[26px] font-semibold leading-8 tracking-tight text-foreground' : 'text-xl font-semibold tracking-tight text-foreground'">
            {{ title }}
          </DialogTitle>
          <p v-if="!isCreateMode" class="text-sm text-muted-foreground">维护数据表字段结构，详情页可继续编辑行数据。</p>
        </DialogHeader>

        <div v-if="loading" class="flex min-h-[420px] items-center justify-center">
          <div class="flex items-center gap-3 text-sm text-muted-foreground">
            <Spinner class="h-4 w-4" />
            <span>请稍候...</span>
          </div>
        </div>

        <form
          v-else
          :class="[
            'flex min-h-0 flex-1 flex-col overflow-hidden',
            isCreateMode ? 'px-8 pb-7' : 'px-5 pb-5',
          ]"
          @submit.prevent="confirmForm"
        >
          <div v-if="isCreateMode" class="min-h-0 flex-1 space-y-6 overflow-y-auto py-3">
            <!-- 入口选择 -->
            <div v-if="showEntry" class="space-y-4">
              <div class="grid grid-cols-3 gap-4">
                <button
                  type="button"
                  class="group flex flex-col items-center justify-center rounded-xl border-2 border-border bg-background p-6 transition hover:border-primary hover:bg-primary/5"
                  @click="handleCreateTypeSelect('custom')"
                >
                  <div class="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-primary/10 text-primary group-hover:bg-primary group-hover:text-white">
                    <DatabaseIcon class="h-6 w-6" />
                  </div>
                  <span class="text-sm font-semibold text-foreground">自定义创建</span>
                  <span class="mt-1 text-xs text-muted-foreground">手动定义字段结构</span>
                </button>
                <button
                  type="button"
                  class="group flex flex-col items-center justify-center rounded-xl border-2 border-border bg-background p-6 transition hover:border-primary hover:bg-primary/5"
                  @click="handleCreateTypeSelect('excel')"
                >
                  <div class="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-primary/10 text-primary group-hover:bg-primary group-hover:text-white">
                    <FileSpreadsheet class="h-6 w-6" />
                  </div>
                  <span class="text-sm font-semibold text-foreground">Excel 导入</span>
                  <span class="mt-1 text-xs text-muted-foreground">从 Excel 文件创建</span>
                </button>
                <button
                  type="button"
                  class="group flex flex-col items-center justify-center rounded-xl border-2 border-border bg-background p-6 transition hover:border-primary hover:bg-primary/5"
                  @click="handleCreateTypeSelect('template')"
                >
                  <div class="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-primary/10 text-primary group-hover:bg-primary group-hover:text-white">
                    <Layout class="h-6 w-6" />
                  </div>
                  <span class="text-sm font-semibold text-foreground">模板创建</span>
                  <span class="mt-1 text-xs text-muted-foreground">使用预设模板</span>
                </button>
              </div>
            </div>

            <!-- Excel 导入 -->
            <DatabaseCreateFromExcel
              v-else-if="createType === 'excel'"
              @submit="handleExcelSubmit"
              @cancel="showEntry = true"
            />

            <!-- 自定义创建 / 模板创建 -->
            <div v-else class="space-y-6">
              <div class="space-y-2">
                <Label class="text-base font-semibold text-foreground">数据表名称 <span class="text-red-500">*</span></Label>
                <div class="relative">
                  <Input
                    v-model="formValue.name"
                    maxlength="50"
                    class="h-11 rounded-lg pr-16 text-base"
                    placeholder="请输入数据表名称"
                  />
                  <span class="pointer-events-none absolute right-4 top-1/2 -translate-y-1/2 text-sm text-muted-foreground">
                    {{ nameCount }}/50
                  </span>
                </div>
                <p v-if="errors.name" class="text-sm text-red-500">{{ errors.name }}</p>
              </div>

            <div class="space-y-2">
              <Label class="text-base font-semibold text-foreground">数据表描述</Label>
              <div class="relative">
                <Textarea
                  v-model="formValue.table_desc"
                  maxlength="100"
                  rows="6"
                  class="min-h-[150px] resize-none rounded-lg pb-9 pr-16 text-base leading-6"
                  placeholder="请介绍数据表的主要用途，让大语言模型更加理解此表的功能"
                />
                <span class="pointer-events-none absolute bottom-3.5 right-4 text-sm text-muted-foreground">
                  {{ descCount }}/100
                </span>
              </div>
              <p v-if="errors.table_desc" class="text-sm text-red-500">{{ errors.table_desc }}</p>
            </div>

            <div class="space-y-2">
              <Label class="text-base font-semibold text-foreground">图标</Label>
              <button
                type="button"
                class="flex h-20 w-20 items-center justify-center rounded-2xl bg-primary text-primary-foreground shadow-sm transition hover:bg-primary/90"
                aria-label="数据表图标"
              >
                <DatabaseIcon class="h-9 w-9" />
              </button>
            </div>

            <div class="space-y-3">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-base font-semibold text-foreground">字段结构</h3>
                  <p class="text-xs text-muted-foreground">内置字段由系统自动管理，可添加自定义字段存储业务数据。</p>
                </div>
                <div class="flex items-center gap-2">
                  <NL2DBPopover @generate="handleAIGenerate" />
                  <Button type="button" variant="outline" size="sm" class="gap-2" @click="addField">
                    <Plus class="h-4 w-4" />添加字段
                  </Button>
                </div>
              </div>
              <Separator />
              
              <!-- 模板选择 -->
              <div v-if="createType === 'template'" class="rounded-lg border border-border bg-muted/30 p-4">
                <div class="mb-3 flex items-center gap-2">
                  <Layout class="h-4 w-4 text-primary" />
                  <span class="text-sm font-semibold text-foreground">选择模板</span>
                </div>
                <div class="grid grid-cols-3 gap-3">
                  <button
                    v-for="template in TEMPLATE_LIST"
                    :key="template.name"
                    type="button"
                    class="group rounded-lg border border-border bg-background p-3 text-left transition hover:border-primary hover:bg-primary/5"
                    @click="applyTemplate(template)"
                  >
                    <div class="mb-1 text-sm font-semibold text-foreground group-hover:text-primary">{{ template.name }}</div>
                    <div class="text-xs text-muted-foreground">{{ template.desc }}</div>
                  </button>
                </div>
              </div>
              
              <div class="space-y-2">
                <!-- 系统字段（只读展示） -->
                <div class="mb-3 rounded-lg border border-blue-100 bg-blue-50/50 p-3">
                  <div class="mb-2 flex items-center gap-2">
                    <span class="text-xs font-medium text-blue-700">内置字段</span>
                    <span class="text-xs text-blue-500">（系统自动管理）</span>
                  </div>
                  <div class="grid grid-cols-4 gap-2 text-xs">
                    <div v-for="field in systemFields" :key="field.id" class="rounded bg-white px-2 py-1.5 text-gray-600">
                      <span class="font-medium">{{ field.name }}</span>
                      <span class="ml-1 text-gray-400">{{ field.desc }}</span>
                    </div>
                  </div>
                </div>
                
                <!-- 用户自定义字段 -->
                <div v-if="formValue.field_list.filter(f => !f.is_system_field).length > 0">
                  <div class="mb-2 text-xs font-medium text-gray-500">自定义字段</div>
                  <div
                    v-for="(field, index) in formValue.field_list.filter(f => !f.is_system_field)"
                    :key="field.id || index"
                    class="mb-2 grid grid-cols-[1fr_120px_1fr_92px_36px] items-start gap-2 rounded-md border border-border bg-white p-2"
                  >
                    <div class="space-y-1">
                      <Input v-model="field.name" placeholder="field_name" />
                      <p v-if="errors[`field_${index}`]" class="text-xs text-red-500">{{ errors[`field_${index}`] }}</p>
                    </div>
                    <Select v-model="field.type">
                      <SelectTrigger><SelectValue /></SelectTrigger>
                      <SelectContent>
                        <SelectItem v-for="item in fieldTypeOptions" :key="item.value" :value="item.value">{{ item.label }}</SelectItem>
                      </SelectContent>
                    </Select>
                    <Input v-model="field.desc" placeholder="字段说明" />
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      :class="field.must_required ? 'border-gray-900 bg-gray-900 text-white hover:bg-gray-800 hover:text-white' : ''"
                      @click="field.must_required = !field.must_required"
                    >
                      必填
                    </Button>
                    <Button type="button" variant="ghost" size="icon" @click="removeField(formValue.field_list.findIndex(f => f.id === field.id))">
                      <Trash2 class="h-4 w-4 text-red-500" />
                    </Button>
                  </div>
                </div>
                <div v-else class="rounded-lg border border-dashed border-gray-300 bg-gray-50 p-4 text-center">
                  <p class="text-sm text-gray-400">暂无自定义字段，点击上方「添加字段」创建</p>
                </div>
              </div>
              <p v-if="errors.fields" class="text-sm text-red-500">{{ errors.fields }}</p>
            </div>
            </div>
          </div>

          <div v-else class="min-h-0 flex-1 space-y-6 overflow-y-auto py-4">
            <div class="grid grid-cols-[1fr_220px] gap-4">
              <div class="space-y-2">
                <Label>表名 <span class="text-red-500">*</span></Label>
                <Input v-model="formValue.name" placeholder="例如：customer_profile" />
                <p v-if="errors.name" class="text-sm text-red-500">{{ errors.name }}</p>
              </div>
              <div class="space-y-2">
                <Label>读写模式</Label>
                <Select v-model="formValue.rw_mode">
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="item in rwModeOptions" :key="item.value" :value="item.value">{{ item.label }}</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div class="space-y-2">
              <Label>描述</Label>
              <Textarea v-model="formValue.table_desc" rows="3" placeholder="描述这张表保存什么信息、智能体应该如何理解它" />
            </div>

            <div class="flex items-center justify-between rounded-md border border-border px-3 py-2">
              <div>
                <p class="text-sm font-medium text-foreground">允许 Prompt 调用</p>
                <p class="text-xs text-muted-foreground">关闭后，工作流和智能体不会主动检索该表。</p>
              </div>
              <Switch :checked="!formValue.prompt_disabled" @update:checked="formValue.prompt_disabled = !$event" />
            </div>

            <div class="space-y-3">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-sm font-semibold text-foreground">字段结构</h3>
                  <p class="text-xs text-muted-foreground">字段名用于 API 和行数据键名，请保持稳定。</p>
                </div>
                <Button type="button" variant="outline" size="sm" class="gap-2" @click="addField">
                  <Plus class="h-4 w-4" />字段
                </Button>
              </div>
              <Separator />
              <div class="space-y-2">
                <div
                  v-for="(field, index) in formValue.field_list"
                  :key="field.id || index"
                  class="grid grid-cols-[24px_1fr_120px_1fr_92px_36px] items-start gap-2 rounded-md border border-border bg-muted/20 p-2"
                >
                  <div class="flex h-9 items-center justify-center text-muted-foreground">
                    <GripVertical class="h-4 w-4" />
                  </div>
                  <div class="space-y-1">
                    <Input v-model="field.name" placeholder="field_name" :disabled="field.is_system_field" />
                    <p v-if="errors[`field_${index}`]" class="text-xs text-red-500">{{ errors[`field_${index}`] }}</p>
                  </div>
                  <Select v-model="field.type" :disabled="field.is_system_field">
                    <SelectTrigger><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem v-for="item in fieldTypeOptions" :key="item.value" :value="item.value">{{ item.label }}</SelectItem>
                    </SelectContent>
                  </Select>
                  <Input v-model="field.desc" placeholder="字段说明" :disabled="field.is_system_field" />
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    :disabled="field.is_system_field"
                    :class="field.must_required ? 'border-gray-900 bg-gray-900 text-white hover:bg-gray-800 hover:text-white' : ''"
                    @click="field.must_required = !field.must_required"
                  >
                    {{ field.is_system_field ? '系统' : '必填' }}
                  </Button>
                  <Button type="button" variant="ghost" size="icon" :disabled="field.is_system_field" @click="removeField(index)">
                    <Trash2 class="h-4 w-4 text-red-500" />
                  </Button>
                </div>
              </div>
              <p v-if="errors.fields" class="text-sm text-red-500">{{ errors.fields }}</p>
            </div>
          </div>

          <DialogFooter :class="['mt-4 flex items-center gap-3', isCreateMode ? 'pt-1' : 'gap-2']">
            <Button
              type="button"
              variant="outline"
              :class="isCreateMode ? 'h-10 min-w-20 rounded-lg border-0 bg-muted px-6 text-sm font-semibold text-foreground hover:bg-muted/80' : ''"
              @click="closeForm"
            >
              取消
            </Button>
            <LoadingButton
              type="submit"
              :loading="formBtnLoading"
              :class="isCreateMode ? 'h-10 min-w-20 rounded-lg bg-primary px-6 text-sm font-semibold hover:bg-primary/90' : ''"
            >
              {{ formValue.id ? '确认保存' : '确认' }}
            </LoadingButton>
          </DialogFooter>
        </form>
      </div>
    </DialogScrollContent>
  </Dialog>
</template>
