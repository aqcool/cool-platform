import { createAlova } from 'alova';
import adapterFetch from 'alova/fetch';
import VueHook from 'alova/vue';

export interface RequestAuthMeta {
  auth?: 'none';
  refreshOnUnauthorized?: boolean;
  authRetried?: boolean;
  [key: string]: unknown;
}

export interface ApiTokenPair {
  accessToken: string;
  refreshToken?: string;
  expiresIn?: number;
}

export interface ApiAuthBridge {
  getAccessToken?: () => string;
  getRefreshToken?: () => string;
  saveTokens?: (tokens: ApiTokenPair) => void;
  clearSession?: () => void;
  onUnauthorized?: () => void;
  refreshTokens?: (refreshToken: string) => Promise<ApiTokenPair>;
  onTokenSynced?: (accessToken: string) => void;
}

let authBridge: ApiAuthBridge = {};

/**
 * 注入认证与会话桥接实现（由应用入口或共享鉴权层配置），避免 API 层耦合路由与 Pinia。
 */
export function configureApiAuth(bridge: ApiAuthBridge) {
  authBridge = { ...authBridge, ...bridge };
}

/**
 * 注册 Token 同步回调，由 userStore 在初始化时注入。
 */
export function registerTokenSync(handler: (token: string) => void) {
  authBridge.onTokenSynced = handler;
}

export function getAccessToken(): string {
  return authBridge.getAccessToken ? authBridge.getAccessToken() : '';
}

function getRefreshToken(): string {
  return authBridge.getRefreshToken ? authBridge.getRefreshToken() : '';
}

function saveTokens(accessToken: string, refreshToken?: string, expiresIn?: number) {
  authBridge.saveTokens?.({ accessToken, refreshToken, expiresIn });
  authBridge.onTokenSynced?.(accessToken);
}

/**
 * 处理 401 认证失败，清除会话并交由应用层处理重定向。
 */
function handle401Unauthorized() {
  authBridge.clearSession?.();
  authBridge.onUnauthorized?.();
}

type ResponseBody = {
  data: any;
  kind: 'empty' | 'json' | 'text';
};

async function readResponseBody(response: Response): Promise<ResponseBody> {
  const text = await response.text();
  if (!text) return { data: {}, kind: 'empty' };
  try {
    return { data: JSON.parse(text), kind: 'json' };
  } catch {
    return {
      data: {
        message: text.trim() || response.statusText || '请求失败',
        raw: text,
      },
      kind: 'text',
    };
  }
}

function responseStatusMessage(status: number) {
  if (status === 403) return '没有权限执行此操作';
  if (status === 404) return '请求的内容不存在';
  if (status === 408 || status === 504) return '请求超时，请稍后重试';
  if (status === 429) return '操作过于频繁，请稍后再试';
  if (status >= 500) return '服务暂时不可用，请稍后重试';
  return '请求失败，请稍后重试';
}

function requestAuthMeta(method: any): RequestAuthMeta {
  return (method.meta ?? {}) as RequestAuthMeta;
}

function applyPlatformAuth(method: any) {
  method.config.headers = {
    'Content-Type': 'application/json',
    ...method.config.headers,
  };

  if (requestAuthMeta(method).auth === 'none') {
    return;
  }

  const token = getAccessToken();
  if (token) {
    method.config.headers.Authorization = `Bearer ${token}`;
  }
}

function unauthorizedError(response: Response, data?: any) {
  const error = new Error(data?.message || '认证失败');
  (error as any).code = data?.reason || data?.code || response.status;
  (error as any).reason = data?.reason;
  (error as any).details = data?.details;
  (error as any).status = response.status;
  return error;
}

// Token 刷新状态
let isRefreshing = false;
let refreshSubscribers: Array<{
  resolve: (token: string) => void;
  reject: (error: unknown) => void;
}> = [];

// BroadcastChannel 用于多标签页同步刷新状态
const REFRESH_CHANNEL_NAME = 'auth-refresh-channel';
const REFRESH_LOCK_NAME = 'auth-refresh-lock';
let refreshChannel: BroadcastChannel | null = null;

