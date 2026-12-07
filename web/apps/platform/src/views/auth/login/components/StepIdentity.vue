<template>
  <div class="space-y-5">
    <!-- 输入框区域 -->
    <div>
      <label class="text-sm font-medium text-foreground/90 mb-3 block">
        {{ inputLabel }}
      </label>
      <div class="relative p-1 -m-1">
        <Input
          ref="inputRef"
          v-model="modelValue"
          type="text"
          autocomplete="username"
          :placeholder="inputPlaceholder"
          :disabled="loading"
          class="h-9 px-3 text-sm bg-white dark:bg-background border-border/80 rounded-xl transition-all duration-200 focus:outline-none focus:outline-2 focus:outline-primary/30 focus:border-primary"
          @keyup.enter="$emit('submit')"
        />
      </div>
    </div>

    <!-- 服务协议勾选 -->
    <div v-if="agreePolicy === 'manual'" class="flex items-start gap-2">
      <Checkbox id="terms" v-model="agreed" class="mt-0.5" />
      <label for="terms" class="text-xs text-muted-foreground leading-5 cursor-pointer">
        {{ isEn ? 'I have read and agree to the ' : '我已阅读并同意' }}
        <a
          :href="termsUrl || '#'"
          :target="termsUrl ? '_blank' : undefined"
          :rel="termsUrl ? 'noopener noreferrer' : undefined"
          class="text-primary hover:underline"
          :style="brandLinkStyle"
          @click="(e) => !termsUrl && e.preventDefault()"
          >{{ isEn ? 'Terms' : '服务协议' }}</a
        >
        {{ isEn ? ' and ' : '和' }}
        <a
          :href="privacyUrl || '#'"
          :target="privacyUrl ? '_blank' : undefined"
          :rel="privacyUrl ? 'noopener noreferrer' : undefined"
          class="text-primary hover:underline"
          :style="brandLinkStyle"
          @click="(e) => !privacyUrl && e.preventDefault()"
          >{{ isEn ? 'Privacy Policy' : '隐私条款' }}</a
        >
      </label>
    </div>
    <p v-else-if="termsUrl || privacyUrl" class="text-xs text-muted-foreground leading-5">
      {{ isEn ? 'By continuing, you agree to the ' : '继续登录即表示您同意' }}
      <a
        :href="termsUrl || '#'"
        :target="termsUrl ? '_blank' : undefined"
        :rel="termsUrl ? 'noopener noreferrer' : undefined"
        class="text-primary hover:underline"
        :style="brandLinkStyle"
        @click="(e) => !termsUrl && e.preventDefault()"
        >{{ isEn ? 'Terms' : '服务协议' }}</a
      >
      {{ isEn ? ' and ' : '和' }}
      <a
        :href="privacyUrl || '#'"
        :target="privacyUrl ? '_blank' : undefined"
        :rel="privacyUrl ? 'noopener noreferrer' : undefined"
        class="text-primary hover:underline"
        :style="brandLinkStyle"
        @click="(e) => !privacyUrl && e.preventDefault()"
        >{{ isEn ? 'Privacy Policy' : '隐私条款' }}</a
      >
    </p>

    <!-- 继续按钮 -->
    <div class="relative">
      <Button
        class="w-full h-12 text-[15px] font-semibold rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground shadow-sm shadow-primary/25 hover:shadow-md hover:shadow-primary/30 active:shadow-none transition-all duration-200 active:scale-[0.98] disabled:opacity-50 disabled:cursor-not-allowed"
        :style="brandButtonStyle"
        :disabled="!modelValue || (agreePolicy === 'manual' && !agreed) || loading"
        @click="$emit('submit')"
      >
        <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
        {{ loading ? (isEn ? 'Checking...' : '安全环境检查中...') : isEn ? 'Sign in' : '登录' }}
      </Button>
    </div>

    <Button
      v-if="passkeyEnabled"
      type="button"
      variant="outline"
      class="w-full h-11 text-sm font-medium rounded-xl"
      :disabled="(agreePolicy === 'manual' && !agreed) || loading"
      @click="$emit('passkey')"
    >
      <Fingerprint class="w-4 h-4 mr-2" />
      {{ isEn ? 'Sign in with Passkey' : '使用通行密钥登录' }}
    </Button>

    <OAuthGroup v-if="socialLoginEnabled" :locale="locale" @select="(p) => $emit('oauth', p)" />

    <div v-if="canRegister" class="pt-1 text-center text-xs text-muted-foreground">
      {{ isEn ? "Don't have an account?" : '还没有账号？' }}
      <button
        type="button"
        class="ml-1 font-medium text-primary hover:underline"
        :style="brandLinkStyle"
        @click="$emit('register')"
      >
        {{ isEn ? 'Sign up' : '立即注册' }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onActivated, nextTick, computed } from 'vue';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Fingerprint, Loader2 } from 'lucide-vue-next';
