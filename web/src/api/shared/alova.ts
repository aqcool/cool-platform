import { createAlova } from 'alova';
import adapterFetch from 'alova/fetch';
import VueHook from 'alova/vue';
import { PageEnum } from '@/enums/pageEnum';
import { ACCESS_TOKEN, REFRESH_TOKEN } from '@/store/mutation-types';
import { storage } from '@/utils/storage';

/**
 * 处理 401 认证失败，清除存储并重定向到登录页
 */
function handle401Unauthorized() {
  storage.clear();
  const LoginPath = PageEnum.BASE_LOGIN;
  window.location.href = LoginPath;
}

function getAccessToken() {
  return storage.get(ACCESS_TOKEN, '');
}

function getRefreshToken() {
  return storage.get(REFRESH_TOKEN, '');
}

function saveTokens(accessToken: string, refreshToken?: string) {
  const ex = 30 * 24 * 60 * 60 * 1000;
  storage.set(ACCESS_TOKEN, accessToken, ex);
  if (refreshToken) {
    storage.set(REFRESH_TOKEN, refreshToken, ex);
  }
}

// Token 刷新状态
let isRefreshing = false;
let refreshSubscribers: Array<(token: string) => void> = [];

// BroadcastChannel 用于多标签页同步刷新状态
const REFRESH_CHANNEL_NAME = 'auth-refresh-channel';
let refreshChannel: BroadcastChannel | null = null;

// 初始化 BroadcastChannel（支持多标签页同步）
function initRefreshChannel() {
  if (typeof BroadcastChannel !== 'undefined' && !refreshChannel) {
    refreshChannel = new BroadcastChannel(REFRESH_CHANNEL_NAME);

    // 监听其他标签页的刷新消息
    refreshChannel.onmessage = (event) => {
      if (event.data.type === 'REFRESH_SUCCESS') {
        // 其他标签页刷新成功，更新本地 token
        saveTokens(event.data.accessToken, event.data.refreshToken);
        onRefreshed(event.data.accessToken);
      } else if (event.data.type === 'REFRESH_FAILED') {
        // 其他标签页刷新失败，跳转登录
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
  refreshSubscribers.forEach((cb) => cb(token));
  refreshSubscribers = [];
}

function addRefreshSubscriber(cb: (token: string) => void) {
  refreshSubscribers.push(cb);
}

/**
 * 尝试刷新 token 并返回新的 access token
 */
async function doRefreshToken(): Promise<string> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    throw new Error('No refresh token');
  }

  const response = await fetch('/core/v1/auth/refresh', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: refreshToken }),
  });

  if (!response.ok) {
    throw new Error('Refresh token expired');
  }

  const data = await response.json();
  if (!data.access_token) {
    throw new Error('No access token in refresh response');
  }

  saveTokens(data.access_token, data.refresh_token);
  return data.access_token;
}

/**
 * 处理 401 响应：尝试刷新 token，失败则跳转登录
 */
async function handle401WithRetry(): Promise<string> {
  // 初始化 BroadcastChannel
  initRefreshChannel();

  if (!isRefreshing) {
    isRefreshing = true;
    try {
      const newToken = await doRefreshToken();
      const newRefreshToken = getRefreshToken();
      isRefreshing = false;
      onRefreshed(newToken);
      // 通知其他标签页刷新成功
      notifyRefreshSuccess(newToken, newRefreshToken);
      return newToken;
    } catch (e) {
      isRefreshing = false;
      // 通知其他标签页刷新失败
      notifyRefreshFailed();
      handle401Unauthorized();
      throw e;
    }
  }

  // 已在刷新中，等待新 token
  return new Promise<string>((resolve) => {
    addRefreshSubscriber(resolve);
  });
}

/**
 * 通用 401 响应处理（在 JSON 解析前调用）
 */
