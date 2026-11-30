<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-140">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑租户' : '添加租户' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[60vh] overflow-y-auto">
        <form ref="formRef" class="space-y-4">
          <!-- 租户名称 & Slug -->
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label for="name">
                租户名称
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="name"
                v-model="formValue.name"
                placeholder="请输入租户名称"
                :class="{ 'border-destructive': errors.name }"
              />
              <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
            </div>
            <div class="space-y-2">
              <Label for="slug">
                租户标识
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="slug"
                v-model="formValue.slug"
                placeholder="请输入唯一标识（slug）"
                class="font-mono"
                :class="{ 'border-destructive': errors.slug }"
              />
              <p v-if="errors.slug" class="text-xs text-destructive">{{ errors.slug }}</p>
            </div>
          </div>

          <!-- 类型 & 状态 -->
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label>租户类型</Label>
              <RadioGroup v-model="formValue.type" class="flex gap-4 h-9 items-center">
                <div class="flex items-center space-x-2">
                  <RadioGroupItem :value="1" id="type-enterprise" />
                  <Label for="type-enterprise" class="cursor-pointer font-normal">企业</Label>
                </div>
                <div class="flex items-center space-x-2">
                  <RadioGroupItem :value="2" id="type-individual" />
                  <Label for="type-individual" class="cursor-pointer font-normal">个人</Label>
                </div>
              </RadioGroup>
            </div>
            <div class="space-y-2">
              <Label>状态</Label>
              <RadioGroup v-model="formValue.status" class="flex gap-4 h-9 items-center">
                <div class="flex items-center space-x-2">
                  <RadioGroupItem :value="1" id="status-normal" />
                  <Label for="status-normal" class="cursor-pointer font-normal">正常</Label>
                </div>
                <div class="flex items-center space-x-2">
                  <RadioGroupItem :value="2" id="status-suspended" />
                  <Label for="status-suspended" class="cursor-pointer font-normal">暂停</Label>
                </div>
              </RadioGroup>
            </div>
          </div>

          <!-- Logo -->
          <div class="space-y-2">
            <Label for="logo">Logo URL</Label>
            <Input id="logo" v-model="formValue.logo" placeholder="请输入 Logo 地址（可选）" />
          </div>

          <!-- 最大用户数 & 最大存储空间 -->
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label for="max_users">最大用户数</Label>
              <NumberField id="max_users" v-model="formValue.max_users" :min="1">
                <NumberFieldInput placeholder="100" />
              </NumberField>
            </div>
            <div class="space-y-2">
              <Label for="max_storage">最大存储 (GB)</Label>
              <NumberField id="max_storage" v-model="formValue.max_storage" :min="1">
                <NumberFieldInput placeholder="10" />
              </NumberField>
            </div>
          </div>

          <!-- 过期时间 -->
          <div class="space-y-2">
            <Label>过期时间</Label>
            <div class="flex items-center gap-2">
              <Popover>
                <PopoverTrigger as-child>
                  <Button
                    variant="outline"
                    :class="
                      cn(
                        'flex-1 justify-start text-left font-normal',
                        !formValue.expire_at && 'text-muted-foreground'
                      )
                    "
                  >
                    <CalendarIcon class="mr-2 h-4 w-4" />
                    {{ dateDisplay }}
                  </Button>
                </PopoverTrigger>
                <PopoverContent class="w-auto p-0" align="start">
                  <Calendar
                    v-model="calendarDate"
                    initial-focus
                    @update:model-value="handleDateSelect"
                  />
                </PopoverContent>
              </Popover>
              <Button
                v-if="formValue.expire_at"
                variant="ghost"
                size="icon"
                class="shrink-0 h-9 w-9"
                @click="handleClear"
              >
                <X class="h-4 w-4" />
              </Button>
            </div>
            <p class="text-xs text-muted-foreground">留空表示永不过期</p>
          </div>
        </form>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="closeForm" :disabled="formBtnLoading">取消</Button>
        <Button
          @click="confirmForm"
          :loading="formBtnLoading"
          :disabled="!isFormValid || formBtnLoading"
        >
          确定
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { createTenant, updateTenant } from '@/api/core/v1/tenant';
import { newTenant, type TenantForm } from './schema';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Calendar } from '@/components/ui/calendar';
import { CalendarIcon, X } from 'lucide-vue-next';
import { cn } from '@/lib/utils';
import { parseDate } from '@internationalized/date';
import { toDate } from 'reka-ui/date';

const emit = defineEmits(['reloadTable']);

const showModal = ref(false);
const formValue = ref<TenantForm>(newTenant());
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ name?: string; slug?: string }>({});

// 日期选择器内部状态
const calendarDate = ref<ReturnType<typeof parseDate> | undefined>();

const dateDisplay = computed(() => {
  if (!formValue.value.expire_at) return '选择过期时间';
  const d = new Date(formValue.value.expire_at);
  if (Number.isNaN(d.getTime())) return '选择过期时间';
  return d.toLocaleDateString('zh-CN');
});

function syncFromExpireAt() {
  if (formValue.value.expire_at) {
    const d = new Date(formValue.value.expire_at);
    if (!Number.isNaN(d.getTime())) {
      const yyyy = d.getFullYear();
      const mm = String(d.getMonth() + 1).padStart(2, '0');
      const dd = String(d.getDate()).padStart(2, '0');
      calendarDate.value = parseDate(`${yyyy}-${mm}-${dd}`);
      return;
    }
  }
  calendarDate.value = undefined;
}

function handleDateSelect(val: any) {
  if (!val) return;
  const date = toDate(val);
  date.setHours(0, 0, 0, 0);
  formValue.value.expire_at = date.toISOString().replace('Z', '').split('.')[0];
}

function handleClear() {
  formValue.value.expire_at = '';
  calendarDate.value = undefined;
}

const isFormValid = computed(
  () => !!formValue.value.name?.trim() && !!formValue.value.slug?.trim()
);

function validateForm(): boolean {
  errors.value = {};
  let isValid = true;
  if (!formValue.value.name?.trim()) {
    errors.value.name = '请输入租户名称';
    isValid = false;
  }
  if (!formValue.value.slug?.trim()) {
    errors.value.slug = '请输入租户标识';
    isValid = false;
  }
  return isValid;
}

async function confirmForm(e?: Event) {
  e?.preventDefault();
  if (!validateForm()) {
    toast.error('请填写完整信息');
    return;
  }
  formBtnLoading.value = true;
  try {
    if (Number(formValue.value.id) > 0) {
      await updateTenant(formValue.value.id, {
        ...formValue.value,
        id: String(formValue.value.id),
      });
    } else {
      await createTenant({ ...formValue.value, id: String(formValue.value.id) });
    }
    toast.success('操作成功');
    closeForm();
    emit('reloadTable');
  } finally {
    formBtnLoading.value = false;
  }
}

function closeForm() {
  showModal.value = false;
  errors.value = {};
}

function openModal(state: TenantForm | Record<string, any> | null) {
  showModal.value = true;
  errors.value = {};
  formValue.value = newTenant(state || undefined);
  syncFromExpireAt();
}

defineExpose({ openModal });
</script>
