<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useDebounceFn } from '@vueuse/core';
import { toast } from 'vue-sonner';
import type { Role } from '@cool/api/types/polaris/v1/role';
import { updateRole } from '@cool/api/polaris/v1/role';
import {
  fromDatetimeLocalValue,
  newState,
  State,
  toDatetimeLocalValue,
} from '@/views/core/role/model';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
} from '@cool/ui/components/ui/number-field';
import { Switch } from '@cool/ui/components/ui/switch';
import { Textarea } from '@cool/ui/components/ui/textarea';
import DateTimePicker from './components/DateTimePicker.vue';

function snapshotRoleForm(state: State): string {
  return JSON.stringify({
    name: state.name || '',
    key: state.key || '',
    sort: Number(state.sort ?? 0),
    status: state.status,
    remark: state.remark || '',
    valid_from: state.valid_from || '',
    valid_until: state.valid_until || '',
  });
}

const props = withDefaults(
  defineProps<{
    role: Role;
    editable?: boolean;
  }>(),
  {
    editable: true,
  }
);

const emit = defineEmits<{
  (e: 'saved'): void;
}>();

const saving = ref(false);
const saveState = ref<'idle' | 'saving' | 'saved'>('idle');
const pendingAutoSave = ref(false);
const lastRoleId = ref('');
const formValue = ref<State>(newState(null));
const initialSnapshot = ref('');
const errors = ref<{ name?: string; key?: string }>({});

let savedResetTimer: ReturnType<typeof setTimeout> | null = null;

function clearSavedResetTimer() {
  if (savedResetTimer) {
    clearTimeout(savedResetTimer);
    savedResetTimer = null;
  }
}

function scheduleSavedReset() {
  clearSavedResetTimer();
  savedResetTimer = setTimeout(() => {
    saveState.value = 'idle';
    savedResetTimer = null;
  }, 2000);
}

onBeforeUnmount(() => {
  clearSavedResetTimer();
});

const isSuperRole = computed(() => Boolean(props.role.is_builtin) || String(props.role.id) === '1');
const dirty = computed(
  () => Boolean(initialSnapshot.value) && snapshotRoleForm(formValue.value) !== initialSnapshot.value
);

function syncFromRole(record: Role) {
  const next = newState(record);
  next.app_id = String(record.app_id || '0');
  next.valid_from = toDatetimeLocalValue(record.valid_from);
  next.valid_until = toDatetimeLocalValue(record.valid_until);
  formValue.value = next;
  initialSnapshot.value = snapshotRoleForm(next);
  errors.value = {};
}

watch(
  () => props.role,
  (record) => {
    const roleId = String(record.id);
    if (roleId !== lastRoleId.value) {
      lastRoleId.value = roleId;
      pendingAutoSave.value = false;
      clearSavedResetTimer();
      saveState.value = 'idle';
      syncFromRole(record);
      return;
    }
    if (!saving.value && !dirty.value) {
      syncFromRole(record);
    }
  },
  { immediate: true }
);

function validateForm(): boolean {
  errors.value = {};
  let valid = true;
  if (!formValue.value.name?.trim()) {
    errors.value.name = '请输入角色名称';
    valid = false;
  }
  if (!formValue.value.key?.trim()) {
    errors.value.key = '请输入角色编码';
    valid = false;
  }
  const from = fromDatetimeLocalValue(formValue.value.valid_from);
  const until = fromDatetimeLocalValue(formValue.value.valid_until);
  if (from && until && from > until) {
    toast.error('角色生效开始时间不能晚于结束时间');
    valid = false;
  }
  return valid;
}

async function triggerAutoSave() {
  if (!props.editable || !dirty.value) return;
  if (!validateForm()) return;

  if (saving.value) {
    pendingAutoSave.value = true;
    return;
  }

  const savedSnapshot = snapshotRoleForm(formValue.value);
  clearSavedResetTimer();
  saving.value = true;
  saveState.value = 'saving';
  try {
    const form = formValue.value;
    const payload = {
      ...form,
      id: String(props.role.id),
      app_id: String(props.role.app_id || '0'),
      valid_from: fromDatetimeLocalValue(form.valid_from),
      valid_until: fromDatetimeLocalValue(form.valid_until),
    };
    await updateRole(props.role.id, payload);
    initialSnapshot.value = savedSnapshot;
    saveState.value = 'saved';
    scheduleSavedReset();
    emit('saved');
  } catch (err) {
    saveState.value = 'idle';
    toast.error(err instanceof Error ? err.message : '保存角色设置失败');
  } finally {
    saving.value = false;
    if (pendingAutoSave.value) {
      pendingAutoSave.value = false;
      void triggerAutoSave();
    }
  }
}

