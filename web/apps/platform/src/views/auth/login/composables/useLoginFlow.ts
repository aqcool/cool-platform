import { ref, onBeforeUnmount, computed, watch } from 'vue'
import { useUserStore } from '@cool/shared/store/modules/user'
import { checkIdentity, getOAuthAuthUrl } from '@cool/api/polaris/v1/auth'
import { mapError, type MappedError } from '@cool/api/shared/error-mapping'
import { VerificationStep, VerificationCodeType } from '@cool/api/types/polaris/v1/auth'
import { useFingerprint } from '@/composables/useFingerprint'
import { useLoginActions } from './useLoginActions'
import { useCaptcha, type CaptchaPayload } from './useCaptcha'
import { toast } from 'vue-sonner'

const FLOW_RESET_ERROR_CODES = new Set([
  'LOGIN_FLOW_EXPIRED',
  'SESSION_EXPIRED',
  'MISSING_SESSION_TOKEN',
  'SESSION_IDENTITY_MISMATCH',
])

export type StepType =
  | 'identity'
  | 'password'
  | 'mfa-choice'
  | 'verify'
  | '2fa'
  | '2fa-setup'
  | 'change-password'
  | 'reset-password'
  | 'register'
  | 'success'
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
  const {
    loading: actionLoading,
    mappedError,
    submitLogin,
    submitPasskeyAuth,
    sendVerificationCode,
    completeConsoleLogin,
  } = useLoginActions()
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
  const newPasswordInput = ref('')
  const changePasswordMessage = ref('')
  const verifyCodeInput = ref<string[]>([])
  const twoFACodeInput = ref<string[]>([])
  const backupCodeInput = ref('')
  const useBackupMode = ref(false)
  const totpSetupSecret = ref('')
  const totpSetupQrCode = ref('')
  const totpSetupCodeInput = ref<string[]>([])
  const setupBackupCodes = ref<string[]>([])
  const pendingAccessToken = ref('')
  const pendingCaptchaAction = ref<'password' | 'verify'>('password')

  const canResendCode = ref(true)
  const countdown = ref(0)
  let countdownTimer: number | null = null

  watch(
    [() => state.value.identity, passwordInput, newPasswordInput, verifyCodeInput, twoFACodeInput, backupCodeInput, totpSetupCodeInput],
    () => {
      if (state.value.error && !state.value.lockedMinutes) {
        state.value.error = null
      }
    }
  )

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

  function clearError() {
    state.value.error = null
    state.value.lockedMinutes = undefined
    mappedError.value = null
  }

  function resetToIdentityStep() {
    state.value.step = 'identity'
    state.value.sessionToken = undefined
    passwordInput.value = ''
    verifyCodeInput.value = []
    twoFACodeInput.value = []
    backupCodeInput.value = ''
  }

  function reportError(error: unknown, preMapped?: MappedError | null) {
    const mapped = preMapped ?? mapError(error)
    if (FLOW_RESET_ERROR_CODES.has(mapped.code)) {
      resetToIdentityStep()
    }
    if (mapped.display === 'inline') {
      mappedError.value = mapped
      state.value.error = mapped.message
      state.value.lockedMinutes = mapped.isLocked ? mapped.remainingMinutes : undefined
      return
    }
    clearError()
    toast.error(mapped.message)
  }

  function handleMissingSession() {
    resetToIdentityStep()
    clearError()
    toast.error('会话已过期，请重新输入账号')
  }

  function handleBack() {
    clearError()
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
      useBackupMode.value = false
      twoFACodeInput.value = []
      backupCodeInput.value = ''
    } else if (state.value.step === '2fa-setup') {
      state.value.step = 'password'
      totpSetupCodeInput.value = []
      setupBackupCodes.value = []
      pendingAccessToken.value = ''
    } else if (state.value.step === 'change-password') {
      state.value.step = 'password'
      newPasswordInput.value = ''
      changePasswordMessage.value = ''
    } else if (state.value.step === 'reset-password') {
      state.value.step = state.value.sessionToken ? 'password' : 'identity'
    } else if (state.value.step === 'register') {
      state.value.step = 'identity'
    }
  }

  function getSignInMethodFlags(identityType?: IdentityType) {
    const type = identityType || 'username'
    const methods = userStore.loginConfig?.signin_methods
    if (!methods?.length) {
      return {
        allowPassword: true,
        allowVerifyCode: type === 'email' || type === 'mobile',
      }
    }
    const matched = methods.find((item) => item.identifier === type)
    if (!matched) {
      return {
        allowPassword: true,
        allowVerifyCode: type === 'email' || type === 'mobile',
      }
    }
    return {
      allowPassword: Boolean(matched.password),
      allowVerifyCode: type !== 'username' && Boolean(matched.verification_code),
    }
  }

  const currentSignInFlags = computed(() => getSignInMethodFlags(state.value.identityType))

  function getDisplayIdentity() {
    return state.value.maskedTarget || state.value.identity
  }

  async function actionCheckIdentity() {
    if (state.value.loading || actionLoading.value) return

    let shouldAutoSendCode = false
    state.value.loading = true
    clearError()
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
      const flags = getSignInMethodFlags(state.value.identityType)
      if (!flags.allowPassword && flags.allowVerifyCode) {
        state.value.step = 'verify'
        shouldAutoSendCode = true
      } else {
        handleNextStep(response.next_step)
      }
    } catch (error: any) {
      reportError(error)
    } finally {
      state.value.loading = false
    }

    if (shouldAutoSendCode) {
      await triggerSendVerificationCode()
    }
  }

  async function triggerSendVerificationCode() {
    if (!canResendCode.value || !state.value.sessionToken || state.value.loading || actionLoading.value) return
    
    state.value.loading = true
    clearError()
    try {
      const res = await sendVerificationCode(
        state.value.identity,
        state.value.identityType === 'mobile' ? 'mobile' : 'email',
        state.value.sessionToken
      )
      
      if (res.ok) {
        state.value.maskedTarget = res.maskedTarget || state.value.identity
        startCountdown()
      } else if (mappedError.value) {
        reportError(null, mappedError.value)
      }
    } catch (error: any) {
      reportError(error)
    } finally {
      state.value.loading = false
    }
  }

  function isCaptchaError(error: any): boolean {
    const captchaErrorCodes = new Set([
      'AUTH_CAPTCHA_INVALID',
      'AUTH_CAPTCHA_EXPIRED',
      'AUTH_CAPTCHA_REQUIRED',
      'MISSING_CAPTCHA',
    ])
    return captchaErrorCodes.has(mappedError.value?.code || '') || /captcha/i.test(error?.message || '')
  }

  async function actionPasswordLogin() {
    if (state.value.loading || actionLoading.value) return

    if (!state.value.sessionToken) {
      handleMissingSession()
      return
    }

    pendingCaptchaAction.value = 'password'
    state.value.loading = true
    clearError()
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
        handleNextStep(result.nextStep, result.mfaMethods, result)
      } else if (result.status === 'error') {
        toast.error(result.message)
      }
    } catch (error: any) {
      if (isCaptchaError(error)) {
        clearError()
        toast.error('验证码不正确或已失效')
        resetCaptcha()
        await openCaptchaModal()
      } else {
        reportError(error, mappedError.value)
      }
    } finally {
      state.value.loading = false
    }
  }

  async function handleCaptchaSuccess(payload: CaptchaPayload) {
    storeCaptchaResult(payload)
    if (pendingCaptchaAction.value === 'verify') {
      await actionVerifyCodeLogin()
      return
    }
    await actionPasswordLogin()
  }

  async function actionVerifyCodeLogin() {
    if (state.value.loading || actionLoading.value) return

    if (!state.value.sessionToken) {
      handleMissingSession()
      return
    }

    const codeType = state.value.identityType === 'email'
      ? VerificationCodeType.VERIFICATION_CODE_TYPE_EMAIL
      : VerificationCodeType.VERIFICATION_CODE_TYPE_SMS

    pendingCaptchaAction.value = 'verify'
    state.value.loading = true
    clearError()
    try {
      const result = await submitLogin({
        identity: state.value.identity,
        sessionToken: state.value.sessionToken,
        verificationCode: verifyCodeInput.value.join(''),
        verificationCodeType: codeType,
        captchaType: captchaType.value,
        captchaKey: captchaKey.value,
        captchaValue: captchaValue.value,
        rememberDevice: state.value.rememberDevice,
      })

      if (result.status === 'continue') {
        handleNextStep(result.nextStep, result.mfaMethods, result)
      } else if (result.status === 'error') {
        toast.error(result.message)
      }
    } catch (error: any) {
      if (isCaptchaError(error)) {
        clearError()
        toast.error('验证码不正确或已失效')
        resetCaptcha()
        await openCaptchaModal()
      } else {
        reportError(error, mappedError.value)
      }
    } finally {
      state.value.loading = false
    }
  }

  async function action2FALogin(useBackup: boolean = false) {
    if (state.value.loading || actionLoading.value) return

    if (!state.value.sessionToken) {
      handleMissingSession()
      return
    }

    const codeType = useBackup
      ? VerificationCodeType.VERIFICATION_CODE_TYPE_BACKUP_CODE
      : VerificationCodeType.VERIFICATION_CODE_TYPE_TOTP

    state.value.loading = true
    clearError()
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
      } else if (result.status === 'error') {
        toast.error(result.message)
      }
    } catch (error: any) {
      reportError(error, mappedError.value)
    } finally {
      state.value.loading = false
    }
  }

  async function actionComplete2FASetup() {
    if (state.value.loading || actionLoading.value) return

    if (!state.value.sessionToken) {
      handleMissingSession()
      return
    }

    state.value.loading = true
    clearError()
    try {
      const result = await submitLogin({
        identity: state.value.identity,
        sessionToken: state.value.sessionToken,
        verificationCode: totpSetupCodeInput.value.join(''),
        verificationCodeType: VerificationCodeType.VERIFICATION_CODE_TYPE_TOTP,
        rememberDevice: state.value.rememberDevice,
      })

      if (result.status === 'setup-complete') {
        setupBackupCodes.value = result.backupCodes
        pendingAccessToken.value = result.accessToken
      } else if (result.status === 'continue') {
        handleNextStep(result.nextStep, result.mfaMethods, result)
      } else if (result.status === 'error') {
        toast.error(result.message)
      }
    } catch (error: any) {
      reportError(error, mappedError.value)
    } finally {
      state.value.loading = false
    }
  }

  async function actionFinish2FASetup() {
    if (!pendingAccessToken.value || state.value.loading || actionLoading.value) return
    state.value.loading = true
    try {
      await completeConsoleLogin(pendingAccessToken.value)
    } catch (error: any) {
      reportError(error)
    } finally {
      state.value.loading = false
    }
  }

  async function actionChangePassword() {
    if (state.value.loading || actionLoading.value) return
    if (!state.value.sessionToken) {
      handleMissingSession()
      return
    }
    state.value.loading = true
    clearError()
    try {
      const result = await submitLogin({
        identity: state.value.identity,
        sessionToken: state.value.sessionToken,
        newPassword: newPasswordInput.value,
        rememberDevice: state.value.rememberDevice,
      })
      if (result.status === 'continue') {
        newPasswordInput.value = ''
        handleNextStep(result.nextStep, result.mfaMethods, result)
      } else if (result.status === 'error') {
        toast.error(result.message)
      }
    } catch (error: any) {
      reportError(error, mappedError.value)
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
    if (stepStr === 'step_2fa_setup' || stepStr === '2fa_setup' || Number(nextStep) === 5) {
      totpSetupSecret.value = loginResult?.totpSetupSecret || ''
      totpSetupQrCode.value = loginResult?.totpSetupQrCode || ''
      totpSetupCodeInput.value = []
      setupBackupCodes.value = []
      pendingAccessToken.value = ''
      state.value.step = '2fa-setup'
    } else if (stepStr === 'step_change_password' || stepStr === 'change_password' || Number(nextStep) === 6) {
      newPasswordInput.value = ''
      changePasswordMessage.value = loginResult?.message || ''
      state.value.step = 'change-password'
    } else if (stepStr === 'step_2fa' || stepStr === '2fa') {
      state.value.mfaMethods = mfaMethods || []
      // 如果有多种 MFA 方法，显示选择页面
      if (mfaMethods && mfaMethods.length > 1) {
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
      toast.error('验证码加载失败，请稍后重试')
      return
    }
    showCaptchaModal.value = true
  }

  async function actionPasskeyLogin() {
    if (state.value.loading || actionLoading.value) return
    state.value.loading = true
    clearError()
    try {
      const result = await submitPasskeyAuth({
        identity: state.value.identity.trim() || undefined,
      })
      if (result.status === 'error') {
        toast.error(result.message)
      }
    } catch (error: any) {
      reportError(error, mappedError.value)
    } finally {
      state.value.loading = false
    }
  }

  async function actionPasskey2FA() {
    if (state.value.loading || actionLoading.value) return
    if (!state.value.sessionToken) {
      handleMissingSession()
      return
    }
    state.value.loading = true
    clearError()
    try {
      const result = await submitPasskeyAuth({
        loginSessionToken: state.value.sessionToken,
      })
      if (result.status === 'error') {
        toast.error(result.message)
      }
    } catch (error: any) {
      reportError(error, mappedError.value)
    } finally {
      state.value.loading = false
    }
  }

  // 选择 MFA 方法后的处理
  function handleMFASelect(method: string) {
    if (method === 'webauthn') {
      void actionPasskey2FA()
    } else if (method === 'sms') {
      state.value.mfaMethods = [method]
      state.value.step = 'verify'
      triggerSendVerificationCode()
    } else if (method === 'email') {
      state.value.mfaMethods = [method]
      state.value.step = 'verify'
      triggerSendVerificationCode()
    } else {
      // TOTP 或备用码
      useBackupMode.value = false
      state.value.mfaMethods = state.value.mfaMethods.filter((m) => m === 'totp' || m === 'webauthn')
      state.value.step = '2fa'
    }
  }

  function switchToVerifyCodeLogin() {
    clearError()
    state.value.step = 'verify'
    if (canResendCode.value) {
      void triggerSendVerificationCode()
    }
  }

  function switchToPasswordLogin() {
    clearError()
    state.value.step = 'password'
  }

  function openResetPassword() {
    clearError()
    state.value.step = 'reset-password'
  }

  function openRegister() {
    clearError()
    state.value.step = 'register'
  }

  function openBackupCodeStep() {
    clearError()
    useBackupMode.value = true
    state.value.step = '2fa'
  }

  async function actionOAuthLogin(provider: string) {
    if (state.value.loading || actionLoading.value) return

    state.value.loading = true
    clearError()
    try {
      const redirectUri = window.location.origin + '/auth/callback'
      const response = await getOAuthAuthUrl(provider, redirectUri)
      if (response.auth_url) {
        window.location.href = response.auth_url
      } else {
        toast.error('获取授权链接失败')
      }
    } catch (error: any) {
      reportError(error)
    } finally {
      state.value.loading = false
    }
  }

  return {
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
  }
}
