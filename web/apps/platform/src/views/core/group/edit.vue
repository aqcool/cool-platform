<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-128">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑用户组' : '创建用户组' }}
        </DialogTitle>
      </DialogHeader>

      <div class="max-h-[65vh] overflow-y-auto px-1 py-4">
        <form class="space-y-4" @submit.prevent="confirmForm">
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label>类型</Label>
              <Select v-model="formValue.type">
                <SelectTrigger class="h-9 text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="org">组织节点（部门/团队）</SelectItem>
                  <SelectItem value="group">用户组（虚拟授权/协作组）</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div class="space-y-2">
              <Label>上级用户组</Label>
              <TreeSelect
                v-model="formValue.parent_id"
                :options="parentOptions"
                key-field="id"
                label-field="name"
                children-field="children"
                clearable
                placeholder="无（根节点）"
                class="w-full"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label for="group-name">
                名称
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="group-name"
                v-model="formValue.name"
                placeholder="例如：研发中心"
                :class="{ 'border-destructive': errors.name }"
              />
              <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
            </div>

            <div class="space-y-2">
              <Label for="group-code">
                编码
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="group-code"
                v-model="formValue.code"
                placeholder="例如：engineering"
                class="font-mono"
                :class="{ 'border-destructive': errors.code }"
              />
              <p v-if="errors.code" class="text-xs text-destructive">{{ errors.code }}</p>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label>负责人（可选）</Label>
              <Select v-model="formValue.leader_id">
                <SelectTrigger class="h-9 text-xs">
                  <SelectValue placeholder="未设置负责人" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">未设置</SelectItem>
                  <SelectItem
                    v-for="item in leaderOptions"
                    :key="item.value"
                    :value="item.value"
                  >
                    {{ item.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div class="space-y-2">
              <Label for="group-sort">排序</Label>
              <NumberField
                id="group-sort"
                v-model="formValue.sort"
                :min="0"
                :format-options="{ useGrouping: false }"
              >
                <NumberFieldContent>
                  <NumberFieldDecrement />
                  <NumberFieldInput />
                  <NumberFieldIncrement />
                </NumberFieldContent>
              </NumberField>
            </div>
          </div>

          <div class="space-y-2">
            <Label>状态</Label>
            <RadioGroup v-model="formValue.status" class="flex h-9 items-center gap-4">
              <div class="flex items-center space-x-2">
                <RadioGroupItem id="group-status-enabled" :value="1" />
                <Label for="group-status-enabled" class="cursor-pointer font-normal">启用</Label>
              </div>
              <div class="flex items-center space-x-2">
                <RadioGroupItem id="group-status-disabled" :value="2" />
                <Label for="group-status-disabled" class="cursor-pointer font-normal">禁用</Label>
              </div>
            </RadioGroup>
          </div>

          <div class="space-y-2">
            <Label for="group-desc">描述</Label>
            <Textarea
              id="group-desc"
              v-model="formValue.description"
              placeholder="说明该用户组的用途或成员范围（可选）"
              class="h-20 resize-none"
            />
          </div>
        </form>
      </div>

      <DialogFooter>
        <Button variant="outline" :disabled="submitting" @click="closeForm">取消</Button>
        <Button :disabled="!isFormValid || submitting" :loading="submitting" @click="confirmForm">
          确定
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { createGroup, updateGroup, type UserGroup } from '@cool/api/polaris/v1/group';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
} from '@cool/ui/components/ui/number-field';
import { Label } from '@cool/ui/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@cool/ui/components/ui/radio-group';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { TreeSelect } from '@cool/ui/components/tree-select';

const props = withDefaults(
  defineProps<{
    groups?: UserGroup[];
    leaderOptions?: Array<{ value: string; label: string }>;
  }>(),
  {
    groups: () => [],
    leaderOptions: () => [],
  }
);

const emit = defineEmits<{ (e: 'reloadTable'): void }>();

const showModal = ref(false);
const submitting = ref(false);
const errors = ref<{ name?: string; code?: string }>({});

const formValue = ref({
  id: '0',
  parent_id: null as string | null,
  type: 'group' as 'org' | 'group',
  leader_id: '0',
  name: '',
  code: '',
  description: '',
  sort: 0,
  status: 1,
});

const parentOptions = computed(() => {
  const selfId = Number(formValue.value.id) > 0 ? formValue.value.id : '';
  const blocked = new Set<string>();
  const childrenMap = new Map<string, string[]>();
  const byId = new Map<string, { id: string; name: string; parent_id: string; children?: any[] }>();

  for (const g of props.groups) {
    const id = String(g.id);
    const pid = String(g.parent_id || '0');
    byId.set(id, { id, name: g.name, parent_id: pid });
    if (pid !== '0') {
      const list = childrenMap.get(pid) || [];
      list.push(id);
      childrenMap.set(pid, list);
    }
  }
  if (selfId) {
    const queue = [selfId];
    while (queue.length > 0) {
      const curr = queue.shift()!;
      if (blocked.has(curr)) continue;
      blocked.add(curr);
      for (const cid of childrenMap.get(curr) || []) {
        queue.push(cid);
      }
    }
  }

  const roots: Array<{ id: string; name: string; children?: any[] }> = [];
  for (const node of byId.values()) {
    if (blocked.has(node.id)) continue;
    const parent = node.parent_id !== '0' && !blocked.has(node.parent_id) ? byId.get(node.parent_id) : undefined;
    if (parent) {
      if (!parent.children) parent.children = [];
      parent.children.push(node);
    } else {
      roots.push(node);
    }
  }
  return roots;
});

const isFormValid = computed(() => Boolean(formValue.value.name.trim() && formValue.value.code.trim()));

function openModal(record: UserGroup | null, defaultParentId?: string) {
  errors.value = {};
  if (record) {
    formValue.value = {
      id: String(record.id),
      parent_id:
        record.parent_id && String(record.parent_id) !== '0' ? String(record.parent_id) : null,
      type: record.type === 'org' ? 'org' : 'group',
      leader_id:
        record.leader_id && String(record.leader_id) !== '0' ? String(record.leader_id) : '0',
      name: record.name || '',
      code: record.code || '',
      description: record.description || '',
      sort: Number(record.sort || 0),
      status: Number(record.status || 1),
    };
  } else {
    formValue.value = {
      id: '0',
      parent_id: defaultParentId && defaultParentId !== '0' ? defaultParentId : null,
      type: defaultParentId ? 'org' : 'group',
      leader_id: '0',
      name: '',
      code: '',
      description: '',
      sort: 0,
      status: 1,
    };
  }
  showModal.value = true;
}

function closeForm() {
  showModal.value = false;
  errors.value = {};
}

async function confirmForm() {
  errors.value = {};
  if (!formValue.value.name.trim()) {
    errors.value.name = '请输入用户组名称';
  }
  if (!formValue.value.code.trim()) {
    errors.value.code = '请输入用户组编码';
  }
  if (errors.value.name || errors.value.code) {
    return;
  }

  submitting.value = true;
  try {
    const payload = {
      parent_id: formValue.value.parent_id || '0',
      type: formValue.value.type,
      leader_id:
        formValue.value.leader_id && formValue.value.leader_id !== '0'
          ? formValue.value.leader_id
          : '0',
      name: formValue.value.name.trim(),
      code: formValue.value.code.trim(),
      description: formValue.value.description.trim(),
      sort: Number(formValue.value.sort) || 0,
      status: formValue.value.status,
    };
    if (Number(formValue.value.id) > 0) {
      await updateGroup(formValue.value.id, payload);
      toast.success('用户组已更新');
    } else {
      await createGroup(payload);
      toast.success('用户组已创建');
    }
    closeForm();
    emit('reloadTable');
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  } finally {
    submitting.value = false;
  }
}

defineExpose({ openModal });
</script>