<script lang="ts" setup>
import { computed, reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import type { Account } from '@/api/types/core/v1/account';
import { updateAccount } from '@/api/core/v1/account';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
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
import { TreeSelect } from '@/components/tree-select';
import { deptTreeOptions, postOptions, sexOptions } from '../model';

const props = defineProps<{ account: Account }>();
const emit = defineEmits<{ (e: 'saved'): void }>();

type ProfileForm = {
  real_name: string;
  sex: number;
  mobile: string;
  email: string;
  dept_id: string | null;
  post_ids: string[];
  remark: string;
};

const form = reactive<ProfileForm>(toForm(props.account));
const snapshot = ref(JSON.stringify(form));
const saving = ref(false);

const dirty = computed(() => JSON.stringify(form) !== snapshot.value);

function toForm(account: Account): ProfileForm {
  return {
    real_name: account.real_name || '',
    sex: Number(account.sex) || 0,
    mobile: account.mobile || '',
    email: account.email || '',
    dept_id: account.dept_id && account.dept_id !== '0' ? String(account.dept_id) : null,
    post_ids: (account.post_ids || []).map(String),
    remark: account.remark || '',
  };
}

function resetForm() {
  Object.assign(form, toForm(props.account));
  snapshot.value = JSON.stringify(form);
}

function isPostSelected(value: number | string) {
  return form.post_ids.includes(String(value));
}

function setPost(value: number | string, enabled: boolean) {
  const key = String(value);
  form.post_ids = enabled
    ? [...new Set([...form.post_ids, key])]
    : form.post_ids.filter((item) => item !== key);
}

async function handleSave() {
  saving.value = true;
  try {
    await updateAccount(props.account.id, {
      ...props.account,
      ...form,
      dept_id: form.dept_id ?? '0',
    });
    toast.success('已保存');
    emit('saved');
  } catch (error: any) {
    toast.error(error?.message || '保存失败');
  } finally {
    saving.value = false;
  }
}

watch(
  () => props.account,
  () => resetForm()
);

function formatDateTime(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}
</script>

<template>
  <div class="space-y-6">
    <section class="space-y-3">
      <h3 class="text-sm font-medium">资料</h3>
      <div class="grid grid-cols-1 gap-4 rounded-lg border bg-card p-4 md:grid-cols-2">
        <div class="space-y-2">
          <Label for="profile-real-name">姓名</Label>
          <Input id="profile-real-name" v-model="form.real_name" />
        </div>
        <div class="space-y-2">
          <Label>性别</Label>
          <Select v-model="form.sex">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="未设置" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="item in sexOptions" :key="item.value" :value="item.value">
                {{ item.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="space-y-2">
          <Label for="profile-mobile">手机号</Label>
          <Input id="profile-mobile" v-model="form.mobile" />
        </div>
        <div class="space-y-2">
          <Label for="profile-email">邮箱</Label>
          <Input id="profile-email" v-model="form.email" />
        </div>
        <div class="space-y-2">
          <Label>所属部门</Label>
          <TreeSelect
            v-model="form.dept_id"
            :options="deptTreeOptions"
            key-field="id"
            label-field="name"
            children-field="children"
            clearable
            placeholder="未分配"
            class="w-full"
          />
        </div>
        <div class="space-y-2">
          <Label>岗位</Label>
          <div class="flex min-h-9 flex-wrap gap-x-4 gap-y-2 rounded-md border px-3 py-2">
            <label
              v-for="item in postOptions"
              :key="item.value"
              class="flex items-center gap-2 text-sm"
            >
              <Checkbox
                :model-value="isPostSelected(item.value)"
                @update:model-value="(value) => setPost(item.value, value === true)"
              />
              {{ item.label }}
            </label>
            <span v-if="postOptions.length === 0" class="text-sm text-muted-foreground">暂无岗位</span>
          </div>
        </div>
        <div class="space-y-2 md:col-span-2">
          <Label for="profile-remark">备注</Label>
          <Textarea id="profile-remark" v-model="form.remark" class="h-20 resize-none" />
        </div>
      </div>
    </section>

    <section class="space-y-3">
      <h3 class="text-sm font-medium">账号</h3>
      <dl class="grid grid-cols-2 gap-4 rounded-lg border bg-card p-4 text-sm md:grid-cols-4">
        <div class="space-y-1">
          <dt class="text-xs text-muted-foreground">用户名</dt>
          <dd class="font-mono">{{ account.username }}</dd>
        </div>
        <div class="space-y-1">
          <dt class="text-xs text-muted-foreground">创建时间</dt>
          <dd>{{ formatDateTime(account.created_at) }}</dd>
        </div>
        <div class="space-y-1">
          <dt class="text-xs text-muted-foreground">更新时间</dt>
          <dd>{{ formatDateTime(account.updated_at) }}</dd>
        </div>
        <div class="space-y-1">
          <dt class="text-xs text-muted-foreground">最近活跃</dt>
          <dd>{{ formatDateTime(account.last_active_at) }}</dd>
        </div>
      </dl>
    </section>

    <div
      v-if="dirty"
      class="sticky bottom-0 z-10 flex items-center justify-between gap-4 rounded-lg border bg-background/95 px-4 py-3 shadow-sm backdrop-blur"
    >
      <span class="text-sm text-muted-foreground">有未保存的修改</span>
      <div class="flex gap-2">
        <Button variant="outline" size="sm" :disabled="saving" @click="resetForm">放弃</Button>
        <Button size="sm" :disabled="saving" @click="handleSave">
          {{ saving ? '保存中...' : '保存' }}
        </Button>
      </div>
    </div>
  </div>
</template>