// 初始化 BroadcastChannel（支持多标签页同步）
function initRefreshChannel() {
  if (typeof BroadcastChannel !== 'undefined' && !refreshChannel) {
    refreshChannel = new BroadcastChannel(REFRESH_CHANNEL_NAME);

    // 监听其他标签页的刷新消息
    refreshChannel.onmessage = (event) => {
      if (event.data.type === 'REFRESH_SUCCESS') {
        saveTokens(event.data.accessToken, event.data.refreshToken);
        onRefreshed(event.data.accessToken);
      } else if (event.data.type === 'REFRESH_FAILED') {
        onRefreshFailed(new Error('Refresh token expired in another tab'));
        handle401Unauthorized();
      }
    };
  }
}

// 发送刷新成功消息到其他标签页
function notifyRefreshSuccess(accessToken: string, refreshToken?: string) {
  if (refreshChannel) {
    refreshChannel.postMessage({
      type: 'REFRESH_SUCCESS',
      accessToken,
      refreshToken,
    });
  }
}

// 发送刷新失败消息到其他标签页
function notifyRefreshFailed() {
  if (refreshChannel) {
    refreshChannel.postMessage({ type: 'REFRESH_FAILED' });
  }
}

function onRefreshed(token: string) {
  refreshSubscribers.forEach(({ resolve }) => resolve(token));
  refreshSubscribers = [];
}

function onRefreshFailed(error: unknown) {
  refreshSubscribers.forEach(({ reject }) => reject(error));
  refreshSubscribers = [];
}

function addRefreshSubscriber(resolve: (token: string) => void, reject: (error: unknown) => void) {
  refreshSubscribers.push({ resolve, reject });
}

async function defaultRefreshTokens(refreshToken: string): Promise<ApiTokenPair> {
  const response = await fetch('/v1/auth/refresh', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: refreshToken }),
  });
  if (!response.ok) throw new Error('Refresh token expired');
  const data = await response.json();
  const accessToken = data.access_token || data.accessToken;
  const nextRefreshToken = data.refresh_token || data.refreshToken;
  const rawExpiresIn = data.expires_in ?? data.expiresIn;
  const expiresIn = rawExpiresIn !== undefined ? Number(rawExpiresIn) : undefined;
  return {
    accessToken,
    refreshToken: nextRefreshToken,
    expiresIn: Number.isFinite(expiresIn) && (expiresIn as number) > 0 ? expiresIn : undefined,
  };
}

/**
 * 尝试刷新 token 并返回新的 access token
 */
async function doRefreshToken(): Promise<string> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    throw new Error('No refresh token');
  }

  const pair = authBridge.refreshTokens
    ? await authBridge.refreshTokens(refreshToken)
    : await defaultRefreshTokens(refreshToken);

  if (!pair.accessToken) {
    throw new Error('No access token in refresh response');
  }

  saveTokens(pair.accessToken, pair.refreshToken, pair.expiresIn);
  return pair.accessToken;
}

function requestAccessToken(method: any): string {
  const authorization = method.config.headers?.Authorization;
  return typeof authorization === 'string' && authorization.startsWith('Bearer ')
    ? authorization.slice('Bearer '.length)
    : '';
}

let inProcessRefreshLock: Promise<string> | null = null;

async function executeRefreshLocked(failedAccessToken: string): Promise<string> {
  const currentAccessToken = getAccessToken();
  // 等待锁期间其他页签或并发请求可能已经完成轮换；此时必须复用新 Token，
  // 不能再次提交共享的旧 Refresh Token 触发服务端重放检测。
  if (currentAccessToken && currentAccessToken !== failedAccessToken) {
    return currentAccessToken;
  }
  return doRefreshToken();
}

async function refreshTokenAcrossTabs(failedAccessToken: string): Promise<string> {
  // 非安全上下文（如内网 HTTP IP）不支持 navigator.locks，降级为进程内共享 Promise 锁。
  if (typeof navigator !== 'undefined' && typeof navigator.locks?.request === 'function') {
    return navigator.locks.request(REFRESH_LOCK_NAME, () =>
      executeRefreshLocked(failedAccessToken)
    );
  }

  if (!inProcessRefreshLock) {
    inProcessRefreshLock = executeRefreshLocked(failedAccessToken).finally(() => {
      inProcessRefreshLock = null;
    });
  }
  return inProcessRefreshLock;
}

