import { defineStore } from 'pinia';
import { createStorage, storage } from '@/utils/storage';
import {
  ACCESS_TOKEN,
  REFRESH_TOKEN,
  CURRENT_CONFIG,
  CURRENT_DICT,
  CURRENT_LOGIN_CONFIG,
  CURRENT_USER,
} from '@/store/mutation-types';
import { fetchGroupConfig, getPublicLoginConfig } from '@/composables/useCoreConfiguration';
import {
  login as loginApi,
  logout as logoutApi,
  refreshToken as refreshTokenApi,
} from '@/api/core/v1/auth';
import { getProfile, getAccess } from '@/api/core/v1/account';
import type { Account, ApiId, AuthLoginResponse } from '@/api/shared/types';
import { CONFIG_GROUP_BASIC } from '@/constants/configuration';
import { isWechatBrowser } from '@/utils/is';
const Storage = createStorage({ storage: localStorage });

export interface UserInfoState {
  id: ApiId;
  tenantId: number;
  deptName: string;
  roleName: string;
  cityLabel: string;
  permissions: string[];
  username: string;
  realName: string;
  avatar: string;
  balance: number;
  integral: number;
  sex: number;
  qq: string;
  email: string;
  mobile: string;
  birthday: string;
  cityId: number;
  address: string;
  createdAt: string;
  loginCount: number;
  lastLoginAt: string;
  lastLoginIp: string;
  openId: string;
}

export interface ConfigState {
  domain: string;
  version: string;
  wsAddr: string;
  mode: string;
}

export interface LoginConfigState {
  register_enable: number;
  captcha_enable: number;
  captcha_type: number;
  avatar: string;
  role_id: number | null;
  dept_id: number | null;
  post_ids: number[];
  protocol: string;
  policy: string;
  sso_enable: number;
  sso_method: string;
  redirect_url: string;
  sso_jwt_secret: string;
  i18n_switch: boolean;
  default_language: string;
  projectName: string;
}

export interface IUserState {
  token: string;
  username: string;
  realName: string;
  avatar: string;
  permissions: string[];
  info: UserInfoState | null;
  config: ConfigState | null;
  loginConfig: LoginConfigState | null;
  // 当前视角的租户ID（平台管理员可切换到其他租户查看）
  currentTenantId: number;
}

