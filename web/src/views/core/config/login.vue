<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="loading" class="flex flex-col gap-6">
      <div v-for="item in 3" :key="item" class="space-y-4">
        <Skeleton class="h-6 w-32" />
        <Skeleton class="h-4 w-64" />
        <Skeleton class="h-24 w-full" />
      </div>
    </div>

    <!-- Form Content -->
    <form v-else ref="formEl" class="flex flex-col gap-8" @submit.prevent="formSubmit">
      <section class="flex flex-col gap-4">
        <div>
          <h3 class="text-base font-medium">登录与注册</h3>
          <p class="text-sm text-muted-foreground">控制登录验证码、注册能力等基础策略。</p>
        </div>

        <ItemGroup class="overflow-hidden rounded-xl border bg-card divide-y">
          <FormField v-slot="{ value }" name="captcha_enable">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>登录验证码</ItemTitle>
                  <ItemDescription>登录流程是否启用验证码校验。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Switch :checked="value === 1" @update:checked="setFieldValue('captcha_enable', $event ? 1 : 2)" />
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>

          <FormField v-if="values.captcha_enable === 1" v-slot="{ value }" name="captcha_type">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>验证码方式</ItemTitle>
                  <ItemDescription>选择固定验证码类型，或随机从全部类型中选取。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Select :model-value="String(value)"
                      @update:model-value="(next) => next && setFieldValue('captcha_type', Number(next))">
                      <SelectTrigger class="w-44">
                        <SelectValue placeholder="选择验证码类型" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem v-for="option in CAPTCHA_TYPE_OPTIONS" :key="option.value"
                          :value="String(option.value)">
                          {{ option.label }}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>

          <FormField v-slot="{ value }" name="register_enable">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>注册开关</ItemTitle>
                  <ItemDescription>控制用户是否可以自助注册。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Switch :checked="value === 1" @update:checked="setFieldValue('register_enable', $event ? 1 : 2)" />
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>

          <FormField v-slot="{ value }" name="i18n_switch">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>国际化开关</ItemTitle>
                  <ItemDescription>是否显示语言切换入口。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Switch :checked="value === true" @update:checked="setFieldValue('i18n_switch', $event)" />
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>
        </ItemGroup>

        <div class="grid grid-cols-1 gap-8 lg:grid-cols-2">
          <FormField v-slot="{ componentField }" name="projectName">
            <div class="space-y-2">
              <FormLabel>项目名称</FormLabel>
              <FormControl>
                <Input v-bind="componentField" placeholder="Cool Platform" />
              </FormControl>
              <FormDescription>登录页和导航中显示的项目名。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="default_language">
            <div class="space-y-2">
              <FormLabel>默认语言</FormLabel>
              <FormControl>
                <Input v-bind="componentField" placeholder="zh-CN" />
              </FormControl>
              <FormDescription>默认界面语言，如 zh-CN、en-US。</FormDescription>
              <FormMessage />
            </div>
          </FormField>
        </div>

        <!-- 默认注册头像 -->
        <FormField v-slot="{ componentField }" name="avatar">
          <div class="space-y-3">
            <FormLabel>默认注册头像</FormLabel>
            <FormControl>
              <div class="block">
                <FileChooser v-model:value="componentField.modelValue" mode="asset" file-type="image"
                  :show-preview="false" @update:value="componentField['onUpdate:modelValue']">
                  <div
                    class="group relative flex items-center justify-center overflow-hidden rounded-xl bg-muted/30 transition-all duration-300 hover:border-primary/50 hover:bg-muted/50 cursor-pointer w-32 h-32">
                    <!-- 头像已上传时显示预览 -->
                    <template v-if="componentField.modelValue">
                      <img :src="avatarUrl" :alt="'默认头像'"
                        class="absolute inset-0 h-full w-full object-contain p-3" @error="errorImg" />
                      <!-- 悬浮遮罩 -->
                      <div
                        class="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 transition-opacity duration-200 group-hover:opacity-100">
                        <div class="flex flex-col items-center gap-1.5 text-white">
                          <ImagePlus class="h-6 w-6" />
                          <span class="text-xs font-medium">更换头像</span>
                        </div>
                      </div>
                    </template>
                    <!-- 头像未上传时显示占位 -->
                    <template v-else>
                      <div
                        class="flex flex-col items-center gap-2 text-muted-foreground transition-colors group-hover:text-primary">
                        <div class="rounded-full bg-muted p-3 transition-colors group-hover:bg-primary/10">
                          <ImagePlus class="h-6 w-6" />
                        </div>
                        <div class="flex flex-col items-center gap-0.5 text-center">
                          <span class="text-xs font-medium">上传/选择头像</span>
                        </div>
                      </div>
                    </template>
                  </div>
                </FileChooser>
              </div>
            </FormControl>
            <FormDescription>新注册用户默认使用的头像。</FormDescription>
            <FormMessage />
          </div>
        </FormField>
      </section>

      <Separator />
      <!-- Section 2: 默认注册角色/部门 -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <FormField v-slot="{ componentField }" name="role_id">
          <div class="space-y-2">
            <FormLabel>默认注册角色</FormLabel>
            <FormControl>
              <TreeSelect :model-value="componentField.modelValue" :options="options.role" key-field="value"
                label-field="label" children-field="children" placeholder="请选择默认角色" class="w-full" clearable
                @update:model-value="componentField['onUpdate:modelValue']" />
            </FormControl>
            <FormDescription>新用户会自动绑定到选定角色。</FormDescription>
            <FormMessage />
          </div>
        </FormField>

        <FormField v-slot="{ componentField }" name="dept_id">
          <div class="space-y-2">
            <FormLabel>默认注册部门</FormLabel>
            <FormControl>
              <TreeSelect :model-value="componentField.modelValue" :options="options.dept" key-field="value"
                label-field="label" children-field="children" placeholder="请选择默认部门" class="w-full" clearable
                @update:model-value="componentField['onUpdate:modelValue']" />
            </FormControl>
            <FormDescription>新用户默认归属的部门节点。</FormDescription>
            <FormMessage />
          </div>
        </FormField>
      </div>

      <Separator />

      <!-- Section 3: 默认注册岗位 -->
      <FormField v-slot="{ value }" name="post_ids">
        <div class="space-y-2">
          <FormLabel>默认注册岗位</FormLabel>
          <FormControl>
            <div class="grid grid-cols-1 lg:grid-cols-3 gap-3">
              <button v-for="post in options.post" :key="post.value" type="button" :class="[
                'flex items-center gap-2.5 min-h-[44px] px-3.5 py-3 border rounded-[14px] text-left transition-all duration-200',
                (value ?? []).includes(post.value)
                  ? 'border-primary/55 bg-primary/10'
                  : 'border-border bg-background',
              ]" @click="togglePost(post.value)">
                <Checkbox :checked="(value ?? []).includes(post.value)"
                  @update:checked="setPost(post.value, Boolean($event))" />
                <span>{{ post.label }}</span>
              </button>
            </div>
          </FormControl>
          <FormDescription>可选，为新用户预置一个或多个岗位。</FormDescription>
          <FormMessage />
        </div>
      </FormField>

      <Separator />

      <!-- Section 4: MFA 策略 -->
      <section class="flex flex-col gap-4">
        <div>
          <h3 class="text-base font-medium">MFA 策略</h3>
          <p class="text-sm text-muted-foreground">配置自适应多因素认证触发条件。</p>
        </div>

        <ItemGroup class="overflow-hidden rounded-xl border bg-card divide-y">
          <FormField v-slot="{ value }" name="mfa_enable">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>MFA 策略开关</ItemTitle>
                  <ItemDescription>是否启用自适应 MFA 策略评估。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Switch :checked="value === 1" @update:checked="setFieldValue('mfa_enable', $event ? 1 : 2)" />
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>

          <FormField v-slot="{ value }" name="mfa_trigger_new_device">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>新设备触发</ItemTitle>
                  <ItemDescription>检测到新设备时触发 MFA。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Switch :checked="value === 1" :disabled="values.mfa_enable !== 1"
                      @update:checked="setFieldValue('mfa_trigger_new_device', $event ? 1 : 0)" />
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>

          <FormField v-slot="{ value }" name="mfa_trigger_new_ip">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>新 IP 触发</ItemTitle>
                  <ItemDescription>检测到新 IP 地址时触发 MFA。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Switch :checked="value === 1" :disabled="values.mfa_enable !== 1"
                      @update:checked="setFieldValue('mfa_trigger_new_ip', $event ? 1 : 0)" />
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>

          <FormField v-slot="{ value }" name="mfa_trigger_blacklist">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>黑名单触发</ItemTitle>
                  <ItemDescription>IP 在黑名单时强制触发 MFA。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Switch :checked="value === 1" :disabled="values.mfa_enable !== 1"
                      @update:checked="setFieldValue('mfa_trigger_blacklist', $event ? 1 : 0)" />
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>
        </ItemGroup>

        <div class="grid grid-cols-1 gap-8 lg:grid-cols-2">
          <FormField v-slot="{ componentField }" name="mfa_risk_threshold">
            <div class="space-y-2">
              <FormLabel>风险评分阈值</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :disabled="values.mfa_enable !== 1" :min="0" :max="100">
                  <NumberFieldInput placeholder="0-100" />
                </NumberField>
              </FormControl>
              <FormDescription>风险评分超过阈值时触发 MFA（0-100）。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="mfa_trust_days">
            <div class="space-y-2">
              <FormLabel>信任天数</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :disabled="values.mfa_enable !== 1" :min="0">
                  <NumberFieldInput placeholder="可信设备有效期" />
                </NumberField>
              </FormControl>
              <FormDescription>可信设备有效期（天）。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="mfa_methods">
            <div class="space-y-2">
              <FormLabel>验证方式</FormLabel>
              <FormControl>
                <Input v-bind="componentField" :disabled="values.mfa_enable !== 1" placeholder="totp, sms, email" />
              </FormControl>
              <FormDescription>允许的 MFA 验证方式（逗号分隔）。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="mfa_sensitive_actions">
            <div class="space-y-2">
              <FormLabel>敏感操作列表</FormLabel>
              <FormControl>
                <Input v-bind="componentField" :disabled="values.mfa_enable !== 1"
                  placeholder="transfer, delete_account" />
              </FormControl>
              <FormDescription>执行敏感操作时强制触发 MFA（逗号分隔）。</FormDescription>
              <FormMessage />
            </div>
          </FormField>
        </div>
      </section>
    </form>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { useForm } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import { ImagePlus } from 'lucide-vue-next';

