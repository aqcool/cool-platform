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
    <form v-else ref="formEl" class="space-y-8" @submit.prevent="formSubmit">
            <FormField v-slot="{ value }" name="captcha_enable">
              <div class="space-y-2">
                <FormLabel>登录验证码</FormLabel>
                <FormControl>
                  <div class="flex flex-wrap gap-2.5">
                    <Button
                      type="button"
                      :variant="value === 1 ? 'default' : 'outline'"
                      @click="setFieldValue('captcha_enable', 1)"
                    >
                      开启
                    </Button>
                    <Button
                      type="button"
                      :variant="value === 2 ? 'default' : 'outline'"
                      @click="setFieldValue('captcha_enable', 2)"
                    >
                      关闭
                    </Button>
                  </div>
                </FormControl>
                <FormDescription>登录流程是否启用验证码校验。</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ value }" name="captcha_type">
              <div class="space-y-2">
                <FormLabel>验证码方式</FormLabel>
                <FormControl>
                  <div class="flex flex-wrap gap-2.5">
                    <Button
                      type="button"
                      :variant="value === 1 ? 'default' : 'outline'"
                      @click="setFieldValue('captcha_type', 1)"
                    >
                      字符
                    </Button>
                    <Button
                      type="button"
                      :variant="value === 2 ? 'default' : 'outline'"
                      @click="setFieldValue('captcha_type', 2)"
                    >
                      算数
                    </Button>
                  </div>
                </FormControl>
                <FormDescription>选择字符验证码或算数验证码。</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ value }" name="register_enable">
              <div class="space-y-2">
                <FormLabel>注册开关</FormLabel>
                <FormControl>
                  <div class="flex flex-wrap gap-2.5">
                    <Button
                      type="button"
                      :variant="value === 1 ? 'default' : 'outline'"
                      @click="setFieldValue('register_enable', 1)"
                    >
                      开启
                    </Button>
                    <Button
                      type="button"
                      :variant="value === 2 ? 'default' : 'outline'"
                      @click="setFieldValue('register_enable', 2)"
                    >
                      关闭
                    </Button>
                  </div>
                </FormControl>
                <FormDescription>控制用户是否可以自助注册。</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <Separator />

            <!-- Section 2: 默认注册头像 -->
            <FormField v-slot="{ componentField }" name="avatar">
              <div class="space-y-3">
                <FormLabel>默认注册头像</FormLabel>
                <FormControl>
                  <div class="block">
                    <FileChooser
                      v-model:value="componentField.modelValue"
                      mode="asset"
                      file-type="image"
                      :show-preview="false"
                      @update:value="componentField['onUpdate:modelValue']"
                    >
                      <div
                        class="group relative flex items-center justify-center overflow-hidden rounded-xl bg-muted/30 transition-all duration-300 hover:border-primary/50 hover:bg-muted/50 cursor-pointer w-32 h-32"
                      >
                        <!-- 头像已上传时显示预览 -->
                        <template v-if="componentField.modelValue">
                          <img
                            :src="buildAccessUrl(componentField.modelValue, { previewPrefix })"
                            :alt="'默认头像'"
                            class="absolute inset-0 h-full w-full object-contain p-3"
                            @error="errorImg"
                          />
                          <!-- 悬浮遮罩 -->
                          <div class="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 transition-opacity duration-200 group-hover:opacity-100">
                            <div class="flex flex-col items-center gap-1.5 text-white">
                              <ImagePlus class="h-6 w-6" />
                              <span class="text-xs font-medium">更换头像</span>
                            </div>
                          </div>
                        </template>
                        <!-- 头像未上传时显示占位 -->
                        <template v-else>
                          <div class="flex flex-col items-center gap-2 text-muted-foreground transition-colors group-hover:text-primary">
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

            <Separator />

            <!-- Section 3: 默认注册角色/部门 -->
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
              <FormField v-slot="{ componentField }" name="role_id">
                <div class="space-y-2">
                  <FormLabel>默认注册角色</FormLabel>
                  <FormControl>
                    <TreeSelect
                      :model-value="componentField.modelValue"
                      :options="options.role"
                      key-field="value"
                      label-field="label"
                      children-field="children"
                      placeholder="请选择默认角色"
                      class="w-full"
                      clearable
                      @update:model-value="componentField['onUpdate:modelValue']"
                    />
                  </FormControl>
                  <FormDescription>新用户会自动绑定到选定角色。</FormDescription>
                  <FormMessage />
                </div>
              </FormField>

              <FormField v-slot="{ componentField }" name="dept_id">
                <div class="space-y-2">
                  <FormLabel>默认注册部门</FormLabel>
                  <FormControl>
                    <TreeSelect
                      :model-value="componentField.modelValue"
                      :options="options.dept"
                      key-field="value"
                      label-field="label"
                      children-field="children"
                      placeholder="请选择默认部门"
                      class="w-full"
                      clearable
                      @update:model-value="componentField['onUpdate:modelValue']"
                    />
                  </FormControl>
                  <FormDescription>新用户默认归属的部门节点。</FormDescription>
                  <FormMessage />
                </div>
              </FormField>
            </div>

            <Separator />

            <!-- Section 4: 默认注册岗位 -->
            <FormField v-slot="{ value }" name="post_ids">
              <div class="space-y-2">
                <FormLabel>默认注册岗位</FormLabel>
                <FormControl>
                  <div class="grid grid-cols-1 lg:grid-cols-3 gap-3">
                    <button
                      v-for="post in options.post"
                      :key="post.value"
                      type="button"
                      :class="[
                        'flex items-center gap-2.5 min-h-[44px] px-3.5 py-3 border rounded-[14px] text-left transition-all duration-200',
                        (value ?? []).includes(post.value)
                          ? 'border-primary/55 bg-primary/10'
                          : 'border-border bg-background',
                      ]"
                      @click="togglePost(post.value)"
                    >
                      <Checkbox
                        :checked="(value ?? []).includes(post.value)"
                        @update:checked="setPost(post.value, Boolean($event))"
                      />
                      <span>{{ post.label }}</span>
                    </button>
                  </div>
                </FormControl>
                <FormDescription>可选，为新用户预置一个或多个岗位。</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <Separator />

            <!-- Section 5: 协议内容 -->
            <h3 class="text-base font-medium">协议内容</h3>
            <p class="text-sm text-muted-foreground">配置注册流程中展示的用户协议与隐私政策。</p>
            <Separator class="my-4" />

            <FormField v-slot="{ componentField }" name="protocol">
              <div class="space-y-2">
                <FormLabel>用户协议</FormLabel>
                <FormControl>
                  <Editor
                    id="protocol"
                    :value="componentField.modelValue"
                    @update:value="componentField['onUpdate:modelValue']"
                    style="height: 320px"
                  />
                </FormControl>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ componentField }" name="policy">
              <div class="space-y-2">
                <FormLabel>隐私政策</FormLabel>
                <FormControl>
                  <Editor
                    id="policy"
                    :value="componentField.modelValue"
                    @update:value="componentField['onUpdate:modelValue']"
                    style="height: 320px"
                  />
                </FormControl>
                <FormMessage />
              </div>
            </FormField>

            <Separator />

            <!-- Section 6: 单点登录 -->
            <h3 class="text-base font-medium">单点登录</h3>
            <p class="text-sm text-muted-foreground">配置 SSO 集成方式、回调地址和 JWT 密钥。</p>
            <Separator class="my-4" />

            <FormField v-slot="{ value }" name="sso_enable">
              <div class="space-y-2">
                <FormLabel>SSO 开关</FormLabel>
                <FormControl>
                  <div class="flex flex-wrap gap-2.5">
                    <Button
                      type="button"
                      :variant="value === 1 ? 'default' : 'outline'"
                      @click="setFieldValue('sso_enable', 1)"
                    >
                      开启
                    </Button>
                    <Button
                      type="button"
                      :variant="value === 2 ? 'default' : 'outline'"
                      @click="setFieldValue('sso_enable', 2)"
                    >
                      关闭
                    </Button>
                  </div>
                </FormControl>
                <FormDescription>决定是否启用单点登录能力。</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
              <FormField v-slot="{ componentField }" name="sso_method">
                <div class="space-y-2">
                  <FormLabel>SSO 方法</FormLabel>
                  <FormControl>
                    <Input v-bind="componentField" placeholder="请输入 SSO 方法" />
                  </FormControl>
                  <FormMessage />
                </div>
              </FormField>

              <FormField v-slot="{ componentField }" name="redirect_url">
                <div class="space-y-2">
                  <FormLabel>SSO 重定向 URL</FormLabel>
                  <FormControl>
                    <Input v-bind="componentField" placeholder="请输入重定向 URL" />
                  </FormControl>
                  <FormMessage />
                </div>
              </FormField>
            </div>

            <FormField v-slot="{ componentField }" name="sso_jwt_secret">
              <div class="space-y-2">
                <FormLabel>SSO JWT 密钥</FormLabel>
                <FormControl>
                  <Input
                    v-bind="componentField"
                    type="password"
                    placeholder="请输入 JWT 密钥"
                  />
                </FormControl>
                <FormMessage />
              </div>
            </FormField>
          </form>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useForm } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import { ImagePlus } from 'lucide-vue-next';