export const useUserStore = defineStore('app-member', {
  state: (): IUserState => ({
    token: Storage.get(ACCESS_TOKEN, ''),
    username: '',
    realName: '',
    avatar: '',
    permissions: [],
    info: Storage.get(CURRENT_USER, null),
    config: Storage.get(CURRENT_CONFIG, null),
    loginConfig: Storage.get(CURRENT_LOGIN_CONFIG, null),
    currentTenantId: 0,
  }),
  getters: {
    getToken(): string {
      return this.token;
    },
    getPermissions(): string[] {
      return this.permissions;
    },
    // 获取头像显示文本：若有头像URL则返回URL，否则返回realName的第一个字符
    getAvatarDisplay(): string {
      if (this.avatar && this.avatar.trim() !== '') {
        return this.avatar;
      }
      // 优先使用 realName，其次使用 username
      const name = this.realName || this.username || '';
      return name.charAt(0).toUpperCase();
    },
    // 判断是否需要显示头像图片（有头像URL时返回true）
    hasAvatarImage(): boolean {
      return !!(this.avatar && this.avatar.trim() !== '');
    },
    // 获取当前视角的租户ID
    getCurrentTenantId(): number {
      return this.currentTenantId;
    },
    // 是否为 master 租户（平台管理租户）
    isMasterTenant(): boolean {
      // master 租户的 ID 通常为 1，或者通过配置判断
      return this.info?.tenantId === 1;
    },
  },
  actions: {
    setToken(token: string, expiresIn?: number) {
      this.token = token;
      // 使用后端返回的 expires_in（毫秒），默认 24 小时
      const ex = expiresIn ? expiresIn * 1000 : 24 * 60 * 60 * 1000;
      storage.set(ACCESS_TOKEN, token, ex);
    },
    setRefreshToken(token: string, expiresIn?: number) {
      // Refresh token 有效期较长，默认 7 天
      const ex = expiresIn ? expiresIn * 1000 : 7 * 24 * 60 * 60 * 1000;
      storage.set(REFRESH_TOKEN, token, ex);
    },
    async refreshAccessToken() {
      const refreshToken = storage.get(REFRESH_TOKEN, '');
      if (!refreshToken) {
        throw new Error('No refresh token available');
      }
      const response = await refreshTokenApi({ refresh_token: refreshToken });
      if (response.access_token) {
        this.setToken(response.access_token);
      }
      if (response.refresh_token) {
        this.setRefreshToken(response.refresh_token);
      }
      return response;
    },
    setAvatar(avatar: string) {
      this.avatar = avatar;
    },
    setUsername(username: string) {
      this.username = username;
    },
    setRealName(realName: string) {
      this.realName = realName;
    },
    setPermissions(permissions: string[]) {
      this.permissions = permissions;
    },
    setUserInfo(info: UserInfoState | null) {
      this.info = info;
    },
    setConfig(config: ConfigState | null) {
      this.config = config;
    },
    setLoginConfig(config: LoginConfigState | null) {
      this.loginConfig = config;
    },
    setCurrentTenantId(tenantId: number) {
      this.currentTenantId = tenantId;
    },
    // 统一登录
    async login(userInfo: {
      identity: string;
      password?: string;
      session_token?: string;
      captcha_type?: string;
      captcha_key?: string;
      captcha_value?: string;
      verification_code_type?: number;
      verification_code?: string;
      remember_device?: boolean;
    }) {
      try {
        const response: AuthLoginResponse = await loginApi({
          identity: userInfo.identity,
          password: userInfo.password || '',
          session_token: userInfo.session_token,
          captcha_type: userInfo.captcha_type,
          captcha_key: userInfo.captcha_key,
          captcha_value: userInfo.captcha_value,
          verification_code_type: userInfo.verification_code_type,
          verification_code: userInfo.verification_code,
          remember_device: userInfo.remember_device,
        });

        if (response.status === 'success' && response.access_token) {
          // 使用后端返回的 expires_in 设置存储过期时间
          const expiresInMs = response.expires_in ? response.expires_in * 1000 : 24 * 60 * 60 * 1000;
          storage.set(ACCESS_TOKEN, response.access_token, expiresInMs);
          this.setToken(response.access_token, response.expires_in);
          if (response.refresh_token) {
            // Refresh token 有效期通常更长，使用默认 7 天
            storage.set(REFRESH_TOKEN, response.refresh_token, 7 * 24 * 60 * 60 * 1000);
          }
        }
        return Promise.resolve(response);
      } catch (e) {
        return Promise.reject(e);
      }
    },
    // Account 转换为 UserInfoState
    accountToUserInfoState(account: Account): UserInfoState {
      return {
        id: account.id,
        tenantId: Number(account.tenant_id),
        username: account.username || '',
        realName: account.real_name,
        avatar: account.avatar,
        sex: account.sex,
        email: account.email,
        mobile: account.mobile,
        deptName: '',
        roleName: '',
        cityLabel: '',
        permissions: [],
        balance: 0,
        integral: 0,
        qq: '',
        birthday: '',
        cityId: 0,
        address: '',
        createdAt: account.created_at || '',
        loginCount: 0,
        lastLoginAt: '',
        lastLoginIp: '',
        openId: '',
      };
    },
    // 获取用户信息
    async GetInfo() {
      try {
        const account = await getProfile();
        this.setUserInfo(this.accountToUserInfoState(account));
        this.setUsername(account.username);
        this.setRealName(account.real_name);
        this.setAvatar(account.avatar);
        // 设置当前租户ID（用户所属租户）
        this.setCurrentTenantId(Number(account.tenant_id));

        // 加载用户权限
        try {
          const access = await getAccess();
          this.setPermissions(access.permissions || []);
        } catch (error) {
          console.warn('Failed to load user permissions:', error);
          // 权限加载失败不影响主流程，但记录错误
        }

        return Promise.resolve(account);
      } catch (error) {
        return Promise.reject(error);
      }
    },
    async GetConfig() {
      try {
        const config = await fetchGroupConfig(CONFIG_GROUP_BASIC);
        const nextConfig: ConfigState = {
          domain: config.basicDomain,
          version: '',
          wsAddr: '',
          mode: '',
        };
        this.setConfig(nextConfig);
        storage.set(CURRENT_CONFIG, nextConfig);
        return Promise.resolve(nextConfig);
      } catch (error) {
        return Promise.reject(error);
      }
    },
    async LoadLoginConfig() {
      try {
        const config = await getPublicLoginConfig();
        this.setLoginConfig(config);
        storage.set(CURRENT_LOGIN_CONFIG, config);
        return Promise.resolve(config);
      } catch (error) {
        return Promise.reject(error);
      }
    },
    // 是否允许获取微信openid
    allowWxOpenId(): boolean {
      if (!isWechatBrowser()) {
        return false;
      }
      return this.info === null || this.info.openId === '';
    },
    // 登出
    async logout() {
      try {
        await logoutApi();
      } catch (error) {
        console.warn('Logout API failed:', error);
        // 忽略登出错误，继续清理本地状态
      }
      // 清理本地状态
      this.setPermissions([]);
      this.setUserInfo(null);
      storage.remove(ACCESS_TOKEN);
      storage.remove(REFRESH_TOKEN);
      storage.remove(CURRENT_USER);
      storage.remove(CURRENT_DICT);
      return Promise.resolve();
    },
  },
});

// Need to be used outside the setup
export function useUserStoreWidthOut() {
  return useUserStore();
}
