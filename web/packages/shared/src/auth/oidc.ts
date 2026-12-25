import { base64url, createRemoteJWKSet, decodeJwt, jwtVerify } from 'jose';
import { configureApiAuth, type ApiTokenPair } from '@cool/api';
import type { AuthorizeResponse, TokenRequest, TokenResponse } from '@cool/api/types/polaris/v1/oauth';
import { ACCESS_TOKEN, REFRESH_TOKEN } from '../store/mutation-types';
import { storage } from '../utils/storage';

export const WEB_CONSOLE_CLIENT_ID = 'app_0195a7e3c4b27d108f2a6c9e41b0d501';
export const WEB_MINDCORE_CLIENT_ID = 'app_0195a7e3c4b27d108f2a6c9e41b0d502';
export const WEB_LICENSE_CLIENT_ID = 'app_0195a7e3c4b27d108f2a6c9e41b0d503';
export const FIRST_PARTY_CLIENT_IDS = new Set<string>([
  WEB_CONSOLE_CLIENT_ID,
  WEB_MINDCORE_CLIENT_ID,
  WEB_LICENSE_CLIENT_ID,
]);

/** 判断是否为平台内置第一方应用（优先读取后端显式 is_builtin 标记） */
export function isFirstPartyOAuthClient(client?: {
  is_builtin?: boolean;
  tenant_id?: string | number | null;
  client_id?: string | null;
} | null): boolean {
  if (!client) return false;
  if (client.is_builtin) return true;
  if (!client.client_id) return false;
  return Number(client.tenant_id || 0) === 0 && FIRST_PARTY_CLIENT_IDS.has(client.client_id);
}

export interface OidcClientOptions {
  clientId: string;
  callbackPath: string;
  /** 授权页所属 origin，默认为当前 origin（Platform IdP 自身）；独立前端 App 传入 Platform 地址。 */
  authorizeOrigin?: string;
  /** sessionStorage key 前缀，避免同域多应用冲突。 */
  storagePrefix?: string;
  /** 仅 IdP 自身直接用 loginToken 换 code 时提供登录页路径。 */
  loginPath?: string;
}

interface OidcTransaction {
  verifier: string;
  state: string;
  nonce: string;
  returnPath: string;
  startedAt: number;
}

export interface OidcClient {
  readonly clientId: string;
  readonly callbackPath: string;
  isClientSession: (token: string) => boolean;
  localReturnPath: (path: unknown) => string;
  rememberReturnPath: (path: unknown) => void;
  authorizeWithLoginToken: (loginToken: string) => Promise<void>;
  redirectToAuthorize: (returnPath?: unknown) => Promise<void>;
  requestTokens: (grant: Partial<TokenRequest>) => Promise<TokenResponse>;
  completeCallback: (code: string, state: string) => Promise<{
    tokens: TokenResponse;
    returnPath: string;
  }>;
}

function randomValue() {
  return base64url.encode(crypto.getRandomValues(new Uint8Array(32)));
}

async function readOAuthResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const data = await response.json().catch(() => null);
    const err = new Error(data?.message || data?.error_description || '认证授权失败');
    (err as any).code = data?.reason || data?.code || data?.error || response.status;
    (err as any).reason = data?.reason || data?.error;
    (err as any).status = response.status;
    throw err;
  }
  return response.json();
}

async function createPkceChallenge(verifier: string) {
  const challenge = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier));
  return base64url.encode(new Uint8Array(challenge));
}

/**
 * 创建标准 OIDC Authorization Code + PKCE 客户端。
 * 既支持 Platform IdP 自身（Web 控制台），也支持独立前端 App（如 MindCore）跳转 SSO。
 */