import { getDeptTree } from '@/api/core/v1/dept';
import { listPosts } from '@/api/core/v1/post';
import { getRoleTree } from '@/api/core/v1/role';
import { fetchGroupConfig, saveGroupConfig } from '@/composables/useCoreConfiguration';
import { CAPTCHA_TYPE_OPTIONS } from '@/api/core/v1/site';
import { LoginConfigSchema } from '@/api/core/v1/configuration-schema';
import FileChooser from '@/components/FileChooser/index.vue';
import { TreeSelect } from '@/components/tree-select';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from '@/components/ui/item';
import { Input } from '@/components/ui/input';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Switch } from '@/components/ui/switch';
import { Separator } from '@/components/ui/separator';
import { Skeleton } from '@/components/ui/skeleton';
import {
  FormField,
  FormLabel,
  FormControl,
  FormDescription,
  FormMessage,
} from '@/components/ui/form';
import { CONFIG_GROUP_LOGIN } from '@/constants/configuration';
import { getDownloadUrl } from '@/api/storage';
import { errorImg } from '@/utils/hotgo';

const group = ref(CONFIG_GROUP_LOGIN);
const loading = ref(false);
const formEl = ref();
const initialFormValues = ref<any>(null);

const formSchema = toTypedSchema(LoginConfigSchema);

