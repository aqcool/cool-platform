import { ref, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/store/modules/user'
import { login, sendSmsCode, sendEmailCode } from '@/api/core/v1/auth'
import { GetActionCaptcha } from '@/api/core/v1/site'
import { VerificationStep, VerificationCodeType } from '@/api/shared/types'
import { useFingerprint } from '@/composables/useFingerprint'
import { mapError, MappedError } from '@/api/shared/error-mapping'

export interface LoginCredentials {
  identity: string
  sessionToken: string
  password?: string
  verificationCode?: string
  verificationCodeType?: VerificationCodeType
  captchaType?: string
  captchaKey?: string
  captchaValue?: string
  rememberDevice?: boolean
}

export type LoginResult =
  | { status: 'continue'; nextStep: VerificationStep; message?: string; failedAttempts?: number; remainingAttempts?: number }
  | { status: 'success'; accessToken: string }
  | { status: 'error'; message: string; mappedError?: MappedError }

export function useLoginActions() {
  const router = useRouter()
  const userStore = useUserStore()
  const { getFingerprint } = useFingerprint()

  const loading = ref(false)
  const error = ref<string | null>(null)
  const mappedError = ref<MappedError | null>(null)
  const failedAttempts = ref<number>(0)

  async function submitLogin(credentials: LoginCredentials): Promise<LoginResult> {
    loading.value = true
    error.value = null
    mappedError.value = null

    try {
      const fingerprint = await getFingerprint()
      
      const params: Record<string, any> = {
        identity: credentials.identity,
        session_token: credentials.sessionToken,
        remember_device: credentials.rememberDevice ?? true,
        device_fingerprint: fingerprint,
      }

      if (credentials.password) {
        params.password = credentials.password
      }

      if (credentials.verificationCode) {
        params.verification_code = credentials.verificationCode
        params.verification_code_type = credentials.verificationCodeType
      }

      if (credentials.captchaKey) {
        params.captcha_type = credentials.captchaType
        params.captcha_key = credentials.captchaKey
        params.captcha_value = credentials.captchaValue
      }

      const response = await login(params)
      return handleLoginResponse(response)
    } catch (err: any) {
      const mapped = mapError(err)
      mappedError.value = mapped
      error.value = mapped.message
      throw err
    } finally {
      loading.value = false
    }
  }

  function handleLoginResponse(response: any): LoginResult {
    if (response.status === 'continue') {
      return {
        status: 'continue' as const,
        nextStep: response.next_step as VerificationStep,
        message: response.message,
      }
    }

    if (response.status === 'success' && response.access_token) {
      userStore.setToken(response.access_token)
      if (response.refresh_token) {
        userStore.setRefreshToken(response.refresh_token)
      }
      router.push('/')
      return {
        status: 'success' as const,
        accessToken: response.access_token,
      }
    }

    error.value = response.message || '登录失败'
    return {
      status: 'error' as const,
      message: response.message || '登录失败',
    }
  }

  async function sendVerificationCode(
    identity: string,
    identityType: 'email' | 'mobile',
    sessionToken: string
  ) {
    try {
      if (identityType === 'mobile') {
        await sendSmsCode({
          mobile: identity,
          event: 'login',
          session_token: sessionToken,
        })
      } else {
        await sendEmailCode({
          email: identity,
          event: 'login',
          session_token: sessionToken,
        })
      }
      return true
    } catch (err: any) {
      const mapped = mapError(err)
      mappedError.value = mapped
      error.value = mapped.message
      return false
    }
  }

  return {
    loading,
    error,
    mappedError,
    failedAttempts,
    submitLogin,
    sendVerificationCode,
  }
}
