<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  createOAuthProvider,
  getOAuthProviderConfig,
  updateOAuthProvider,
  type OAuthProviderConfig,
} from '@/api/core/v1/oauth-provider';
import { Button } from '@/components/ui/button';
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Textarea } from '@/components/ui/textarea';

const emit = defineEmits<{
  (e: 'reloadTable'): void;
}>();

const PROVIDER_TYPES = [
  { value: 'dingtalk', label: '钉钉 (DingTalk)', defaultName: 'dingtalk', defaultDisplay: '钉钉' },
  { value: 'wecom', label: '企业微信 (WeCom)', defaultName: 'wecom', defaultDisplay: '企业微信' },
  { value: 'feishu', label: '飞书 (Feishu)', defaultName: 'feishu', defaultDisplay: '飞书' },
  { value: 'wechat', label: '微信 (WeChat)', defaultName: 'wechat', defaultDisplay: '微信' },
  { value: 'qq', label: 'QQ', defaultName: 'qq', defaultDisplay: 'QQ' },
];

const showModal = ref(false);
const loading = ref(false);
const submitting = ref(false);

const form = reactive({
  id: '' as string | number,
  name: '',
  display_name: '',
  provider_type: 'dingtalk',
  client_id: '',
  client_secret: '',
  has_secret: false,
  agent_id: '',
  extra_config: '',
  status: 1,
});

const isEdit = computed(() => Boolean(form.id));
const isWeCom = computed(() => form.provider_type === 'wecom');

function resetForm() {
  form.id = '';
  form.name = 'dingtalk';
  form.display_name = '钉钉';
  form.provider_type = 'dingtalk';
  form.client_id = '';
  form.client_secret = '';
  form.has_secret = false;
  form.agent_id = '';
  form.extra_config = '';
  form.status = 1;
}

function hydrateForm(cfg: OAuthProviderConfig) {
  form.id = cfg.id;
  form.name = cfg.name || '';
  form.display_name = cfg.display_name || '';
  form.provider_type = cfg.provider_type || 'dingtalk';
  form.client_id = cfg.client_id || '';
  form.client_secret = '';
  form.has_secret = Boolean(cfg.has_secret);
  form.extra_config = cfg.extra_config || '';
  form.status = cfg.status || 1;
  form.agent_id = '';
  if (cfg.extra_config) {
    try {
      const parsed = JSON.parse(cfg.extra_config) as Record<string, string>;
      form.agent_id = parsed.agent_id || '';
    } catch {
      // 保留原始 JSON 文本
    }
  }
}

function handleProviderTypeChange(value: unknown) {
  const nextType = String(value || '');
  form.provider_type = nextType;
  if (!isEdit.value) {
    const preset = PROVIDER_TYPES.find((item) => item.value === nextType);
    if (preset) {
      form.name = preset.defaultName;
      form.display_name = preset.defaultDisplay;
    }
  }
}

function buildExtraConfig(): string {
  const raw = form.extra_config.trim();
  let extraMap: Record<string, string> = {};
  if (raw) {
    extraMap = JSON.parse(raw) as Record<string, string>;
  }
  if (isWeCom.value) {
    const agentId = form.agent_id.trim();
    if (agentId) {
      extraMap.agent_id = agentId;
    } else {
      delete extraMap.agent_id;
    }
  }
  return Object.keys(extraMap).length > 0 ? JSON.stringify(extraMap) : '';
}

async function openModal(record: OAuthProviderConfig | null) {
  resetForm();
  showModal.value = true;
  if (!record?.id) return;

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

  let extraConfig = '';
  try {
    extraConfig = buildExtraConfig();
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
        <DialogTitle>{{ isEdit ? '编辑第三方身份源' : '添加第三方身份源' }}</DialogTitle>
        <DialogDescription>
          {{
            isEdit
              ? '修改第三方登录凭据与状态；Client Secret 留空表示保留当前密钥。'
              : '配置完成后将在登录页与个人中心开放对应的第三方登录与绑定能力。'
          }}
        </DialogDescription>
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
                <SelectItem v-for="opt in PROVIDER_TYPES" :key="opt.value" :value="opt.value">
                  {{ opt.label }}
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

          <div class="space-y-1.5">
            <Label for="provider-extra-config">扩展配置 (JSON，可选)</Label>
            <Textarea
              id="provider-extra-config"
              v-model="form.extra_config"
              class="min-h-[72px] font-mono text-xs"
              placeholder='例如：{"agent_id":"1000002"}'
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
