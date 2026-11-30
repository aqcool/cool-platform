<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  createOAuthClient,
  getOAuthClient,
  updateOAuthClient,
  type CreateOAuthClientResponse,
  type OAuthClient,
} from '@/api/core/v1/oauth-client';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Spinner } from '@/components/ui/spinner';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { useUserStore } from '@/store/modules/user';

const userStore = useUserStore();

const emit = defineEmits<{
  (e: 'reloadTable'): void;
  (e: 'created', payload: CreateOAuthClientResponse): void;
}>();

const GRANT_TYPE_OPTIONS = [
  { value: 'authorization_code', label: '授权码模式 (authorization_code)' },
  { value: 'refresh_token', label: '刷新令牌 (refresh_token)' },
  { value: 'client_credentials', label: '客户端凭证 (client_credentials)' },
  { value: 'urn:ietf:params:oauth:grant-type:device_code', label: '设备码模式 (device_code)' },
];

const DEFAULT_SCOPE_OPTIONS = ['openid', 'profile', 'email', 'phone', 'offline_access'];

const showModal = ref(false);
const loading = ref(false);
const submitting = ref(false);

const form = reactive({
  id: '' as string | number,
  client_id: '',
  name: '',
  redirect_uris_text: '',
  grant_types: ['authorization_code', 'refresh_token'] as string[],
  scopes: ['openid', 'profile', 'email'] as string[],
  custom_scopes: '',
  is_confidential: true,
  token_lifetime: 3600,
  refresh_token_lifetime: 2592000,
  description: '',
  logo_url: '',
  homepage_url: '',
  status: 1,
});

const isEdit = computed(() => Boolean(form.id));

function resetForm() {
  form.id = '';
  form.client_id = '';
  form.name = '';
  form.redirect_uris_text = '';
  form.grant_types = ['authorization_code', 'refresh_token'];
  form.scopes = ['openid', 'profile', 'email'];
  form.custom_scopes = '';
  form.is_confidential = true;
  form.token_lifetime = 3600;
  form.refresh_token_lifetime = 2592000;
  form.description = '';
  form.logo_url = '';
  form.homepage_url = '';
  form.status = 1;
}

function hydrateForm(client: OAuthClient) {
  const scopes = client.scopes || [];
  const presetScopes = scopes.filter((s) => DEFAULT_SCOPE_OPTIONS.includes(s));
  const extraScopes = scopes.filter((s) => !DEFAULT_SCOPE_OPTIONS.includes(s));

  form.id = client.id;
  form.client_id = client.client_id || '';
  form.name = client.name || '';
  form.redirect_uris_text = (client.redirect_uris || []).join('\n');
  form.grant_types = [...(client.grant_types || [])];
  form.scopes = presetScopes;
  form.custom_scopes = extraScopes.join(', ');
  form.is_confidential = client.is_confidential ?? true;
  form.token_lifetime = client.token_lifetime || 3600;
  form.refresh_token_lifetime = client.refresh_token_lifetime || 2592000;
  form.description = client.description || '';
  form.logo_url = client.logo_url || '';
  form.homepage_url = client.homepage_url || '';
  form.status = client.status || 1;
}

function toggleArrayItem(list: string[], value: string, checked: boolean) {
  if (checked) {
    if (!list.includes(value)) list.push(value);
    return;
  }
  const index = list.indexOf(value);
  if (index >= 0) list.splice(index, 1);
}

function parseRedirectUris(): string[] {
  return form.redirect_uris_text
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean);
}

function buildScopes(): string[] {
  const extra = form.custom_scopes
    .split(/[,\s]+/)
    .map((s) => s.trim())
    .filter(Boolean);
  return Array.from(new Set([...form.scopes, ...extra]));
}

async function openModal(record: OAuthClient | null) {
  resetForm();
  showModal.value = true;
  if (!record?.id) return;

  loading.value = true;
  try {
    const detail = await getOAuthClient(record.id);
    hydrateForm(detail);
  } catch (error: any) {
    toast.error(error?.message || '获取客户端详情失败');
    hydrateForm(record);
  } finally {
    loading.value = false;
  }
}

function closeModal() {
  showModal.value = false;
  loading.value = false;
}

