<template>
  <div class="w-full">
    <!-- Error Alert -->
    <Transition name="slide-fade">
      <Alert v-if="state.error" variant="destructive" class="mb-6 shadow-sm">
        <AlertCircle class="h-4 w-4" />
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
            @submit="actionCheckIdentity"
            @oauth="actionOAuthLogin"
            @register="$emit('goRegister')"
          />
          <StepPassword
            v-else-if="state.step === 'password'"
            v-model="passwordInput"
            v-model:rememberDevice="state.rememberDevice"
            :display-identity="getDisplayIdentity()"
            :loading="state.loading"
            :error="state.error"
            :mapped-error="mappedError"
            :failed-attempts="state.failedAttempts"
            :max-password-attempts="state.maxPasswordAttempts"
            :locked-minutes="state.lockedMinutes"
            @submit="actionPasswordLogin"
            @forgot-password="state.step = 'identity'"
          />
          <StepMFAChoice
            v-else-if="state.step === 'mfa-choice'"
            :mfa-methods="state.mfaMethods"
            :masked-email="state.maskedEmail"
            :masked-mobile="state.maskedMobile"
            :loading="state.loading"
            @select="handleMFASelect"
            @use-backup="action2FALogin(true)"
          />
          <StepVerifyCode
            v-else-if="state.step === 'verify'"
            v-model="verifyCodeInput"
            :masked-target="state.maskedTarget || ''"
            :can-resend="canResendCode"
            :countdown="countdown"
            :loading="state.loading"
            @submit="actionVerifyCodeLogin"
            @resend="triggerSendVerificationCode"
          />
          <Step2FA
            v-else-if="state.step === '2fa'"
            v-model:twoFACode="twoFACodeInput"
            v-model:backupCode="backupCodeInput"
            :loading="state.loading"
            @submit="action2FALogin"
          />
        </KeepAlive>
      </Transition>

      <!-- Back Button -->
      <Transition name="fade">
        <Button
          v-if="state.step !== 'identity'"
          variant="ghost"
          class="w-full mt-6 text-muted-foreground hover:text-foreground hover:bg-muted transition-colors active:scale-[0.98]"
          @click="handleBack"
        >
          <ArrowLeft class="w-4 h-4 mr-2" />
          返回上一步
        </Button>
      </Transition>
    </div>

    <!-- Captcha Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showCaptchaModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm">
          <div class="bg-card rounded-2xl border border-border p-6 w-full max-w-md mx-4 shadow-xl">
            <div class="flex justify-between items-center mb-4">
              <h3 class="text-lg font-semibold tracking-tight text-foreground">行为安全验证</h3>
              <button
                class="text-muted-foreground hover:text-foreground transition-colors p-1 rounded-md hover:bg-muted"
                @click="showCaptchaModal = false"
              >
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>

            <ActionCaptcha
              ref="actionCaptchaRef"
              :type="captchaType"
              :prefetch="captchaPrefetch"
              @pass="handleCaptchaSuccess"
              @close="showCaptchaModal = false"
            />
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { AlertCircle, ArrowLeft } from 'lucide-vue-next'
import ActionCaptcha from '@/views/auth/components/action-captcha.vue'

// Import Composables & Components
import { useLoginFlow } from './composables/useLoginFlow'
import { useLoginActions } from './composables/useLoginActions'
import StepIdentity from './components/StepIdentity.vue'
import StepPassword from './components/StepPassword.vue'
import StepMFAChoice from './components/StepMFAChoice.vue'
import StepVerifyCode from './components/StepVerifyCode.vue'
import Step2FA from './components/Step2FA.vue'

const {
  state,
  passwordInput,
  verifyCodeInput,
  twoFACodeInput,
  backupCodeInput,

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
  actionOAuthLogin,
  handleMFASelect,
} = useLoginFlow()

const { mappedError } = useLoginActions()

const actionCaptchaRef = ref()

// 计算预加载数据，确保 ref 正确解包
const captchaPrefetch = computed(() => ({
  key: prefetchKey.value,
  data: prefetchData.value,
}))

// 监听验证码弹窗显示，调用组件的 openCaptcha 方法
watch(showCaptchaModal, (newVal) => {
  if (newVal) {
    // 使用 nextTick 确保 DOM 更新完成后再调用
    setTimeout(() => {
      actionCaptchaRef.value?.openCaptcha()
    }, 0)
  }
})

defineEmits<{
  (e: 'goRegister'): void
}>()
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
