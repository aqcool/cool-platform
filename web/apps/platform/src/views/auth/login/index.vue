<template>
  <div class="w-full">
    <!-- Error Alert -->
    <Transition name="slide-fade">
      <Alert v-if="state.error" variant="destructive" class="mb-6 shadow-sm">
        <Lock v-if="mappedError?.isLocked" class="h-4 w-4" />
        <AlertCircle v-else class="h-4 w-4" />
        <AlertDescription class="ml-1">{{ state.error }}</AlertDescription>
      </Alert>
    </Transition>

    <!-- Main Content Container with Transitions -->
    <div class="relative transition-all duration-300">

      <Transition name="page-slide" mode="out-in">
        <KeepAlive include="StepIdentity">
          <StepIdentity
            v-if="state.step === 'identity'"
            v-model="state.identity"
            :loading="state.loading"
            :enabled-identifiers="enabledIdentifiers"
            :can-register="canRegister"
            :brand-color="brandColor"
            :brand-button-style="brandButtonStyle"
            :locale="locale"
            @submit="handleIdentitySubmit"
            @passkey="actionPasskeyLogin"
            @oauth="actionOAuthLogin"
            @register="openRegister"
          />
          <StepPassword
            v-else-if="state.step === 'password'"
            v-model="passwordInput"
            v-model:rememberDevice="state.rememberDevice"
            :display-identity="getDisplayIdentity()"
            :loading="state.loading"
            :locked-minutes="state.lockedMinutes"
            :can-use-verify-code="currentSignInFlags.allowVerifyCode"
            :verify-code-label="state.identityType === 'mobile' ? '改用短信验证码登录' : '改用邮箱验证码登录'"
            :can-reset-password="forgotPasswordMethods.length > 0"
            :brand-button-style="brandButtonStyle"
            @submit="actionPasswordLogin"
            @use-verify-code="switchToVerifyCodeLogin"
            @forgot-password="openResetPassword"
          />
          <StepMFAChoice
            v-else-if="state.step === 'mfa-choice'"
            :mfa-methods="state.mfaMethods"
            :masked-email="state.maskedEmail"
            :masked-mobile="state.maskedMobile"
            :loading="state.loading"
            @select="handleMFASelect"
            @use-backup="openBackupCodeStep"
          />
          <StepVerifyCode
            v-else-if="state.step === 'verify'"
            v-model="verifyCodeInput"
            :masked-target="state.maskedTarget || ''"
            :can-resend="canResendCode"
            :countdown="countdown"
            :loading="state.loading"
            :can-use-password="currentSignInFlags.allowPassword"
            :brand-button-style="brandButtonStyle"
            @submit="actionVerifyCodeLogin"
            @resend="triggerSendVerificationCode"
            @use-password="switchToPasswordLogin"
          />
          <Step2FA
            v-else-if="state.step === '2fa'"
            v-model:twoFACode="twoFACodeInput"
            v-model:backupCode="backupCodeInput"
            v-model:useBackupMode="useBackupMode"
            :loading="state.loading"
            :has-passkey="state.mfaMethods.includes('webauthn')"
            :passkey-only="state.mfaMethods.length === 1 && state.mfaMethods[0] === 'webauthn'"
            :allow-backup="allowBackupCode"
            :brand-button-style="brandButtonStyle"
            @submit="action2FALogin"
            @passkey="actionPasskey2FA"
          />
          <Step2FASetup
            v-else-if="state.step === '2fa-setup'"
            v-model:code="totpSetupCodeInput"
            :loading="state.loading"
            :secret="totpSetupSecret"
            :qr-code="totpSetupQrCode"
            :backup-codes="setupBackupCodes"
            :brand-button-style="brandButtonStyle"
            @submit="actionComplete2FASetup"
            @finish="actionFinish2FASetup"
          />
          <StepChangePassword
            v-else-if="state.step === 'change-password'"
            v-model="newPasswordInput"
            :display-identity="getDisplayIdentity()"
            :reason-message="changePasswordMessage"
            :loading="state.loading"
            :brand-button-style="brandButtonStyle"
            @submit="actionChangePassword"
          />
          <StepResetPassword
            v-else-if="state.step === 'reset-password'"
            :initial-identity="state.identity"
            :allowed-methods="forgotPasswordMethods"
            :brand-button-style="brandButtonStyle"
            @done="handleResetPasswordDone"
          />
          <StepRegister
            v-else-if="state.step === 'register'"
            :brand-button-style="brandButtonStyle"
            @done="handleResetPasswordDone"
          />
        </KeepAlive>
      </Transition>

      <!-- Back Button -->
      <Transition name="fade">
        <Button
          v-if="state.step !== 'identity' && !(state.step === '2fa-setup' && setupBackupCodes.length > 0)"
          variant="ghost"
          class="w-full mt-6 text-muted-foreground hover:text-foreground hover:bg-muted transition-colors active:scale-[0.98]"
          @click="handleBack"
        >
          <ArrowLeft class="w-4 h-4 mr-2" />
          返回上一步
        </Button>
      </Transition>
    </div>

    <Dialog :open="showCaptchaModal" @update:open="showCaptchaModal = $event">
      <DialogContent class="gap-5 sm:max-w-[390px]" @open-auto-focus="handleCaptchaOpenAutoFocus">
        <DialogHeader class="pr-6">
          <DialogTitle class="flex items-center gap-2">
            <ShieldCheck class="text-primary" data-icon="inline-start" />
            请完成安全检查
          </DialogTitle>
          <DialogDescription class="sr-only">完成安全验证后继续登录</DialogDescription>
        </DialogHeader>

        <ActionCaptcha
          ref="actionCaptchaRef"
          :type="captchaType"
          :prefetch="captchaPrefetch"
          @pass="handleCaptchaSuccess"
        />
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed, nextTick } from 'vue'
import { useUserStore } from '@cool/shared/store/modules/user'
import { Alert, AlertDescription } from '@cool/ui/components/ui/alert'
import { Button } from '@cool/ui/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog'
import { AlertCircle, ArrowLeft, Lock, ShieldCheck } from 'lucide-vue-next'
import ActionCaptcha from '@/views/auth/components/action-captcha.vue'

