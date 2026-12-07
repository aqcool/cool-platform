<script lang="ts" setup>
import { Loader2, Shield } from 'lucide-vue-next';

import { ref } from 'vue';
import { toast } from 'vue-sonner';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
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
import { createPermission, updatePermission } from '@cool/api/polaris/v1/permission';
import type { PermissionGroup } from '@cool/api/types/polaris/v1/permission';
import {
  PermissionState,
  newPermissionState,
  permissionTypeOptions,
  httpMethodOptions,
} from './model';

const props = withDefaults(
  defineProps<{
    groupOptions: PermissionGroup[];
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
const formData = ref<PermissionState>(newPermissionState(null));

function openModal(record: PermissionState | Record<string, any> | null) {
  const next = newPermissionState(record);
  next.app_id = String(record?.app_id ?? props.appId ?? '0');
  formData.value = next;
  visible.value = true;
}

async function handleSubmit() {
  if (!formData.value.name) {
    toast.error('请输入权限名称');
    return;
  }
  if (!formData.value.code) {
    toast.error('请输入权限编码');
    return;
  }

  loading.value = true;
  try {
    const appId = String(formData.value.app_id || props.appId || '0');
    if (formData.value.id) {
      await updatePermission({
        ...formData.value,
        id: String(formData.value.id),
        app_id: appId,
        group_id: String(formData.value.group_id),
      });
      toast.success('更新成功');
    } else {
      await createPermission({
        ...formData.value,
        id: String(formData.value.id),
        app_id: appId,
        group_id: String(formData.value.group_id),
      });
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
    <DialogContent class="sm:max-w-[520px]">
      <DialogHeader>
        <div class="flex items-center gap-2.5">
          <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-primary/10">
            <Shield class="h-4.5 w-4.5 text-primary" />
          </div>
          <div>
            <DialogTitle>{{ formData.id ? '编辑权限' : '新增权限' }}</DialogTitle>
            <DialogDescription class="mt-0.5">
              {{ formData.id ? '修改权限的基本信息与API配置' : '创建一条新的权限记录' }}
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
                <Label for="perm-name" class="text-sm">
                  权限名称 <span class="text-destructive">*</span>
                </Label>
                <Input
                  id="perm-name"
                  v-model="formData.name"
                  placeholder="如: 创建角色"
                  class="h-9"
                />
              </div>
              <div class="flex flex-col gap-1.5">
                <Label for="perm-code" class="text-sm">
                  权限编码 <span class="text-destructive">*</span>
                </Label>
                <Input
                  id="perm-code"
                  v-model="formData.code"
                  placeholder="如: role:create"
                  class="h-9 font-mono text-sm"
                />
              </div>
            </div>
            <div class="grid grid-cols-2 gap-3">
              <div class="flex flex-col gap-1.5">
                <Label for="perm-group" class="text-sm">所属分组</Label>
                <Select v-model="formData.group_id">
                  <SelectTrigger id="perm-group" class="h-9">
                    <SelectValue placeholder="选择分组" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="g in groupOptions" :key="g.id" :value="String(g.id)">
                      {{ g.name }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div class="flex flex-col gap-1.5">
                <Label for="perm-type" class="text-sm">权限类型</Label>
                <Select v-model="formData.type">
                  <SelectTrigger id="perm-type" class="h-9">
                    <SelectValue placeholder="选择类型" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem
                      v-for="opt in permissionTypeOptions"
                      :key="opt.value"
                      :value="String(opt.value)"
                    >
                      {{ opt.label }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
            <div class="flex flex-col gap-1.5">
              <Label for="perm-desc" class="text-sm">描述</Label>
              <Input
                id="perm-desc"
                v-model="formData.description"
                placeholder="简要说明该权限的用途"
                class="h-9"
              />
            </div>
          </div>
        </div>

        <Separator />

        <!-- API Config -->
        <div class="flex flex-col gap-3">
          <div class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            API 配置
          </div>
          <div class="grid gap-3">
            <div class="grid grid-cols-2 gap-3">
              <div class="flex flex-col gap-1.5">
                <Label for="perm-resource" class="text-sm">资源标识</Label>
                <Input
                  id="perm-resource"
                  v-model="formData.resource"
                  placeholder="如: roles"
                  class="h-9 font-mono text-sm"
                />
                <p class="text-[11px] text-muted-foreground">API 资源名称，用于中间件匹配</p>
              </div>
              <div class="flex flex-col gap-1.5">
                <Label for="perm-action" class="text-sm">操作标识</Label>
                <Input
                  id="perm-action"
                  v-model="formData.action"
                  placeholder="如: create"
                  class="h-9 font-mono text-sm"
                />
                <p class="text-[11px] text-muted-foreground">操作类型，如 view / create / delete</p>
              </div>
            </div>
            <div class="grid grid-cols-[1fr_120px] gap-3">
              <div class="flex flex-col gap-1.5">
                <Label for="perm-path" class="text-sm">请求路径</Label>
                <Input
                  id="perm-path"
                  v-model="formData.path"
                  placeholder="/v1/roles/create"
                  class="h-9 font-mono text-sm"
                />
              </div>
              <div class="flex flex-col gap-1.5">
                <Label for="perm-method" class="text-sm">请求方法</Label>
                <Select v-model="formData.method">
                  <SelectTrigger id="perm-method" class="h-9">
                    <SelectValue placeholder="方法" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem
                      v-for="opt in httpMethodOptions"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
          </div>
        </div>

        <Separator />

        <!-- Settings -->
        <div class="flex flex-col gap-3">
          <div class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            其他设置
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="flex flex-col gap-1.5">
              <Label for="perm-sort" class="text-sm">排序</Label>
              <NumberField id="perm-sort" v-model="formData.sort" :min="0">
                <NumberFieldInput class="h-9" />
              </NumberField>
              <p class="text-[11px] text-muted-foreground">数值越小越靠前</p>
            </div>
            <div class="flex flex-col gap-1.5">
              <Label for="perm-status" class="text-sm">状态</Label>
              <Select v-model="formData.status">
                <SelectTrigger id="perm-status" class="h-9">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem :value="1">启用</SelectItem>
                  <SelectItem :value="0">禁用</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
        </div>
      </div>

      <DialogFooter class="gap-2">
        <Button variant="outline" :disabled="loading" @click="visible = false">取消</Button>
        <Button :disabled="loading" @click="handleSubmit">
          <Loader2 v-if="loading" class="mr-1.5 h-4 w-4 animate-spin" />
          {{ formData.id ? '保存修改' : '创建权限' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
