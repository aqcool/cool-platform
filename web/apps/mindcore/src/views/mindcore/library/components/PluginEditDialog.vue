<template>
  <TooltipProvider>
  <!-- Code Dialog -->
  <PluginCodeDialog ref="codeDialogRef" @success="handleImportSuccess" />
  <!-- Import Dialog -->
  <PluginImportDialog ref="importDialogRef" @success="handleImportSuccess" />

  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogScrollContent
      class="!h-[min(720px,calc(100vh-3rem))] !w-[640px] !max-w-[calc(100vw-32px)] gap-0 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface p-0 shadow-[var(--popover-shadow)]"
      @interact-outside.prevent
      @pointer-down-outside.prevent
    >
      <div class="flex h-full min-h-0 flex-col overflow-hidden bg-surface">
        <!-- Header -->
        <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4 pr-12">
          <div class="flex w-full items-center justify-between gap-3">
            <DialogTitle class="text-lg font-semibold tracking-tight text-foreground">
              新建工具插件
            </DialogTitle>
            <div class="flex items-center gap-1.5">
              <Button
                type="button"
                variant="outline"
                class="size-8 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
                size="icon"
                aria-label="代码维护工具契约"
                title="代码维护工具契约"
                @click="handleCodeView"
              >
                <Code class="h-4 w-4" />
              </Button>
              <Button
                type="button"
                variant="outline"
                class="h-8 rounded-xl border-[var(--hairline)] bg-surface px-3 hover:bg-surface-hover"
                size="sm"
                @click="handleImport"
              >
                导入
              </Button>
            </div>
          </div>
        </DialogHeader>

        <form class="flex min-h-0 flex-1 flex-col overflow-hidden p-0" @submit.prevent="confirmForm">
          <div class="flex-1 space-y-5 overflow-y-auto px-6 py-5">
            <!-- 插件名称 -->
            <div class="space-y-1.5">
              <Label class="text-xs font-medium text-foreground">
                插件名称
                <span class="ml-0.5 text-destructive">*</span>
              </Label>
              <Textarea
                v-model="formValue.name"
                placeholder="例如：订单系统工具、网页检索工具集、客户资料同步"
                class="min-h-[38px] max-h-[64px] resize-none rounded-xl border-[var(--hairline)] bg-canvas/55 text-sm shadow-none focus-visible:bg-surface"
                rows="1"
                maxlength="30"
              />
              <div class="flex justify-end">
                <span class="text-xs text-muted-foreground">{{ formValue.name.length }}/30</span>
              </div>
            </div>

            <!-- 一句话介绍 -->
            <div class="space-y-1.5">
              <Label class="text-xs font-medium text-foreground">
                能力说明
                <span class="ml-0.5 text-destructive">*</span>
              </Label>
              <Textarea
                v-model="formValue.brief_intro"
                placeholder="描述插件用途"
                class="min-h-[56px] max-h-[96px] resize-none rounded-xl border-[var(--hairline)] bg-canvas/55 text-sm shadow-none focus-visible:bg-surface"
                rows="2"
                maxlength="50"
              />
              <div class="flex justify-end">
                <span class="text-xs text-muted-foreground">{{ (formValue.brief_intro || '').length }}/50</span>
              </div>
            </div>

            <!-- 插件头像 -->
            <div class="space-y-1.5">
              <Label class="text-xs font-medium text-foreground">资产图标</Label>
              <div class="flex items-center gap-4">
                <div class="relative">
                  <img
                    v-if="formValue.icon_uri"
                    :src="formValue.icon_uri"
                    class="size-14 rounded-xl border border-[var(--hairline)] object-cover"
                    alt=""
                  />
                  <div
                    v-else
                    class="flex size-14 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon"
                  >
                    <Puzzle class="size-6" />
                  </div>
                </div>
                <div class="flex gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    class="h-8 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
                    @click="triggerFileInput"
                  >
                    上传图片
                  </Button>
                  <input
                    ref="fileInputRef"
                    type="file"
                    accept="image/*"
                    class="hidden"
                    @change="handleFileChange"
                  />
                </div>
              </div>
            </div>

            <!-- 授权方式 -->
            <div class="space-y-3">
                <Label class="text-xs font-medium text-foreground">鉴权方式</Label>
                <div class="grid grid-cols-2 gap-2" role="radiogroup" aria-label="鉴权方式">
                  <button
                    v-for="option in authTypeOptions"
                    :key="option.value"
                    type="button"
                    role="radio"
                    :aria-checked="formValue.auth_type === option.value"
                    class="flex items-center justify-between gap-2 rounded-xl border px-3 py-2 text-left text-xs font-medium transition-colors"
                    :class="
                      formValue.auth_type === option.value
                        ? 'border-pill-active-icon/50 bg-accent-soft/60 text-foreground'
                        : 'border-[var(--hairline)] bg-canvas/45 text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                    "
                    @click="formValue.auth_type = option.value"
                  >
                    <span class="truncate">{{ option.label }}</span>
                    <span
                      class="flex size-3.5 shrink-0 items-center justify-center rounded-full border"
                      :class="
                        formValue.auth_type === option.value
                          ? 'border-pill-active-icon'
                          : 'border-muted-foreground/40'
                      "
                    >
                      <span
                        v-if="formValue.auth_type === option.value"
                        class="size-2 rounded-full bg-pill-active-icon"
                      />
                    </span>
                  </button>
                </div>

                <!-- Token / API Key 配置 -->
                <div v-if="formValue.auth_type === 'service_token'" class="space-y-4 pt-2">
                  <!-- 位置 -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">传递位置</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          选择 Token 或 API Key 的传递位置
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <RadioGroup v-model="formValue.auth_location" class="flex gap-4">
                      <div class="flex items-center space-x-2">
                        <RadioGroupItem value="header" id="loc-header" />
                        <Label for="loc-header" class="font-normal text-sm">Header</Label>
                      </div>
                      <div class="flex items-center space-x-2">
                        <RadioGroupItem value="query" id="loc-query" />
                        <Label for="loc-query" class="font-normal text-sm">Query</Label>
                      </div>
                    </RadioGroup>
                  </div>

                  <!-- 参数名 -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">参数名</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          设置传递 Token 或 API Key 的参数名称
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.param_name"
                        placeholder="例如 Authorization 或 api_key"
                        maxlength="100"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.param_name.length }}/100</span>
                    </div>
                  </div>

                  <!-- Service token / API key -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">Token / API Key</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          输入服务访问所需的 Token 或 API Key
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.auth_value"
                        placeholder="请输入 Token 或 API Key"
                        maxlength="2000"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.auth_value.length }}/2000</span>
                    </div>
                  </div>
                </div>

                <!-- OAuth 2.0 & OIDC 配置 -->
                <div v-if="formValue.auth_type === 'service_oauth'" class="space-y-4 pt-2">
                  <!-- grant_type -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">grant_type</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 2.0 授权类型
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <Input
                      v-model="formValue.oauth_grant_type"
                      placeholder="请输入 grant_type"
                      class="h-9"
                    />
                  </div>

                  <!-- TokenExchange endpoint_url -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">endpoint_url</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          Token 交换端点地址
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_endpoint_url"
                        placeholder="请输入 endpoint_url"
                        maxlength="600"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_endpoint_url.length }}/600</span>
                    </div>
                  </div>

                  <!-- audience -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">audience</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 2.0 受众标识
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_audience"
                        placeholder="请输入 audience"
                        maxlength="600"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_audience.length }}/600</span>
                    </div>
                  </div>

                  <!-- scope -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">scope</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 2.0 权限范围
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_scope"
                        placeholder="请输入 scope"
                        maxlength="600"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_scope.length }}/600</span>
                    </div>
                  </div>

                  <!-- client_id -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">client_id</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 2.0 客户端 ID
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_client_id"
                        placeholder="请输入 client_id"
                        maxlength="200"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_client_id.length }}/200</span>
                    </div>
                  </div>
                </div>

                <!-- OAuth standard 配置 -->
                <div v-if="formValue.auth_type === 'oauth_standard'" class="space-y-4 pt-2">
                  <!-- client_id -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">client_id</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 客户端 ID
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_client_id"
                        placeholder="请输入 client_id"
                        maxlength="100"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_client_id.length }}/100</span>
                    </div>
                  </div>

                  <!-- client_secret -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">client_secret</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 客户端密钥
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_client_secret"
                        placeholder="请输入 client_secret"
                        maxlength="100"
                        type="password"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_client_secret.length }}/100</span>
                    </div>
                  </div>

                  <!-- client_url -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">client_url</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 客户端 URL
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <Input
                      v-model="formValue.oauth_client_url"
                      placeholder="请输入 client_url"
                      class="h-9"
                    />
                  </div>

                  <!-- scope -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">scope</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 权限范围
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_scope"
                        placeholder="请输入 scope"
                        maxlength="500"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_scope.length }}/500</span>
                    </div>
                  </div>

                  <!-- authorization_url -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">authorization_url</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 授权地址
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <Input
                      v-model="formValue.oauth_authorization_url"
                      placeholder="请输入 authorization_url"
                      class="h-9"
                    />
                  </div>

                  <!-- authorization_content_type -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">authorization_content_type</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          授权请求的内容类型
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <Input
                      v-model="formValue.oauth_authorization_content_type"
                      placeholder="请输入 authorization_content_type"
                      class="h-9"
                    />
                  </div>
                </div>
              </div>
            </div>

          <!-- Footer -->
          <DialogFooter class="mt-0 shrink-0 flex-row justify-end gap-2 border-t border-[var(--hairline)] bg-surface px-6 py-4">
            <Button
              type="button"
              variant="outline"
              class="h-9 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
              @click="closeForm"
            >
              取消
            </Button>
            <LoadingButton type="submit" :loading="formBtnLoading" class="h-9 rounded-xl px-5 shadow-sm">
              保存
            </LoadingButton>
          </DialogFooter>
        </form>
      </div>
    </DialogScrollContent>
  </Dialog>
