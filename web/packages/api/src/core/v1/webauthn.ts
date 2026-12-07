import { coreAlova } from '../../shared/alova';
import type {
  StartRegistrationRequest,
  StartRegistrationResponse,
  FinishRegistrationRequest,
  FinishRegistrationResponse,
  StartAuthenticationRequest,
  StartAuthenticationResponse,
  FinishAuthenticationRequest,
  FinishAuthenticationResponse,
  ListCredentialsResponse,
  UpdateCredentialRequest,
  UpdateCredentialResponse,
} from '../../types/core/v1/webauthn';

export function startWebAuthnRegistration(data: Partial<StartRegistrationRequest> = {}) {
  return coreAlova.Post<StartRegistrationResponse>('/core/v1/webauthn/register/start', {
    display_name: data.display_name || '',
  });
}

export function finishWebAuthnRegistration(data: Partial<FinishRegistrationRequest> & Pick<FinishRegistrationRequest, 'challenge_id' | 'credential_json'>) {
  return coreAlova.Post<FinishRegistrationResponse>('/core/v1/webauthn/register/finish', {
    challenge_id: data.challenge_id,
    credential_json: data.credential_json,
    display_name: data.display_name || '',
  });
}

export function startWebAuthnAuthentication(data: Partial<StartAuthenticationRequest> = {}) {
  return coreAlova.Post<StartAuthenticationResponse>(
    '/core/v1/webauthn/authenticate/start',
    {
      identity: data.identity || '',
      login_session_token: data.login_session_token || '',
    },
    { meta: { auth: 'none' } }
  );
}

export function finishWebAuthnAuthentication(
  data: Pick<FinishAuthenticationRequest, 'challenge_id' | 'credential_json'> &
    Partial<FinishAuthenticationRequest>
) {
  return coreAlova.Post<FinishAuthenticationResponse>(
    '/core/v1/webauthn/authenticate/finish',
    {
      challenge_id: data.challenge_id,
      credential_json: data.credential_json,
      login_session_token: data.login_session_token || '',
    },
    { meta: { auth: 'none' } }
  );
}

export function listWebAuthnCredentials() {
  return coreAlova.Get<ListCredentialsResponse>('/core/v1/webauthn/credentials');
}

export function updateWebAuthnCredential(data: UpdateCredentialRequest) {
  return coreAlova.Post<UpdateCredentialResponse>('/core/v1/webauthn/credentials/update', {
    id: data.id,
    display_name: data.display_name,
  });
}

export function deleteWebAuthnCredential(id: string) {
  return coreAlova.Post<void>('/core/v1/webauthn/credentials/delete', { id });
}

export function isWebAuthnSupported(): boolean {
  return (
    typeof window !== 'undefined' &&
    typeof window.PublicKeyCredential !== 'undefined' &&
    typeof navigator !== 'undefined' &&
    typeof navigator.credentials?.create === 'function' &&
    typeof navigator.credentials?.get === 'function'
  );
}

export function base64UrlToUint8Array(value: string): Uint8Array<ArrayBuffer> {
  const normalized = value.replace(/-/g, '+').replace(/_/g, '/');
  const padding = normalized.length % 4 === 0 ? '' : '='.repeat(4 - (normalized.length % 4));
  const binary = atob(normalized + padding);
  const buffer = new ArrayBuffer(binary.length);
  const bytes = new Uint8Array(buffer);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes;
}

export function bufferToBase64Url(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer);
  let binary = '';
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i]!);
  }
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

export function parseCreationOptions(creationOptionsJson: string): PublicKeyCredentialCreationOptions {
  const parsed = JSON.parse(creationOptionsJson);
  const raw = parsed?.publicKey ?? parsed;
  return {
    ...raw,
    challenge: base64UrlToUint8Array(String(raw.challenge)),
    user: {
      ...raw.user,
      id: base64UrlToUint8Array(String(raw.user.id)),
    },
    excludeCredentials: Array.isArray(raw.excludeCredentials)
      ? raw.excludeCredentials.map((item: any) => ({
          ...item,
          id: base64UrlToUint8Array(String(item.id)),
        }))
      : [],
  };
}

export function serializeRegistrationCredential(cred: PublicKeyCredential): string {
  const response = cred.response as AuthenticatorAttestationResponse & {
    getTransports?: () => string[];
  };
  return JSON.stringify({
    id: cred.id,
    rawId: bufferToBase64Url(cred.rawId),
    type: cred.type,
    authenticatorAttachment: cred.authenticatorAttachment ?? undefined,
    clientExtensionResults: cred.getClientExtensionResults?.() ?? {},
    response: {
      clientDataJSON: bufferToBase64Url(response.clientDataJSON),
      attestationObject: bufferToBase64Url(response.attestationObject),
      transports: typeof response.getTransports === 'function' ? response.getTransports() : [],
    },
  });
}

export function parseRequestOptions(requestOptionsJson: string): PublicKeyCredentialRequestOptions {
  const parsed = JSON.parse(requestOptionsJson);
  const raw = parsed?.publicKey ?? parsed;
  return {
    ...raw,
    challenge: base64UrlToUint8Array(String(raw.challenge)),
    allowCredentials: Array.isArray(raw.allowCredentials)
      ? raw.allowCredentials.map((item: any) => ({
          ...item,
          id: base64UrlToUint8Array(String(item.id)),
        }))
      : undefined,
  };
}

export function serializeAuthenticationCredential(cred: PublicKeyCredential): string {
  const response = cred.response as AuthenticatorAssertionResponse;
  return JSON.stringify({
    id: cred.id,
    rawId: bufferToBase64Url(cred.rawId),
    type: cred.type,
    authenticatorAttachment: cred.authenticatorAttachment ?? undefined,
    clientExtensionResults: cred.getClientExtensionResults?.() ?? {},
    response: {
      clientDataJSON: bufferToBase64Url(response.clientDataJSON),
      authenticatorData: bufferToBase64Url(response.authenticatorData),
      signature: bufferToBase64Url(response.signature),
      userHandle: response.userHandle ? bufferToBase64Url(response.userHandle) : undefined,
    },
  });
}

const WEBAUTHN_DOM_ERROR_NAMES = new Set([
  'NotAllowedError',
  'AbortError',
  'InvalidStateError',
  'SecurityError',
  'NotSupportedError',
]);

export function isWebAuthnDOMError(err: unknown): boolean {
  if (!err || typeof err !== 'object') {
    return false;
  }
  if ('status' in err || 'reason' in err) {
    return false;
  }
  if (typeof DOMException !== 'undefined' && err instanceof DOMException) {
    return true;
  }
  const name = String((err as { name?: string }).name || '');
  return WEBAUTHN_DOM_ERROR_NAMES.has(name);
}

export function formatWebAuthnError(err: unknown): string {
  if (err && typeof err === 'object' && 'name' in err) {
    const name = String((err as { name?: string }).name || '');
    switch (name) {
      case 'NotAllowedError':
      case 'AbortError':
        return '已取消或超时，请重试通行密钥验证';
      case 'InvalidStateError':
        return '当前设备已添加过该通行密钥，无需重复添加';
      case 'SecurityError':
        return '当前访问来源不支持通行密钥，请检查访问域名设置';
      case 'NotSupportedError':
        return '当前设备或浏览器暂不支持该通行密钥操作';
    }
  }
  if (err && typeof err === 'object' && 'message' in err) {
    const msg = String((err as { message?: string }).message || '').trim();
    if (msg) return msg;
  }
  return '通行密钥操作失败，请稍后重试';
}