/**
 * HTTP 与实时连接共用刷新锁，避免同时轮换同一个 Refresh Token。
 * 认证刷新失败时沿用统一的退出登录处理。
 */
export async function refreshAccessToken(failedAccessToken: string): Promise<string> {
  initRefreshChannel();

  if (!isRefreshing) {
    isRefreshing = true;
    try {
      const newToken = await refreshTokenAcrossTabs(failedAccessToken);
      const newRefreshToken = getRefreshToken();
      isRefreshing = false;
      onRefreshed(newToken);
      notifyRefreshSuccess(newToken, newRefreshToken);
      return newToken;
    } catch (e) {
      isRefreshing = false;
      onRefreshFailed(e);
      notifyRefreshFailed();
      handle401Unauthorized();
      throw e;
    }
  }

  return new Promise<string>((resolve, reject) => {
    addRefreshSubscriber(resolve, reject);
  });
}

/**
 * 通用 401 响应处理（在 JSON 解析前调用）
 */
async function handle401Response(response: Response, method: any, data?: any) {
  const meta = requestAuthMeta(method);

  // 公开接口的失败属于接口自身，不应被残留登录态转换成刷新或跳转。
  if (meta.auth === 'none') {
    throw unauthorizedError(response, data);
  }

  // 登出等请求携带 Access Token，但认证失败时只清理本地会话。
  if (meta.refreshOnUnauthorized === false || meta.authRetried) {
    handle401Unauthorized();
    throw unauthorizedError(response, data);
  }

  await refreshAccessToken(requestAccessToken(method));

  const token = getAccessToken();
  if (token) {
    method.config.headers.Authorization = `Bearer ${token}`;
  }

  method.meta = {
    ...meta,
    authRetried: true,
  };

  return method.send(true);
}

/**
 * 统一的平台服务响应处理，对齐 Kratos 错误格式并透传 status / reason / code / details。
 */
async function handlePlatformResponse(response: Response, method: any) {
  // Content-Type 可能被网关遗漏，以实际响应体能否解析为 JSON 为准。
  const body = await readResponseBody(response);
  const { data } = body;
  if (response.status === 401) {
    return handle401Response(response, method, body.kind === 'json' ? data : undefined);
  }
  if (!response.ok) {
    // Kratos 错误格式: {code, reason, message, details}
    const error = new Error(
      body.kind === 'json' && data?.message
        ? data.message
        : responseStatusMessage(response.status)
    );
    (error as any).code = data?.reason || data?.code || response.status;
    (error as any).reason = data?.reason;
    (error as any).details = data?.details;
    (error as any).status = response.status;
    throw error;
  }
  if (body.kind === 'text') {
    const error = new Error('服务响应异常，请稍后重试');
    (error as any).code = 'INVALID_RESPONSE';
    (error as any).status = response.status;
    throw error;
  }
  return data;
}

export const polarisAlova = createAlova({
  baseURL: '',
  statesHook: VueHook,
  requestAdapter: adapterFetch(),
  timeout: 30000,
  cacheFor: { GET: 0 },

  beforeRequest(method) {
    applyPlatformAuth(method);
  },

  responded: {
    onSuccess: handlePlatformResponse,
    onError: (error) => {
      throw error;
    },
  },
});

export const mindcoreAlova = createAlova({
  baseURL: '',
  statesHook: VueHook,
  requestAdapter: adapterFetch(),
  timeout: 30000,
  cacheFor: { GET: 0 },

  beforeRequest(method) {
    applyPlatformAuth(method);
  },

  responded: {
    onSuccess: handlePlatformResponse,
    onError: (error) => {
      throw error;
    },
  },
});

export const licenseAlova = createAlova({
  baseURL: '',
  statesHook: VueHook,
  requestAdapter: adapterFetch(),
  timeout: 30000,
  cacheFor: { GET: 0 },

  beforeRequest(method) {
    applyPlatformAuth(method);
  },

  responded: {
    onSuccess: handlePlatformResponse,
    onError: (error) => {
      throw error;
    },
  },
});
