import { ref, onBeforeUnmount, computed } from 'vue'
import { useUserStore } from '@/store/modules/user'
import { checkIdentity, getOAuthAuthUrl } from '@/api/core/v1/auth'
import { VerificationStep, VerificationCodeType } from '@/api/types/core/v1/auth'
import { useFingerprint } from '@/composables/useFingerprint'
import { useLoginActions } from './useLoginActions'
import { useCaptcha, type CaptchaPayload } from './useCaptcha'
import { toast } from 'vue-sonner'

export type StepType = 'identity' | 'password' | 'mfa-choice' | 'verify' | '2fa' | 'success'
export type IdentityType = 'email' | 'username' | 'mobile'

export interface LoginFlowState {
  step: StepType
  identity: string
  identityType?: IdentityType
  maskedTarget?: string
  maskedEmail?: string
  maskedMobile?: string
  sessionToken?: string
  rememberDevice: boolean
  loading: boolean
  error: string | null
  // MFA 相关
  mfaMethods: string[]
  has2FA: boolean
  // 密码失败次数
  failedAttempts?: number
  maxPasswordAttempts?: number
  lockedMinutes?: number
}

function identifyTypeLocal(identity: string): IdentityType {
  if (identity.includes('@')) return 'email'
  if (/^1\d{10}$/.test(identity)) return 'mobile'
  return 'username'
}