// Import Composables & Components
import { useLoginFlow } from './composables/useLoginFlow'
import StepIdentity from './components/StepIdentity.vue'
import StepPassword from './components/StepPassword.vue'
import StepMFAChoice from './components/StepMFAChoice.vue'
import StepVerifyCode from './components/StepVerifyCode.vue'
import Step2FA from './components/Step2FA.vue'
import Step2FASetup from './components/Step2FASetup.vue'
import StepChangePassword from './components/StepChangePassword.vue'
import StepResetPassword from './components/StepResetPassword.vue'
import StepRegister from './components/StepRegister.vue'

const {
  state,
  mappedError,
  passwordInput,
  newPasswordInput,
  changePasswordMessage,
  verifyCodeInput,
  twoFACodeInput,
  backupCodeInput,
  useBackupMode,
  totpSetupSecret,
  totpSetupQrCode,
  totpSetupCodeInput,
  setupBackupCodes,
  currentSignInFlags,

  canResendCode,
  countdown,
  showCaptchaModal,
  captchaType,
  prefetchKey,
  prefetchData,

  handleBack,
  getDisplayIdentity,
  handleCaptchaSuccess,
  triggerSendVerificationCode,

  actionCheckIdentity,
  actionPasswordLogin,
  actionVerifyCodeLogin,
  action2FALogin,
  actionComplete2FASetup,
  actionFinish2FASetup,
  actionChangePassword,
  actionPasskeyLogin,
  actionPasskey2FA,
  actionOAuthLogin,
  handleMFASelect,
  switchToVerifyCodeLogin,
  switchToPasswordLogin,
  openResetPassword,
  openRegister,
  openBackupCodeStep,
} = useLoginFlow()

type SignInIdentifier = 'username' | 'email' | 'mobile'

const props = withDefaults(
  defineProps<{
    locale?: 'zh-CN' | 'zh-TW' | 'en'
  }>(),
  {
    locale: 'zh-CN',
  }
)

const userStore = useUserStore()

const canRegister = computed(() => (userStore.loginConfig?.register_enable ?? 1) === 1)

