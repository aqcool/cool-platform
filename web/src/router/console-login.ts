import { base64url, createRemoteJWKSet, decodeJwt, jwtVerify } from 'jose';
import type { AuthorizeResponse, TokenRequest, TokenResponse } from '@/api/types/core/v1/oauth';

export const consoleClientID = 'web-console';
export const consoleCallbackPath = '/auth/console/callback';
const transactionKey = 'web-console.oauth.transaction';
const returnPathKey = 'web-console.oauth.return-path';

interface ConsoleTransaction {
  verifier: string;
  state: string;
  nonce: string;
  returnPath: string;
  startedAt: number;
}

function localReturnPath(path: unknown) {
  if (
    typeof path !== 'string' ||
    !path.startsWith('/') ||
    path.startsWith('//') ||
    path.includes('\\')
  )
    return '/';
  const target = new URL(path, window.location.origin);
  if (
    target.origin !== window.location.origin ||
    ['/login', '/auth/callback', consoleCallbackPath].includes(target.pathname)
  )
    return '/';
  return target.pathname + target.search + target.hash;
}

export function rememberConsoleReturnPath(path: unknown) {
  sessionStorage.setItem(returnPathKey, localReturnPath(path));
}

// 这里只识别升级前的会话。身份与权限始终由网关验签、Core 鉴权。
export function isConsoleSession(token: string) {
  try {
    return decodeJwt(token).cid === consoleClientID;
  } catch {
    return false;
  }
}

function randomValue() {
  return base64url.encode(crypto.getRandomValues(new Uint8Array(32)));
}

function callbackURI() {
  return new URL(consoleCallbackPath, window.location.origin).href;
}

async function readResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const error = await response.json().catch(() => null);
    throw new Error(error?.message || error?.error_description || '登录失败');
  }
  return response.json();
}

export async function authorizeConsole(loginToken: string) {
  const transaction: ConsoleTransaction = {
    verifier: randomValue(),
    state: randomValue(),
    nonce: randomValue(),
    returnPath: localReturnPath(sessionStorage.getItem(returnPathKey)),
    startedAt: Date.now(),
  };
  const challenge = await crypto.subtle.digest(
    'SHA-256',
    new TextEncoder().encode(transaction.verifier)
  );
  const params = new URLSearchParams({
    client_id: consoleClientID,
    redirect_uri: callbackURI(),
    response_type: 'code',
    scope: 'openid profile',
    state: transaction.state,
    nonce: transaction.nonce,
    code_challenge: base64url.encode(new Uint8Array(challenge)),
    code_challenge_method: 'S256',
  });
  const response = await fetch('/oauth/authorize?' + params, {
    headers: { Authorization: 'Bearer ' + loginToken },
    cache: 'no-store',
  });
  const grant = await readResponse<AuthorizeResponse>(response);
  if (!grant.code || grant.state !== transaction.state) throw new Error('登录失败');
  sessionStorage.setItem(transactionKey, JSON.stringify(transaction));
  const callback = new URL(callbackURI());
  callback.searchParams.set('code', grant.code);
  callback.searchParams.set('state', grant.state);
  window.location.replace(callback);
}

export async function requestConsoleTokens(grant: Partial<TokenRequest>): Promise<TokenResponse> {
  const response = await fetch('/oauth/token', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...grant, client_id: consoleClientID }),
    cache: 'no-store',
  });
  return readResponse<TokenResponse>(response);
}

export async function completeConsoleLogin(code: string, state: string) {
  const raw = sessionStorage.getItem(transactionKey);
  if (!raw) throw new Error('登录失败');
  const transaction: ConsoleTransaction = JSON.parse(raw);
  if (
    !code ||
    !state ||
    state !== transaction.state ||
    Date.now() - transaction.startedAt > 5 * 60_000
  ) {
    throw new Error('登录失败');
  }
  sessionStorage.removeItem(transactionKey);
  const tokens = await requestConsoleTokens({
    grant_type: 'authorization_code',
    code,
    code_verifier: transaction.verifier,
    redirect_uri: callbackURI(),
  });
  const { issuer } = await readResponse<{ issuer: string }>(
    await fetch('/.well-known/openid-configuration')
  );
  if (!issuer || !tokens.access_token || !tokens.refresh_token || !tokens.id_token)
    throw new Error('登录失败');
  const keys = createRemoteJWKSet(new URL('/.well-known/jwks.json', window.location.origin));
  const { payload } = await jwtVerify(tokens.id_token, keys, {
    issuer,
    audience: consoleClientID,
    algorithms: ['RS256'],
    requiredClaims: ['sub', 'exp', 'iat', 'nonce'],
  });
  if (payload.nonce !== transaction.nonce) throw new Error('登录失败');
  sessionStorage.removeItem(returnPathKey);
  return { tokens, returnPath: localReturnPath(transaction.returnPath) };
}