export function useLoginFlow() {
  const userStore = useUserStore()
  const configCaptchaType = computed(() => userStore.loginConfig?.captcha_type)
  const { getFingerprint } = useFingerprint()
  const { loading: actionLoading, mappedError, submitLogin, sendVerificationCode } = useLoginActions()
  const {
    captchaType,
    captchaKey,
    captchaValue,
    showCaptchaModal,
    prefetchKey,
    prefetchData,
    preloadCaptcha,
    handleCaptchaSuccess: storeCaptchaResult,
    resetCaptcha,
  } = useCaptcha(configCaptchaType)

  const state = ref<LoginFlowState>({
    step: 'identity',
    identity: '',
    rememberDevice: true,
    loading: false,
    error: null,
    mfaMethods: [],
    has2FA: false,
  })

  const passwordInput = ref('')
  const verifyCodeInput = ref<string[]>([])
  const twoFACodeInput = ref<string[]>([])
  const backupCodeInput = ref('')

  const canResendCode = ref(true)
  const countdown = ref(0)
  let countdownTimer: number | null = null

  onBeforeUnmount(() => {
    clearTimer()
  })

  function clearTimer() {
    if (countdownTimer) {
      clearInterval(countdownTimer)
      countdownTimer = null
    }
    canResendCode.value = true
    countdown.value = 0
  }

  function startCountdown() {
    canResendCode.value = false
    countdown.value = 60
    countdownTimer = window.setInterval(() => {
      countdown.value--
      if (countdown.value <= 0) {
        clearTimer()
      }
    }, 1000)
  }

  function handleBack() {
    if (state.value.step === 'password' || state.value.step === 'verify') {
      state.value.step = 'identity'
      passwordInput.value = ''
      verifyCodeInput.value = []
      resetCaptcha()
      clearTimer()
    } else if (state.value.step === 'mfa-choice') {
      state.value.step = 'password'
      state.value.mfaMethods = []
    } else if (state.value.step === '2fa') {
      // 如果有多种 MFA 方法，返回选择页面
      if (state.value.mfaMethods.length > 1) {
        state.value.step = 'mfa-choice'
      } else {
        state.value.step = 'password'
      }
      twoFACodeInput.value = []
      backupCodeInput.value = ''
    }
  }

  function getDisplayIdentity() {
    return state.value.maskedTarget || state.value.identity
  }

  async function actionCheckIdentity() {
    if (state.value.loading || actionLoading.value) return

    state.value.loading = true
    state.value.error = null
    try {
      const fingerprint = await getFingerprint()
      const response = await checkIdentity({
        identity: state.value.identity,
        captcha_key: '',
        captcha_value: '',
        device_fingerprint: fingerprint,
      })

      // 身份关联信息（脱敏邮箱/手机号、2FA状态等）在密码验证成功后才返回
      state.value.sessionToken = response.session_token
      state.value.identityType = identifyTypeLocal(state.value.identity)
      handleNextStep(response.next_step)
    } catch (error: any) {
      state.value.error = error.message || error.error_description || '检查失败'
    } finally {
      state.value.loading = false
    }
  }

  async function triggerSendVerificationCode() {
    if (!canResendCode.value || !state.value.sessionToken || state.value.loading || actionLoading.value) return
    
    state.value.loading = true
    state.value.error = null
    try {
      const success = await sendVerificationCode(
        state.value.identity,
        state.value.identityType === 'mobile' ? 'mobile' : 'email',
        state.value.sessionToken
      )
      
      if (success) {
        startCountdown()
      }
    } catch (error: any) {
      state.value.error = error.message || '发送失败'
    } finally {
      state.value.loading = false
    }
  }

  async function actionPasswordLogin() {
    if (state.value.loading || actionLoading.value) return

    if (!state.value.sessionToken) {
      state.value.error = '会话已过期，请重新输入账号'
      state.value.step = 'identity'
      return
    }

    state.value.loading = true
    state.value.error = null
    try {
      const result = await submitLogin({
        identity: state.value.identity,
        sessionToken: state.value.sessionToken,
        password: passwordInput.value,
        captchaType: captchaType.value,
        captchaKey: captchaKey.value,
        captchaValue: captchaValue.value,
        rememberDevice: state.value.rememberDevice,
      })

      if (result.status === 'continue') {
        handleNextStep(result.nextStep, undefined, result)
      }
    } catch (error: any) {
      const captchaErrorCodes = new Set([
        'AUTH_CAPTCHA_INVALID',
        'AUTH_CAPTCHA_EXPIRED',
        'AUTH_CAPTCHA_REQUIRED',
        'MISSING_CAPTCHA',
      ])
      if (captchaErrorCodes.has(mappedError.value?.code || '') || /captcha/i.test(error?.message || '')) {
        state.value.error = null
        toast.error('验证码不正确或已失效')
        resetCaptcha()
        await openCaptchaModal()
      } else {
        state.value.error = mappedError.value?.message || error.message || '登录失败'
      }
    } finally {
      state.value.loading = false
    }
  }

  async function handleCaptchaSuccess(payload: CaptchaPayload) {
    storeCaptchaResult(payload)
    await actionPasswordLogin()
  }

  async function actionVerifyCodeLogin() {
    if (state.value.loading || actionLoading.value) return

    if (!state.value.sessionToken) {
      state.value.error = '会话已过期，请重新开始'
      state.value.step = 'identity'
      return
    }

    const codeType = state.value.identityType === 'email'
      ? VerificationCodeType.VERIFICATION_CODE_TYPE_EMAIL
      : VerificationCodeType.VERIFICATION_CODE_TYPE_SMS

    state.value.loading = true
    state.value.error = null
    try {
      const result = await submitLogin({
        identity: state.value.identity,
        sessionToken: state.value.sessionToken,
        verificationCode: verifyCodeInput.value.join(''),
        verificationCodeType: codeType,
        rememberDevice: state.value.rememberDevice,
      })

      if (result.status === 'continue') {
        handleNextStep(result.nextStep, undefined, result)
      }
    } catch (error: any) {
      state.value.error = error.message || '验证失败'
    } finally {
      state.value.loading = false
    }
  }

  async function action2FALogin(useBackup: boolean = false) {
    if (state.value.loading || actionLoading.value) return

    if (!state.value.sessionToken) {
      state.value.error = '会话已过期'
      state.value.step = 'identity'
      return
    }

    const codeType = useBackup
      ? VerificationCodeType.VERIFICATION_CODE_TYPE_BACKUP_CODE
      : VerificationCodeType.VERIFICATION_CODE_TYPE_TOTP

    state.value.loading = true
    state.value.error = null
    try {
      const result = await submitLogin({
        identity: state.value.identity,
        sessionToken: state.value.sessionToken,
        verificationCode: useBackup ? backupCodeInput.value : twoFACodeInput.value.join(''),
        verificationCodeType: codeType,
        rememberDevice: state.value.rememberDevice,
      })

      if (result.status === 'continue') {
        handleNextStep(result.nextStep, undefined, result)
      }
    } catch (error: any) {
      state.value.error = error.message || '验证失败'
    } finally {
      state.value.loading = false
    }
  }

  function handleNextStep(nextStep: VerificationStep | string, mfaMethods?: string[], loginResult?: any) {
    const stepStr = String(nextStep).toLowerCase()
    // 保存失败次数信息
    if (loginResult) {
      state.value.failedAttempts = loginResult.failedAttempts
      state.value.maxPasswordAttempts = loginResult.maxPasswordAttempts
    }
    if (stepStr === 'step_2fa' || stepStr === '2fa') {
      // 如果有多种 MFA 方法，显示选择页面
      if (mfaMethods && mfaMethods.length > 1) {
        state.value.mfaMethods = mfaMethods
        state.value.step = 'mfa-choice'
      } else {
        state.value.step = '2fa'
      }
    } else if (stepStr === 'step_email_code' || stepStr === 'email_code' || stepStr === 'step_sms_code' || stepStr === 'sms_code') {
      state.value.step = 'verify'
    } else if (stepStr === 'step_captcha' || stepStr === 'captcha') {
      void openCaptchaModal()
    } else if (stepStr === 'step_mfa_choice' || stepStr === 'mfa_choice') {
      state.value.mfaMethods = mfaMethods || []
      state.value.step = 'mfa-choice'
    } else {
      state.value.step = 'password'
    }
  }

  async function openCaptchaModal() {
    const loaded = await preloadCaptcha()
    if (!loaded) {
      state.value.error = '验证码加载失败，请稍后重试'
      return
    }
    showCaptchaModal.value = true
  }

  // 选择 MFA 方法后的处理
  function handleMFASelect(method: string) {
    state.value.mfaMethods = [method]
    if (method === 'webauthn') {
      // WebAuthn 有单独的流程，这里简化处理
      state.value.step = '2fa'
    } else if (method === 'sms') {
      state.value.step = 'verify'
      triggerSendVerificationCode()
    } else if (method === 'email') {
      state.value.step = 'verify'
      triggerSendVerificationCode()
    } else {
      // TOTP 或备用码
      state.value.step = '2fa'
    }
  }

  async function actionOAuthLogin(provider: string) {
    if (state.value.loading || actionLoading.value) return

    state.value.loading = true
    state.value.error = null
    try {
      const redirectUri = window.location.origin + '/auth/callback'
      const response = await getOAuthAuthUrl(provider, redirectUri)
      if (response.auth_url) {
        window.location.href = response.auth_url
      } else {
        state.value.error = '获取授权链接失败'
      }
    } catch (error: any) {
      state.value.error = error.message || '获取授权链接失败'
    } finally {
      state.value.loading = false
    }
  }

  return {
    state,
    mappedError,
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
  }
}
