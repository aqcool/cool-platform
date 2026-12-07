<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';
import { AppWindow, Globe, Server, Smartphone } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import {
  createOAuthClient,
  type CreateOAuthClientResponse,
} from '@cool/api/polaris/v1/oauth-client';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { useUserStore } from '@cool/shared/store/modules/user';

type AppTypeKey = 'native' | 'spa' | 'traditional' | 'm2m';
export type ThirdPartyTypeKey = 'traditional' | 'spa' | 'native';

interface AppTypeOption {
  key: AppTypeKey;
  title: string;
  description: string;
  examples: string;
  icon: typeof AppWindow;
  isConfidential: boolean;
  grantTypes: string[];
  scopes: string[];
}

const APP_TYPE_OPTIONS: AppTypeOption[] = [
  {
    key: 'native',
    title: '原生应用',
    description: '在原生环境中运行的应用程序',
    examples: '例如 iOS 应用程序、Android 应用程序、桌面应用程序、电视、CLI',
    icon: Smartphone,
    isConfidential: false,
    grantTypes: ['authorization_code', 'refresh_token'],
    scopes: ['openid', 'profile', 'email'],
  },
  {
    key: 'spa',
    title: '单页应用',
    description: '在浏览器中运行并动态更新数据的应用程序',
    examples: '例如 React DOM 应用程序，Vue 应用程序',
    icon: AppWindow,
    isConfidential: false,
    grantTypes: ['authorization_code', 'refresh_token'],
    scopes: ['openid', 'profile', 'email'],
  },
  {
    key: 'traditional',
    title: '传统网页应用',
    description: '仅由 Web 服务器渲染和更新的应用程序',
    examples: '例如 Next.js, PHP',
    icon: Globe,
    isConfidential: true,
    grantTypes: ['authorization_code', 'refresh_token'],
    scopes: ['openid', 'profile', 'email'],
  },
  {
    key: 'm2m',
    title: '机器对机器',
    description: '直接与资源对话的应用程序（通常是服务）',
    examples: '例如后端服务',
    icon: Server,
    isConfidential: true,
    grantTypes: ['client_credentials'],
    scopes: ['openid', 'profile'],
  },
];

const THIRD_PARTY_TYPE_KEYS: ThirdPartyTypeKey[] = ['traditional', 'spa', 'native'];

const THIRD_PARTY_TYPE_OPTIONS = computed(() =>
  THIRD_PARTY_TYPE_KEYS.map((key) => APP_TYPE_OPTIONS.find((item) => item.key === key)!).filter(Boolean)
);

const userStore = useUserStore();

const emit = defineEmits<{
  (e: 'created', payload: CreateOAuthClientResponse): void;
}>();

const showModal = ref(false);
const submitting = ref(false);
const lockedThirdPartyType = ref<ThirdPartyTypeKey | null>(null);

const form = reactive({
  appType: 'spa' as AppTypeKey,
  name: '',
  description: '',
  is_third_party: false,
});

const selectedOption = computed(
  () => APP_TYPE_OPTIONS.find((item) => item.key === form.appType) ?? APP_TYPE_OPTIONS[1]
);

const dialogTitle = computed(() => {
  if (!form.is_third_party) return '创建应用';
  if (lockedThirdPartyType.value) {
    return `创建第三方应用（${selectedOption.value.title}）`;
  }
  return '创建第三方应用';
});

const dialogDescription = computed(() => {
  if (form.is_third_party) {
    return '使用平台作为身份提供者为第三方服务提供 OAuth 授权。包括资源访问的预建用户同意屏幕。';
  }
  return '创建一个移动、单页、机器对机器或传统 Web 应用程序，并通过平台进行身份验证。';
});

function openModal(defaultIsThirdParty = false, presetThirdPartyType?: ThirdPartyTypeKey) {
  form.is_third_party = defaultIsThirdParty;
  lockedThirdPartyType.value =
    defaultIsThirdParty && presetThirdPartyType ? presetThirdPartyType : null;
  form.appType = defaultIsThirdParty
    ? (presetThirdPartyType ?? 'traditional')
    : 'spa';
  form.name = '';
  form.description = '';
  showModal.value = true;
}

