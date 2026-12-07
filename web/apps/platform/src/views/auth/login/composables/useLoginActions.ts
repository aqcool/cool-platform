import { ref } from 'vue'
import { authorizeConsole } from '@/auth/oidc'
import { login, sendSmsCode, sendEmailCode } from '@cool/api/polaris/v1/auth'
import {
  startWebAuthnAuthentication,
  finishWebAuthnAuthentication,
  isWebAuthnSupported,
  parseRequestOptions,
  serializeAuthenticationCredential,
  isWebAuthnDOMError,
  formatWebAuthnError,
} from '@cool/api/polaris/v1/webauthn'
import { VerificationStep, VerificationCodeType, type AuthLoginRequest } from '@cool/api/types/polaris/v1/auth'
import { useFingerprint } from '@/composables/useFingerprint'
import { mapError, MappedError } from '@cool/api/shared/error-mapping'

export interface LoginCredentials {
  identity: string
  sessionToken: string
  password?: string
  newPassword?: string
  verificationCode?: string
  verificationCodeType?: VerificationCodeType
  captchaType?: string
  captchaKey?: string
  captchaValue?: string
  rememberDevice?: boolean
}

export type LoginResult =
  | {
      status: 'continue'
      nextStep: VerificationStep
      mfaMethods?: string[]
      totpSetupSecret?: string
      totpSetupQrCode?: string
      message?: string
      failedAttempts?: number
      remainingAttempts?: number
    }
  | { status: 'setup-complete'; accessToken: string; backupCodes: string[] }
  | { status: 'success' }
  | { status: 'error'; message: string; mappedError?: MappedError }

export function useLoginActions() {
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
      
      const params: AuthLoginRequest = {
        identity: credentials.identity,
        password: '',
        new_password: credentials.newPassword ?? '',
        session_token: credentials.sessionToken,
        device_info: '',
        captcha_type: '',
        captcha_key: '',
        captcha_value: '',
        verification_code_type: VerificationCodeType.VERIFICATION_CODE_TYPE_UNSPECIFIED,
        verification_code: '',
        remember_device: credentials.rememberDevice ?? true,
        device_fingerprint: fingerprint,
      }

      if (credentials.password) {
        params.password = credentials.password
      }

      if (credentials.verificationCode) {
        params.verification_code = credentials.verificationCode
        params.verification_code_type =
          credentials.verificationCodeType ?? VerificationCodeType.VERIFICATION_CODE_TYPE_UNSPECIFIED
      }

      if (credentials.captchaKey) {
        params.captcha_type = credentials.captchaType ?? ''
        params.captcha_key = credentials.captchaKey
        params.captcha_value = credentials.captchaValue ?? ''
      }

      const response = await login(params)
      return await handleLoginResponse(response)
    } catch (err: any) {
      const mapped = mapError(err)
      mappedError.value = mapped
      error.value = mapped.message
      throw err
    } finally {
      loading.value = false
    }
  }

  async function handleLoginResponse(response: any): Promise<LoginResult> {
    if (response.status === 'continue') {
      return {
        status: 'continue' as const,
        nextStep: response.next_step as VerificationStep,
        mfaMethods: Array.isArray(response.mfa_methods) ? response.mfa_methods : [],
        totpSetupSecret: response.totp_setup_secret || undefined,
        totpSetupQrCode: response.totp_setup_qr_code || undefined,
        message: response.message,
      }
    }

    if (response.status === 'success' && response.access_token) {
      if (Array.isArray(response.backup_codes) && response.backup_codes.length > 0) {
        return {
          status: 'setup-complete' as const,
          accessToken: response.access_token,
          backupCodes: response.backup_codes,
        }
      }
      await authorizeConsole(response.access_token)
      return {
        status: 'success' as const,
      }
    }

    error.value = response.message || '登录失败'
    return {
      status: 'error' as const,
      message: response.message || '登录失败',
    }
  }

  async function completeConsoleLogin(accessToken: string) {
    loading.value = true
    try {
      await authorizeConsole(accessToken)
    } finally {
      loading.value = false
    }
  }

  async function sendVerificationCode(
    identity: string,
    identityType: 'email' | 'mobile',
    sessionToken: string
  ): Promise<{ ok: true; maskedTarget?: string } | { ok: false }> {
    try {
      if (identityType === 'mobile') {
        const res = await sendSmsCode({
          mobile: identity,
          event: 'login',
          session_token: sessionToken,
        })
        return { ok: true, maskedTarget: res.masked_mobile || identity }
      }
      const res = await sendEmailCode({
        email: identity,
        event: 'login',
        session_token: sessionToken,
      })
      return { ok: true, maskedTarget: res.masked_email || identity }
    } catch (err: any) {
      const mapped = mapError(err)
      mappedError.value = mapped
      error.value = mapped.message
      return { ok: false }
    }
  }

  async function submitPasskeyAuth(params: {
    identity?: string
    loginSessionToken?: string
  } = {}): Promise<LoginResult> {
    if (!isWebAuthnSupported()) {
      const msg = '当前浏览器或设备不支持通行密钥'
      error.value = msg
      return { status: 'error', message: msg }
    }

    loading.value = true
    error.value = null
    mappedError.value = null

    try {
      const startResp = await startWebAuthnAuthentication({
        identity: params.identity || '',
        login_session_token: params.loginSessionToken || '',
      })
      const publicKey = parseRequestOptions(startResp.request_options)
      const credential = await navigator.credentials.get({ publicKey })
      if (!(credential instanceof PublicKeyCredential)) {
        const msg = '未获取到有效的通行密钥凭据'
        error.value = msg
        return { status: 'error', message: msg }
      }

      const finishResp = await finishWebAuthnAuthentication({
        challenge_id: startResp.challenge_id,
        credential_json: serializeAuthenticationCredential(credential),
        login_session_token: params.loginSessionToken || '',
      })

      if (finishResp.access_token) {
        await authorizeConsole(finishResp.access_token)
        return { status: 'success' }
      }

      const msg = '通行密钥验证失败'
      error.value = msg
      return { status: 'error', message: msg }
    } catch (err: any) {
      if (isWebAuthnDOMError(err)) {
        const mappedMsg = formatWebAuthnError(err)
        error.value = mappedMsg
        return { status: 'error', message: mappedMsg }
      }
      const mapped = mapError(err)
      mappedError.value = mapped
      error.value = mapped.message
      throw err
    } finally {
      loading.value = false
    }
  }

  return {
    loading,
    error,
    mappedError,
    failedAttempts,
    submitLogin,
    submitPasskeyAuth,
    sendVerificationCode,
    completeConsoleLogin,
  }
}