const debouncedAutoSave = useDebounceFn(() => {
  void triggerAutoSave();
}, 400);
</script>

<template>
  <form class="max-w-4xl space-y-5" @submit.prevent="triggerAutoSave">
    <!-- 卡片 1：基本信息 -->
    <section class="rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="flex items-center justify-between gap-2 border-b border-[var(--hairline)] px-6 py-4">
        <h2 class="text-sm font-semibold text-foreground">基本信息</h2>
        <span v-if="saveState !== 'idle'" class="text-xs text-muted-foreground">
          {{ saveState === 'saving' ? '正在保存...' : '已保存' }}
        </span>
      </div>

      <div class="divide-y divide-[var(--hairline)] px-6">
        <!-- 角色名称 -->
        <div
          class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
        >
          <div class="flex items-center gap-1 md:pt-2">
            <Label for="role-basic-name">角色名称</Label>
            <span class="text-xs text-destructive">*</span>
          </div>
          <div class="space-y-1.5">
            <Input
              id="role-basic-name"
              v-model="formValue.name"
              :disabled="!editable"
              placeholder="请输入角色名称"
              :class="{ 'border-destructive': errors.name }"
              @blur="triggerAutoSave"
            />
            <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
          </div>
        </div>

        <!-- 角色编码 -->
        <div
          class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
        >
          <div class="flex items-center gap-1 md:pt-2">
            <Label for="role-basic-key">角色编码</Label>
            <span class="text-xs text-destructive">*</span>
          </div>
          <div class="space-y-1.5">
            <Input
              id="role-basic-key"
              v-model="formValue.key"
              :disabled="!editable"
              placeholder="请输入角色编码"
              class="font-mono text-xs"
              :class="{ 'border-destructive': errors.key }"
              @blur="triggerAutoSave"
            />
            <p v-if="errors.key" class="text-xs text-destructive">{{ errors.key }}</p>
          </div>
        </div>

        <!-- 排序 -->
        <div
          class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
        >
          <div class="md:pt-2">
            <Label for="role-basic-sort">排序</Label>
          </div>
          <NumberField
            id="role-basic-sort"
            v-model="formValue.sort"
            :disabled="!editable"
            :min="0"
            :step="1"
            class="w-full max-w-44"
            @update:model-value="debouncedAutoSave"
          >
            <NumberFieldContent>
              <NumberFieldDecrement />
              <NumberFieldInput @blur="triggerAutoSave" />
              <NumberFieldIncrement />
            </NumberFieldContent>
          </NumberField>
        </div>

        <!-- 状态 -->
        <div
          class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6"
        >
          <div>
            <Label>状态</Label>
          </div>
          <div class="flex items-center justify-between gap-4">
            <span class="text-xs text-muted-foreground">禁用后该角色下的权限将不再生效。</span>
            <Switch
              :model-value="formValue.status === 1"
              :disabled="!editable || isSuperRole"
              @update:model-value="
                (checked) => {
                  formValue.status = checked ? 1 : 0;
                  void triggerAutoSave();
                }
              "
            />
          </div>
        </div>

        <!-- 备注 -->
        <div
          class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
        >
          <div class="md:pt-2">
            <Label for="role-basic-remark">备注</Label>
          </div>
          <Textarea
            id="role-basic-remark"
            v-model="formValue.remark"
            :disabled="!editable"
            placeholder="请输入备注信息（可选）"
            class="min-h-[84px] resize-none"
            @blur="triggerAutoSave"
          />
        </div>
      </div>
    </section>

    <!-- 卡片 2：角色有效期 -->
    <section class="rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="border-b border-[var(--hairline)] px-6 py-4">
        <h2 class="text-sm font-semibold text-foreground">角色有效期</h2>
        <p class="mt-0.5 text-xs text-muted-foreground">留空表示长期有效</p>
      </div>

      <fieldset :disabled="!editable" class="min-w-0 p-6">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="space-y-1.5">
            <Label for="role-basic-valid-from">生效开始时间</Label>
            <DateTimePicker
              id="role-basic-valid-from"
              v-model="formValue.valid_from"
              default-time="00:00"
              placeholder="选择生效开始时间"
              :disabled="!editable"
              @change="triggerAutoSave"
            />
          </div>
          <div class="space-y-1.5">
            <Label for="role-basic-valid-until">生效结束时间</Label>
            <DateTimePicker
              id="role-basic-valid-until"
              v-model="formValue.valid_until"
              default-time="23:59"
              placeholder="选择生效结束时间"
              :disabled="!editable"
              @change="triggerAutoSave"
            />
          </div>
        </div>
      </fieldset>
    </section>
  </form>
</template>