import { getDeptTree } from '@/api/core/v1/dept';
import { listPosts } from '@/api/core/v1/post';
import { getRoleTree } from '@/api/core/v1/role';
import { fetchGroupConfig, saveGroupConfig } from '@/composables/useCoreConfiguration';
import { LoginConfigSchema } from '@/api/core/v1/configuration-schema';
import Editor from '@/components/Editor/editor.vue';
import FileChooser from '@/components/FileChooser/index.vue';
import { TreeSelect } from '@/components/tree-select';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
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
import { useAccessUrl, usePreviewPrefix } from '@/composables/useAccessUrl';
import { errorImg } from '@/utils/hotgo';

const { buildAccessUrl } = useAccessUrl();
const { previewPrefix } = usePreviewPrefix();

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
    captcha_type: 1,
    avatar: '',
    role_id: null as number | null,
    dept_id: null as number | null,
    post_ids: [] as number[],
    protocol: '',
    policy: '',
    sso_enable: 2,
    sso_method: '',
    redirect_url: '',
    sso_jwt_secret: '',
  },
});

const options = ref<{
  role: any[];
  dept: any[];
  post: { label: string; value: number }[];
}>({
  role: [],
  dept: [],
  post: [],
});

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
  return list.map((item) => ({
    ...item,
    label: item.name ?? item.label ?? item.title ?? '',
    value: Number(item.id ?? item.value),
    children: item.children ? normalizeTreeOptions(item.children) : undefined,
  }));
}

async function loadOptions() {
  const [dept, role, post] = await Promise.all([getDeptTree(), getRoleTree(), listPosts()]);
  if (dept.tree !== undefined) {
    options.value.dept = normalizeTreeOptions(dept.tree);
  }
  if (role.tree !== undefined) {
    options.value.role = normalizeTreeOptions(role.tree);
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
      captcha_type: config.captcha_type ?? 1,
      avatar: config.avatar ?? '',
      role_id: normalizeNumberValue(config.role_id),
      dept_id: normalizeNumberValue(config.dept_id),
      post_ids: normalizePostIds(config.post_ids),
      protocol: config.protocol ?? '',
      policy: config.policy ?? '',
      sso_enable: config.sso_enable ?? 2,
      sso_method: config.sso_method ?? '',
      redirect_url: config.redirect_url ?? '',
      sso_jwt_secret: config.sso_jwt_secret ?? '',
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
