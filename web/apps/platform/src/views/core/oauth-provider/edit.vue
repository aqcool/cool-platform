<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  createOAuthProvider,
  getOAuthProviderConfig,
  updateOAuthProvider,
  type OAuthProviderConfig,
} from '@cool/api/polaris/v1/oauth-provider';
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
import { RadioGroup, RadioGroupItem } from '@cool/ui/components/ui/radio-group';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { Textarea } from '@cool/ui/components/ui/textarea';
import {
  buildProviderExtraConfig,
  createEmptyStructuredExtra,
  getProviderLoginModeMeta,
  getProviderLoginModes,
  isCustomEndpointProvider,
  isValidHttpUrl,
  parseProviderExtraConfig,
} from './catalog';

const emit = defineEmits<{
  (e: 'reloadTable'): void;
}>();

const props = defineProps<{
  categoryLabel: string;
  providerTypes: { value: string; name: string }[];
  categoryTypes: { value: string; name: string }[];
}>();

const showModal = ref(false);
const loading = ref(false);
const submitting = ref(false);

const form = reactive({
  id: '' as string | number,
  name: '',
  display_name: '',
  provider_type: '',
  client_id: '',
  client_secret: '',
  has_secret: false,
  created_at: '',
  extra_config: '',
  status: 1,
  ...createEmptyStructuredExtra(),
});

const isEdit = computed(() => Boolean(form.id));
const isWeChat = computed(() => form.provider_type === 'wechat');
const isWeChatMpOAuth = computed(() => isWeChat.value && form.login_mode === 'mp_oauth');
const isWeCom = computed(() => form.provider_type === 'wecom');
const isGitLab = computed(() => form.provider_type === 'gitlab');
const isMicrosoft = computed(() => form.provider_type === 'microsoft');
const isCustom = computed(() => isCustomEndpointProvider(form.provider_type));
const loginModes = computed(() => getProviderLoginModes(form.provider_type));
const availableTypes = computed(() => (isEdit.value ? props.providerTypes : props.categoryTypes));
const dialogDescription = computed(() => {
  if (isEdit.value) {
    return `修改${props.categoryLabel}的登录凭据与状态。Client Secret 留空可保留当前密钥。`;
  }
  const names = props.categoryTypes.map((type) => type.name).join('、');
  return `可接入的平台包括${names}。启用后，用户可使用所选平台登录，也可在个人中心绑定账号。`;
});
const createdAt = computed(() => {
  if (!form.created_at) return '';
  const date = new Date(form.created_at);
  return Number.isNaN(date.getTime()) ? form.created_at : date.toLocaleString();
});

function resetForm(presetProviderType?: string) {
  const preset =
    props.categoryTypes.find((item) => item.value === presetProviderType) ??
    props.providerTypes.find((item) => item.value === presetProviderType) ??
    props.categoryTypes[0];
  form.id = '';
  form.name = preset?.value || '';
  form.display_name = preset?.name || '';
  form.provider_type = preset?.value || '';
  form.client_id = '';
  form.client_secret = '';
  form.has_secret = false;
  form.created_at = '';
  form.extra_config = '';
  form.status = 1;
  Object.assign(form, createEmptyStructuredExtra());
  const defaultMode = getProviderLoginModeMeta(form.provider_type);
  if (defaultMode) {
    form.login_mode = defaultMode.value;
  }
  if (form.provider_type === 'oidc') {
    form.scope = 'openid profile email';
  }
}

function hydrateForm(cfg: OAuthProviderConfig) {
  form.id = cfg.id;
  form.name = cfg.name || '';
  form.display_name = cfg.display_name || '';
  form.provider_type = cfg.provider_type || 'dingtalk';
  form.client_id = cfg.client_id || '';
  form.client_secret = '';
  form.has_secret = Boolean(cfg.has_secret);
  form.created_at = cfg.created_at || '';
  form.extra_config = cfg.extra_config || '';
  form.status = cfg.status || 1;
  Object.assign(form, parseProviderExtraConfig(cfg.extra_config || ''));
  const resolvedMode = getProviderLoginModeMeta(form.provider_type, form.login_mode);
  if (resolvedMode) {
    form.login_mode = resolvedMode.value;
  }
}

function handleProviderTypeChange(value: unknown) {
  const nextType = String(value || '');
  form.provider_type = nextType;
  const defaultMode = getProviderLoginModeMeta(nextType);
  form.login_mode = defaultMode?.value || '';
  if (!isEdit.value) {
    const preset = availableTypes.value.find((item) => item.value === nextType);
    if (preset) {
      form.name = preset.value;
      form.display_name = preset.name;
    }
  }
}