function closeModal() {
  showModal.value = false;
}

async function handleSubmit() {
  const name = form.name.trim();
  if (!name) {
    toast.error('请输入应用名称');
    return;
  }

  const preset = selectedOption.value;
  const grantTypes = [...preset.grantTypes];

  submitting.value = true;
  try {
    const res = await createOAuthClient({
      tenant_id: userStore.currentTenantId || userStore.info?.tenantId || 0,
      name,
      description: form.description.trim(),
      redirect_uris: [],
      grant_types: grantTypes,
      scopes: [...preset.scopes],
      is_confidential: preset.isConfidential,
      is_third_party: form.is_third_party,
    });
    toast.success('创建成功');
    closeModal();
    emit('created', res);
  } catch (error: any) {
    toast.error(error?.message || '创建失败');
  } finally {
    submitting.value = false;
  }
}

defineExpose({
  openModal,
});
</script>

<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeModal()">
    <DialogContent :class="form.is_third_party ? 'sm:max-w-xl' : 'sm:max-w-4xl'">
      <DialogHeader>
        <DialogTitle>{{ dialogTitle }}</DialogTitle>
        <DialogDescription>{{ dialogDescription }}</DialogDescription>
      </DialogHeader>

      <form class="space-y-5 pt-2" @submit.prevent="handleSubmit">
        <!-- 我的应用：4 种应用类型卡片 -->
        <div v-if="!form.is_third_party" class="space-y-2.5">
          <Label>选择应用类型</Label>
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <button
              v-for="item in APP_TYPE_OPTIONS"
              :key="item.key"
              type="button"
              class="flex flex-col rounded-xl border p-4 text-left transition-all"
              :class="
                form.appType === item.key
                  ? 'border-primary bg-primary/5 ring-1 ring-primary/30'
                  : 'border-[var(--hairline)] bg-background/50 hover:border-border hover:bg-surface-hover'
              "
              @click="form.appType = item.key"
            >
              <div
                class="mb-3 flex h-10 w-10 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon"
              >
                <component :is="item.icon" class="h-5 w-5" />
              </div>
              <div class="text-sm font-semibold text-foreground">{{ item.title }}</div>
              <p class="mt-1.5 text-xs leading-relaxed text-muted-foreground">
                {{ item.description }}
              </p>
              <p class="mt-2 text-[11px] leading-relaxed text-muted-foreground/80">
                {{ item.examples }}
              </p>
            </button>
          </div>
        </div>

        <!-- 第三方应用（从顶部按钮打开未锁定类型时，允许 3 选 1） -->
        <div v-else-if="!lockedThirdPartyType" class="space-y-2.5">
          <Label>选择应用类型</Label>
          <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
            <button
              v-for="item in THIRD_PARTY_TYPE_OPTIONS"
              :key="item.key"
              type="button"
              class="flex items-center gap-2.5 rounded-xl border px-3.5 py-2.5 text-left transition-all"
              :class="
                form.appType === item.key
                  ? 'border-primary bg-primary/5 ring-1 ring-primary/30'
                  : 'border-[var(--hairline)] bg-background/50 hover:border-border hover:bg-surface-hover'
              "
              @click="form.appType = item.key"
            >
              <div
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-pill-active-icon"
              >
                <component :is="item.icon" class="h-4 w-4" />
              </div>
              <span class="text-xs font-semibold text-foreground">{{ item.title }}</span>
            </button>
          </div>
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between">
            <Label for="create-app-name">应用名称</Label>
            <span class="text-xs text-muted-foreground">必填</span>
          </div>
          <Input id="create-app-name" v-model="form.name" placeholder="我的应用" />
        </div>

        <div class="space-y-1.5">
          <Label for="create-app-desc">应用描述</Label>
          <Input id="create-app-desc" v-model="form.description" placeholder="请输入应用描述" />
        </div>

        <DialogFooter class="pt-2">
          <Button type="button" variant="outline" @click="closeModal">取消</Button>
          <Button type="submit" :disabled="submitting || !form.name.trim()">
            {{ submitting ? '创建中...' : '创建应用' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
