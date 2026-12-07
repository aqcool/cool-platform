<script lang="ts" setup>
import { Folder, Loader2 } from 'lucide-vue-next';

import { ref } from 'vue';
import { toast } from 'vue-sonner';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Separator } from '@cool/ui/components/ui/separator';
import { NumberField, NumberFieldInput } from '@cool/ui/components/ui/number-field';
import { createPermissionGroup, updatePermissionGroup } from '@cool/api/polaris/v1/permission';
import { PermissionGroupState, newPermissionGroupState } from './model';

const props = withDefaults(
  defineProps<{
    appId?: string;
  }>(),
  {
    appId: '0',
  }
);

const emit = defineEmits<{
  'reload-table': [];
}>();

const visible = ref(false);
const loading = ref(false);
const formData = ref<PermissionGroupState>(newPermissionGroupState(null));

function openModal(record: PermissionGroupState | Record<string, any> | null) {
  const next = newPermissionGroupState(record);
  next.app_id = String(record?.app_id ?? props.appId ?? '0');
  formData.value = next;
  visible.value = true;
}

async function handleSubmit() {
  if (!formData.value.name) {
    toast.error('请输入分组名称');
    return;
  }
  if (!formData.value.code) {
    toast.error('请输入分组编码');
    return;
  }

  loading.value = true;
  try {
    const appId = String(formData.value.app_id || props.appId || '0');
    if (formData.value.id) {
      await updatePermissionGroup({ ...formData.value, id: String(formData.value.id), app_id: appId });
      toast.success('更新成功');
    } else {
      await createPermissionGroup({ ...formData.value, id: String(formData.value.id), app_id: appId });
      toast.success('创建成功');
    }
    visible.value = false;
    emit('reload-table');
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  } finally {
    loading.value = false;
  }
}

defineExpose({ openModal });
</script>

<template>
  <Dialog v-model:open="visible">
    <DialogContent class="sm:max-w-[480px]">
      <DialogHeader>
        <div class="flex items-center gap-2.5">
          <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-primary/10">
            <Folder class="h-4.5 w-4.5 text-primary" />
          </div>
          <div>
            <DialogTitle>{{ formData.id ? '编辑分组' : '新增分组' }}</DialogTitle>
            <DialogDescription class="mt-0.5">
              {{ formData.id ? '修改权限分组的基本信息' : '创建一个新的权限分组' }}
            </DialogDescription>
          </div>
        </div>
      </DialogHeader>

      <div class="flex flex-col gap-5 py-2">
        <!-- Basic Info -->
        <div class="flex flex-col gap-3">
          <div class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            基本信息
          </div>
          <div class="grid gap-3">
            <div class="grid grid-cols-2 gap-3">
              <div class="flex flex-col gap-1.5">
                <Label for="group-name" class="text-sm">
                  分组名称 <span class="text-destructive">*</span>
                </Label>
                <Input
                  id="group-name"
                  v-model="formData.name"
                  placeholder="如: 系统管理"
                  class="h-9"
                />
              </div>
              <div class="flex flex-col gap-1.5">
                <Label for="group-code" class="text-sm">
                  分组编码 <span class="text-destructive">*</span>
                </Label>
                <Input
                  id="group-code"
                  v-model="formData.code"
                  placeholder="如: system"
                  class="h-9 font-mono text-sm"
                />
              </div>
            </div>
            <div class="flex flex-col gap-1.5">
              <Label for="group-desc" class="text-sm">描述</Label>
              <Input
                id="group-desc"
                v-model="formData.description"
                placeholder="简要说明该分组的用途"
                class="h-9"
              />
            </div>
          </div>
        </div>

        <Separator />

        <!-- Settings -->
        <div class="flex flex-col gap-3">
          <div class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            其他设置
          </div>
          <div class="flex flex-col gap-1.5">
            <Label for="group-sort" class="text-sm">排序</Label>
            <NumberField id="group-sort" v-model="formData.sort" :min="0">
              <NumberFieldInput class="h-9" />
            </NumberField>
            <p class="text-[11px] text-muted-foreground">数值越小越靠前</p>
          </div>
        </div>
      </div>

      <DialogFooter class="gap-2">
        <Button variant="outline" :disabled="loading" @click="visible = false">取消</Button>
        <Button :disabled="loading" @click="handleSubmit">
          <Loader2 v-if="loading" class="mr-1.5 h-4 w-4 animate-spin" />
          {{ formData.id ? '保存修改' : '创建分组' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