</TooltipProvider>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle, DialogFooter } from '@cool/ui/components/ui/dialog';
import { Button } from '@cool/ui/components/ui/button';
import LoadingButton from '@cool/ui/components/ui/button/LoadingButton.vue';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@cool/ui/components/ui/radio-group';
import { Puzzle, Code, Info } from 'lucide-vue-next';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@cool/ui/components/ui/tooltip';
import { useUserStore } from '@cool/shared/store/modules/user';
import PluginImportDialog from './PluginImportDialog.vue';
import PluginCodeDialog from './PluginCodeDialog.vue';
import {
  AuthorizationServiceLocation,
  AuthorizationType,
  RegisterPluginMeta,
} from '@cool/api/mindcore/v1/plugin';

const router = useRouter();
const emit = defineEmits(['reloadTable']);
const userStore = useUserStore();
const { currentTenantId } = storeToRefs(userStore);

const showModal = ref(false);
const formBtnLoading = ref(false);
const fileInputRef = ref<HTMLInputElement | null>(null);
const importDialogRef = ref();

const authTypeOptions = [
  { value: 'none', label: '不需要授权' },
  { value: 'service_token', label: 'Service Token / API Key' },
  { value: 'service_oauth', label: 'OAuth 2.0 & OIDC' },
  { value: 'oauth_standard', label: 'OAuth Standard' },
] as const;
const codeDialogRef = ref();