const { handleSubmit, setValues, setFieldValue, values, meta } = useForm({
  validationSchema: formSchema,
  initialValues: {
    register_enable: 1,
    captcha_enable: 1,
    captcha_type: 0,
    avatar: '',
    role_id: null as number | null,
    dept_id: null as number | null,
    post_ids: [] as number[],
    mfa_enable: 2,
    mfa_trigger_new_device: 1,
    mfa_trigger_new_ip: 0,
    mfa_trigger_blacklist: 1,
    mfa_risk_threshold: 50,
    mfa_sensitive_actions: 'transfer,delete_account',
    mfa_methods: 'totp',
    mfa_trust_days: 30,
    i18n_switch: false,
    default_language: 'zh-CN',
    projectName: 'Cool Platform',
  },
});

// 解析头像 URL
const avatarUrl = ref('');
watch(
  () => values.avatar,
  async (key) => {
    if (!key) { avatarUrl.value = ''; return; }
    try {
      const res = await getDownloadUrl(key);
      avatarUrl.value = res.download_url;
    } catch { avatarUrl.value = ''; }
  },
  { immediate: true }
);

const options = ref<{
  role: any[];
  dept: any[];
  post: { label: string; value: number }[];
}>({
  role: [],
  dept: [],
  post: [],
});

