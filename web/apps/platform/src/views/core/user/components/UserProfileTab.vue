<script lang="ts" setup>
import { computed, reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { updateAccount } from '@cool/api/polaris/v1/account';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { TreeSelect } from '@cool/ui/components/tree-select';
import { groupOptions, groupTreeOptions } from '../model';

const props = defineProps<{ account: Account }>();
const emit = defineEmits<{ (e: 'saved'): void }>();

type ProfileForm = {
  real_name: string;
  mobile: string;
  email: string;
  primary_group_id: string | null;
  group_ids: string[];
  remark: string;
};

const form = reactive<ProfileForm>(toForm(props.account));
const snapshot = ref(JSON.stringify(form));
const saving = ref(false);

const dirty = computed(() => JSON.stringify(form) !== snapshot.value);

function toForm(account: Account): ProfileForm {
  return {
    real_name: account.real_name || '',
    mobile: account.mobile || '',
    email: account.email || '',
    primary_group_id:
      account.primary_group_id && String(account.primary_group_id) !== '0'
        ? String(account.primary_group_id)
        : null,
    group_ids: (account.group_ids || []).map(String),
    remark: account.remark || '',
  };
}

function resetForm() {
  Object.assign(form, toForm(props.account));
  snapshot.value = JSON.stringify(form);
}

function isGroupSelected(value: number | string) {
  return form.group_ids.includes(String(value));
}

function setPrimaryGroup(value: unknown) {
  const key = value && String(value) !== '0' ? String(value) : null;
  form.primary_group_id = key;
  if (key && !form.group_ids.includes(key)) {
    form.group_ids = [...form.group_ids, key];
  }
}

function setGroup(value: number | string, enabled: boolean) {
  const key = String(value);
  form.group_ids = enabled
    ? [...new Set([...form.group_ids, key])]
    : form.group_ids.filter((item) => item !== key);
  if (!enabled && form.primary_group_id === key) {
    form.primary_group_id = null;
  }
}

async function handleSave() {
  saving.value = true;
  try {
    await updateAccount(props.account.id, {
      ...props.account,
      ...form,
      primary_group_id: form.primary_group_id ?? '0',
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

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatDateTime(value?: string) {
  if (!value) return '—';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`;
}
</script>

<template>
  <div class="max-w-4xl space-y-5">
    <section class="rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="border-b border-[var(--hairline)] px-6 py-4">
        <h2 class="text-sm font-semibold text-foreground">个人资料</h2>
        <p class="mt-0.5 text-xs text-muted-foreground">维护成员的姓名、联系方式与组织归属</p>
      </div>

      <div class="grid grid-cols-1 gap-x-6 gap-y-5 p-6 md:grid-cols-2">
        <div class="space-y-2 md:col-span-2">
          <Label for="profile-real-name">姓名</Label>
          <Input id="profile-real-name" v-model="form.real_name" placeholder="请输入姓名" />
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between gap-2">
            <Label for="profile-mobile">手机号</Label>
            <span
              v-if="account.mobile"
              class="inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium"
              :class="
                account.phone_verified && form.mobile === account.mobile
                  ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                  : 'bg-amber-500/10 text-amber-600 dark:text-amber-400'
              "
            >
              {{ account.phone_verified && form.mobile === account.mobile ? '已验证' : '未验证' }}
            </span>
          </div>
          <Input id="profile-mobile" v-model="form.mobile" placeholder="请输入手机号" />
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between gap-2">
            <Label for="profile-email">邮箱</Label>
            <span
              v-if="account.email"
              class="inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium"
              :class="
                account.email_verified && form.email === account.email
                  ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                  : 'bg-amber-500/10 text-amber-600 dark:text-amber-400'
              "
            >
              {{ account.email_verified && form.email === account.email ? '已验证' : '未验证' }}
            </span>
          </div>
          <Input id="profile-email" v-model="form.email" placeholder="请输入邮箱地址" />
        </div>

        <div class="space-y-2 md:col-span-2">
          <Label>主属组织 / 用户组</Label>
          <TreeSelect
            :model-value="form.primary_group_id"
            :options="groupTreeOptions"
            key-field="id"
            label-field="name"
            children-field="children"
            clearable
            placeholder="未指定主归属"
            class="w-full"
            @update:model-value="setPrimaryGroup"
          />
        </div>

        <div class="space-y-2 md:col-span-2">
          <Label>用户组</Label>
          <div class="flex flex-wrap gap-2 pt-0.5">
            <label
              v-for="item in groupOptions"
              :key="item.value"
              class="inline-flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-1.5 text-sm transition-colors select-none"
              :class="
                isGroupSelected(item.value)
                  ? 'border-foreground/30 bg-muted/60 text-foreground'
                  : 'border-[var(--hairline)] bg-background text-muted-foreground hover:border-foreground/20 hover:text-foreground'
              "
            >
              <Checkbox
                :model-value="isGroupSelected(item.value)"
                @update:model-value="(value) => setGroup(item.value, value === true)"
              />
              <span>{{ item.label }}</span>
            </label>
            <span v-if="groupOptions.length === 0" class="text-sm text-muted-foreground">暂无可选用户组</span>
          </div>
        </div>

        <div class="space-y-2 md:col-span-2">
          <Label for="profile-remark">备注</Label>
          <Textarea
            id="profile-remark"
            v-model="form.remark"
            placeholder="输入补充说明（可选）"
            class="min-h-20 resize-none"
          />
        </div>
      </div>
    </section>

    <section class="rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="border-b border-[var(--hairline)] px-6 py-3.5">
        <h2 class="text-sm font-semibold text-foreground">账号信息</h2>
      </div>
      <dl class="grid grid-cols-2 gap-x-6 gap-y-4 px-6 py-4 md:grid-cols-4">
        <div class="space-y-1">
          <dt class="text-xs text-muted-foreground">用户名</dt>
          <dd class="font-mono text-sm text-foreground">{{ account.username }}</dd>
        </div>
        <div class="space-y-1">
          <dt class="text-xs text-muted-foreground">创建时间</dt>
          <dd class="font-mono text-xs tabular-nums text-foreground/90">
            {{ formatDateTime(account.created_at) }}
          </dd>
        </div>
        <div class="space-y-1">
          <dt class="text-xs text-muted-foreground">更新时间</dt>
          <dd class="font-mono text-xs tabular-nums text-foreground/90">
            {{ formatDateTime(account.updated_at) }}
          </dd>
        </div>
        <div class="space-y-1">
          <dt class="text-xs text-muted-foreground">最近活跃</dt>
          <dd class="font-mono text-xs tabular-nums text-foreground/90">
            {{ formatDateTime(account.last_active_at) }}
          </dd>
        </div>
      </dl>
    </section>

    <div
      v-if="dirty"
      class="sticky bottom-0 z-10 flex items-center justify-between gap-4 rounded-xl border border-[var(--hairline)] bg-surface/95 px-5 py-3 shadow-sm backdrop-blur"
    >
      <div class="flex items-center gap-2 text-sm text-muted-foreground">
        <span class="size-1.5 rounded-full bg-amber-500" />
        <span>有未保存的修改</span>
      </div>
      <div class="flex items-center gap-2">
        <Button variant="outline" size="sm" class="h-8" :disabled="saving" @click="resetForm">
          放弃
        </Button>
        <Button size="sm" class="h-8" :disabled="saving" @click="handleSave">
          {{ saving ? '保存中...' : '保存更改' }}
        </Button>
      </div>
    </div>
  </div>
</template>
