<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-[700px] max-h-[90vh]">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formParams.id) > 0 ? '编辑菜单 - ' + formParams.title : '添加菜单' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[70vh] overflow-y-auto">
        <div v-if="loading" class="flex items-center justify-center py-8">
          <Spinner />
          <span class="ml-2 text-muted-foreground">请稍候...</span>
        </div>

        <form v-else ref="formRef" class="space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <!-- 菜单类型 -->
            <div class="space-y-2">
              <Label>菜单类型</Label>
              <ToggleGroup
                type="single"
                variant="outline"
                :model-value="String(formParams.type)"
                @update:model-value="
                  (v) => {
                    if (v) formParams.type = Number(v) as MenuType;
                  }
                "
              >
                <ToggleGroupItem
                  v-for="menuType in menuTypeOptions"
                  :key="menuType.value"
                  :value="String(menuType.value)"
                >
                  {{ menuType.label }}
                </ToggleGroupItem>
              </ToggleGroup>
            </div>

            <!-- 上级目录 -->
            <div class="space-y-2">
              <Label for="pid">上级目录</Label>
              <TreeSelect
                id="pid"
                v-model="formParams.pid"
                :options="filterTreeOption"
                key-field="id"
                label-field="title"
                children-field="children"
                clearable
                placeholder="请选择上级目录"
                class="w-full"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <!-- 名称 -->
            <div class="space-y-2">
              <Label for="title">
                {{ titleLabel }}
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="title"
                v-model="formParams.title"
                placeholder="请输入"
                :class="{ 'border-destructive': errors.title }"
              />
              <p v-if="errors.title" class="text-sm text-destructive">{{ errors.title }}</p>
            </div>

            <!-- 图标 -->
            <div class="space-y-2">
              <Label for="icon">菜单图标</Label>
              <IconPicker id="icon" v-model="formParams.icon" class="w-full" />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <!-- 路由地址 -->
            <div class="space-y-2">
              <Label for="path">
                路由地址
                <span v-if="formParams.type === 2" class="text-destructive">*</span>
              </Label>
              <Input
                id="path"
                v-model="formParams.path"
                placeholder="如：/user"
                :class="{ 'border-destructive': errors.path }"
              />
              <p v-if="errors.path" class="text-sm text-destructive">{{ errors.path }}</p>
            </div>

            <!-- 路由别名 -->
            <div class="space-y-2">
              <Label for="name">
                路由别名
                <span v-if="formParams.type === 2" class="text-destructive">*</span>
              </Label>
              <Input
                id="name"
                v-model="formParams.name"
                placeholder="路由配置中的 name 字段"
                :class="{ 'border-destructive': errors.name }"
              />
              <p v-if="errors.name" class="text-sm text-destructive">{{ errors.name }}</p>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <!-- 组件（目录类型） -->
            <div v-if="formParams.type === 1" class="space-y-2">
              <Label for="component">
                目录组件
                <span class="text-destructive">*</span>
              </Label>
              <Select v-model="formParams.component">
                <SelectTrigger :class="{ 'border-destructive': errors.component }">
                  <SelectValue placeholder="请选择目录组件" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem
                    v-for="item in menuComponentOptions"
                    :key="item.value"
                    :value="item.value"
                  >
                    {{ item.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <p v-if="errors.component" class="text-sm text-destructive">{{ errors.component }}</p>
            </div>

            <!-- 组件路径（菜单类型） -->
            <div v-if="formParams.type === 2" class="space-y-2">
              <Label for="component">
                组件路径
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="component"
                v-model="formParams.component"
                placeholder="如：/system/menu/menu"
                :class="{ 'border-destructive': errors.component }"
              />
              <p v-if="errors.component" class="text-sm text-destructive">{{ errors.component }}</p>
              <p v-else class="text-xs text-muted-foreground">填 Vue 组件路径</p>
            </div>

            <!-- 默认跳转（目录类型） -->
            <div v-if="formParams.type === 1" class="space-y-2">
              <Label for="redirect">默认跳转</Label>
              <Input id="redirect" v-model="formParams.redirect" placeholder="默认路由跳转地址" />
              <p class="text-xs text-muted-foreground">当目录下存在多个同级菜单时适用</p>
            </div>
          </div>

          <div class="border-t pt-4">
            <p class="text-sm text-muted-foreground mb-4">功能设置</p>

            <div class="grid grid-cols-2 gap-4">
              <!-- 菜单排序 -->
              <div class="space-y-2">
                <Label for="sort">菜单排序</Label>
                <NumberField id="sort" v-model="formParams.sort" :min="0" :step="1" class="w-full">
                  <NumberFieldContent>
                    <NumberFieldDecrement />
                    <NumberFieldInput />
                    <NumberFieldIncrement />
                  </NumberFieldContent>
                </NumberField>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4 mt-4">
              <!-- 内嵌链接 -->
              <div class="space-y-2">
                <Label>内嵌链接</Label>
                <div class="flex gap-2">
                  <Select v-model="formParams.is_frame" class="w-[100px]">
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem :value="1">是</SelectItem>
                      <SelectItem :value="0">否</SelectItem>
                    </SelectContent>
                  </Select>
                  <Input
                    v-model="formParams.frame_src"
                    placeholder="格式：http://www.xxx.cn"
                    class="flex-1"
                    :class="{ 'border-destructive': errors.frame_src }"
                  />
                </div>
                <p v-if="errors.frame_src" class="text-sm text-destructive">
                  {{ errors.frame_src }}
                </p>
              </div>

              <!-- 菜单状态 -->
              <div class="space-y-2">
                <Label>菜单状态</Label>
                <ToggleGroup
                  type="single"
                  variant="outline"
                  :model-value="String(formParams.status)"
                  @update:model-value="
                    (v) => {
                      if (v) formParams.status = Number(v) as MenuStatus;
                    }
                  "
                >
                  <ToggleGroupItem
                    v-for="status in statusOptions"
                    :key="status.value"
                    :value="String(status.value)"
                  >
                    {{ status.label }}
                  </ToggleGroupItem>
                </ToggleGroup>
              </div>
            </div>
          </div>

          <!-- 高级选项 -->
          <div class="space-y-2">
            <Label>高级选项</Label>
            <div class="flex flex-wrap gap-4">
              <div class="flex items-center space-x-2">
                <Checkbox
                  id="keep_alive"
                  :model-value="keepAliveChecked"
                  @update:model-value="keepAliveChecked = $event"
                />
                <Label for="keep_alive" class="cursor-pointer">缓存路由</Label>
              </div>
              <div class="flex items-center space-x-2">
                <Checkbox
                  id="hidden"
                  :model-value="hiddenChecked"
                  @update:model-value="hiddenChecked = $event"
                />
                <Label for="hidden" class="cursor-pointer">隐藏菜单</Label>
              </div>
              <div class="flex items-center space-x-2">
                <Checkbox
                  id="always_show"
                  :model-value="alwaysShowChecked"
                  @update:model-value="alwaysShowChecked = $event"
                />
                <Label for="always_show" class="cursor-pointer">总是显示父菜单</Label>
              </div>
              <div class="flex items-center space-x-2">
                <Checkbox
                  id="affix"
                  :model-value="affixChecked"
                  @update:model-value="affixChecked = $event"
                />
                <Label for="affix" class="cursor-pointer">页签固定</Label>
              </div>
              <div class="flex items-center space-x-2">
                <Checkbox
                  id="is_root"
                  :model-value="isRootChecked"
                  @update:model-value="isRootChecked = $event"
                />
                <Label for="is_root" class="cursor-pointer">根路由</Label>
              </div>
            </div>
          </div>
        </form>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="closeForm" :disabled="formLoading">关闭</Button>
        <Button variant="outline" @click="handleReset" :disabled="formLoading">重置</Button>
        <Button @click="formSubmit" :loading="formLoading">
          {{ Number(formParams.id) > 0 ? '确认修改' : '确认添加' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { cloneDeep } from 'lodash-es';
import { newState, State, defaultState, type MenuType, type MenuStatus } from './model';
import { createMenu, updateMenu } from '@/api/core/v1/menu';
import type { Menu } from '@/api/shared/types';
import { useDictStore } from '@/store/modules/dict';
import { findTreeNode } from '@/utils';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldInput,
  NumberFieldDecrement,
  NumberFieldIncrement,
} from '@/components/ui/number-field';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { Checkbox } from '@/components/ui/checkbox';
import { Spinner } from '@/components/ui/spinner';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { TreeSelect } from '@/components/tree-select';
import IconPicker from '@/components/icon-picker/index.vue';

const props = defineProps<{
  treeData?: any[];
}>();
const emit = defineEmits(['reloadTable']);
const dict = useDictStore();

const loading = ref(false);
const showModal = ref(false);
const formParams = ref<State>({ ...defaultState });
const formRef = ref<HTMLFormElement>();
const formLoading = ref(false);
const errors = ref<FormErrors>({});

const titleLabel = computed(() => {
  const type = formParams.value.type;
  if (type === 1) return '目录名称';
  return '菜单名称';
});

const menuTypeOptions = [
  { label: '目录', value: 1 },
  { label: '菜单', value: 2 },
];

const statusOptions = [
  { label: '正常', value: 1 },
  { label: '停用', value: 0 },
];

const layoutComponentOptions = [
  { label: '中后台布局', value: 'LAYOUT' },
  { label: '空白布局', value: 'BLANK' },
  { label: '聊天布局', value: 'CHAT_LAYOUT' },
  { label: '内嵌页面', value: 'IFRAME' },
];

const menuComponentOptions = computed(() => {
  const options = dict.getOptionUnRef('sys_menu_component') || [];
  const values = new Set(options.map((item: any) => item.value));
  return [...options, ...layoutComponentOptions.filter((item) => !values.has(item.value))];
});

type BooleanFlagField = keyof Pick<
  State,
  'keep_alive' | 'hidden' | 'always_show' | 'affix' | 'is_root'
>;
type CheckboxValue = boolean | 'indeterminate';

function booleanFlag(field: BooleanFlagField) {
  return computed<CheckboxValue>({
    get: () => formParams.value[field] === 1,
    set: (checked) => {
      formParams.value[field] = checked === true ? 1 : 0;
    },
  });
}

const keepAliveChecked = booleanFlag('keep_alive');
const hiddenChecked = booleanFlag('hidden');
const alwaysShowChecked = booleanFlag('always_show');
const affixChecked = booleanFlag('affix');
const isRootChecked = booleanFlag('is_root');

const filterTreeOption = computed(() => {
  const list = cloneDeep(props.treeData || []) as any[];
  for (const item of list) {
    if (item.id === formParams.value.id) {
      item.disabled = true;
      setChildrenDisabled(item.children);
    } else if (item.children) {
      const found = findItemById(item.children, formParams.value.id);
      if (found) {
        found.disabled = true;
        setChildrenDisabled(found.children);
      }
    }
  }
  return list;
});

function setChildrenDisabled(children: any[]) {
  if (!children) return;
  for (const child of children) {
    child.disabled = true;
    if (child.children) {
      setChildrenDisabled(child.children);
    }
  }
}

function findItemById(children: any[], id: string | number): any {
  if (!children) return null;
  for (const item of children) {
    if (String(item.id) === String(id)) return item;
    if (item.children) {
      const found = findItemById(item.children, id);
      if (found) return found;
    }
  }
  return null;
}

interface FormErrors {
  title?: string;
  path?: string;
  name?: string;
  component?: string;
  frame_src?: string;
}

function validateForm(): boolean {
  const e: FormErrors = {};
  const form = formParams.value;

  // 名称始终必填
  if (!form.title?.trim()) {
    e.title = '请输入名称';
  }

  // 菜单类型(type=2)：路由地址、路由别名、组件路径必填
  if (form.type === 2) {
    if (!form.path?.trim()) {
      e.path = '请输入路由地址';
    }
    if (!form.name?.trim()) {
      e.name = '请输入路由别名';
    }
    if (!form.component?.trim()) {
      e.component = '请输入组件路径';
    }
  }

  // 目录类型(type=1)：目录组件必选
  if (form.type === 1) {
    if (!form.component?.trim()) {
      e.component = '请选择目录组件';
    }
  }

  // 开启内嵌链接时，链接地址必填且需要合法 URL
  if (form.is_frame === 1) {
    if (!form.frame_src?.trim()) {
      e.frame_src = '请输入内嵌链接地址';
    } else if (!/^https?:\/\/.+/.test(form.frame_src.trim())) {
      e.frame_src = '请输入合法的链接地址，以 http:// 或 https:// 开头';
    }
  }

  errors.value = e;
  return Object.keys(e).length === 0;
}

// 将表单数据转换为 Menu 格式
function formToMenu(form: State): Partial<Menu> {
  return {
    pid: form.pid || 0,
    title: form.title,
    name: form.name,
    path: form.path || '',
    icon: form.icon || '',
    type: form.type,
    redirect: form.redirect || '',
    component: form.component || '',
    always_show: form.always_show,
    is_root: form.is_root,
    is_frame: form.is_frame,
    frame_src: form.frame_src || '',
    keep_alive: form.keep_alive,
    hidden: form.hidden,
    affix: form.affix,
    sort: form.sort,
    status: form.status,
  };
}

async function formSubmit() {
  if (!validateForm()) {
    toast.error('请填写完整信息');
    return;
  }

  formLoading.value = true;
  try {
    const menuData = formToMenu(formParams.value);

    if (Number(formParams.value.id) > 0) {
      // 更新菜单
      await updateMenu(formParams.value.id, menuData);
    } else {
      // 创建菜单
      await createMenu(menuData);
    }
    toast.success('操作成功');
    emit('reloadTable');
    closeForm();
  } finally {
    formLoading.value = false;
  }
}

function handleReset() {
  const item = findTreeNode(props.treeData || [], formParams.value.id);
  formParams.value = newState(item);
}

function closeForm() {
  showModal.value = false;
  loading.value = false;
  errors.value = {};
}

function openModal(state: State | null) {
  showModal.value = true;
  errors.value = {};
  formParams.value = newState(state);
}

defineExpose({
  openModal,
});
</script>