const allowBackupCode = computed(() => {
  const methods = userStore.loginConfig?.mfa_methods
  if (!Array.isArray(methods) || methods.length === 0) return true
  return methods.includes('backup_code')
})

const forgotPasswordMethods = computed<string[]>(() => {
  const list = userStore.loginConfig?.forgot_password_methods
  if (!Array.isArray(list)) return ['email']
  return list.filter((item) => item === 'email' || item === 'mobile')
})

function handleResetPasswordDone(resetIdentity: string) {
  state.value.identity = resetIdentity
  state.value.step = 'identity'
  state.value.sessionToken = undefined
  passwordInput.value = ''
}

const enabledIdentifiers = computed<SignInIdentifier[]>(() => {
  const methods = userStore.loginConfig?.signin_methods
  if (!methods?.length) return ['username', 'email', 'mobile']
  const list = methods
    .filter((item) => item.password || item.verification_code)
    .map((item) => item.identifier as SignInIdentifier)
  return list.length > 0 ? list : ['username']
})

const brandColor = computed(() => {
  const color = userStore.loginConfig?.brand_color?.trim() || ''
  if (!/^#[0-9a-fA-F]{6}$/.test(color) || color.toUpperCase() === '#18181B') {
    return ''
  }
  return color
})

const brandButtonStyle = computed<Record<string, string> | undefined>(() => {
  const color = brandColor.value
  if (!color) return undefined
  const hex = color.slice(1)
  const r = Number.parseInt(hex.slice(0, 2), 16)
  const g = Number.parseInt(hex.slice(2, 4), 16)
  const b = Number.parseInt(hex.slice(4, 6), 16)
  const luminance = (r * 299 + g * 587 + b * 114) / 1000
  return {
    backgroundColor: color,
    borderColor: color,
    color: luminance >= 150 ? '#18181B' : '#FFFFFF',
  }
})

function detectIdentityType(raw: string): SignInIdentifier {
  if (raw.includes('@')) return 'email'
  if (/^1\d{10}$/.test(raw)) return 'mobile'
  return 'username'
}

async function handleIdentitySubmit() {
  const value = state.value.identity.trim()
  if (!value) return
  const detected = detectIdentityType(value)
  if (!enabledIdentifiers.value.includes(detected)) {
    const isEn = props.locale === 'en'
    if (detected === 'email') {
      state.value.error = isEn ? 'Email sign-in is disabled' : '当前未启用邮箱登录'
    } else if (detected === 'mobile') {
      state.value.error = isEn ? 'Phone sign-in is disabled' : '当前未启用手机号登录'
    } else {
      state.value.error = isEn ? 'Username sign-in is disabled' : '当前未启用用户名登录'
    }
    return
  }
  await actionCheckIdentity()
}

const actionCaptchaRef = ref()

// 计算预加载数据，确保 ref 正确解包
const captchaPrefetch = computed(() => ({
  key: prefetchKey.value,
  type: captchaType.value,
  data: prefetchData.value,
}))

function handleCaptchaOpenAutoFocus(event: Event) {
  event.preventDefault()
  void nextTick(() => {
    document
      .querySelector<HTMLInputElement>('[data-slot="dialog-content"][data-state="open"] [data-slot="captcha-traditional"] input')
      ?.focus()
  })
}

// 监听验证码弹窗显示，调用组件的 openCaptcha 方法
watch(showCaptchaModal, async (newVal) => {
  if (newVal) {
    await nextTick()
    actionCaptchaRef.value?.openCaptcha()
  }
})
</script>

<style scoped>
/* Alert animations */
.slide-fade-enter-active,
.slide-fade-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.slide-fade-enter-from {
  opacity: 0;
  transform: translateY(-10px);
}
.slide-fade-leave-to {
  opacity: 0;
  transform: translateY(10px);
}

/* Page sliding animations for steps */
.page-slide-enter-active,
.page-slide-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.page-slide-enter-from {
  opacity: 0;
  transform: translateX(20px);
}
.page-slide-leave-to {
  opacity: 0;
  transform: translateX(-20px);
}

/* Generic fade */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