interface FormState {
  name: string;
  brief_intro: string;
  icon_uri: string;
  auth_type: string;
  auth_location: string;
  param_name: string;
  auth_value: string;
  oauth_grant_type: string;
  oauth_endpoint_url: string;
  oauth_audience: string;
  oauth_scope: string;
  oauth_client_id: string;
  oauth_client_secret: string;
  oauth_client_url: string;
  oauth_authorization_url: string;
  oauth_authorization_content_type: string;
}

const formValue = reactive<FormState>({
  name: '',
  brief_intro: '',
  icon_uri: '',
  auth_type: 'none',
  auth_location: 'header',
  param_name: '',
  auth_value: '',
  oauth_grant_type: '',
  oauth_endpoint_url: '',
  oauth_audience: '',
  oauth_scope: '',
  oauth_client_id: '',
  oauth_client_secret: '',
  oauth_client_url: '',
  oauth_authorization_url: '',
  oauth_authorization_content_type: '',
});

function resetForm() {
  formValue.name = '';
  formValue.brief_intro = '';
  formValue.icon_uri = '';
  formValue.auth_type = 'none';
  formValue.auth_location = 'header';
  formValue.param_name = '';
  formValue.auth_value = '';
  formValue.oauth_grant_type = '';
  formValue.oauth_endpoint_url = '';
  formValue.oauth_audience = '';
  formValue.oauth_scope = '';
  formValue.oauth_client_id = '';
  formValue.oauth_client_secret = '';
  formValue.oauth_client_url = '';
  formValue.oauth_authorization_url = '';
  formValue.oauth_authorization_content_type = '';
}