async function handle401Response(_response: Response, method: any) {
  // 刷新请求自身的 401 不触发重试
  if (method.config.headers?.['X-Skip-Auth-Refresh'] === '1') {
    handle401Unauthorized();
    return;
  }

  try {
    await handle401WithRetry();
  } catch {
    // handle401WithRetry 失败后已调用 handle401Unauthorized
    return;
  }

  // 刷新成功，重试原始请求
  const token = getAccessToken();
  if (token) {
    method.config.headers.Authorization = `Bearer ${token}`;
  }

  try {
    const retryResponse = await method.send();
    const retryData = await retryResponse.json();
    return retryData;
  } catch {
    handle401Unauthorized();
  }
}

/**
 * Core 服务 Alova 实例
 * 对应后端 api/core/v1 服务
 */
export const coreAlova = createAlova({
  // 开发环境使用服务前缀，Gateway 会通过 rewrite 去掉前缀
  baseURL: import.meta.env.DEV ? '/core' : import.meta.env.VITE_GLOB_API_URL || '',
  statesHook: VueHook,
  requestAdapter: adapterFetch(),
  timeout: 30000,
  // 禁用 GET 请求默认缓存，避免增删改后列表不刷新
  cacheFor: { GET: 0 },

  beforeRequest(method) {
    const token = getAccessToken();
    console.log('[alova] beforeRequest - token:', token ? token.substring(0, 20) + '...' : 'NO TOKEN');

    method.config.headers = {
      'Content-Type': 'application/json',
      ...method.config.headers,
    };

    if (token) {
      // 后端期望 'Bearer {token}' 格式
      method.config.headers.Authorization = `Bearer ${token}`;
    } else {
      console.warn('[alova] No access token found, request will be sent without Authorization header');
    }
  },

  responded: {
    onSuccess: async (response, method) => {
      // 检查响应类型，确保是 JSON
      const contentType = response.headers.get('content-type') || '';
      if (!contentType.includes('application/json')) {
        // 非 JSON 响应（可能是 HTML 错误页面或认证失败）
        const error = new Error('服务器返回非 JSON 响应，请检查认证状态或服务是否正常');
        (error as any).code = response.status;
        if (response.status === 401) {
          return handle401Response(response, method);
        }
        throw error;
      }
      const data = await response.json();
      if (!response.ok) {
        if (response.status === 401) {
          return handle401Response(response, method);
        }
        // Kratos 错误格式: {code, message, details}
        const error = new Error(data.message || '请求失败');
        (error as any).code = data.code;
        (error as any).details = data.details;
        throw error;
      }
      return data;
    },
    onError: (error) => {
      throw error;
    },
  },
});

/**
 * Storage 服务 Alova 实例
 * 对应后端 api/storage/v1 服务
 */
export const storageAlova = createAlova({
  // 开发环境使用服务前缀，Gateway 会通过 rewrite 去掉前缀
  baseURL: import.meta.env.DEV ? '/storage' : import.meta.env.VITE_STORAGE_API_URL || import.meta.env.VITE_GLOB_API_URL || '',
  statesHook: VueHook,
  requestAdapter: adapterFetch(),
  timeout: 30000,
  // 禁用 GET 请求默认缓存，避免增删改后列表不刷新
  cacheFor: { GET: 0 },

  beforeRequest(method) {
    const token = getAccessToken();
    console.log('[alova] beforeRequest - token:', token ? token.substring(0, 20) + '...' : 'NO TOKEN');

    method.config.headers = {
      'Content-Type': 'application/json',
      ...method.config.headers,
    };

    if (token) {
      // 后端期望 'Bearer {token}' 格式
      method.config.headers.Authorization = `Bearer ${token}`;
    } else {
      console.warn('[alova] No access token found, request will be sent without Authorization header');
    }
  },

  responded: {
    onSuccess: async (response, method) => {
      if (response.status === 401) {
        return handle401Response(response, method);
      }
      const data = await response.json();
      if (!response.ok) {
        const error = new Error(data.message || '请求失败');
        (error as any).code = data.code;
        (error as any).details = data.details;
        throw error;
      }
      return data;
    },
    onError: (error) => {
      throw error;
    },
  },
});

/**
 * Object storage direct-upload Alova instance.
 * Presigned URLs are complete URLs and must not receive platform baseURL/auth headers.
 */