async function openModal(record: OAuthProviderConfig | null, presetProviderType?: string) {
  resetForm(presetProviderType);
  showModal.value = true;
  if (!record?.id) return;

  form.id = record.id;
  loading.value = true;
  try {
    const detail = await getOAuthProviderConfig(record.id);
    hydrateForm(detail);
  } catch (error: any) {
    toast.error(error?.message || '获取身份源详情失败');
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
  if (!form.name.trim() || !form.display_name.trim() || !form.client_id.trim()) {
    toast.error('请填写完整标识、显示名称和 Client ID');
    return;
  }
  if (!isEdit.value && !form.client_secret.trim()) {
    toast.error('请输入 Client Secret');
    return;
  }
  if (isWeCom.value && !form.agent_id.trim() && !form.extra_config.includes('agent_id')) {
    toast.error('企业微信登录需要填写应用 Agent ID');
    return;
  }
  if (isGitLab.value && form.base_url.trim() && !isValidHttpUrl(form.base_url)) {
    toast.error('请输入合法的 GitLab 实例地址（http:// 或 https://）');
    return;
  }
  if (
    isCustom.value &&
    (!isValidHttpUrl(form.auth_url) ||
      !isValidHttpUrl(form.token_url) ||
      !isValidHttpUrl(form.userinfo_url))
  ) {
    toast.error('请填写合法的授权、令牌与用户信息端点 URL（http:// 或 https://）');
    return;
  }

  let extraConfig = '';
  try {
    extraConfig = buildProviderExtraConfig(form.provider_type, form.extra_config, form);
  } catch {
    toast.error('扩展配置必须是合法的 JSON 对象');
    return;
  }

  submitting.value = true;
  try {
    if (isEdit.value) {
      await updateOAuthProvider(form.id, {
        name: form.name.trim(),
        display_name: form.display_name.trim(),
        provider_type: form.provider_type,
        client_id: form.client_id.trim(),
        client_secret: form.client_secret.trim(),
        extra_config: extraConfig,
        status: form.status,
      });
      toast.success('更新成功');
    } else {
      await createOAuthProvider({
        name: form.name.trim(),
        display_name: form.display_name.trim(),
        provider_type: form.provider_type,
        client_id: form.client_id.trim(),
        client_secret: form.client_secret.trim(),
        extra_config: extraConfig,
        status: form.status,
      });
      toast.success('创建成功');
    }
    closeModal();
    emit('reloadTable');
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
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ isEdit ? '编辑' : '添加' }}{{ categoryLabel }}</DialogTitle>
        <DialogDescription>{{ dialogDescription }}</DialogDescription>
      </DialogHeader>

      <div class="max-h-[70vh] overflow-y-auto px-1 py-2">
        <div v-if="loading" class="flex items-center justify-center py-10">
          <Spinner />
          <span class="ml-2 text-sm text-muted-foreground">加载中...</span>
        </div>

        <form v-else class="space-y-4" @submit.prevent="handleSubmit">
          <div class="space-y-1.5">
            <Label>身份源类型 <span class="text-destructive">*</span></Label>
            <Select
              :model-value="form.provider_type"
              @update:model-value="handleProviderTypeChange"
            >
              <SelectTrigger>
                <SelectValue placeholder="选择身份源类型" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="opt in availableTypes" :key="opt.value" :value="opt.value">
                  {{ opt.name }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div v-if="loginModes.length > 0" class="space-y-1.5">
            <Label>登录模式 <span class="text-destructive">*</span></Label>
            <Select
              :model-value="form.login_mode || loginModes[0].value"
              @update:model-value="(val) => (form.login_mode = String(val || loginModes[0].value))"
            >
              <SelectTrigger>
                <SelectValue placeholder="选择登录模式" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="mode in loginModes"
                  :key="mode.value"
                  :value="mode.value"
                  :disabled="!mode.supported"
                >
                  {{ mode.name }}（{{ mode.scene }}{{ mode.supported ? '' : ' · 暂未接入' }}）
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div class="space-y-1.5">
              <Label for="provider-display-name">
                显示名称 <span class="text-destructive">*</span>
              </Label>
              <Input
                id="provider-display-name"
                v-model="form.display_name"
                placeholder="例如：钉钉"
              />
            </div>

            <div class="space-y-1.5">
              <Label for="provider-name">
                唯一标识 <span class="text-destructive">*</span>
              </Label>
              <Input
                id="provider-name"
                v-model="form.name"
                placeholder="例如：dingtalk"
                class="font-mono text-xs"
              />
            </div>
          </div>

          <div class="space-y-1.5">
            <Label for="provider-client-id">
              {{ isWeCom ? 'CorpID' : 'Client ID / AppID' }}
              <span class="text-destructive">*</span>
            </Label>
            <Input
              id="provider-client-id"
              v-model="form.client_id"
              placeholder="请输入应用 Client ID / AppID / CorpID"
              class="font-mono text-xs"
            />
          </div>

          <div class="space-y-1.5">
            <Label for="provider-client-secret">
              Client Secret
              <span v-if="!isEdit" class="text-destructive">*</span>
            </Label>
            <Input
              id="provider-client-secret"
              v-model="form.client_secret"
              type="password"
              autocomplete="new-password"
              :placeholder="
                isEdit && form.has_secret
                  ? '已配置密钥，留空则保持不变'
                  : '请输入应用 Client Secret'
              "
              class="font-mono text-xs"
            />
          </div>

          <div v-if="isWeChatMpOAuth" class="space-y-1.5">
            <Label for="provider-wechat-scope">授权范围 (Scope)</Label>
            <Input
              id="provider-wechat-scope"
              v-model="form.scope"
              placeholder="snsapi_userinfo"
              class="font-mono text-xs"
            />
          </div>

          <div v-if="isWeCom" class="space-y-1.5">
            <Label for="provider-agent-id">
              企业微信 Agent ID <span class="text-destructive">*</span>
            </Label>
            <Input
              id="provider-agent-id"
              v-model="form.agent_id"
              placeholder="例如：1000002"
              class="font-mono text-xs"
            />
          </div>

          <div v-if="isGitLab" class="space-y-1.5">
            <Label for="provider-gitlab-url">GitLab 实例地址</Label>
            <Input
              id="provider-gitlab-url"
              v-model="form.base_url"
              placeholder="https://gitlab.com"
              class="font-mono text-xs"
            />
          </div>

          <div v-if="isMicrosoft" class="space-y-1.5">
            <Label for="provider-ms-tenant">租户 ID / Tenant</Label>
            <Input
              id="provider-ms-tenant"
              v-model="form.tenant"
              placeholder="common"
              class="font-mono text-xs"
            />
          </div>

          <template v-if="isCustom">
            <div class="space-y-1.5">
              <Label for="provider-auth-url">
                授权端点 (Auth URL) <span class="text-destructive">*</span>
              </Label>
              <Input
                id="provider-auth-url"
                v-model="form.auth_url"
                placeholder="https://idp.example.com/oauth2/authorize"
                class="font-mono text-xs"
              />
            </div>

            <div class="space-y-1.5">
              <Label for="provider-token-url">
                令牌端点 (Token URL) <span class="text-destructive">*</span>
              </Label>
              <Input
                id="provider-token-url"
                v-model="form.token_url"
                placeholder="https://idp.example.com/oauth2/token"
                class="font-mono text-xs"
              />
            </div>

            <div class="space-y-1.5">
              <Label for="provider-userinfo-url">
                用户信息端点 (UserInfo URL) <span class="text-destructive">*</span>
              </Label>
              <Input
                id="provider-userinfo-url"
                v-model="form.userinfo_url"
                placeholder="https://idp.example.com/oauth2/userinfo"
                class="font-mono text-xs"
              />
            </div>

            <div class="space-y-1.5">
              <Label for="provider-scope">授权范围 (Scope)</Label>
              <Input
                id="provider-scope"
                v-model="form.scope"
                placeholder="openid profile email"
                class="font-mono text-xs"
              />
            </div>
          </template>

          <div class="space-y-1.5">
            <Label for="provider-extra-config">扩展配置 (JSON，可选)</Label>
            <Textarea
              id="provider-extra-config"
              v-model="form.extra_config"
              class="min-h-[72px] font-mono text-xs"
              placeholder='例如：{"custom_param":"value"}'
            />
          </div>

          <div class="space-y-1.5">
            <Label>状态</Label>
            <RadioGroup
              :model-value="String(form.status)"
              class="flex h-9 items-center gap-4"
              @update:model-value="(val) => (form.status = Number(val))"
            >
              <div class="flex items-center space-x-2">
                <RadioGroupItem id="provider-status-enabled" value="1" />
                <Label for="provider-status-enabled" class="cursor-pointer">启用</Label>
              </div>
              <div class="flex items-center space-x-2">
                <RadioGroupItem id="provider-status-disabled" value="2" />
                <Label for="provider-status-disabled" class="cursor-pointer">禁用</Label>
              </div>
            </RadioGroup>
          </div>

          <p v-if="createdAt" class="text-xs text-muted-foreground">创建于 {{ createdAt }}</p>
        </form>
      </div>

      <DialogFooter>
        <Button type="button" variant="outline" :disabled="submitting" @click="closeModal">
          取消
        </Button>
        <Button type="button" :disabled="loading || submitting" @click="handleSubmit">
          {{ submitting ? '提交中...' : isEdit ? '保存更改' : '创建身份源' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