export function createOidcClient(options: OidcClientOptions): OidcClient {
  const {
    clientId,
    callbackPath,
    authorizeOrigin,
    storagePrefix = `${clientId}.oauth`,
    loginPath = '/login',
  } = options;

  const transactionKey = `${storagePrefix}.transaction`;
  const returnPathKey = `${storagePrefix}.return-path`;

  function localReturnPath(path: unknown): string {
    if (
      typeof path !== 'string' ||
      !path.startsWith('/') ||
      path.startsWith('//') ||
      path.includes('\\')
    ) {
      return '/';
    }
    const target = new URL(path, window.location.origin);
    if (
      target.origin !== window.location.origin ||
      [loginPath, '/auth/callback', callbackPath].includes(target.pathname)
    ) {
      return '/';
    }
    return target.pathname + target.search + target.hash;
  }

  function rememberReturnPath(path: unknown) {
    sessionStorage.setItem(returnPathKey, localReturnPath(path));
  }

  function isClientSession(token: string): boolean {
    try {
      return decodeJwt(token).cid === clientId;
    } catch {
      return false;
    }
  }

  function callbackURI(): string {
    return new URL(callbackPath, window.location.origin).href;
  }

  async function buildTransaction(returnPath?: unknown): Promise<{
    transaction: OidcTransaction;
    params: URLSearchParams;
  }> {
    const transaction: OidcTransaction = {
      verifier: randomValue(),
      state: randomValue(),
      nonce: randomValue(),
      returnPath: localReturnPath(
        returnPath !== undefined ? returnPath : sessionStorage.getItem(returnPathKey)
      ),
      startedAt: Date.now(),
    };
    const codeChallenge = await createPkceChallenge(transaction.verifier);
    const params = new URLSearchParams({
      client_id: clientId,
      redirect_uri: callbackURI(),
      response_type: 'code',
      scope: 'openid profile',
      state: transaction.state,
      nonce: transaction.nonce,
      code_challenge: codeChallenge,
      code_challenge_method: 'S256',
    });
    return { transaction, params };
  }

  async function authorizeWithLoginToken(loginToken: string): Promise<void> {
    const { transaction, params } = await buildTransaction();
    const response = await fetch('/oauth/authorize?' + params, {
      headers: { Authorization: 'Bearer ' + loginToken },
      cache: 'no-store',
    });
    const grant = await readOAuthResponse<AuthorizeResponse>(response);
    if (!grant.code || grant.state !== transaction.state) throw new Error('登录失败');
    sessionStorage.setItem(transactionKey, JSON.stringify(transaction));
    const callback = new URL(callbackURI());
    callback.searchParams.set('code', grant.code);
    callback.searchParams.set('state', grant.state);
    window.location.replace(callback);
  }

  async function redirectToAuthorize(returnPath?: unknown): Promise<void> {
    const { transaction, params } = await buildTransaction(returnPath);
    sessionStorage.setItem(transactionKey, JSON.stringify(transaction));
    const origin = authorizeOrigin || window.location.origin;
    const authorizeUrl = new URL('/oauth/authorize', origin);
    authorizeUrl.search = params.toString();
    window.location.replace(authorizeUrl.href);
  }

  async function requestTokens(grant: Partial<TokenRequest>): Promise<TokenResponse> {
    const response = await fetch('/oauth/token', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...grant, client_id: clientId }),
      cache: 'no-store',
    });
    return readOAuthResponse<TokenResponse>(response);
  }

  async function completeCallback(code: string, state: string) {
    const raw = sessionStorage.getItem(transactionKey);
    if (!raw) throw new Error('登录失败：会话已过期，请重试');
    const transaction: OidcTransaction = JSON.parse(raw);
    if (
      !code ||
      !state ||
      state !== transaction.state ||
      Date.now() - transaction.startedAt > 5 * 60_000
    ) {
      throw new Error('登录失败：无效的授权状态');
    }
    sessionStorage.removeItem(transactionKey);
    const tokens = await requestTokens({
      grant_type: 'authorization_code',
      code,
      code_verifier: transaction.verifier,
      redirect_uri: callbackURI(),
    });
    const { issuer } = await readOAuthResponse<{ issuer: string }>(
      await fetch('/.well-known/openid-configuration')
    );
    if (!issuer || !tokens.access_token || !tokens.refresh_token || !tokens.id_token) {
      throw new Error('登录失败：未返回完整令牌');
    }
    const keys = createRemoteJWKSet(new URL('/.well-known/jwks.json', window.location.origin));
    const { payload } = await jwtVerify(tokens.id_token, keys, {
      issuer,
      audience: clientId,
      algorithms: ['RS256'],
      requiredClaims: ['sub', 'exp', 'iat', 'nonce'],
    });
    if (payload.nonce !== transaction.nonce) throw new Error('登录失败：nonce 校验失败');
    sessionStorage.removeItem(returnPathKey);
    return { tokens, returnPath: localReturnPath(transaction.returnPath) };
  }

  return {
    clientId,
    callbackPath,
    isClientSession,
    localReturnPath,
    rememberReturnPath,
    authorizeWithLoginToken,
    redirectToAuthorize,
    requestTokens,
    completeCallback,
  };
}

export function saveStoredTokens(accessToken: string, refreshToken?: string, expiresIn?: number) {
  const accessExpireSeconds = expiresIn && expiresIn > 0 ? expiresIn : 12 * 60 * 60;
  const refreshExpireSeconds = 7 * 24 * 60 * 60;
  storage.set(ACCESS_TOKEN, accessToken, accessExpireSeconds);
  if (refreshToken) {
    storage.set(REFRESH_TOKEN, refreshToken, refreshExpireSeconds);
  }
}

export interface SetupAppAuthOptions {
  oidcClient: OidcClient;
  /** 401 且无法刷新时的处理；IdP 应用跳登录页，独立 OIDC 应用跳转授权中心。 */
  onUnauthorized?: () => void;
}

/**
 * 将应用的 OIDC 客户端与 storage 注入 @cool/api 的请求与刷新管线。
 */
export function setupAppApiAuth(options: SetupAppAuthOptions) {
  const { oidcClient, onUnauthorized } = options;

  configureApiAuth({
    getAccessToken: () => storage.get(ACCESS_TOKEN, ''),
    getRefreshToken: () => storage.get(REFRESH_TOKEN, ''),
    saveTokens: ({ accessToken, refreshToken, expiresIn }: ApiTokenPair) => {
      saveStoredTokens(accessToken, refreshToken, expiresIn);
    },
    clearSession: () => {
      storage.clear();
    },
    onUnauthorized:
      onUnauthorized ||
      (() => {
        const returnPath =
          window.location.pathname + window.location.search + window.location.hash;
        void oidcClient.redirectToAuthorize(returnPath);
      }),
    refreshTokens: async (refreshToken: string): Promise<ApiTokenPair> => {
      const data = oidcClient.isClientSession(refreshToken)
        ? await oidcClient.requestTokens({
            grant_type: 'refresh_token',
            refresh_token: refreshToken,
          })
        : await fetch('/v1/auth/refresh', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ refresh_token: refreshToken }),
          }).then((response) => {
            if (!response.ok) throw new Error('Refresh token expired');
            return response.json();
          });

      const accessToken = (data as any).access_token || (data as any).accessToken;
      const nextRefreshToken = (data as any).refresh_token || (data as any).refreshToken;
      const rawExpiresIn = (data as any).expires_in ?? (data as any).expiresIn;
      const expiresIn = rawExpiresIn !== undefined ? Number(rawExpiresIn) : undefined;
      return {
        accessToken,
        refreshToken: nextRefreshToken,
        expiresIn: Number.isFinite(expiresIn) && (expiresIn as number) > 0 ? expiresIn : undefined,
      };
    },
  });
}