export const uploadAlova = createAlova({
  baseURL: '',
  statesHook: VueHook,
  requestAdapter(elements, method) {
    if (elements.url === '__skip_upload__') {
      return {
        response: async () => ({
          status: 200,
          statusText: 'OK',
          data: null,
          headers: {},
        }),
        headers: async () => ({}),
        abort: () => {},
      };
    }

    // Use fetch adapter for presigned URL upload (XHR may not handle File body correctly)
    return (adapterFetch() as any)(elements, method);
  },
  timeout: 0,
  async beforeRequest(method) {
    const prepareUpload = (method.meta as any)?.prepareUpload;
    if (typeof prepareUpload === 'function') {
      method.url = await prepareUpload();
    }
  },
  responded: {
    onSuccess: async (response: any) => {
      if (response.status >= 200 && response.status < 300) {
        // S3 PUT returns empty body, parse as text first
        const text = await response.text();
        try {
          return JSON.parse(text);
        } catch {
          return text || null;
        }
      }

      const error = new Error(response.statusText || '上传失败');
      (error as any).code = response.status;
      throw error;
    },
    onError: (error) => {
      throw error;
    },
  },
});

/**
 * MindCore 服务 Alova 实例
 * 对应后端 api/mindcore/v1 服务
 * REST 路径: /v1/conversations, /v1/knowledges, /v1/apps, /v1/agents, /v1/workflows
 */
export const mindcoreAlova = createAlova({
  // 开发环境使用服务前缀，Gateway 会通过 rewrite 去掉前缀
  baseURL: import.meta.env.DEV
    ? '/mindcore'
    : import.meta.env.VITE_MINDCORE_API_URL || import.meta.env.VITE_GLOB_API_URL || '',
  statesHook: VueHook,
  requestAdapter: adapterFetch(),
  timeout: 30000,
  cacheFor: { GET: 0 },

  beforeRequest(method) {
    const token = getAccessToken();

    method.config.headers = {
      'Content-Type': 'application/json',
      ...method.config.headers,
    };

    if (token) {
      method.config.headers.Authorization = `Bearer ${token}`;
    }
  },

  responded: {
    onSuccess: async (response, method) => {
      if (response.status === 401) {
        return handle401Response(response, method);
      }
      const data = await response.json();
      if (!response.ok) {
        const error = new Error(data.message || '请求失败');
        (error as any).code = data.code;
        (error as any).details = data.details;
        throw error;
      }
      return data;
    },
    onError: (error) => {
      throw error;
    },
  },
});

/**
 * Message 服务 Alova 实例
 * 对应后端 api/message/v1 服务
 */
export const messageAlova = createAlova({
  // 开发环境使用服务前缀，Gateway 会通过 rewrite 去掉前缀
  baseURL: import.meta.env.DEV
    ? '/message'
    : import.meta.env.VITE_MESSAGE_API_URL || import.meta.env.VITE_GLOB_API_URL || '',
  statesHook: VueHook,
  requestAdapter: adapterFetch(),
  timeout: 30000,
  // 禁用 GET 请求默认缓存，避免增删改后列表不刷新
  cacheFor: { GET: 0 },

  beforeRequest(method) {
    const token = getAccessToken();
    console.log('[alova] beforeRequest - token:', token ? token.substring(0, 20) + '...' : 'NO TOKEN');

    method.config.headers = {
      'Content-Type': 'application/json',
      ...method.config.headers,
    };

    if (token) {
      // 后端期望 'Bearer {token}' 格式
      method.config.headers.Authorization = `Bearer ${token}`;
    } else {
      console.warn('[alova] No access token found, request will be sent without Authorization header');
    }
  },

  responded: {
    onSuccess: async (response, method) => {
      if (response.status === 401) {
        return handle401Response(response, method);
      }
      const data = await response.json();
      if (!response.ok) {
        const error = new Error(data.message || '请求失败');
        (error as any).code = data.code;
        (error as any).details = data.details;
        throw error;
      }
      return data;
    },
    onError: (error) => {
      throw error;
    },
  },
});