async function handleSubmit() {
  const name = form.name.trim();
  const redirectUris = parseRedirectUris();
  if (!name) {
    toast.error('请输入应用名称');
    return;
  }
  if (redirectUris.length === 0) {
    toast.error('请至少填写一个回调地址');
    return;
  }
  if (form.grant_types.length === 0) {
    toast.error('请至少选择一种授权模式');
    return;
  }

  const payload = {
    name,
    redirect_uris: redirectUris,
    grant_types: [...form.grant_types],
    scopes: buildScopes(),
    token_lifetime: Math.max(60, Number(form.token_lifetime) || 3600),
    refresh_token_lifetime: Math.max(300, Number(form.refresh_token_lifetime) || 2592000),
    description: form.description.trim(),
    logo_url: form.logo_url.trim(),
    homepage_url: form.homepage_url.trim(),
  };

  submitting.value = true;
  try {
    if (isEdit.value) {
      await updateOAuthClient(form.id, {
        ...payload,
        status: form.status,
      });
      toast.success('更新成功');
      closeModal();
      emit('reloadTable');
    } else {
      const res = await createOAuthClient({
        ...payload,
        tenant_id: userStore.currentTenantId || userStore.info?.tenantId || 0,
        is_confidential: form.is_confidential,
      });
      toast.success('创建成功');
      closeModal();
      emit('created', res);
    }
  } catch (error: any) {
    toast.error(error?.message || (isEdit.value ? '更新失败' : '创建失败'));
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
    <DialogContent class="sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle>{{ isEdit ? '编辑 OAuth 客户端' : '创建 OAuth 客户端' }}</DialogTitle>
        <DialogDescription>
          {{
            isEdit
              ? '修改客户端回调地址、授权范围与有效期配置。'
              : '创建后系统将自动生成 Client ID；机密客户端将一次性返回明文 Secret。'
          }}
        </DialogDescription>
      </DialogHeader>

      <div class="max-h-[70vh] overflow-y-auto px-1 py-2">
        <div v-if="loading" class="flex items-center justify-center py-10">
          <Spinner />
          <span class="ml-2 text-sm text-muted-foreground">加载中...</span>
        </div>

        <form v-else class="space-y-4" @submit.prevent="handleSubmit">
          <div v-if="isEdit && form.client_id" class="space-y-1.5">
            <Label>Client ID</Label>
            <Input :model-value="form.client_id" disabled class="font-mono text-xs" />
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div class="space-y-1.5">
              <Label for="oauth-name">
                应用名称 <span class="text-destructive">*</span>
              </Label>
              <Input id="oauth-name" v-model="form.name" placeholder="例如：内部工单系统" />
            </div>

            <div class="space-y-1.5">
              <Label for="oauth-homepage">应用主页 URL</Label>
              <Input
                id="oauth-homepage"
                v-model="form.homepage_url"
                placeholder="https://app.example.com"
              />
            </div>
          </div>

          <div class="space-y-1.5">
            <Label for="oauth-redirect-uris">
              回调地址白名单 <span class="text-destructive">*</span>
            </Label>
            <Textarea
              id="oauth-redirect-uris"
              v-model="form.redirect_uris_text"
              class="min-h-[88px] font-mono text-xs"
              placeholder="每行填写一个合法回调地址，例如：&#10;https://app.example.com/auth/callback"
            />
          </div>

          <div class="space-y-2">
            <Label>授权模式 <span class="text-destructive">*</span></Label>
            <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <label
                v-for="opt in GRANT_TYPE_OPTIONS"
                :key="opt.value"
                class="flex cursor-pointer items-center gap-2 rounded-md border px-3 py-2 text-sm hover:bg-muted/40"
              >
                <Checkbox
                  :model-value="form.grant_types.includes(opt.value)"
                  @update:model-value="
                    (checked) => toggleArrayItem(form.grant_types, opt.value, checked === true)
                  "
                />
                <span class="truncate">{{ opt.label }}</span>
              </label>
            </div>
          </div>

          <div class="space-y-2">
            <Label>允许的权限范围 (Scopes)</Label>
            <div class="flex flex-wrap gap-2">
              <label
                v-for="scope in DEFAULT_SCOPE_OPTIONS"
                :key="scope"
                class="flex cursor-pointer items-center gap-2 rounded-md border px-3 py-1.5 text-sm hover:bg-muted/40"
              >
                <Checkbox
                  :model-value="form.scopes.includes(scope)"
                  @update:model-value="
                    (checked) => toggleArrayItem(form.scopes, scope, checked === true)
                  "
                />
                <span class="font-mono text-xs">{{ scope }}</span>
              </label>
            </div>
            <Input
              v-model="form.custom_scopes"
              placeholder="自定义 Scope（可选，多个用逗号或空格分隔）"
              class="font-mono text-xs"
            />
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div class="space-y-1.5">
              <Label for="oauth-token-lifetime">Access Token 有效期（秒）</Label>
              <Input
                id="oauth-token-lifetime"
                v-model.number="form.token_lifetime"
                type="number"
                min="60"
              />
            </div>

            <div class="space-y-1.5">
              <Label for="oauth-refresh-lifetime">Refresh Token 有效期（秒）</Label>
              <Input
                id="oauth-refresh-lifetime"
                v-model.number="form.refresh_token_lifetime"
                type="number"
                min="300"
              />
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div class="space-y-1.5">
              <Label for="oauth-logo">Logo URL</Label>
              <Input
                id="oauth-logo"
                v-model="form.logo_url"
                placeholder="https://app.example.com/logo.png"
              />
            </div>

            <div class="flex items-center justify-between rounded-md border px-3 py-2">
              <div>
                <div class="text-sm font-medium">机密客户端</div>
                <div class="text-xs text-muted-foreground">
                  {{ isEdit ? '创建后不可变更客户端类型' : '服务端应用建议开启并持有 Secret' }}
                </div>
              </div>
              <Switch
                :checked="form.is_confidential"
                :disabled="isEdit"
                @update:checked="(val) => (form.is_confidential = val)"
              />
            </div>
          </div>

          <div class="space-y-1.5">
            <Label for="oauth-description">应用描述</Label>
            <Textarea
              id="oauth-description"
              v-model="form.description"
              class="min-h-[68px]"
              placeholder="可选，描述该客户端用途"
            />
          </div>

          <div v-if="isEdit" class="space-y-1.5">
            <Label>状态</Label>
            <RadioGroup
              :model-value="String(form.status)"
              class="flex h-9 items-center gap-4"
              @update:model-value="(val) => (form.status = Number(val))"
            >
              <div class="flex items-center space-x-2">
                <RadioGroupItem id="oauth-status-enabled" value="1" />
                <Label for="oauth-status-enabled" class="cursor-pointer">启用</Label>
              </div>
              <div class="flex items-center space-x-2">
                <RadioGroupItem id="oauth-status-disabled" value="2" />
                <Label for="oauth-status-disabled" class="cursor-pointer">禁用</Label>
              </div>
            </RadioGroup>
          </div>
        </form>
      </div>

      <DialogFooter>
        <Button type="button" variant="outline" :disabled="submitting" @click="closeModal">
          取消
        </Button>
        <Button type="button" :disabled="loading || submitting" @click="handleSubmit">
          {{ submitting ? '提交中...' : isEdit ? '保存更改' : '创建客户端' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
