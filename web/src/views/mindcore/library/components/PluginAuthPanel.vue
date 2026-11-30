<template>
  <div class="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
    <div class="border-b border-border bg-muted/30 px-4 py-3">
      <div class="text-base font-semibold tracking-tight text-foreground">认证设置</div>
      <div class="text-xs leading-4 text-muted-foreground">配置插件的认证方式</div>
    </div>
    <div class="space-y-4 px-4 py-4">
      <!-- 认证类型选择 -->
      <div class="space-y-2">
        <Label class="text-sm font-medium">认证类型</Label>
        <RadioGroup v-model="authType" class="flex flex-wrap gap-4">
          <div class="flex items-center space-x-2">
            <RadioGroupItem id="auth-none" value="none" />
            <Label for="auth-none" class="text-sm font-normal cursor-pointer">None</Label>
          </div>
          <div class="flex items-center space-x-2">
            <RadioGroupItem id="auth-service" value="service" />
            <Label for="auth-service" class="text-sm font-normal cursor-pointer">Service Token</Label>
          </div>
          <div class="flex items-center space-x-2">
            <RadioGroupItem id="auth-oauth" value="oauth" />
            <Label for="auth-oauth" class="text-sm font-normal cursor-pointer">OAuth</Label>
          </div>
        </RadioGroup>
      </div>

      <!-- Service Token 配置 -->
      <template v-if="authType === 'service'">
        <Separator />
        <div class="space-y-2">
          <Label class="text-sm font-medium">Location</Label>
          <RadioGroup v-model="serviceLocation" class="flex flex-wrap gap-4">
            <div class="flex items-center space-x-2">
              <RadioGroupItem id="loc-header" value="header" />
              <Label for="loc-header" class="text-sm font-normal cursor-pointer">Header</Label>
            </div>
            <div class="flex items-center space-x-2">
              <RadioGroupItem id="loc-query" value="query" />
              <Label for="loc-query" class="text-sm font-normal cursor-pointer">Query</Label>
            </div>
          </RadioGroup>
        </div>
        <div class="space-y-2">
          <Label class="text-sm font-medium">Key</Label>
          <Input v-model="serviceKey" placeholder="例如: Authorization" class="h-10" />
        </div>
        <div class="space-y-2">
          <Label class="text-sm font-medium">Token</Label>
          <Input v-model="serviceToken" placeholder="例如: Bearer xxx" class="h-10" />
        </div>
      </template>

      <!-- OAuth 配置 -->
      <template v-if="authType === 'oauth'">
        <Separator />
        <div class="space-y-2">
          <Label class="text-sm font-medium">子类型</Label>
          <RadioGroup v-model="oauthSubType" class="flex flex-wrap gap-4">
            <div class="flex items-center space-x-2">
              <RadioGroupItem id="oauth-code" value="authorization_code" />
              <Label for="oauth-code" class="text-sm font-normal cursor-pointer">Authorization Code</Label>
            </div>
          </RadioGroup>
        </div>
        <div class="space-y-2">
          <Label class="text-sm font-medium">Client ID</Label>
          <Input v-model="oauthClientId" placeholder="客户端 ID" class="h-10" />
        </div>
        <div class="space-y-2">
          <Label class="text-sm font-medium">Client Secret</Label>
          <Input v-model="oauthClientSecret" type="password" placeholder="客户端密钥" class="h-10" />
        </div>
        <div class="space-y-2">
          <Label class="text-sm font-medium">Authorization URL</Label>
          <Input v-model="oauthAuthUrl" placeholder="授权地址" class="h-10" />
        </div>
        <div class="space-y-2">
          <Label class="text-sm font-medium">Token URL</Label>
          <Input v-model="oauthTokenUrl" placeholder="令牌地址" class="h-10" />
        </div>
        <div class="space-y-2">
          <Label class="text-sm font-medium">Scope</Label>
          <Input v-model="oauthScope" placeholder="权限范围，多个用空格分隔" class="h-10" />
        </div>
        <Separator />
        <div class="space-y-2">
          <Label class="text-sm font-medium">Access Token（手动绑定）</Label>
          <Input v-model="oauthAccessToken" placeholder="粘贴 access_token" class="h-10" />
          <p class="text-xs text-muted-foreground">完成授权码流程前，可手动保存 Token 供调试/工作流调用。</p>
        </div>
      </template>

      <!-- 保存按钮 -->
      <div class="flex justify-end gap-2 pt-2">
        <LoadingButton
          v-if="authType === 'oauth' && oauthAccessToken.trim()"
          variant="outline"
          :loading="saving"
          @click="handleSaveOAuthToken"
        >
          保存 OAuth Token
        </LoadingButton>
        <LoadingButton :loading="saving" @click="handleSave">
          保存认证配置
        </LoadingButton>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { SavePluginOAuthToken, UpdatePlugin } from '@/api/mindcore/v1/plugin';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';