import { isWebAuthnSupported } from '@cool/api/polaris/v1/webauthn';
import { useUserStore } from '@cool/shared/store/modules/user';
import OAuthGroup from './OAuthGroup.vue';

type SignInIdentifier = 'username' | 'email' | 'mobile';

const props = withDefaults(
  defineProps<{
    loading: boolean;
    enabledIdentifiers?: SignInIdentifier[];
    canRegister?: boolean;
    brandColor?: string;
    brandButtonStyle?: Record<string, string>;
    locale?: 'zh-CN' | 'zh-TW' | 'en';
  }>(),
  {
    enabledIdentifiers: () => ['username', 'email', 'mobile'],
    canRegister: false,
    brandColor: '',
    brandButtonStyle: undefined,
    locale: 'zh-CN',
  }
);

const userStore = useUserStore();
const modelValue = defineModel<string>({ required: true });
const agreed = ref(true);
const inputRef = ref<InstanceType<typeof Input> | null>(null);

const isEn = computed(() => props.locale === 'en');
const socialLoginEnabled = computed(() => userStore.loginConfig?.social_login_enable !== false);
const passkeyEnabled = computed(
  () => Boolean(userStore.loginConfig?.passkey_enable) && isWebAuthnSupported()
);
const agreePolicy = computed(() => userStore.loginConfig?.agree_to_terms_policy || 'manual');
const termsUrl = computed(() => userStore.loginConfig?.terms_of_use_url?.trim() || '');
const privacyUrl = computed(() => userStore.loginConfig?.privacy_policy_url?.trim() || '');
const brandLinkStyle = computed(() =>
  props.brandColor ? { color: props.brandColor } : undefined
);

function getIdentifierLabel(id: SignInIdentifier) {
  if (id === 'email') return isEn.value ? 'Email' : '邮箱';
  if (id === 'mobile') return isEn.value ? 'Phone' : '手机号';
  return isEn.value ? 'Username' : '用户名';
}

const inputLabel = computed(() => {
  const list = props.enabledIdentifiers;
  if (!list.length) return getIdentifierLabel('username');
  return list.map(getIdentifierLabel).join(' / ');
});

const inputPlaceholder = computed(() => {
  const list = props.enabledIdentifiers;
  if (!list.length) {
    return isEn.value ? 'Enter username' : '请输入用户名';
  }
  if (isEn.value) {
    return `Enter ${list.map((id) => getIdentifierLabel(id).toLowerCase()).join(', ')}`;
  }
  return `请输入${list.map(getIdentifierLabel).join('、')}`;
});

// 组件激活时自动聚焦输入框（KeepAlive 场景）
onActivated(() => {
  nextTick(() => {
    // Input 是 Vue 组件，需要通过 $el 访问原生 DOM 元素
    const el = inputRef.value?.$el as HTMLElement | undefined;
    if (el?.tagName === 'INPUT') {
      (el as HTMLInputElement).focus();
    } else {
      // 如果 $el 不是 input，尝试查找内部的 input 元素
      el?.querySelector('input')?.focus();
    }
  });
});

defineEmits<{
  (e: 'submit'): void;
  (e: 'passkey'): void;
  (e: 'oauth', provider: string): void;
  (e: 'register'): void;
}>();
</script>