function normalizeNumberValue(value: null | undefined | ''): null;
function normalizeNumberValue(value: number): number;
function normalizeNumberValue(value: any): number | null;
function normalizeNumberValue(value: any) {
  if (value === null || value === undefined || value === '') {
    return null;
  }
  const num = Number(value);
  return Number.isNaN(num) ? null : num;
}

function normalizePostIds(value: any) {
  if (value === null || value === undefined || value === '') {
    return [];
  }
  const list = Array.isArray(value) ? value : [value];
  return list.map((item) => Number(item)).filter((item) => !Number.isNaN(item) && item > 0);
}

function normalizeTreeOptions(list: any[]) {
  if (!list?.length) return [];
  return list.map((item) => {
    // 适配后端 DeptTree / RoleTree 结构: { dept/role: { id, name }, children }
    const node = item.dept ?? item.role ?? item;
    return {
      label: node.name ?? node.label ?? node.title ?? '',
      value: Number(node.id ?? node.value),
      children: item.children ? normalizeTreeOptions(item.children) : undefined,
    };
  });
}

async function loadOptions() {
  const [dept, role, post] = await Promise.all([getDeptTree(), getRoleTree(), listPosts()]);
  if (dept) {
    options.value.dept = normalizeTreeOptions([dept]);
  }
  if (role) {
    options.value.role = normalizeTreeOptions([role]);
  }
  if (post.items?.length) {
    options.value.post = post.items.map((item: any) => ({
      label: item.name ?? '',
      value: Number(item.id),
    }));
  }
}

function setPost(value: number, enabled: boolean) {
  const current = values.post_ids ?? [];
  if (enabled) {
    if (!current.includes(value)) {
      setFieldValue('post_ids', [...current, value]);
    }
    return;
  }
  setFieldValue('post_ids', current.filter((item: number) => item !== value));
}

function togglePost(value: number) {
  const current = values.post_ids ?? [];
  setPost(value, !current.includes(value));
}

const formSubmit = handleSubmit(async (formValues) => {
  try {
    await saveGroupConfig(group.value, {
      ...formValues,
      role_id: normalizeNumberValue(formValues.role_id),
      dept_id: normalizeNumberValue(formValues.dept_id),
      post_ids: normalizePostIds(formValues.post_ids),
      mfa_enable: normalizeNumberValue(formValues.mfa_enable),
      mfa_trigger_new_device: normalizeNumberValue(formValues.mfa_trigger_new_device),
      mfa_trigger_new_ip: normalizeNumberValue(formValues.mfa_trigger_new_ip),
      mfa_trigger_blacklist: normalizeNumberValue(formValues.mfa_trigger_blacklist),
      mfa_risk_threshold: normalizeNumberValue(formValues.mfa_risk_threshold),
      mfa_trust_days: normalizeNumberValue(formValues.mfa_trust_days),
    });
    toast.success('更新成功');
    initialFormValues.value = { ...values };
  } catch {
    toast.error('更新失败');
  }
});

async function load() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(group.value);
    setValues({
      register_enable: config.register_enable ?? 1,
      captcha_enable: config.captcha_enable ?? 1,
      captcha_type: config.captcha_type ?? 0,
      avatar: config.avatar ?? '',
      role_id: normalizeNumberValue(config.role_id),
      dept_id: normalizeNumberValue(config.dept_id),
      post_ids: normalizePostIds(config.post_ids),
      mfa_enable: config.mfa_enable ?? 2,
      mfa_trigger_new_device: config.mfa_trigger_new_device ?? 1,
      mfa_trigger_new_ip: config.mfa_trigger_new_ip ?? 0,
      mfa_trigger_blacklist: config.mfa_trigger_blacklist ?? 1,
      mfa_risk_threshold: config.mfa_risk_threshold ?? 50,
      mfa_sensitive_actions: config.mfa_sensitive_actions ?? 'transfer,delete_account',
      mfa_methods: config.mfa_methods ?? 'totp',
      mfa_trust_days: config.mfa_trust_days ?? 30,
      i18n_switch: config.i18n_switch ?? false,
      default_language: config.default_language ?? 'zh-CN',
      projectName: config.projectName ?? 'Cool Platform',
    });
    initialFormValues.value = { ...values };
  } finally {
    loading.value = false;
  }
}

function getDirtyState() {
  if (!initialFormValues.value) return false;
  return JSON.stringify(values) !== JSON.stringify(initialFormValues.value);
}

defineExpose({
  save: formSubmit,
  getDirtyState,
  isValid: meta,
  formEl,
});

onMounted(async () => {
  await Promise.all([load(), loadOptions()]);
});
</script>