function handleImport() {
  showModal.value = false;
  importDialogRef.value?.openModal();
}

function handleCodeView() {
  showModal.value = false;
  codeDialogRef.value?.openModal();
}

function handleImportSuccess() {
  closeForm();
  emit('reloadTable');
}

function triggerFileInput() {
  fileInputRef.value?.click();
}

async function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;

  if (file.size > 2 * 1024 * 1024) {
    toast.error('图片大小不能超过 2MB');
    return;
  }

  if (!file.type.startsWith('image/')) {
    toast.error('请选择图片文件');
    return;
  }

  const reader = new FileReader();
  reader.onload = (e) => {
    formValue.icon_uri = e.target?.result as string;
  };
  reader.readAsDataURL(file);

  toast.success('图标已设置为本地预览（保存时将写入 icon_uri）');
}

async function confirmForm() {
  if (!formValue.name.trim()) {
    toast.error('请输入插件名称');
    return;
  }
  if (!formValue.brief_intro?.trim()) {
    toast.error('请输入一句话介绍');
    return;
  }
  if (formValue.auth_type === 'service_token' && (!formValue.param_name.trim() || !formValue.auth_value.trim())) {
    toast.error('请填写 Service token/API key 的参数名和值');
    return;
  }

  formBtnLoading.value = true;

  try {
    const res = await RegisterPluginMeta({
      name: formValue.name,
      desc: formValue.brief_intro,
      icon: formValue.icon_uri ? { uri: formValue.icon_uri, url: '' } : undefined,
      ...buildAuthPayload(),
      tenant_id: currentTenantId.value || 0,
    });

    toast.success('工具插件已创建');
    closeForm();
    emit('reloadTable');

    if (res?.plugin_id) {
      router.push({
        path: '/mindcore/library/plugin',
        query: { id: String(res.plugin_id) },
      });
    }
  } finally {
    formBtnLoading.value = false;
  }
}

function buildAuthPayload() {
  if (formValue.auth_type === 'service_token') {
    return {
      auth_type: AuthorizationType.AUTH_TYPE_SERVICE,
      location: formValue.auth_location === 'query'
        ? AuthorizationServiceLocation.AUTH_LOCATION_QUERY
        : AuthorizationServiceLocation.AUTH_LOCATION_HEADER,
      key: formValue.param_name,
      service_token: formValue.auth_value,
    };
  }

  if (formValue.auth_type === 'service_oauth') {
    return {
      auth_type: AuthorizationType.AUTH_TYPE_OAUTH,
      sub_auth_type: 1,
      oauth_info: JSON.stringify({
        mode: 'service_oauth',
        grant_type: formValue.oauth_grant_type,
        endpoint_url: formValue.oauth_endpoint_url,
        audience: formValue.oauth_audience,
        scope: formValue.oauth_scope,
        client_id: formValue.oauth_client_id,
      }),
    };
  }

  if (formValue.auth_type === 'oauth_standard') {
    return {
      auth_type: AuthorizationType.AUTH_TYPE_OAUTH,
      sub_auth_type: 2,
      oauth_info: JSON.stringify({
        mode: 'oauth_standard',
        client_id: formValue.oauth_client_id,
        client_secret: formValue.oauth_client_secret,
        client_url: formValue.oauth_client_url,
        scope: formValue.oauth_scope,
        authorization_url: formValue.oauth_authorization_url,
        authorization_content_type: formValue.oauth_authorization_content_type,
      }),
    };
  }

  return {
    auth_type: AuthorizationType.AUTH_TYPE_NONE,
  };
}

function closeForm() {
  showModal.value = false;
  resetForm();
}

function handleModalOpenChange(open: boolean) {
  if (!open) {
    closeForm();
  }
}

function openModal() {
  showModal.value = true;
  resetForm();
}

defineExpose({
  openModal,
});
</script>