interface ServiceTokenConfig {
  auth_type: 'service';
  location: 'header' | 'query';
  key: string;
  service_token: string;
}

interface OAuthConfig {
  auth_type: 'oauth';
  sub_type: 'authorization_code';
  client_id: string;
  client_secret: string;
  authorization_url: string;
  token_url: string;
  scope: string;
}

type AuthConfig = ServiceTokenConfig | OAuthConfig | null;

const props = defineProps<{
  pluginId: string;
  authConfigJson: string;
}>();

const emit = defineEmits<{
  saved: [configJson: string];
}>();

const saving = ref(false);

const authType = ref<'none' | 'service' | 'oauth'>('none');

// Service Token fields
const serviceLocation = ref<'header' | 'query'>('header');
const serviceKey = ref('');
const serviceToken = ref('');

// OAuth fields
const oauthSubType = ref<'authorization_code'>('authorization_code');
const oauthClientId = ref('');
const oauthClientSecret = ref('');
const oauthAuthUrl = ref('');
const oauthTokenUrl = ref('');
const oauthScope = ref('');
const oauthAccessToken = ref('');

function parseAuthConfig(json: string): AuthConfig {
  if (!json) return null;
  try {
    return JSON.parse(json) as AuthConfig;
  } catch {
    return null;
  }
}

function loadConfig(json: string) {
  const config = parseAuthConfig(json);
  if (!config) {
    authType.value = 'none';
    serviceLocation.value = 'header';
    serviceKey.value = '';
    serviceToken.value = '';
    oauthClientId.value = '';
    oauthClientSecret.value = '';
    oauthAuthUrl.value = '';
    oauthTokenUrl.value = '';
    oauthScope.value = '';
    return;
  }

  if (config.auth_type === 'service') {
    authType.value = 'service';
    serviceLocation.value = config.location || 'header';
    serviceKey.value = config.key || '';
    serviceToken.value = config.service_token || '';
  } else if (config.auth_type === 'oauth') {
    authType.value = 'oauth';
    oauthSubType.value = config.sub_type || 'authorization_code';
    oauthClientId.value = config.client_id || '';
    oauthClientSecret.value = config.client_secret || '';
    oauthAuthUrl.value = config.authorization_url || '';
    oauthTokenUrl.value = config.token_url || '';
    oauthScope.value = config.scope || '';
  } else {
    authType.value = 'none';
  }
}

function buildConfigJson(): string {
  if (authType.value === 'none') {
    return '';
  }
  if (authType.value === 'service') {
    const cfg: ServiceTokenConfig = {
      auth_type: 'service',
      location: serviceLocation.value,
      key: serviceKey.value,
      service_token: serviceToken.value,
    };
    return JSON.stringify(cfg);
  }
  const cfg: OAuthConfig = {
    auth_type: 'oauth',
    sub_type: oauthSubType.value,
    client_id: oauthClientId.value,
    client_secret: oauthClientSecret.value,
    authorization_url: oauthAuthUrl.value,
    token_url: oauthTokenUrl.value,
    scope: oauthScope.value,
  };
  return JSON.stringify(cfg);
}

async function handleSaveOAuthToken() {
  if (!props.pluginId || !oauthAccessToken.value.trim()) return;
  saving.value = true;
  try {
    await SavePluginOAuthToken({
      plugin_id: props.pluginId,
      access_token: oauthAccessToken.value.trim(),
    });
    toast.success('OAuth Token 已保存');
  } catch (error) {
    console.error(error);
    toast.error('保存 Token 失败');
  } finally {
    saving.value = false;
  }
}

async function handleSave() {
  if (!props.pluginId) {
    toast.error('缺少插件 ID');
    return;
  }

  saving.value = true;
  try {
    const configJson = buildConfigJson();
    await UpdatePlugin(props.pluginId, {
      auth_config_json: configJson,
    });
    toast.success('认证配置保存成功');
    emit('saved', configJson);
  } catch (error) {
    console.error(error);
    toast.error('保存认证配置失败');
  } finally {
    saving.value = false;
  }
}

// Watch for external authConfigJson changes
watch(() => props.authConfigJson, (val) => {
  loadConfig(val);
}, { immediate: true });
</script>
